package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func profile(email, workspace, plan string) Profile {
	return Profile{Name: workspace, Email: email, Workspace: workspace, Plan: plan}
}
func TestTwentyAndPersistence(t *testing.T) {
	c := Catalog{Schema: 1}
	ids := map[string]bool{}
	for i := 0; i < 20; i++ {
		var e error
		c, e = c.Upsert(profile(fmt.Sprintf("test%d@example.com", i), "Pessoal", "Plus"))
		if e != nil {
			t.Fatal(e)
		}
	}
	b, _ := json.Marshal(c)
	r, e := decodeCatalog(b)
	if e != nil || len(r.Profiles) != 20 {
		t.Fatal(e)
	}
	for _, p := range r.Profiles {
		if ids[p.ID] {
			t.Fatal("duplicate ID")
		}
		ids[p.ID] = true
	}
	if len(r.Remove(r.Profiles[2].ID).Profiles) != 19 {
		t.Fatal("remove failed")
	}
}
func TestPlusTeamAndDuplicates(t *testing.T) {
	c := Catalog{Schema: 1}
	c, _ = c.Upsert(profile("user@example.com", "Pessoal", "Plus"))
	c, e := c.Upsert(profile("USER@example.com", "Palace", "Team"))
	if e != nil || len(c.Profiles) != 2 {
		t.Fatal(e)
	}
	if _, e = c.Upsert(profile("USER@example.com", " palace ", "Business")); e == nil {
		t.Fatal("duplicate")
	}
	a := &Account{Type: "chatgpt", Email: "user@example.com", Plan: "team"}
	if s, _ := describeMatch(c, c.Profiles[0], a); s != "Plano diferente" {
		t.Fatal(s)
	}
	if s, _ := describeMatch(c, c.Profiles[1], a); s != "E-mail e plano coincidem" {
		t.Fatal(s)
	}
	c, _ = c.Upsert(profile("user@example.com", "Outra equipe", "Business"))
	if s, _ := describeMatch(c, c.Profiles[1], a); s != "Workspace ambíguo" {
		t.Fatal(s)
	}
}
func TestWrongAndUnavailable(t *testing.T) {
	p := profile("a@example.com", "Pessoal", "Plus")
	for _, a := range []*Account{nil, {Type: "chatgpt", Email: "b@example.com", Plan: "plus"}, {Type: "chatgpt", Email: "a@example.com", Plan: "unknown"}, {Type: "apiKey"}, {Type: "chatgpt", Email: "", Plan: "plus"}} {
		s, _ := describeMatch(Catalog{}, p, a)
		if s == "E-mail e plano coincidem" {
			t.Fatal(s)
		}
	}
}
func TestMalformedCatalog(t *testing.T) {
	for _, b := range []string{`broken`, `{"schema":9}`, `{"schema":1,"profiles":[{"id":""}]}`} {
		if _, e := decodeCatalog([]byte(b)); e == nil {
			t.Fatal(b)
		}
	}
}
func TestReadOnlyProtocol(t *testing.T) {
	var in bytes.Buffer
	out := strings.NewReader("{\"id\":0,\"result\":{}}\n{\"method\":\"account/updated\",\"params\":{}}\n{\"id\":1,\"result\":{\"account\":{\"type\":\"chatgpt\",\"email\":\"user@example.com\",\"planType\":\"team\"}}}\n")
	a, e := readOfficialAccount(&in, out)
	if e != nil || a.Plan != "team" {
		t.Fatal(a, e)
	}
	if strings.Count(in.String(), "\n") != 3 || !strings.Contains(in.String(), `"refreshToken":false`) {
		t.Fatal(in.String())
	}
}
func TestProtocolError(t *testing.T) {
	var in bytes.Buffer
	for _, response := range []string{"{\"id\":0,\"error\":{}}\n", "{\"id\":0,\"result\":{}}\n{\"id\":1,\"result\":{}}\n"} {
		if _, e := readOfficialAccount(&in, strings.NewReader(response)); e == nil {
			t.Fatal(response)
		}
	}
}

func TestDraftFromAccount(t *testing.T) {
	p, e := draftFromAccount(&Account{Type: "chatgpt", Email: "USER@example.com", Plan: "team"})
	if e != nil || p.Name != "user" || p.Email != "user@example.com" || p.Plan != "Business (Team)" || p.Workspace != "" || p.ID != "" {
		t.Fatal(p, e)
	}
	if _, e := draftFromAccount(&Account{Type: "chatgpt", Email: "bad", Plan: "plus"}); e == nil {
		t.Fatal("bad identity accepted")
	}
}
func TestMatchesNeverMixPlusAndTeam(t *testing.T) {
	c := Catalog{Schema: 1}
	c, _ = c.Upsert(profile("a@example.com", "Pessoal", "Plus"))
	c, _ = c.Upsert(profile("a@example.com", "Empresa 1", "Team"))
	c, _ = c.Upsert(profile("a@example.com", "Empresa 2", "Business"))
	m := matchingProfiles(c, &Account{Type: "chatgpt", Email: "a@example.com", Plan: "plus"})
	if len(m) != 1 || m[0].Workspace != "Pessoal" {
		t.Fatal(m)
	}
	if m := matchingProfiles(c, &Account{Type: "chatgpt", Email: "a@example.com", Plan: "business"}); len(m) != 2 {
		t.Fatal(m)
	}
	if m := matchingProfiles(c, &Account{Type: "chatgpt", Email: "a@example.com", Plan: "unknown"}); len(m) != 0 {
		t.Fatal(m)
	}
}
func TestCurrentUsageReadOnly(t *testing.T) {
	var in bytes.Buffer
	a := `{"account":{"type":"chatgpt","email":"a@example.com","planType":"plus"}}`
	out := strings.NewReader("{\"id\":0,\"result\":{}}\n" + `{"id":1,"result":` + a + "}\n" + `{"id":2,"result":{"rateLimits":{"limitId":"codex","planType":"plus","primary":{"usedPercent":33,"windowDurationMins":300},"secondary":{"usedPercent":12,"windowDurationMins":10080}}}}` + "\n" + `{"id":3,"result":` + a + "}\n")
	acc, u, ue, e := readCurrentStatus(&in, out, true)
	if e != nil || ue != nil || acc == nil || !strings.Contains(u, "5h: 33% usado") || !strings.Contains(u, "7d: 12% usado") {
		t.Fatal(acc, u, ue, e)
	}
	if strings.Count(in.String(), "account/read") != 2 || strings.Count(in.String(), "account/rateLimits/read") != 1 || strings.Contains(in.String(), "login") {
		t.Fatal(in.String())
	}
}
func TestUsageRejectsChangedAccount(t *testing.T) {
	var in bytes.Buffer
	out := strings.NewReader(`{"id":0,"result":{}}` + "\n" + `{"id":1,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"plus"}}}` + "\n" + `{"id":2,"result":{"rateLimits":{"primary":{"usedPercent":33}}}}` + "\n" + `{"id":3,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"team"}}}` + "\n")
	acc, u, _, e := readCurrentStatus(&in, out, true)
	if e == nil || acc != nil || u != "" {
		t.Fatal(acc, u, e)
	}
}
func TestUsageUnavailableOrMismatch(t *testing.T) {
	a := &Account{Type: "chatgpt", Email: "a@example.com", Plan: "plus"}
	for _, b := range []string{`{}`, `{"rateLimits":{"planType":"team","primary":{"usedPercent":12}}}`, `{"rateLimits":{"primary":{"usedPercent":150}}}`, `{"rateLimits":{"primary":{}}}`} {
		if u, e := parseUsage([]byte(b), a); e == nil || u != "" {
			t.Fatal(b, u, e)
		}
	}
}

func TestLegacyCatalogPreservesIDs(t *testing.T) {
	legacy := []byte(`{"schema":1,"profiles":[{"id":"00000000000000000000000000000001","name":"Conta pessoal","email":"a@example.com","workspace":"Pessoal","plan":"Plus"},{"id":"00000000000000000000000000000002","name":"Conta equipe","email":"a@example.com","workspace":"Equipe","plan":"Business (Team)"}]}`)
	c, e := decodeCatalog(legacy)
	if e != nil || len(c.Profiles) != 2 {
		t.Fatal(c, e)
	}
	data, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	again, e := decodeCatalog(data)
	if e != nil {
		t.Fatal(e)
	}
	for i, p := range c.Profiles {
		if again.Profiles[i] != p {
			t.Fatal("legacy profile changed", i)
		}
	}
	if c.Profiles[0].ID != "00000000000000000000000000000001" || c.Profiles[1].ID != "00000000000000000000000000000002" {
		t.Fatal("legacy IDs changed")
	}
}
