package main

import (
	"fmt"
	"strings"
	"time"
)

// Navigation state and geometry are independent of the Windows renderer.
type page int

const (
	accountsPage page = iota
	historyPage
	settingsPage
	editPage
	reportsPage
	overviewPage
)

type pageGeometry struct{ X, W, ListW, DetailX, DetailW int }

func pageBounds(width int) pageGeometry {
	x := 224
	w := width - x - 24
	lw := w * 38 / 100
	if lw < 278 {
		lw = 278
	}
	if lw > 380 {
		lw = 380
	}
	return pageGeometry{x, w, lw, x + lw + 16, w - lw - 16}
}
func quotaCaption(s UsageSnapshot, period int64, now time.Time) (string, string, bool) {
	w, ok := windowOf(s, period)
	if !ok {
		return "—", "Não informado", false
	}
	if s.Source == adminSource {
		return usagePercent(w) + " usado", "Relatório, não saldo atual", false
	}
	if windowExpired(w, now) {
		return fmt.Sprintf("%.0f%% usado", w.Used), "Leitura vencida", false
	}
	desc := "Renovação não informada"
	if w.ResetAt > 0 {
		desc = "Renova " + time.Unix(w.ResetAt, 0).Local().Format("02/01 15:04")
	}
	return fmt.Sprintf("%.0f%% restante", 100-w.Used), desc, true
}

// Summarize a saved observation without treating expired windows as live balances.
func compactUsage(s UsageSnapshot, now time.Time) string {
	parts := []string{}
	for _, p := range []struct {
		m    int64
		name string
	}{{300, "5h"}, {10080, "7d"}} {
		if w, ok := windowOf(s, p.m); ok {
			v := p.name + " " + usagePercent(w)
			if windowExpired(w, now) {
				v += " (venc.)"
			}
			parts = append(parts, v)
		}
	}
	if len(parts) == 0 {
		return "Janelas não informadas"
	}
	return "Uso salvo: " + strings.Join(parts, " · ")
}

// A report's reference date is distinct from the time it was imported.
func overviewSourceCaption(s UsageSnapshot, now time.Time) string {
	label := sourceCaption(s)
	if s.Source == adminSource && now.UTC().Sub(s.At) > 48*time.Hour {
		return label + " · antigo"
	}
	return label
}
