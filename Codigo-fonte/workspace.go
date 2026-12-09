package main

import (
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const adminSource = "admin-report"

// Scope is immutable within a reading. A local label is not an official ID.
func validWorkspaceID(s string) bool    { return goodText(s, 200) && strings.TrimSpace(s) == s }
func validLocalProfileID(s string) bool { b, e := hex.DecodeString(s); return e == nil && len(b) == 16 }
func groupedProfiles(c Catalog) []Profile {
	out := append([]Profile(nil), c.Profiles...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if canon(a.Email) != canon(b.Email) {
			return canon(a.Email) < canon(b.Email)
		}
		if planKey(a.Plan) != planKey(b.Plan) {
			return planKey(a.Plan) < planKey(b.Plan)
		}
		return canon(a.Workspace) < canon(b.Workspace)
	})
	return out
}
func distinctAccounts(c Catalog) int {
	m := map[string]bool{}
	for _, p := range c.Profiles {
		m[canon(p.Email)] = true
	}
	return len(m)
}
func sameIdentity(s UsageSnapshot, p Profile) bool {
	return canon(s.Email) == canon(p.Email) && planKey(s.Plan) == planKey(p.Plan)
}
func (h History) ProfileReadings(p Profile, source string) []UsageSnapshot {
	var out []UsageSnapshot
	for _, s := range h.Readings {
		if !sameIdentity(s, p) {
			continue
		}
		switch source {
		case "admin":
			if s.Source != adminSource || s.ProfileID != p.ID || canon(s.Workspace) != canon(p.Workspace) {
				continue
			}
		case "legacy":
			if s.Source == adminSource || s.WorkspaceID != "" {
				continue
			}
		default:
			if s.Source == adminSource || p.WorkspaceID == "" || s.WorkspaceID != p.WorkspaceID {
				continue
			}
		}
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].At.Equal(out[j].At) {
			return out[i].ImportedAt.Before(out[j].ImportedAt)
		}
		return out[i].At.Before(out[j].At)
	})
	return out
}
func (h History) LatestScoped(p Profile) (*UsageSnapshot, string) {
	var best *UsageSnapshot
	source := ""
	for _, key := range []string{"cli", "admin"} {
		r := h.ProfileReadings(p, key)
		if len(r) == 0 {
			continue
		}
		s := r[len(r)-1]
		if best == nil || s.At.After(best.At) {
			best = &s
			source = key
		}
	}
	return best, source
}
func sourceCaption(s UsageSnapshot) string {
	if s.Source == adminSource {
		return "Relatório administrativo · até " + s.At.UTC().Format("02/01/2006") + " UTC"
	}
	if s.WorkspaceID != "" {
		return "CLI · " + s.At.Local().Format("02/01/2006 15:04")
	}
	return "CLI legado · " + s.At.Local().Format("02/01/2006 15:04")
}
func usagePercent(w UsageWindow) string {
	if w.Below {
		return fmt.Sprintf("<%.0f%%", w.Used)
	}
	return fmt.Sprintf("%.0f%%", w.Used)
}
func parseReportPercent(s string, period int64) (UsageWindow, bool, error) {
	w := UsageWindow{Minutes: period}
	s = canon(s)
	if s == "" || s == "—" || s == "-" || s == "indisponível" || s == "indisponivel" || s == "unavailable" || s == "n/a" {
		return w, false, nil
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if strings.HasPrefix(s, "<") {
		w.Below = true
		s = strings.TrimSpace(s[1:])
	}
	v, e := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100 || (w.Below && v != 1) {
		return w, false, errors.New("Use percentual de 0 a 100, <1% ou indisponível.")
	}
	w.Used = v
	return w, true, nil
}

// Accept either explicit three-column rows or a plain-text selection of the
// administrative table. In the latter case an e-mail begins a row; both
// labelled metrics must occur exactly once, unless the row is unavailable.
var reportEmailLine = regexp.MustCompile(`(?i)[a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9.-]+\.[a-z]{2,}`)
var reportMetric = regexp.MustCompile(`(?i)(semanal|weekly|5\s*(?:horas|hours|h))\s*[:=]?\s*(<\s*1\s*%|[0-9]+(?:[.,][0-9]+)?\s*%|indispon[ií]vel|unavailable|n/a)`)

func adminInputCSV(input string) (string, error) {
	// Explicit row format takes precedence. Tab-delimited three-column rows
	// are accepted only if no labelled dashboard fields occur.
	if strings.Contains(input, ";") || (strings.Contains(input, "\t") && !reportMetric.MatchString(input)) {
		return input, nil
	}
	emails := reportEmailLine.FindAllStringIndex(input, -1)
	if len(emails) == 0 {
		return input, nil
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = ';'
	for i, loc := range emails {
		end := len(input)
		if i+1 < len(emails) {
			end = emails[i+1][0]
		}
		email := input[loc[0]:loc[1]]
		body := input[loc[1]:end]
		fields := reportMetric.FindAllStringSubmatch(body, -1)
		values := map[string]string{}
		for _, f := range fields {
			key := "5h"
			if canon(f[1]) == "semanal" || canon(f[1]) == "weekly" {
				key = "7d"
			}
			if _, ok := values[key]; ok {
				return "", fmt.Errorf("Mais de um percentual %s na linha de %s; use o formato de três colunas.", key, email)
			}
			values[key] = strings.ReplaceAll(f[2], " ", "")
		}
		if len(values) == 0 && (strings.Contains(canon(body), "indisponível") || strings.Contains(canon(body), "unavailable")) {
			values["5h"] = "indisponível"
			values["7d"] = "indisponível"
		}
		if len(values) != 2 {
			return "", fmt.Errorf("Não foi possível identificar as duas janelas de %s no texto copiado; use e-mail;5h;semanal.", email)
		}
		if e := w.Write([]string{email, values["5h"], values["7d"]}); e != nil {
			return "", e
		}
	}
	w.Flush()
	return b.String(), w.Error()
}

// Only imports user-provided rows from an authorized administrative report.
// No session changes, network requests, credentials, or scraping.
func parseAdminReport(c Catalog, workspace, date, input string, now time.Time) ([]UsageSnapshot, int, error) {
	workspace = strings.TrimSpace(workspace)
	if !goodText(workspace, 120) {
		return nil, 0, errors.New("Informe o nome exato do workspace do relatório.")
	}
	day, e := time.Parse("02/01/2006", strings.TrimSpace(date))
	if e != nil || day.Year() < 2000 || day.After(now.UTC()) {
		return nil, 0, errors.New("Informe a data UTC do relatório (DD/MM/AAAA), sem data futura.")
	}
	if len(input) > 200000 {
		return nil, 0, errors.New("Relatório muito grande; divida em lotes menores.")
	}
	input, e = adminInputCSV(input)
	if e != nil {
		return nil, 0, e
	}
	var out []UsageSnapshot
	skipped := 0
	seen := map[string]bool{}
	r := csv.NewReader(strings.NewReader(input))
	r.Comma = ';'
	if strings.Contains(input, "\t") && !strings.Contains(input, ";") {
		r.Comma = '\t'
	}
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	for n := 1; ; n++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(row) != 3 {
			return nil, 0, fmt.Errorf("Linha %d: use e-mail;5h usado;semanal usado.", n)
		}
		email := canon(row[0])
		if n == 1 && (email == "email" || email == "e-mail") {
			continue
		}
		if seen[email] {
			return nil, 0, fmt.Errorf("Linha %d: e-mail repetido no mesmo relatório.", n)
		}
		seen[email] = true
		w5, b5, e5 := parseReportPercent(row[1], 300)
		w7, b7, e7 := parseReportPercent(row[2], 10080)
		if e5 != nil || e7 != nil {
			return nil, 0, fmt.Errorf("Linha %d: percentual inválido.", n)
		}
		if !b5 && !b7 {
			skipped++
			continue
		}
		// A named organization is local user-confirmed metadata, not an official workspace ID.
		count := 0
		var p Profile
		for _, q := range c.Profiles {
			if canon(q.Email) == email && canon(q.Workspace) == canon(workspace) && planKey(q.Plan) == "business" {
				count++
				p = q
			}
		}
		if count != 1 {
			return nil, 0, fmt.Errorf("Linha %d: cadastre exatamente um perfil Business para %s neste workspace antes de importar.", n, email)
		}
		s := UsageSnapshot{Email: p.Email, Plan: "business", Workspace: p.Workspace, Source: adminSource, ProfileID: p.ID, At: day, ImportedAt: now.UTC()}
		if b5 {
			s.Windows = append(s.Windows, w5)
		}
		if b7 {
			s.Windows = append(s.Windows, w7)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, skipped, errors.New("Nenhum percentual disponível para importar.")
	}
	return out, skipped, nil
}
func (h History) AddReport(rows []UsageSnapshot) (History, int, error) {
	next := h
	added := 0
	for _, s := range rows {
		if s.Source != adminSource || !validSnapshot(s) {
			return h, 0, errors.New("Relatório inválido; nada foi salvo.")
		}
		duplicate := false
		for _, old := range next.Readings {
			if old.Source != adminSource || old.ProfileID != s.ProfileID || canon(old.Email) != canon(s.Email) || canon(old.Workspace) != canon(s.Workspace) || !old.At.Equal(s.At) || len(old.Windows) != len(s.Windows) {
				continue
			}
			same := true
			for i, w := range old.Windows {
				if w != s.Windows[i] {
					same = false
					break
				}
			}
			if same {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		var e error
		next, e = next.Add(s)
		if e != nil {
			return h, 0, e
		}
		added++
	}
	return next, added, nil
}
func bindProfile(c Catalog, p Profile, a *Account) (Catalog, error) {
	if a == nil || a.Type != "chatgpt" || !validWorkspaceID(a.WorkspaceID) || !goodText(a.WorkspaceName, 120) {
		return c, errors.New("O CLI não informou nome e ID do workspace. Nenhum vínculo foi criado.")
	}
	if canon(p.Email) != canon(a.Email) || planKey(p.Plan) == "" || planKey(p.Plan) != planKey(a.Plan) || canon(p.Workspace) != canon(a.WorkspaceName) {
		return c, errors.New("E-mail, plano ou nome do workspace não coincidem. Confirme no cliente oficial.")
	}
	if p.WorkspaceID != "" && p.WorkspaceID != a.WorkspaceID {
		return c, errors.New("Este perfil já possui outro ID de workspace. Não será substituído automaticamente.")
	}
	for _, q := range c.Profiles {
		if q.ID != p.ID && canon(q.Email) == canon(p.Email) && q.WorkspaceID == a.WorkspaceID {
			return c, errors.New("Este workspace já está vinculado a outro perfil desta conta.")
		}
	}
	p.WorkspaceID = a.WorkspaceID
	return c.Upsert(p)
}
