package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func reading(email, plan string, used float64, at time.Time) UsageSnapshot {
	return UsageSnapshot{Email: email, Plan: plan, At: at, Windows: []UsageWindow{{Minutes: 300, Used: used, ResetAt: at.Add(time.Hour).Unix()}, {Minutes: 10080, Used: used / 2}}}
}
func TestHistoryKeepsPreviousAccountAndPlan(t *testing.T) {
	h := History{Schema: 1}
	base := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	var e error
	for i, s := range []UsageSnapshot{reading("a@example.com", "plus", 20, base), reading("b@example.com", "team", 64, base.Add(time.Minute)), reading("a@example.com", "business", 77, base.Add(2*time.Minute)), reading("A@example.com", "Plus", 34, base.Add(3*time.Minute))} {
		h, e = h.Add(s)
		if e != nil {
			t.Fatal(i, e)
		}
	}
	b, _ := json.Marshal(h)
	again, e := decodeHistory(b)
	if e != nil {
		t.Fatal(e)
	}
	a := again.For("a@example.com", "plus")
	team := again.For("a@example.com", "team")
	other := again.For("b@example.com", "business")
	if len(a) != 2 || a[0].Windows[0].Used != 20 || a[1].Windows[0].Used != 34 || len(team) != 1 || team[0].Windows[0].Used != 77 || len(other) != 1 || other[0].Windows[0].Used != 64 {
		t.Fatalf("mismatch %+v %+v %+v", a, team, other)
	}
}
func TestInvalidHistoryDoesNotOverwrite(t *testing.T) {
	h := History{Schema: 1}
	base := time.Now()
	h, _ = h.Add(reading("a@example.com", "plus", 10, base))
	for _, s := range []UsageSnapshot{reading("a@example.com", "team", math.NaN(), base), reading("a@example.com", "team", 101, base), reading("a@example.com", "unknown", 10, base)} {
		n, e := h.Add(s)
		if e == nil || len(n.Readings) != 1 {
			t.Fatal("bad snapshot accepted")
		}
	}
	for _, b := range []string{`{"schema":2}`, `{"schema":1,"readings":[{}]}`, `broken`} {
		if _, e := decodeHistory([]byte(b)); e == nil {
			t.Fatal("corrupt history accepted")
		}
	}
}
func TestHistoryTwentyAccounts(t *testing.T) {
	h := History{Schema: 1}
	now := time.Now()
	for i := 0; i < 20; i++ {
		p := profile(string(rune('a'+i))+"@example.com", "Personal", "Plus")
		var e error
		h, e = h.Add(reading(p.Email, p.Plan, float64(i), now))
		if e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 20; i++ {
		r := h.For(string(rune('a'+i))+"@example.com", "plus")
		if len(r) != 1 || r[0].Windows[0].Used != float64(i) {
			t.Fatal(i, r)
		}
	}
}
func TestUsageStructuredResetAndWindows(t *testing.T) {
	a := &Account{Type: "chatgpt", Email: "a@example.com", Plan: "team"}
	s, e := parseUsageSnapshot([]byte(`{"rateLimits":{"limitId":"codex","planType":"business","primary":{"usedPercent":100,"windowDurationMins":300,"resetsAt":1780000000},"secondary":{"usedPercent":24,"windowDurationMins":10080}}}`), a)
	if e != nil || s.Plan != "business" {
		t.Fatal(s, e)
	}
	v, ok := windowOf(*s, 300)
	if !ok || v.Used != 100 || v.ResetAt != 1780000000 {
		t.Fatal(v, ok)
	}
	w, ok := windowOf(*s, 10080)
	if !ok || w.Used != 24 || w.ResetAt != 0 {
		t.Fatal(w, ok)
	}
}
func TestSameWorkspaceLabelSeparatePlans(t *testing.T) {
	c := Catalog{Schema: 1}
	c, _ = c.Upsert(profile("a@example.com", "Kay", "Plus"))
	c, e := c.Upsert(profile("a@example.com", "Kay", "Business"))
	if e != nil || len(c.Profiles) != 2 {
		t.Fatal(c, e)
	}
	if _, e = c.Upsert(profile("a@example.com", "Kay", "Team")); e == nil {
		t.Fatal("duplicate canonical plan")
	}
}
func TestCSVExportSelectedHistory(t *testing.T) {
	var b bytes.Buffer
	now := time.Now()
	h := History{Schema: 1}
	h, _ = h.Add(reading("a@example.com", "Plus", 20, now))
	h, _ = h.Add(reading("b@example.com", "Team", 70, now))
	if e := writeHistoryCSV(&b, h.For("a@example.com", "plus")); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(b.String(), "b@example.com") || !strings.Contains(b.String(), "a@example.com;Plus;não;300;20.00;") || !strings.Contains(b.String(), "10080;10.00;") {
		t.Fatal(b.String())
	}
	if csvText("=HYPERLINK") != "'=HYPERLINK" {
		t.Fatal("formula not escaped")
	}
}
func TestUnidentifiedQuotaNeverMislabeled(t *testing.T) {
	a := &Account{Type: "chatgpt", Email: "a@example.com", Plan: "plus"}
	s, e := parseUsageSnapshot([]byte(`{"rateLimits":{"primary":{"usedPercent":12,"windowDurationMins":60}}}`), a)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := windowOf(*s, 300); ok {
		t.Fatal("unknown window treated as 5h")
	}
	if _, ok := windowOf(*s, 10080); ok {
		t.Fatal("unknown window treated as weekly")
	}
}
