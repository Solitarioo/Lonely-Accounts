//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

var activePage = accountsPage
var editOrigin string
var shown = map[string]bool{}
var navBg = color(20, 23, 29)
var headingColor = color(246, 248, 251)
var subtle = color(139, 148, 165)
var teal = color(52, 211, 153)
var navy = color(18, 21, 27)
var navKeys = map[int]page{ID_NAV_ACCOUNTS: accountsPage, ID_NAV_HISTORY: historyPage, ID_NAV_SETTINGS: settingsPage, ID_NAV_REPORTS: reportsPage, ID_NAV_OVERVIEW: overviewPage}

func initPages() {
	label("navLabel", "ESPAÇO DE TRABALHO", smallFont)
	label("navFoot", "Lonely Accounts", sectionFont)
	label("navLocal", "Edição local  ·  v"+version, smallFont)
	label("pageHeading", "Contas", titleFont)
	label("pageSub", "Gerencie seus perfis e a identidade informada pelo Codex.", baseFont)
	button("navAccounts", "Contas", ID_NAV_ACCOUNTS)
	button("navHistory", "Histórico", ID_NAV_HISTORY)
	button("navSettings", "Configurações", ID_NAV_SETTINGS)
	button("editProfile", "Editar perfil", ID_EDIT_PROFILE)
	button("cancel", "Cancelar", ID_CANCEL_EDIT)
	button("dataFolder", "Abrir pasta de dados", ID_DATA_FOLDER)
	button("backup", "Criar backup", ID_BACKUP)
	button("profileHistory", "Ver histórico", ID_PROFILE_HISTORY)
	initReports()
	initOverview()
	initMonitorControls()
	text(controls["leftTitle"], "Contas e workspaces")
	text(controls["brand"], "Lonely")
	text(controls["sub"], "ACCOUNTS")
	text(controls["activeLabel"], "CONTA DETECTADA  /  CODEX CLI")
	text(controls["formSub"], "Edite o cadastro. O login continua sendo gerenciado pelo Codex.")
	text(controls["nameLabel"], "Nome do perfil")
	text(controls["workspaceLabel"], "Workspace (confirme no cliente oficial)")
	text(controls["footer"], "LOCAL E PRIVADO  ·  Nenhuma credencial importada")
}
func updatePageActions() {
	_, ok := lookup(selected)
	setEnabled("editProfile", ok)
	setEnabled("profileHistory", ok)
	setEnabled("bindWorkspace", ok && !busy && !signingIn && current != nil && currentError == "")
}
func setPage(p page) {
	activePage = p
	heading, desc := "Contas", "Seus perfis, em um só lugar."
	switch p {
	case overviewPage:
		heading, desc = "Visão geral", "Últimas leituras de todos os perfis, por workspace."
		refreshOverview()
	case historyPage:
		chooseHistorySource()
		refreshHistoryView()
		heading, desc = "Histórico", "Selecione o workspace e a fonte das leituras."
	case reportsPage:
		heading, desc = "Relatórios", "Importação local de dados administrativos já autorizados."
	case settingsPage:
		heading, desc = "Configurações", "Privacidade, cópias de segurança e acesso oficial."
	case editPage:
		heading, desc = "Editar perfil", "Personalize a identificação do seu cadastro local."
		if selected == "" {
			heading = "Novo perfil"
		}
	}
	text(controls["pageHeading"], heading)
	text(controls["pageSub"], desc)
	layoutPages()
	updatePageActions()
	for _, k := range []string{"navOverview", "navAccounts", "navHistory", "navReports", "navSettings"} {
		invalidate.Call(controls[k], 0, 1)
	}
}
func navigate(p page) {
	if activePage == reportsPage && p != reportsPage && previewBatch != nil {
		if mb("Cancelar a prévia do relatório? Os dados digitados serão mantidos.", 0x24) != 6 {
			return
		}
		cancelReportPreview()
	}
	if p == activePage {
		return
	}
	if activePage == editPage {
		if !confirmDiscard() {
			return
		}
		if old, ok := lookup(editOrigin); ok {
			rebuild(old.ID)
			loadForm(old)
		} else if old, ok := lookup(selected); ok {
			rebuild(old.ID)
			loadForm(old)
		} else if len(catalog.Profiles) > 0 {
			old := catalog.Profiles[0]
			rebuild(old.ID)
			loadForm(old)
		} else {
			clearForm()
		}
	}
	setPage(p)
}
func vis(k string, visible bool) {
	if old, ok := shown[k]; ok && old == visible {
		return
	}
	shown[k] = visible
	if visible {
		show.Call(controls[k], 5)
	} else {
		show.Call(controls[k], 0)
	}
}
func layoutPages() {
	if len(controls) == 0 || controls["pageHeading"] == 0 {
		return
	}
	w, h := dimensions()
	if w < 1080 || h < 740 {
		return
	}
	g := pageBounds(w)
	active := map[string]bool{}
	place := func(k string, x, y, w, h int) {
		if w < 1 || h < 1 {
			return
		}
		active[k] = true
		pos(k, x, y, w, h)
	}
	place("brand", 76, 23, 130, 38)
	place("sub", 77, 61, 120, 20)
	place("navLabel", 24, 117, 170, 20)
	for i, k := range []string{"navOverview", "navAccounts", "navHistory", "navReports", "navSettings"} {
		place(k, 14, 148+i*51, 174, 43)
	}
	place("navFoot", 24, h-87, 167, 24)
	place("navLocal", 24, h-61, 164, 21)
	place("pageHeading", g.X, 26, g.W-190, 38)
	place("pageSub", g.X, 68, g.W, 23)
	place("version", w-192, 31, 168, 19)
	if activePage == accountsPage || activePage == historyPage {
		place("activeLabel", g.X+18, 115, g.W-336, 18)
		place("activeEmail", g.X+18, 135, g.W-336, 26)
		place("activePlan", g.X+18, 165, g.W-38, 18)
		// Keep read and write actions separate. The CLI status does not imply desktop authentication.
		place("refresh", w-324, 118, 140, 33)
		place("usage", w-176, 118, 132, 33)
		place("activeUsage", g.X+18, 187, g.W-38, 18)
		place("leftTitle", g.X+16, 236, g.ListW-32, 25)
		place("count", g.X+16, 265, g.ListW-32, 19)
		place("search", g.X+16, 292, g.ListW-32, 32)
		ly := 335
		lh := h - ly - 86
		if activePage == historyPage {
			lh = h - ly - 46
		}
		place("list", g.X+13, ly, g.ListW-26, lh)
		if activePage == accountsPage {
			place("new", g.X+16, h-70, g.ListW-32, 35)
			dx, dw := g.DetailX, g.DetailW
			// Selected profile summary and two primary actions; editing is a different page.
			if selected != "" {
				place("editProfile", dx+dw-132, 237, 114, 30)
				place("status", dx+28, 372, dw-56, 46)
				place("bindWorkspace", dx+20, 428, dw-40, 32)
				place("login", dx+20, h-145, dw-40, 40)
				place("profileHistory", dx+20, h-96, dw-40, 34)
			} else {
				place("import", dx+20, 387, dw-40, 40)
				place("login", dx+20, 438, dw-40, 38)
			}
			// Import is an explicit action from the account overview, not a login.
			if selected != "" {
				place("import", g.X+16, h-110, g.ListW-32, 31)
				place("list", g.X+13, ly, g.ListW-26, h-ly-126)
			}
		} else {
			place("export", g.DetailX+18, h-70, g.DetailW-36, 34)
			place("source", g.DetailX+18, 237, g.DetailW-36, 125)
		}
	} else if activePage == overviewPage {
		x, ww := g.X+18, g.W-36
		place("overviewSummary", x, 123, ww-184, 25)
		place("trayHide", x+ww-172, 118, 172, 34)
		place("overviewStatus", x, 156, ww, 21)
		place("overviewFilter", x, 190, 235, 200)
		place("overviewSearch", x+247, 190, ww-405, 32)
		place("overviewToggleAll", x+ww-146, 190, 146, 32)
		place("overviewList", x, 260, ww, h-340)
		place("overviewOpen", x, h-66, 210, 36)
		place("overviewUpdate", x+222, h-66, 210, 36)
		place("overviewReport", x+444, h-66, ww-444, 36)
	} else if activePage == reportsPage {
		x, ww := g.X+24, g.W-48
		place("reportTitle", x, 125, ww, 28)
		place("reportIntro", x, 159, ww, 44)
		place("reportWorkspaceLabel", x, 216, ww, 21)
		place("reportWorkspace", x, 240, ww, 35)
		place("reportDateLabel", x, 285, ww, 21)
		place("reportDate", x, 309, 230, 35)
		place("reportRowsLabel", x, 360, ww, 22)
		place("reportRows", x, 386, ww, h-535)
		place("reportExample", x, h-142, ww, 21)
		place("reportNote", x, h-117, ww, 41)
		if previewBatch != nil {
			place("reportCancel", x, h-67, (ww-12)/2, 37)
			place("reportImport", x+(ww-12)/2+12, h-67, (ww-12)/2, 37)
		} else {
			bw := (ww - 24) / 3
			place("reportOpen", x, h-67, bw, 37)
			place("reportImage", x+bw+12, h-67, bw, 37)
			place("reportImport", x+2*(bw+12), h-67, bw, 37)
		}
	} else if activePage == editPage {
		fw := g.W - 52
		if fw > 640 {
			fw = 640
		}
		x := g.X + 26
		place("formTitle", x, 128, fw, 27)
		place("formSub", x, 159, fw, 25)
		fields := []struct {
			k, label string
			y        int
		}{{"name", "nameLabel", 210}, {"email", "emailLabel", 283}, {"workspace", "workspaceLabel", 356}, {"plan", "planLabel", 429}}
		for _, f := range fields {
			place(f.label, x, f.y, fw, 20)
			hh := 36
			if f.k == "plan" {
				hh = 220
			}
			place(f.k, x, f.y+23, fw, hh)
		}
		place("save", x, 517, 190, 40)
		place("cancel", x+200, 517, 140, 40)
		if selected != "" {
			place("delete", x+350, 517, 130, 40)
		}
		place("resultTitle", x, 586, fw, 24)
		place("status", x, 615, fw, h-650)
	} else {
		x := g.X + 24
		ww := g.W - 48
		bw := (ww - 12) / 2
		place("backup", x, 253, bw, 39)
		place("dataFolder", x+bw+12, 253, bw, 39)
		place("monitorInterval", x, 400, bw, 175)
		place("monitorNotify", x+bw+12, 400, bw, 35)
		place("desktop", x, 544, bw, 37)
		place("web", x+bw+12, 544, bw, 37)
		place("chat", x, 592, bw, 37)
		place("help", x+bw+12, 592, bw, 37)
	}
	for k := range controls {
		vis(k, active[k])
	}
	invalidate.Call(hwnd, 0, 1)
}
func navIcon(dc uintptr, p page, x, y int, c uintptr) {
	switch p {
	case overviewPage:
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				rounded(dc, rr(x+i*9, y+j*9, 7, 7), c, c, 2)
			}
		}
	case accountsPage:
		rounded(dc, rr(x, y, 17, 17), c, c, 4)
		rounded(dc, rr(x+3, y+3, 11, 11), panel, panel, 3)
		rounded(dc, rr(x+6, y+5, 5, 5), c, c, 5)
		strokeLine(dc, x+5, y+12, x+12, y+12, c, 2)
	case historyPage:
		strokeLine(dc, x+1, y+16, x+17, y+16, c, 1)
		strokeLine(dc, x+1, y+16, x+1, y+1, c, 1)
		strokeLine(dc, x+4, y+12, x+8, y+8, c, 2)
		strokeLine(dc, x+8, y+8, x+12, y+10, c, 2)
		strokeLine(dc, x+12, y+10, x+17, y+3, c, 2)
	case reportsPage:
		rounded(dc, rr(x+2, y, 13, 17), c, c, 3)
		rounded(dc, rr(x+4, y+2, 9, 13), panel, panel, 2)
		for i := 0; i < 3; i++ {
			strokeLine(dc, x+6, y+5+i*3, x+11, y+5+i*3, c, 1)
		}
	case settingsPage:
		for i := 0; i < 3; i++ {
			yy := y + 3 + i*6
			strokeLine(dc, x, yy, x+17, yy, c, 1)
			xx := x + 4 + i*4
			rounded(dc, rr(xx-2, yy-2, 5, 5), c, c, 5)
		}
	}
}
func drawNav(d *drawItem) bool {
	p, ok := navKeys[int(d.CtlID)]
	if !ok {
		return false
	}
	fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), panelBrush)
	chosen := activePage == p || (activePage == editPage && p == accountsPage)
	c := muted
	if chosen {
		rounded(d.Hdc, d.Rect, color(30, 55, 61), color(37, 83, 79), 10)
		rounded(d.Hdc, rr(2, 8, 3, 27), teal, teal, 3)
		c = teal
	}
	if d.ItemState&1 != 0 {
		rounded(d.Hdc, d.Rect, field, border, 10)
	}
	navIcon(d.Hdc, p, 13, 13, c)
	r := d.Rect
	r.L += int32(px(43))
	drawLine(d.Hdc, str(d.Hwnd), r, baseFont, c, 0x4|0x20|0x8000)
	if d.ItemState&0x10 != 0 {
		r := d.Rect
		r.L += 3
		r.R -= 3
		r.T += 3
		r.B -= 3
		drawFocus.Call(d.Hdc, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
func paintPages(dc uintptr) {
	w, h := dimensions()
	if w < 1080 || h < 740 {
		return
	}
	g := pageBounds(w)
	rounded(dc, rr(0, 0, 202, h), navBg, navBg, 1)
	strokeLine(dc, 201, 0, 201, h, border, 1)
	if appIcon != 0 {
		proc(user, "DrawIconEx").Call(dc, uintptr(px(23)), uintptr(px(29)), appIcon, uintptr(px(41)), uintptr(px(41)), 0, 0, 3)
	}
	strokeLine(dc, 23, h-103, 179, h-103, border, 1)
	if activePage == accountsPage || activePage == historyPage {
		rounded(dc, rr(g.X, 104, g.W, 112), panel, border, 13)
		rounded(dc, rr(g.X, 226, g.ListW, h-252), panel, border, 13)
		rounded(dc, rr(g.DetailX, 226, g.DetailW, h-252), panel, border, 13)
		if activePage == accountsPage {
			paintAccountDetail(dc, g, h)
		} else {
			paintHistoryPage(dc, g, h)
		}
	} else if activePage == overviewPage {
		paintOverview(dc, g, h)
	} else if activePage == editPage || activePage == reportsPage {
		rounded(dc, rr(g.X, 104, g.W, h-130), panel, border, 13)
	} else {
		paintSettings(dc, g, h)
	}
}
func paintAccountDetail(dc uintptr, g pageGeometry, h int) {
	x, w := g.DetailX+20, g.DetailW-40
	p, ok := lookup(selected)
	if !ok {
		uiText(dc, "Sua central de contas", x, 245, w, 30, sectionFont, headingColor)
		uiParagraph(dc, "Adicione um perfil manualmente ou importe o e-mail e plano do CLI. O workspace é confirmado no cliente oficial.", x, 293, w, 78, baseFont, muted)
		return
	}
	uiText(dc, "PERFIL SELECIONADO", x, 242, w-124, 21, smallFont, subtle)
	uiText(dc, p.Name, x, 268, w, 30, sectionFont, headingColor)
	uiText(dc, p.Email, x, 300, w, 22, baseFont, muted)
	uiText(dc, planBadge(p.Plan)+"  ·  "+p.Workspace, x, 326, w, 22, smallFont, teal)
	strokeLine(dc, x, 355, x+w, 355, border, 1)
	rounded(dc, rr(x, 365, w, 58), navy, border, 10)
	// Two historical snapshot tiles, explicitly not current balances.
	sy := h - 295
	if sy < 470 {
		sy = 470
	}
	snap, _ := profileCardSnapshot(p)
	uiText(dc, "Último registro  ·  não é saldo ao vivo", x, sy, w, 23, sectionFont, fg)
	if historyError != "" {
		uiParagraph(dc, "Histórico indisponível; arquivo preservado.", x, sy+33, w, 45, baseFont, amber)
		return
	}
	if snap == nil {
		uiParagraph(dc, "Sem leitura vinculada a este workspace. Consulte o Histórico legado ou importe um relatório.", x, sy+32, w, 58, baseFont, muted)
		return
	}
	s := *snap
	uiText(dc, sourceCaption(s), x, sy+24, w, 20, smallFont, muted)
	tw := (w - 12) / 2
	for i, v := range []struct {
		period int64
		label  string
		c      uintptr
	}{{300, "5 horas", cyan}, {10080, "7 dias", teal}} {
		tx := x + i*(tw+12)
		ty := sy + 50
		rounded(dc, rr(tx, ty, tw, 81), navy, border, 10)
		val, desc, valid := quotaCaption(s, v.period, time.Now())
		col := v.c
		if !valid {
			col = amber
		}
		uiText(dc, v.label, tx+10, ty+9, tw-20, 18, smallFont, muted)
		uiText(dc, val, tx+10, ty+29, tw-20, 26, sectionFont, col)
		uiText(dc, desc, tx+10, ty+56, tw-20, 17, smallFont, muted)
	}
}
func paintHistoryPage(dc uintptr, g pageGeometry, h int) {
	x, w := g.DetailX+18, g.DetailW-36
	email, pl, name := historyIdentity()
	uiText(dc, name, x, 277, w, 24, sectionFont, fg)
	uiText(dc, email+" · "+planLabel(pl), x, 303, w, 19, smallFont, muted)
	records := historyRecords()
	if historyError != "" {
		uiParagraph(dc, "Histórico indisponível. O arquivo original foi preservado.", x, 340, w, 75, baseFont, amber)
		return
	}
	if len(records) == 0 {
		uiParagraph(dc, "Nenhuma leitura nesta fonte. Escolha outra fonte no seletor acima, vincule o workspace do CLI ou importe um relatório autorizado.", x, 340, w, 95, baseFont, muted)
		return
	}
	s := records[len(records)-1]
	uiText(dc, sourceCaption(s), x, 327, w, 20, smallFont, amber)
	paintUsageBar(dc, x, 352, w, s, 300, "5 horas", cyan)
	paintUsageBar(dc, x, 420, w, s, 10080, "7 dias", teal)
	scope := sourceName()
	if selectedSource() == "legacy" {
		scope = "Legado: não atribuído a workspace"
	}
	uiText(dc, scope+" · "+readingsLabel(len(records)), x, 485, w, 19, smallFont, muted)
	ch := h - 604
	if ch < 110 {
		ch = 110
	}
	paintTrend(dc, x, 514, w, ch, records)
}
func paintSettings(dc uintptr, g pageGeometry, h int) {
	x, w := g.X+24, g.W-48
	rounded(dc, rr(g.X, 104, g.W, 207), panel, border, 13)
	uiText(dc, "Dados e privacidade", x, 124, w, 28, sectionFont, fg)
	uiParagraph(dc, "Perfis e histórico armazenados no Windows com DPAPI. O aplicativo não lê tokens de outros gerenciadores. As cópias de segurança só podem ser abertas no contexto Windows autorizado.", x, 159, w, 58, baseFont, muted)
	uiText(dc, fmt.Sprintf("%d perfis  ·  %d leituras armazenadas", len(catalog.Profiles), len(history.Readings)), x, 220, w, 23, smallFont, teal)
	rounded(dc, rr(g.X, 328, g.W, 142), panel, border, 13)
	uiText(dc, "Monitoramento local", x, 344, w, 27, sectionFont, fg)
	uiText(dc, "Atualiza somente a conta/workspace atual do CLI; relatórios administrativos são importados.", x, 376, w, 20, smallFont, muted)
	uiText(dc, "Alertas do contexto atual: uso alto (90% ou mais). Sem troca de sessão.", x, 440, w, 19, smallFont, muted)
	rounded(dc, rr(g.X, 484, g.W, h-510), panel, border, 13)
	uiText(dc, "Clientes oficiais", x, 501, w, 27, sectionFont, fg)
	uiParagraph(dc, "Login e seleção de workspace nos clientes oficiais. Versão "+version+" · sem assinatura Authenticode.", x, 641, w, h-667, smallFont, muted)
}
func openDataFolder() {
	p, e := dataPath()
	if e == nil {
		e = os.MkdirAll(filepath.Dir(p), 0700)
	}
	if e != nil {
		mb("Pasta de dados indisponível.", 0x30)
		return
	}
	r, _, _ := shellExecute.Call(hwnd, ptr(u16("open")), ptr(u16(filepath.Dir(p))), 0, 0, 1)
	if r <= 32 {
		mb("Não foi possível abrir a pasta de dados.", 0x30)
	}
}
func manualBackup() {
	// Only the application's own protected files; no credential caches.
	if e := backupLocalDataAt(time.Now().UTC().Format("20060102T150405.000000000Z")); e != nil {
		mb("Backup não concluído. Os arquivos originais foram preservados.\n"+e.Error(), 0x30)
		return
	}
	mb("Backup concluído na pasta de dados do Lonely Accounts. Arquivos existentes foram preservados.", 0x40)
}
