package main

import (
	"strings"
	"testing"
	"time"
)

func TestV2PageBounds(t *testing.T) {
	for _, width := range []int{1080, 1120, 1280, 1366, 1920, 2560} {
		g := pageBounds(width)
		if g.X < 202 || g.ListW < 278 || g.DetailW < 360 || g.DetailX < g.X+g.ListW+16 || g.DetailX+g.DetailW != width-24 {
			t.Fatal(width, g)
		}
	}
}
func TestV2QuotaCaptionExpired(t *testing.T) {
	now := time.Unix(1800000000, 0)
	s := reading("a@example.com", "plus", 75, now)
	s.Windows[0].ResetAt = now.Unix()
	label, desc, ok := quotaCaption(s, 300, now)
	if ok || desc != "Leitura vencida" || !strings.Contains(label, "usado") {
		t.Fatal(label, desc, ok)
	}
	s.Windows[0].ResetAt = now.Add(time.Hour).Unix()
	label, _, ok = quotaCaption(s, 300, now)
	if !ok || !strings.Contains(label, "restante") {
		t.Fatal(label, ok)
	}
}
func TestV2QuotaMissingAndAmbiguous(t *testing.T) {
	s := UsageSnapshot{Windows: []UsageWindow{{Minutes: 300, Used: 90}, {Minutes: 300, Used: 100}}}
	for _, m := range []int64{300, 10080} {
		if v, _, ok := quotaCaption(s, m, time.Now()); ok || v != "—" {
			t.Fatal(v, ok)
		}
	}
	if compactUsage(s, time.Now()) != "Janelas não informadas" {
		t.Fatal("ambiguous data displayed")
	}
}
func TestV2CompactUsagePreservesHistoricalStatus(t *testing.T) {
	now := time.Unix(1800000000, 0)
	s := UsageSnapshot{Windows: []UsageWindow{{Minutes: 300, Used: 100, ResetAt: now.Unix()}, {Minutes: 10080, Used: 44, ResetAt: now.Add(time.Hour).Unix()}}}
	label := compactUsage(s, now)
	if !strings.Contains(label, "Uso salvo") || !strings.Contains(label, "5h 100% (venc.)") || !strings.Contains(label, "7d 44%") {
		t.Fatal(label)
	}
}
