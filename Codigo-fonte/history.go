package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// A reading is only attributed to the identity and plan exposed by the official
// current CLI context. The protocol does not expose a verified workspace ID.
// No authentication data is recorded. No polling or account switching is done.
type UsageWindow struct {
	Minutes int64   `json:"minutes"`
	Used    float64 `json:"usedPercent"`
	ResetAt int64   `json:"resetAt,omitempty"`
	Below   bool    `json:"below,omitempty"`
}
type UsageSnapshot struct {
	Email       string        `json:"email"`
	Plan        string        `json:"plan"`
	At          time.Time     `json:"at"`
	Windows     []UsageWindow `json:"windows"`
	Workspace   string        `json:"workspace,omitempty"`
	WorkspaceID string        `json:"workspaceId,omitempty"`
	Source      string        `json:"source,omitempty"`
	ProfileID   string        `json:"profileId,omitempty"`
	ImportedAt  time.Time     `json:"importedAt,omitempty"`
}
type History struct {
	Schema   int             `json:"schema"`
	Readings []UsageSnapshot `json:"readings"`
}

const maxReadings = 20000

func validSnapshot(s UsageSnapshot) bool {
	if _, e := draftFromAccount(&Account{Type: "chatgpt", Email: s.Email, Plan: s.Plan}); e != nil || planKey(s.Plan) == "" || s.At.IsZero() || len(s.Windows) == 0 || len(s.Windows) > 2 {
		return false
	}
	if s.Source != adminSource && s.ProfileID != "" {
		return false
	}
	if s.Source != "" && s.Source != adminSource {
		return false
	}
	if s.WorkspaceID != "" && !validWorkspaceID(s.WorkspaceID) {
		return false
	}
	if s.Workspace != "" && !goodText(s.Workspace, 120) {
		return false
	}
	if s.Source == adminSource && (s.Workspace == "" || s.WorkspaceID != "" || !validLocalProfileID(s.ProfileID) || planKey(s.Plan) != "business" || s.ImportedAt.IsZero() || s.At.After(s.ImportedAt)) {
		return false
	}
	for _, w := range s.Windows {
		if w.Below && (s.Source != adminSource || w.Used != 1) {
			return false
		}
		if s.Source == adminSource && (w.ResetAt != 0 || (w.Minutes != 300 && w.Minutes != 10080)) {
			return false
		}
		if w.Minutes < 0 || w.Minutes > 525600 || math.IsNaN(w.Used) || math.IsInf(w.Used, 0) || w.Used < 0 || w.Used > 100 || w.ResetAt < 0 || w.ResetAt > 253402300799 {
			return false
		}
	}
	return true
}
func (h History) Add(s UsageSnapshot) (History, error) {
	if !validSnapshot(s) || duplicateKnownWindows(s) {
		return h, errors.New("Leitura de uso inválida; histórico não alterado.")
	}
	s.Email = canon(s.Email)
	s.Plan = planKey(s.Plan)
	s.At = s.At.UTC()
	if len(h.Readings) >= maxReadings {
		return h, errors.New("Histórico atingiu o limite de 20 mil leituras. Nenhuma leitura antiga foi excluída.")
	}
	out := History{Schema: 1, Readings: append([]UsageSnapshot(nil), h.Readings...)}
	out.Readings = append(out.Readings, s)
	return out, nil
}
func decodeHistory(b []byte) (History, error) {
	var h History
	if e := json.Unmarshal(b, &h); e != nil || h.Schema != 1 || len(h.Readings) > maxReadings {
		return History{}, errors.New("Formato do histórico inválido.")
	}
	for i, s := range h.Readings {
		if !validSnapshot(s) {
			return History{}, errors.New("Leitura inválida no histórico; arquivo preservado.")
		}
		h.Readings[i].Email = canon(s.Email)
		h.Readings[i].Plan = planKey(s.Plan)
	}
	return h, nil
}
func (h History) For(email, plan string) []UsageSnapshot {
	if planKey(plan) == "" {
		return nil
	}
	var out []UsageSnapshot
	for _, s := range h.Readings {
		if canon(email) == canon(s.Email) && planKey(plan) == planKey(s.Plan) && s.Source != adminSource && s.WorkspaceID == "" {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func duplicateKnownWindows(s UsageSnapshot) bool {
	seen := map[int64]bool{}
	for _, w := range s.Windows {
		if w.Minutes > 0 && seen[w.Minutes] {
			return true
		}
		seen[w.Minutes] = true
	}
	return false
}
func windowOf(s UsageSnapshot, minutes int64) (UsageWindow, bool) {
	var found UsageWindow
	ok := false
	for _, w := range s.Windows {
		if w.Minutes == minutes {
			if ok {
				return UsageWindow{}, false
			}
			found, ok = w, true
		}
	}
	return found, ok
}
func (s UsageSnapshot) Summary() string {
	var v []string
	for _, w := range s.Windows {
		m := w.Minutes
		u := w.Used
		v = append(v, usageLabel(&quotaWindow{Minutes: &m, Used: &u}))
	}
	return "Uso registrado • " + strings.Join(v, "  /  ") + "  •  " + s.At.Local().Format("02/01 15:04")
}
func resetLabel(w UsageWindow) string {
	if w.ResetAt == 0 {
		return "Renovação não informada"
	}
	t := time.Unix(w.ResetAt, 0).Local()
	if t.Before(time.Now()) {
		return "Renovação informada: " + t.Format("02/01 15:04") + " (passou)"
	}
	return "Renovação informada: " + t.Format("02/01 15:04")
}
func readingsLabel(n int) string {
	if n == 1 {
		return "1 leitura"
	}
	return fmt.Sprintf("%d leituras", n)
}

// Distinguish expired observations from actual current balances.
func windowExpired(w UsageWindow, now time.Time) bool {
	return w.ResetAt > 0 && !now.Before(time.Unix(w.ResetAt, 0))
}

func historyScope(c Catalog, email, plan string) string {
	n := 0
	for _, p := range c.Profiles {
		if canon(p.Email) == canon(email) && planKey(p.Plan) != "" && planKey(p.Plan) == planKey(plan) {
			n++
		}
	}
	if n > 1 {
		return fmt.Sprintf("%d perfis: histórico compartilhado", n)
	}
	return "Histórico por e-mail e plano"
}

// Time-based chart coordinates. Equal timestamps overlap, not fictitious time.
func trendFraction(first, last, at time.Time) float64 {
	if !last.After(first) {
		return 0.5
	}
	f := float64(at.Sub(first)) / float64(last.Sub(first))
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}
