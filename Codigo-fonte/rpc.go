package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
)

// Only documented read-only operations for the current CLI context. No login,
// logout, token access, account rotation, quota reset, or background polling.
type rpcClient struct {
	enc *json.Encoder
	sc  *bufio.Scanner
}

func newRPC(in io.Writer, out io.Reader) *rpcClient {
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 4096), 2<<20)
	return &rpcClient{json.NewEncoder(in), sc}
}
func (c *rpcClient) wait(id int) (json.RawMessage, error) {
	for n := 0; n < 500 && c.sc.Scan(); n++ {
		var m struct {
			ID     *int            `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(c.sc.Bytes(), &m) != nil || m.ID == nil || *m.ID != id || m.Method != "" {
			continue
		}
		if len(m.Error) > 0 && string(m.Error) != "null" {
			return nil, errors.New("O Codex recusou a consulta oficial.")
		}
		if len(m.Result) == 0 {
			return nil, errors.New("Resposta do Codex incompleta.")
		}
		return m.Result, nil
	}
	return nil, errors.New("O Codex não retornou a resposta esperada.")
}
func (c *rpcClient) init() error {
	if e := c.enc.Encode(map[string]any{"id": 0, "method": "initialize", "params": map[string]any{"capabilities": map[string]bool{"experimentalApi": true}, "clientInfo": map[string]string{"name": "lonely_accounts_local", "title": "Lonely Accounts", "version": version}}}); e != nil {
		return e
	}
	if _, e := c.wait(0); e != nil {
		return e
	}
	return c.enc.Encode(map[string]any{"method": "initialized", "params": map[string]any{}})
}
func (c *rpcClient) readAccount(id int) (*Account, error) {
	if e := c.enc.Encode(map[string]any{"id": id, "method": "account/read", "params": map[string]bool{"refreshToken": false}}); e != nil {
		return nil, e
	}
	b, e := c.wait(id)
	if e != nil {
		return nil, e
	}
	var r AccountResult
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &r) != nil || json.Unmarshal(b, &fields) != nil || fields["account"] == nil {
		return nil, errors.New("Formato da conta não reconhecido.")
	}
	if r.Account != nil {
		if !goodText(r.Account.WorkspaceName, 120) {
			r.Account.WorkspaceName = ""
		}
		if r.WorkspaceRouting != nil && validWorkspaceID(r.WorkspaceRouting.ID) {
			r.Account.WorkspaceID = r.WorkspaceRouting.ID
		}
	}
	return r.Account, nil
}
func readOfficialAccount(in io.Writer, out io.Reader) (*Account, error) {
	c := newRPC(in, out)
	if e := c.init(); e != nil {
		return nil, e
	}
	return c.readAccount(1)
}

type quotaWindow struct {
	Used     *float64 `json:"usedPercent"`
	Minutes  *int64   `json:"windowDurationMins"`
	ResetsAt *int64   `json:"resetsAt"`
}
type quotaBucket struct {
	ID        string       `json:"limitId"`
	Plan      string       `json:"planType"`
	Primary   *quotaWindow `json:"primary"`
	Secondary *quotaWindow `json:"secondary"`
}

func usageLabel(w *quotaWindow) string {
	if w == nil || w.Used == nil || math.IsNaN(*w.Used) || math.IsInf(*w.Used, 0) || *w.Used < 0 || *w.Used > 100 {
		return ""
	}
	period := "Janela"
	if w.Minutes != nil && *w.Minutes > 0 {
		m := *w.Minutes
		if m%1440 == 0 {
			period = fmt.Sprintf("%dd", m/1440)
		} else if m%60 == 0 {
			period = fmt.Sprintf("%dh", m/60)
		} else {
			period = fmt.Sprintf("%dmin", m)
		}
	}
	return fmt.Sprintf("%s: %.0f%% usado", period, *w.Used)
}
func parseUsageSnapshot(b []byte, a *Account) (*UsageSnapshot, error) {
	var r struct {
		RateLimits *quotaBucket           `json:"rateLimits"`
		ByID       map[string]quotaBucket `json:"rateLimitsByLimitId"`
	}
	if json.Unmarshal(b, &r) != nil {
		return nil, errors.New("Formato de uso não reconhecido.")
	}
	if _, e := draftFromAccount(a); e != nil || planKey(a.Plan) == "" {
		return nil, errors.New("Identidade ou plano não confirmado.")
	}
	q := r.RateLimits
	if x, ok := r.ByID["codex"]; ok {
		q = &x
	}
	if q == nil || (q.ID != "" && q.ID != "codex") {
		return nil, errors.New("Uso do Codex indisponível.")
	}
	if q.Plan != "" && (planKey(q.Plan) == "" || planKey(q.Plan) != planKey(a.Plan)) {
		return nil, errors.New("Plano do uso não coincide com a conta consultada.")
	}
	s := UsageSnapshot{Email: canon(a.Email), Plan: planKey(a.Plan), At: time.Now().UTC(), Workspace: a.WorkspaceName, WorkspaceID: a.WorkspaceID}
	for _, w := range []*quotaWindow{q.Primary, q.Secondary} {
		if usageLabel(w) == "" {
			continue
		}
		v := UsageWindow{Used: *w.Used}
		if w.Minutes != nil && *w.Minutes > 0 && *w.Minutes <= 525600 {
			v.Minutes = *w.Minutes
		}
		if w.ResetsAt != nil && *w.ResetsAt > 0 && *w.ResetsAt <= 253402300799 {
			v.ResetAt = *w.ResetsAt
		}
		s.Windows = append(s.Windows, v)
	}
	if !validSnapshot(s) || duplicateKnownWindows(s) {
		return nil, errors.New("Nenhuma janela de uso informada.")
	}
	return &s, nil
}
func parseUsage(b []byte, a *Account) (string, error) {
	s, e := parseUsageSnapshot(b, a)
	if e != nil {
		return "", e
	}
	return s.Summary(), nil
}
func readCurrentSnapshot(in io.Writer, out io.Reader, withUsage bool) (*Account, *UsageSnapshot, error, error) {
	c := newRPC(in, out)
	if e := c.init(); e != nil {
		return nil, nil, nil, e
	}
	a, e := c.readAccount(1)
	if e != nil {
		return nil, nil, nil, e
	}
	if !withUsage {
		return a, nil, nil, nil
	}
	if _, e := draftFromAccount(a); e != nil {
		return a, nil, e, nil
	}
	if e := c.enc.Encode(map[string]any{"id": 2, "method": "account/rateLimits/read"}); e != nil {
		return a, nil, e, nil
	}
	b, ue := c.wait(2)
	var u *UsageSnapshot
	if ue == nil {
		u, ue = parseUsageSnapshot(b, a)
	}
	// Discard the usage if the account changed between the two reads. Usage
	// is bound only to the account and plan observed in this CLI context.
	after, e := c.readAccount(3)
	if e != nil || after == nil || after.Type != a.Type || canon(after.Email) != canon(a.Email) || planKey(after.Plan) != planKey(a.Plan) || planKey(a.Plan) == "" || after.WorkspaceID != a.WorkspaceID || after.WorkspaceName != a.WorkspaceName {
		return nil, nil, nil, errors.New("A conta mudou ou não pôde ser confirmada durante a consulta. Atualize novamente.")
	}
	if ue != nil {
		return after, nil, ue, nil
	}
	return after, u, nil, nil
}

func readCurrentStatus(in io.Writer, out io.Reader, withUsage bool) (*Account, string, error, error) {
	a, s, ue, e := readCurrentSnapshot(in, out, withUsage)
	if s == nil {
		return a, "", ue, e
	}
	return a, s.Summary(), ue, e
}
