package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

// Recognizes explicit rows joined by a clipboard that removed line breaks.
// A delimiter-free join is accepted only after an unambiguous % or unavailable
// marker; numeric joins without a delimiter are rejected instead of guessed.
var explicitRow = regexp.MustCompile(`(?i)([a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9.-]+\.[a-z]{2,})\s*;\s*(<\s*1\s*%|[0-9]+(?:[.,][0-9]+)?\s*%?|indispon[ií]vel|n/a|—|-)\s*;\s*(<\s*1\s*%|[0-9]+(?:[.,][0-9]+)?\s*%?|indispon[ií]vel|n/a|—|-)`)

func repairReportRows(input string) (string, error) {
	input = strings.TrimSpace(strings.TrimPrefix(input, "\ufeff"))
	input = strings.ReplaceAll(strings.ReplaceAll(input, "\r\n", "\n"), "\r", "\n")
	if !strings.Contains(input, ";") {
		return input, nil
	}
	// Preserve well-formed three-column CSV (including optional header and quoted cells).
	normal := csv.NewReader(strings.NewReader(input))
	normal.Comma = ';'
	normal.FieldsPerRecord = 3
	normal.TrimLeadingSpace = true
	good := true
	count := 0
	for {
		row, e := normal.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			good = false
			break
		}
		count++
		email := canon(row[0])
		if count == 1 && (email == "email" || email == "e-mail") {
			continue
		}
		if _, e := draftFromAccount(&Account{Type: "chatgpt", Email: email, Plan: "business"}); e != nil {
			good = false
			break
		}
		if _, _, e := parseReportPercent(row[1], 300); e != nil {
			good = false
			break
		}
		if _, _, e := parseReportPercent(row[2], 10080); e != nil {
			good = false
			break
		}
	}
	if good && count > 0 {
		return input, nil
	}
	// Repair malformed explicit rows only.
	input = strings.TrimPrefix(input, "email;5h;semanal\n")
	input = strings.TrimPrefix(input, "e-mail;5h;semanal\n")
	var out strings.Builder
	cursor := 0
	for _, m := range explicitRow.FindAllStringSubmatchIndex(input, -1) {
		if strings.TrimSpace(input[cursor:m[0]]) != "" {
			return "", errors.New("Texto entre linhas não reconhecido. Confira e-mail;5h;semanal.")
		}
		if cursor > 0 && m[0] == cursor {
			prev := input[:cursor]
			if !strings.HasSuffix(prev, "%") && !strings.HasSuffix(canon(prev), "indisponível") && !strings.HasSuffix(canon(prev), "indisponivel") && !strings.HasSuffix(canon(prev), "n/a") && !strings.HasSuffix(prev, "—") {
				return "", errors.New("Linhas sem separador após um número. Insira uma quebra de linha.")
			}
		}
		out.WriteString(input[m[2]:m[3]] + ";" + strings.TrimSpace(input[m[4]:m[5]]) + ";" + strings.TrimSpace(input[m[6]:m[7]]) + "\n")
		cursor = m[1]
	}
	if cursor == 0 || strings.TrimSpace(input[cursor:]) != "" {
		return "", errors.New("Não foi possível separar as linhas. Confira os três campos de cada usuário.")
	}
	return out.String(), nil
}

type ReportEntry struct {
	Profile     Profile
	New         bool
	Has5, Has7  bool
	Five, Seven UsageWindow
}
type ReportBatch struct {
	Catalog                Catalog
	Rows                   []UsageSnapshot
	Entries                []ReportEntry
	Workspace, Date        string
	NewCount, MissingCount int
}

func prepareReportBatch(c Catalog, workspace, date, raw string, now time.Time) (ReportBatch, error) {
	b := ReportBatch{Catalog: c, Workspace: strings.TrimSpace(workspace), Date: strings.TrimSpace(date)}
	if !goodText(b.Workspace, 120) {
		return b, errors.New("Informe o nome exato do workspace.")
	}
	day, e := time.Parse("02/01/2006", b.Date)
	if e != nil || day.Year() < 2000 || day.After(now.UTC()) {
		return b, errors.New("Informe a data UTC do painel (DD/MM/AAAA), sem data futura.")
	}
	if len(raw) > 200000 {
		return b, errors.New("Relatório muito grande; divida em lotes.")
	}
	raw, e = repairReportRows(raw)
	if e != nil {
		return b, e
	}
	raw, e = adminInputCSV(raw)
	if e != nil {
		return b, e
	}
	r := csv.NewReader(strings.NewReader(raw))
	r.Comma = ';'
	if strings.Contains(raw, "\t") && !strings.Contains(raw, ";") {
		r.Comma = '\t'
	}
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	seen := map[string]bool{}
	for n := 1; ; n++ {
		fields, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(fields) != 3 {
			return b, fmt.Errorf("Linha %d: use e-mail;5h usado;semanal usado.", n)
		}
		email := canon(fields[0])
		if n == 1 && (email == "email" || email == "e-mail") {
			continue
		}
		if seen[email] {
			return b, fmt.Errorf("Linha %d: e-mail repetido.", n)
		}
		seen[email] = true
		if len(seen) > 200 {
			return b, errors.New("Limite de 200 membros por importação.")
		}
		five, has5, e5 := parseReportPercent(fields[1], 300)
		seven, has7, e7 := parseReportPercent(fields[2], 10080)
		if e5 != nil || e7 != nil {
			return b, fmt.Errorf("Linha %d: percentual inválido.", n)
		}
		var p Profile
		count := 0
		for _, q := range b.Catalog.Profiles {
			if canon(q.Email) == email && canon(q.Workspace) == canon(b.Workspace) && planKey(q.Plan) == "business" {
				p = q
				count++
			}
		}
		if count > 1 {
			return b, fmt.Errorf("Linha %d: perfil ambíguo; revise o cadastro.", n)
		}
		isNew := count == 0
		if isNew {
			draft, err := draftFromAccount(&Account{Type: "chatgpt", Email: email, Plan: "business"})
			if err != nil {
				return b, fmt.Errorf("Linha %d: e-mail inválido.", n)
			}
			if existing := profilesForEmail(b.Catalog, email); len(existing) > 0 {
				draft.Name = sharedAccountName(existing, email)
			}
			draft.Workspace = b.Workspace
			draft, err = normalizeProfile(draft)
			if err != nil {
				return b, err
			}
			b.Catalog, err = b.Catalog.Upsert(draft)
			if err != nil {
				return b, err
			}
			p = draft
			b.NewCount++
		}
		b.Entries = append(b.Entries, ReportEntry{p, isNew, has5, has7, five, seven})
		if !has5 && !has7 {
			b.MissingCount++
			continue
		}
		s := UsageSnapshot{Email: p.Email, Plan: "business", Workspace: p.Workspace, Source: adminSource, ProfileID: p.ID, At: day, ImportedAt: now.UTC()}
		if has5 {
			s.Windows = append(s.Windows, five)
		}
		if has7 {
			s.Windows = append(s.Windows, seven)
		}
		b.Rows = append(b.Rows, s)
	}
	if len(b.Entries) == 0 {
		return b, errors.New("Nenhum membro identificado.")
	}
	return b, nil
}
func (b ReportBatch) PreviewText() string {
	var s strings.Builder
	fmt.Fprintf(&s, "%s  |  referência: %s UTC\r\n%d membros · %d novos cadastros · %d sem percentuais\r\n\r\n", b.Workspace, b.Date, len(b.Entries), b.NewCount, b.MissingCount)
	for _, e := range b.Entries {
		status := "EXISTENTE"
		if e.New {
			status = "NOVO"
		}
		v5, v7 := "Indisponível", "Indisponível"
		if e.Has5 {
			v5 = usagePercent(e.Five)
		}
		if e.Has7 {
			v7 = usagePercent(e.Seven)
		}
		fmt.Fprintf(&s, "[%s] %s\r\n%s · 5h usado: %s · semanal usado: %s\r\n\r\n", status, e.Profile.Email, e.Profile.Workspace, v5, v7)
	}
	return s.String()
}

func sameCatalog(a, b Catalog) bool {
	if a.Schema != b.Schema || len(a.Profiles) != len(b.Profiles) {
		return false
	}
	for i, p := range a.Profiles {
		if p != b.Profiles[i] {
			return false
		}
	}
	return true
}
