//go:build windows

package main

import (
	"fmt"
	"time"
)

var cyan = color(105, 175, 230)
var amber = color(230, 180, 106)

func historyIdentity() (string, string, string) {
	if p, ok := lookup(selected); ok {
		return p.Email, p.Plan, p.Name
	}
	if current != nil && currentError == "" && current.Type == "chatgpt" {
		return current.Email, current.Plan, "Conta observada no CLI"
	}
	return "", "", "Nenhum perfil selecionado"
}
func refreshHistoryView() {
	if controls["export"] == 0 {
		return
	}
	setEnabled("export", historyError == "" && len(historyRecords()) > 0)
	invalidate.Call(hwnd, 0, 1)
}
func uiText(dc uintptr, s string, x, y, w, h int, f, c uintptr) {
	drawLine(dc, s, rr(x, y, w, h), f, c, 0x20|0x8000)
}
func uiParagraph(dc uintptr, s string, x, y, w, h int, f, c uintptr) {
	drawLine(dc, s, rr(x, y, w, h), f, c, 0x10)
}
func strokeLine(dc uintptr, x1, y1, x2, y2 int, c uintptr, weight int) {
	p, _, _ := proc(gdi, "CreatePen").Call(0, uintptr(px(weight)), c)
	if p == 0 {
		return
	}
	old, _, _ := selectObject.Call(dc, p)
	proc(gdi, "MoveToEx").Call(dc, uintptr(px(x1)), uintptr(px(y1)), 0)
	proc(gdi, "LineTo").Call(dc, uintptr(px(x2)), uintptr(px(y2)))
	selectObject.Call(dc, old)
	deleteObject.Call(p)
}
func paintUsageBar(dc uintptr, x, y, w int, s UsageSnapshot, period int64, name string, c uintptr) {
	v, ok := windowOf(s, period)
	if ok {
		if s.Source == adminSource {
			name += " · relatório"
			c = amber
		} else if windowExpired(v, time.Now()) {
			name += " • leitura vencida"
			c = amber
		} else {
			name = fmt.Sprintf("%s • %.0f%% na leitura", name, 100-v.Used)
		}
	}
	uiText(dc, name, x, y, w-110, 22, baseFont, fg)
	if !ok {
		uiText(dc, "Não informado", x+w-110, y, 110, 21, smallFont, muted)
		rounded(dc, rr(x, y+27, w, 9), field, field, 6)
		uiText(dc, "Sem dados para esta janela", x, y+40, w, 18, smallFont, muted)
		return
	}
	uiText(dc, usagePercent(v)+" usado", x+w-105, y, 105, 23, baseFont, c)
	rounded(dc, rr(x, y+27, w, 9), field, field, 6)
	n := int(float64(w) * v.Used / 100)
	if n > 0 && !v.Below {
		rounded(dc, rr(x, y+27, n, 9), c, c, 6)
	}
	desc := resetLabel(v)
	if s.Source == adminSource {
		desc = "Data do relatório; renovação não informada"
	}
	uiText(dc, desc, x, y+40, w, 20, smallFont, muted)
}
func paintTrend(dc uintptr, x, y, w, h int, readings []UsageSnapshot) {
	if len(readings) > 24 {
		readings = readings[len(readings)-24:]
	}
	uiText(dc, "Histórico de uso", x, y, w, 24, sectionFont, fg)
	uiText(dc, "Últimas 24 leituras no tempo • 5h / 7d", x, y+26, w, 18, smallFont, muted)
	chartY := y + 57
	chartH := h - 85
	chartX := x + 34
	chartW := w - 40
	if chartH < 42 {
		chartH = 42
	}
	for _, v := range []int{0, 50, 100} {
		yy := chartY + chartH*(100-v)/100
		strokeLine(dc, chartX, yy, chartX+chartW, yy, border, 1)
		uiText(dc, fmt.Sprintf("%d%%", v), x, yy-8, 31, 17, smallFont, muted)
	}
	for _, series := range []struct {
		minutes int64
		c       uintptr
	}{{300, cyan}, {10080, green}} {
		prevX, prevY, prevOK := 0, 0, false
		for _, s := range readings {
			v, ok := windowOf(s, series.minutes)
			if !ok || v.Below {
				prevOK = false
				continue
			}
			xx := chartX + chartW/2
			if len(readings) > 1 {
				xx = chartX + int(trendFraction(readings[0].At, readings[len(readings)-1].At, s.At)*float64(chartW))
			}
			yy := chartY + int(float64(chartH)*(100-v.Used)/100)
			if prevOK {
				strokeLine(dc, prevX, prevY, xx, yy, series.c, 2)
			}
			rounded(dc, rr(xx-3, yy-3, 6, 6), series.c, series.c, 6)
			prevX, prevY, prevOK = xx, yy, true
		}
	}
	if len(readings) > 0 {
		uiText(dc, chartDate(readings[0]), chartX, chartY+chartH+7, 105, 19, smallFont, muted)
		if len(readings) > 1 {
			uiText(dc, chartDate(readings[len(readings)-1]), chartX+chartW-101, chartY+chartH+7, 101, 19, smallFont, muted)
		}
	}
}
func paintHistory(dc uintptr, rx, rw, h int) {
	x, w := rx+18, rw-36
	uiText(dc, "Uso e cotas", x, 205, w, 25, sectionFont, fg)
	email, pl, name := historyIdentity()
	uiText(dc, name, x, 234, w, 22, baseFont, fg)
	uiText(dc, email, x, 255, w, 18, smallFont, muted)
	if email == "" {
		uiParagraph(dc, "Selecione um perfil ou atualize a conta no CLI. As leituras ficam neste painel após mudar de conta.", x, 282, w, 80, baseFont, muted)
		return
	}
	uiText(dc, planLabel(pl)+"  /  Workspace não verificado", x, 276, w, 20, smallFont, amber)
	readings := history.For(email, pl)
	if historyError != "" {
		uiParagraph(dc, "Histórico indisponível. O arquivo original foi preservado.", x, 307, w, 75, baseFont, amber)
		return
	}
	if len(readings) == 0 {
		uiParagraph(dc, "Nenhuma leitura salva para este e-mail e plano. Use Registrar uso atual na conta conectada. Leituras anteriores à versão 1.3 não foram gravadas.", x, 309, w, 125, baseFont, muted)
		return
	}
	s := readings[len(readings)-1]
	uiText(dc, "REGISTRO, NÃO SALDO AO VIVO  •  "+s.At.Local().Format("02/01 15:04"), x, 301, w, 19, smallFont, muted)
	paintUsageBar(dc, x, 330, w, s, 300, "5 horas", cyan)
	paintUsageBar(dc, x, 404, w, s, 10080, "7 dias", green)
	uiText(dc, historyScope(catalog, email, pl)+" • "+readingsLabel(len(readings)), x, 470, w, 20, smallFont, muted)
	chartHeight := h - 635
	if chartHeight < 125 {
		chartHeight = 125
	}
	if chartHeight > 218 {
		chartHeight = 218
	}
	paintTrend(dc, x, 494, w, chartHeight, readings)
	bottom := h - 131
	if bottom > 494+chartHeight+5 {
		uiText(dc, "5h", x, bottom, 32, 18, smallFont, cyan)
		uiText(dc, "7d", x+39, bottom, 32, 18, smallFont, green)
		uiText(dc, readingsLabel(len(readings))+" registradas", x+82, bottom, w-82, 18, smallFont, muted)
	}
}
func exportSelectedHistory() {
	records := historyRecords()
	if len(records) == 0 {
		return
	}
	if mb("Exportar as leituras da fonte selecionada em CSV?\nA fonte e a identificação do workspace serão indicadas.\n\nO arquivo conterá o e-mail, plano e horários de uso. Ele não será protegido por DPAPI depois da exportação. Nenhum token será exportado.", 0x24) != 6 {
		return
	}
	if err := exportHistoryCSV(hwnd, records); err != nil {
		mb(err.Error(), 0x30)
	}
}

// time is kept in local display, source records use UTC.

func chartDate(s UsageSnapshot) string {
	if s.Source == adminSource {
		return s.At.UTC().Format("02/01") + " UTC"
	}
	return s.At.Local().Format("02/01 15:04")
}
