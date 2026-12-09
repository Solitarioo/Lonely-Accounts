package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type MonitorPrefs struct {
	Minutes int  `json:"minutes"`
	Notify  bool `json:"notify"`
}

var monitorIntervals = []int{0, 5, 15, 30, 60}

func decodeMonitor(b []byte) (MonitorPrefs, error) {
	var p MonitorPrefs
	if e := json.Unmarshal(b, &p); e != nil {
		return p, e
	}
	for _, v := range monitorIntervals {
		if p.Minutes == v {
			return p, nil
		}
	}
	return MonitorPrefs{}, errors.New("Intervalo de monitoramento inválido.")
}

// Notifications concern only a freshly read active CLI context, never a stale
// report or a comparison among accounts. No authentication actions are taken.
func alertKeys(s UsageSnapshot, now time.Time) []string {
	if s.Source == adminSource || s.At.IsZero() || now.Sub(s.At) > 2*time.Minute || s.At.After(now.Add(time.Minute)) {
		return nil
	}
	var out []string
	for _, w := range s.Windows {
		if (w.Minutes == 300 || w.Minutes == 10080) && w.Used >= 90 && !w.Below && !windowExpired(w, now) && w.ResetAt > 0 {
			out = append(out, fmt.Sprintf("%s|%s|%s|%d|%d", canon(s.Email), planKey(s.Plan), s.WorkspaceID, w.Minutes, w.ResetAt))
		}
	}
	return out
}
