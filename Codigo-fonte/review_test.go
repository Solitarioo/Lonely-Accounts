package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestReviewExpiredIsNotReplenished(t *testing.T) {
	now := time.Unix(1800000000, 0)
	w := UsageWindow{Minutes: 300, Used: 100, ResetAt: now.Unix()}
	if !windowExpired(w, now) || windowExpired(w, now.Add(-time.Second)) || w.Used != 100 {
		t.Fatal(w)
	}
	w.ResetAt = 0
	if windowExpired(w, now) {
		t.Fatal("unknown reset")
	}
}
func TestReviewAmbiguousWorkspaceScope(t *testing.T) {
	c := Catalog{Schema: 1}
	c, _ = c.Upsert(profile("a@example.com", "A", "Business"))
	c, _ = c.Upsert(profile("a@example.com", "B", "Team"))
	c, _ = c.Upsert(profile("a@example.com", "Pessoal", "Plus"))
	if !strings.Contains(historyScope(c, "a@example.com", "team"), "2 perfis") || strings.Contains(historyScope(c, "a@example.com", "plus"), "compartilhado") {
		t.Fatal(c)
	}
}
func TestReviewTimeAxis(t *testing.T) {
	a := time.Unix(1800000000, 0)
	b := a.Add(time.Hour)
	if math.Abs(trendFraction(a, b, a.Add(5*time.Minute))-1.0/12) > 1e-8 || trendFraction(a, a, a) != 0.5 || trendFraction(a, b, b.Add(time.Second)) != 1 || trendFraction(a, b, a.Add(-time.Second)) != 0 {
		t.Fatal("time axis")
	}
}
func TestReviewScaleFitsTypicalWorkAreas(t *testing.T) {
	for _, c := range []struct {
		dpi  float64
		w, h int
	}{{1, 1920, 1040}, {1.25, 1920, 1040}, {1.5, 1920, 1040}, {1.0, 1366, 728}, {2, 2560, 1400}} {
		f := fitScale(c.dpi, c.w, c.h)
		if f > c.dpi || f*1120 > float64(c.w-24)+0.001 || f*820 > float64(c.h-24)+0.001 {
			t.Fatal(c, f)
		}
	}
}
func TestReviewDuplicateWindowsPreserveLegacy(t *testing.T) {
	s := reading("a@example.com", "plus", 50, time.Now())
	s.Windows[1].Minutes = s.Windows[0].Minutes
	h := History{Schema: 1, Readings: []UsageSnapshot{s}}
	b, _ := json.Marshal(h)
	old, e := decodeHistory(b)
	if e != nil || len(old.Readings) != 1 {
		t.Fatal(e)
	}
	if _, ok := windowOf(old.Readings[0], 300); ok {
		t.Fatal("ambiguous historical window")
	}
	if _, e = h.Add(s); e == nil {
		t.Fatal("duplicate accepted")
	}
	if _, e = parseUsageSnapshot([]byte(`{"rateLimits":{"primary":{"usedPercent":30,"windowDurationMins":300},"secondary":{"usedPercent":40,"windowDurationMins":300}}}`), &Account{Type: "chatgpt", Email: "a@example.com", Plan: "plus"}); e == nil {
		t.Fatal("ambiguous new response")
	}
}
func TestReviewRecheckIdentityAfterUsageError(t *testing.T) {
	var in bytes.Buffer
	lines := `{"id":0,"result":{}}
{"id":1,"result":{"account":{"type":"chatgpt","email":"a@example.com","planType":"plus"}}}
{"id":2,"error":{"code":-1}}
{"id":3,"result":{"account":{"type":"chatgpt","email":"b@example.com","planType":"team"}}}
`
	a, s, _, e := readCurrentSnapshot(&in, strings.NewReader(lines), true)
	if a != nil || s != nil || e == nil {
		t.Fatal(a, s, e)
	}
}
func TestReviewEditingProfileDoesNotMoveHistory(t *testing.T) {
	c := Catalog{Schema: 1}
	c, _ = c.Upsert(profile("a@example.com", "Pessoal", "Plus"))
	h := History{Schema: 1}
	h, _ = h.Add(reading("a@example.com", "plus", 50, time.Now()))
	p := c.Profiles[0]
	p.Email = "b@example.com"
	p.Plan = "Business"
	c, e := c.Upsert(p)
	if e != nil || len(c.Profiles) != 1 || len(h.For(p.Email, p.Plan)) != 0 || len(h.For("a@example.com", "plus")) != 1 {
		t.Fatal(c, e, h)
	}
}
