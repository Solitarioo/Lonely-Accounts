package main

import (
	"testing"
	"time"
)

func TestMonitorPreferencesAndAlerts(t *testing.T) {
	for _, raw := range []string{`{"minutes":0,"notify":false}`, `{"minutes":15,"notify":true}`} {
		if _, e := decodeMonitor([]byte(raw)); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := decodeMonitor([]byte(`{"minutes":1}`)); e == nil {
		t.Fatal("bad interval")
	}
	now := time.Now()
	s := UsageSnapshot{Email: "a@example.com", Plan: "business", WorkspaceID: "a", At: now, Windows: []UsageWindow{{Minutes: 300, Used: 95, ResetAt: now.Add(time.Hour).Unix()}}}
	if len(alertKeys(s, now)) != 1 {
		t.Fatal(s)
	}
	s.Source = adminSource
	if len(alertKeys(s, now)) != 0 {
		t.Fatal("admin alerted")
	}
	s.Source = ""
	s.At = now.Add(-3 * time.Minute)
	if len(alertKeys(s, now)) != 0 {
		t.Fatal("stale alerted")
	}
	s.At = now
	s.Windows[0].ResetAt = now.Add(-time.Minute).Unix()
	if len(alertKeys(s, now)) != 0 {
		t.Fatal("expired alerted")
	}
}
