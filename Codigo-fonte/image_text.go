package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Local OCR results are drafts only, never authoritative data. Align text by
// vertical row to avoid relying on the reading order of multi-column tables.
type OCRWord struct {
	Text       string `json:"text"`
	X, Y, W, H float64
}
type visualLine struct {
	Y, H  float64
	Words []OCRWord
}

func imageDraft(words []OCRWord) (string, bool) {
	if len(words) == 0 || len(words) > 20000 {
		return "", false
	}
	sorted := append([]OCRWord(nil), words...)
	for _, w := range sorted {
		if !goodText(w.Text, 500) || w.H <= 0 || w.W <= 0 || math.IsNaN(w.X+w.Y+w.W+w.H) || math.IsInf(w.X+w.Y+w.W+w.H, 0) {
			return "", false
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Y+sorted[i].H/2 < sorted[j].Y+sorted[j].H/2 })
	var lines []visualLine
	for _, w := range sorted {
		y := w.Y + w.H/2
		n := len(lines)
		if n > 0 && math.Abs(lines[n-1].Y-y) <= math.Max(3, math.Min(lines[n-1].H, w.H)*0.58) {
			lines[n-1].Words = append(lines[n-1].Words, w)
		} else {
			lines = append(lines, visualLine{y, w.H, []OCRWord{w}})
		}
	}
	texts := make([]string, len(lines))
	var anchors []int
	for i, line := range lines {
		sort.SliceStable(line.Words, func(a, b int) bool { return line.Words[a].X < line.Words[b].X })
		var parts []string
		for _, w := range line.Words {
			parts = append(parts, w.Text)
		}
		texts[i] = strings.Join(parts, " ")
		if reportEmailLine.MatchString(texts[i]) {
			anchors = append(anchors, i)
		}
	}
	fallback := strings.Join(texts, "\r\n")
	if len(anchors) == 0 {
		return fallback, false
	}
	// The current seats table aligns the weekly metric with the name line and
	// the 5h metric with the email line. For a differing layout, require editing.
	var rows []string
	for j, i := range anchors {
		emails := reportEmailLine.FindAllString(texts[i], -1)
		if len(emails) != 1 {
			return fallback, false
		}
		email := emails[0]
		lo, hi := i, i
		if i > 0 && (j == 0 || i-1 > anchors[j-1]) && lines[i].Y-lines[i-1].Y <= 2.8*math.Max(lines[i].H, lines[i-1].H) {
			lo = i - 1
		}
		if i+1 < len(lines) && (j+1 == len(anchors) || i+1 < anchors[j+1]-1) && lines[i+1].Y-lines[i].Y <= 1.5*math.Max(lines[i].H, lines[i+1].H) {
			hi = i + 1
		}
		body := strings.Join(texts[lo:hi+1], " ")
		values := map[string]string{}
		for _, f := range reportMetric.FindAllStringSubmatch(body, -1) {
			key := "5h"
			if canon(f[1]) == "semanal" || canon(f[1]) == "weekly" {
				key = "7d"
			}
			if _, ok := values[key]; ok {
				return fallback, false
			}
			values[key] = strings.ReplaceAll(f[2], " ", "")
		}
		if len(values) == 0 && (strings.Contains(canon(body), "indisponível") || strings.Contains(canon(body), "indisponivel") || strings.Contains(canon(body), "unavailable")) {
			values["5h"] = "indisponível"
			values["7d"] = "indisponível"
		}
		if len(values) != 2 {
			return fallback, false
		}
		for _, v := range values {
			if _, _, e := parseReportPercent(v, 300); e != nil {
				return fallback, false
			}
		}
		rows = append(rows, fmt.Sprintf("%s;%s;%s", email, values["5h"], values["7d"]))
	}
	return strings.Join(rows, "\r\n"), true
}
