package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func workspaceFixture(t *testing.T) (Catalog, Profile, Profile, Profile) {
	t.Helper()
	c := Catalog{Schema: 1}
	var e error
	for _, p := range []Profile{profile("a@example.com", "Workspace A", "Business"), profile("a@example.com", "Workspace B", "Business"), profile("a@example.com", "Pessoal", "Plus")} {
		c, e = c.Upsert(p)
		if e != nil {
			t.Fatal(e)
		}
	}
	return c, c.Profiles[0], c.Profiles[1], c.Profiles[2]
}
func TestWorkspaceSeparateAdminHistory(t *testing.T) {
	c, a, b, p := workspaceFixture(t)
	now := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	h := History{Schema: 1}
	h, _ = h.Add(reading(a.Email, a.Plan, 77, now))
	for i, q := range []Profile{a, b} {
		raw := []string{"a@example.com;49%;69%", "a@example.com;7%;4%"}[i]
		rows, _, e := parseAdminReport(c, q.Workspace, "02/12/2026", raw, now)
		if e != nil {
			t.Fatal(e)
		}
		h, _, e = h.AddReport(rows)
		if e != nil {
			t.Fatal(e)
		}
	}
	d, _ := json.Marshal(h)
	h, e := decodeHistory(d)
	if e != nil {
		t.Fatal(e)
	}
	ar, br := h.ProfileReadings(a, "admin"), h.ProfileReadings(b, "admin")
	if len(ar) != 1 || len(br) != 1 || ar[0].Windows[0].Used != 49 || br[0].Windows[0].Used != 7 || len(h.ProfileReadings(p, "admin")) != 0 || len(h.For(a.Email, a.Plan)) != 1 || len(h.ProfileReadings(a, "cli")) != 0 {
		t.Fatal(h)
	}
}
func TestWorkspaceReadIdentityAndBinding(t *testing.T) {
	c, a, b, _ := workspaceFixture(t)
	raw := `{"id":0,"result":{}}
{"id":1,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"team","workspaceName":"Workspace A"},"workspaceRouting":{"chatgptAccountId":"workspace-id-a"}}}
{"id":2,"result":{"rateLimits":{"limitId":"codex","primary":{"usedPercent":10,"windowDurationMins":300}}}}
{"id":3,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"team","workspaceName":"Workspace A"},"workspaceRouting":{"chatgptAccountId":"workspace-id-a"}}}
`
	var in bytes.Buffer
	account, s, ue, e := readCurrentSnapshot(&in, strings.NewReader(raw), true)
	if e != nil || ue != nil || s == nil || s.WorkspaceID != "workspace-id-a" || s.Workspace != "Workspace A" {
		t.Fatal(account, s, ue, e)
	}
	c, e = bindProfile(c, a, account)
	if e != nil {
		t.Fatal(e)
	}
	a = c.Profiles[0]
	if _, e = bindProfile(c, b, account); e == nil {
		t.Fatal("wrong workspace bound")
	}
	h := History{Schema: 1}
	h, e = h.Add(*s)
	if e != nil || len(h.ProfileReadings(a, "cli")) != 1 || len(h.ProfileReadings(b, "cli")) != 0 || len(h.For(a.Email, a.Plan)) != 0 {
		t.Fatal(h, e)
	}
}
func TestWorkspaceChangeDuringReadRejected(t *testing.T) {
	raw := `{"id":0,"result":{}}
{"id":1,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"team","workspaceName":"A"},"workspaceRouting":{"chatgptAccountId":"a"}}}
{"id":2,"result":{"rateLimits":{"primary":{"usedPercent":10,"windowDurationMins":300}}}}
{"id":3,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"team","workspaceName":"B"},"workspaceRouting":{"chatgptAccountId":"b"}}}
`
	var in bytes.Buffer
	a, s, _, e := readCurrentSnapshot(&in, strings.NewReader(raw), true)
	if e == nil || a != nil || s != nil {
		t.Fatal(a, s, e)
	}
}
func TestReportPasteFromVisibleRows(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	raw := "Usuários\nPessoa A\na@example.com\nPadrão\nSemanal\t<1%\n5 horas\t49%\nManter Padrão\nOutra Pessoa\nunknown@example.com\nIndisponível\n"
	r, sk, e := parseAdminReport(c, a.Workspace, "02/12/2026", raw, now)
	if e != nil || sk != 1 || len(r) != 1 || r[0].Windows[0].Used != 49 || !r[0].Windows[1].Below || r[0].Windows[1].Used != 1 {
		t.Fatal(r, sk, e)
	}
	val, _, live := quotaCaption(r[0], 10080, now)
	if live || val != "<1% usado" {
		t.Fatal(val, live)
	}
	var b bytes.Buffer
	if e = writeHistoryCSV(&b, r); e != nil || !strings.Contains(b.String(), "Relatório administrativo;<;") {
		t.Fatal(b.String(), e)
	}
}
func TestReportDuplicatesAndInvalidData(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	r, _, e := parseAdminReport(c, a.Workspace, "02/12/2026", "a@example.com;49;69", now)
	if e != nil {
		t.Fatal(e)
	}
	h := History{Schema: 1}
	h, n, e := h.AddReport(r)
	if n != 1 || e != nil {
		t.Fatal(n, e)
	}
	h, n, e = h.AddReport(r)
	if n != 0 || e != nil || len(h.Readings) != 1 {
		t.Fatal(n, e)
	}
	for _, input := range []string{"a@example.com;101;9", "a@example.com;NaN;10", "a@example.com;49;69\na@example.com;5;6", "bad@example.com;9;10", "a@example.com\nSemanal 30%\nSemanal 20%\n5 horas 10%"} {
		if _, _, e = parseAdminReport(c, a.Workspace, "02/12/2026", input, now); e == nil {
			t.Fatal(input)
		}
	}
	if _, _, e = parseAdminReport(c, a.Workspace, "10/12/2026", "a@example.com;49;69", now); e == nil {
		t.Fatal("future date")
	}
}
func TestReportLocalProfileNotTransferred(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	now := time.Now()
	r, _, e := parseAdminReport(c, a.Workspace, now.UTC().Format("02/01/2006"), "a@example.com;49;69", now)
	if e != nil {
		t.Fatal(e)
	}
	h := History{Schema: 1}
	h, _, e = h.AddReport(r)
	if e != nil {
		t.Fatal(e)
	}
	p := a
	p.ID = ""
	p, e = normalizeProfile(p)
	if e != nil || len(h.ProfileReadings(p, "admin")) != 0 {
		t.Fatal("new profile inherited history", e)
	}
	a.Workspace = "New organization"
	if len(h.ProfileReadings(a, "admin")) != 0 {
		t.Fatal("moved workspace inherited history")
	}
}
func TestAccountGroupsAndLegacy(t *testing.T) {
	c, _, _, _ := workspaceFixture(t)
	var e error
	c, e = c.Upsert(profile("b@example.com", "Pessoal", "Plus"))
	if e != nil {
		t.Fatal(e)
	}
	g := groupedProfiles(c)
	if distinctAccounts(c) != 2 || len(g) != 4 || g[0].Email != "a@example.com" || g[2].Email != "a@example.com" || g[3].Email != "b@example.com" {
		t.Fatal(g)
	}
}
