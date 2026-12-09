package main

import (
	"strings"
	"testing"
)

func TestImageDraftAlignsRows(t *testing.T) {
	w := func(s string, x, y float64) OCRWord { return OCRWord{Text: s, X: x, Y: y, W: 55, H: 12} }
	words := []OCRWord{w("Pessoa A", 20, 100), w("Semanal", 600, 100), w("4%", 700, 100), w("a@example.com", 20, 120), w("5 horas", 600, 120), w("Indisponível", 700, 120), w("Pessoa B", 20, 180), w("Semanal", 600, 180), w("<1%", 700, 180), w("b@example.com", 20, 200), w("5 horas", 600, 200), w("3%", 700, 200)}
	got, ok := imageDraft(words)
	if !ok || got != "a@example.com;Indisponível;4%\r\nb@example.com;3%;<1%" {
		t.Fatal(got, ok)
	}
	words = words[:len(words)-1]
	got, ok = imageDraft(words)
	if ok || !strings.Contains(got, "b@example.com") {
		t.Fatal(got, ok)
	}
}
