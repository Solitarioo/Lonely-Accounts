//go:build windows

package main

import (
	"fmt"
	"sort"
	"time"
	"unsafe"
)

var overviewRows []AccountListRow
var overviewCollapsed = map[string]bool{}
var overviewWorkspaces []string

func initOverview() {
	button("navOverview", "Visão geral", ID_NAV_OVERVIEW)
	label("overviewSummary", "Painel de utilização", sectionFont)
	label("overviewStatus", "Dados salvos · sem troca de conta · confira a fonte e o horário.", smallFont)
	add("overviewFilter", "COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|0x0003, ID_OVERVIEW_FILTER, baseFont)
	edit("overviewSearch", ID_OVERVIEW_SEARCH, 200)
	send.Call(controls["overviewSearch"], 0x1501, 1, ptr(u16("Buscar conta, e-mail ou workspace")))
	button("overviewToggleAll", "Recolher tudo", ID_OVERVIEW_TOGGLE)
	add("overviewList", "LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT|0x20|0x40, ID_OVERVIEW_LIST, baseFont)
	installListInteraction(controls["overviewList"])
	button("overviewOpen", "Abrir perfil", ID_OVERVIEW_OPEN)
	button("overviewUpdate", "Atualizar CLI atual", ID_USAGE)
	button("overviewReport", "Importar relatório", ID_NAV_REPORTS)
	button("trayHide", "Minimizar à bandeja", ID_TRAY_HIDE)
}

func refreshOverview() {
	if controls["overviewFilter"] == 0 {
		return
	}
	old := overviewWorkspace()
	set := map[string]string{}
	for _, p := range catalog.Profiles {
		if _, ok := set[canon(p.Workspace)]; !ok {
			set[canon(p.Workspace)] = p.Workspace
		}
	}
	overviewWorkspaces = []string{""}
	var keys []string
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		overviewWorkspaces = append(overviewWorkspaces, set[k])
	}
	send.Call(controls["overviewFilter"], 0x14b, 0, 0)
	pos := 0
	for i, w := range overviewWorkspaces {
		lbl := w
		if i == 0 {
			lbl = "Todos os workspaces"
		}
		send.Call(controls["overviewFilter"], CB_ADDSTRING, 0, ptr(u16(lbl)))
		if canon(w) == canon(old) {
			pos = i
		}
	}
	send.Call(controls["overviewFilter"], CB_SETCURSEL, uintptr(pos), 0)
	text(controls["overviewSummary"], fmt.Sprintf("%d contas  ·  %d perfis  ·  %d workspaces cadastrados", distinctAccounts(catalog), len(catalog.Profiles), len(overviewWorkspaces)-1))
	refreshOverviewRows()
	setEnabled("overviewUpdate", !busy && !signingIn && current != nil && currentError == "")
	if historyError != "" {
		text(controls["overviewStatus"], "Histórico indisponível · arquivo original preservado")
	} else {
		text(controls["overviewStatus"], "Registros salvos, não cotas ao vivo · clique na conta para expandir ou recolher")
	}
}

func overviewWorkspace() string {
	if controls["overviewFilter"] == 0 {
		return ""
	}
	i, _, _ := send.Call(controls["overviewFilter"], CB_GETCURSEL, 0, 0)
	if i < uintptr(len(overviewWorkspaces)) {
		return overviewWorkspaces[i]
	}
	return ""
}

func toggleOverviewAccount(email string) {
	em := canon(email)
	overviewCollapsed[em] = !overviewCollapsed[em]
	refreshOverviewRows()
}

func toggleAllOverviewAccounts() {
	groups := buildAccountGroups(catalog, overviewWorkspace(), str(controls["overviewSearch"]))
	anyExpanded := false
	for _, g := range groups {
		if !overviewCollapsed[canon(g.Email)] {
			anyExpanded = true
			break
		}
	}
	for _, g := range groups {
		overviewCollapsed[canon(g.Email)] = anyExpanded
	}
	refreshOverviewRows()
}

func refreshOverviewRows() {
	if controls["overviewList"] == 0 {
		return
	}
	oldIndex, _, _ := send.Call(controls["overviewList"], LB_GETCURSEL, 0, 0)
	oldProfileID := ""
	oldEmail := ""
	if oldIndex < uintptr(len(overviewRows)) {
		if overviewRows[oldIndex].Kind == RowWorkspace {
			oldProfileID = overviewRows[oldIndex].Profile.ID
		} else {
			oldEmail = overviewRows[oldIndex].Group.Email
		}
	}
	groups := buildAccountGroups(catalog, overviewWorkspace(), str(controls["overviewSearch"]))
	if current != nil && current.Type == "chatgpt" && currentError == "" {
		groups = prioritizeConnectedAccount(groups, current.Email)
	}
	overviewRows = flattenAccountGroups(groups, overviewCollapsed)

	anyExpanded := false
	for _, g := range groups {
		if !overviewCollapsed[canon(g.Email)] {
			anyExpanded = true
			break
		}
	}
	if controls["overviewToggleAll"] != 0 {
		if anyExpanded {
			text(controls["overviewToggleAll"], "Recolher tudo")
		} else {
			text(controls["overviewToggleAll"], "Expandir tudo")
		}
		setEnabled("overviewToggleAll", len(groups) > 0)
	}

	topIdx, _, _ := send.Call(controls["overviewList"], 0x018E, 0, 0) // LB_GETTOPINDEX
	send.Call(controls["overviewList"], LB_RESETCONTENT, 0, 0)
	pick := -1
	for i, row := range overviewRows {
		if row.Kind == RowAccount {
			send.Call(controls["overviewList"], LB_ADDSTRING, 0, ptr(u16(row.Group.DisplayName+" ("+row.Group.Email+")")))
			if oldProfileID == "" && oldEmail != "" && row.Group.Email == oldEmail {
				pick = i
			}
		} else {
			send.Call(controls["overviewList"], LB_ADDSTRING, 0, ptr(u16(row.Profile.Workspace+" | "+row.Profile.Plan)))
			if oldProfileID != "" && row.Profile.ID == oldProfileID {
				pick = i
			}
		}
	}
	if len(overviewRows) > 0 {
		if pick < 0 {
			pick = 0
		}
		send.Call(controls["overviewList"], LB_SETCURSEL, uintptr(pick), 0)
	}
	if int(topIdx) < len(overviewRows) {
		send.Call(controls["overviewList"], 0x0197, topIdx, 0) // LB_SETTOPINDEX
	}
	setEnabled("overviewOpen", len(overviewRows) > 0)
	invalidate.Call(controls["overviewList"], 0, 1)
	invalidate.Call(hwnd, 0, 0)
}

func openOverviewProfile() {
	i, _, _ := send.Call(controls["overviewList"], LB_GETCURSEL, 0, 0)
	if i >= uintptr(len(overviewRows)) {
		return
	}
	row := overviewRows[i]
	var p Profile
	if row.Kind == RowWorkspace {
		p = row.Profile
	} else if len(row.Group.Workspaces) > 0 {
		p = row.Group.Workspaces[0]
	} else {
		return
	}
	navigate(accountsPage)
	text(controls["search"], "")
	accountCollapsed[canon(p.Email)] = false
	rebuild(p.ID)
	loadForm(p)
}

func paintOverview(dc uintptr, g pageGeometry, h int) {
	rounded(dc, rr(g.X, 104, g.W, h-130), panel, border, 13)
	uiText(dc, "CONTA / WORKSPACE", g.X+30, 232, g.W/2, 19, smallFont, muted)
	uiText(dc, "COTAS REGISTRADAS · UTILIZADO", g.X+g.W/2, 232, g.W/2-32, 19, smallFont, muted)
	if len(overviewRows) == 0 {
		uiParagraph(dc, "Nenhuma conta ou workspace neste filtro. Abra Contas para cadastrar ou Relatórios para importar.", g.X+30, 275, g.W-60, 48, baseFont, muted)
	}
}

func drawOverviewRow(d *drawItem) {
	fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), panelBrush)
	if d.ItemID >= uint32(len(overviewRows)) {
		return
	}
	row := overviewRows[d.ItemID]
	if row.Kind == RowAccount {
		drawOverviewAccountHeader(d, row)
		return
	}
	drawOverviewWorkspaceCard(d, row)
}

func drawOverviewAccountHeader(d *drawItem, row AccountListRow) {
	r := d.Rect
	r.L += int32(px(2))
	r.R -= int32(px(4))
	r.T += int32(px(6))
	if row.Expanded {
		r.B -= int32(px(2))
	} else {
		r.B -= int32(px(4))
	}
	fill, stroke := cardHeaderBg, border
	isConnected := current != nil && current.Type == "chatgpt" && currentError == "" && canon(row.Group.Email) == canon(current.Email)
	if isConnected {
		stroke = green
	}
	if d.ItemState&1 != 0 {
		fill, stroke = color(28, 48, 46), accent
	}
	rounded(d.Hdc, r, fill, stroke, 12)
	x, y, w := int(float64(r.L)/scale), int(float64(r.T)/scale), int(float64(r.R-r.L)/scale)

	av := accent
	hasPersonal := false
	for _, wp := range row.Group.Workspaces {
		if isPersonalPlan(wp.Plan) {
			hasPersonal = true
			break
		}
	}
	if !hasPersonal {
		av = purple
	}
	avatar := rr(x+14, y+13, 40, 40)
	rounded(d.Hdc, avatar, av, av, 40)
	drawLine(d.Hdc, row.Group.Initial, avatar, sectionFont, fg, 0x1|0x4|0x20)

	left := x + 66
	toggleW := 136
	connW := 0
	if isConnected {
		connW = 112
		connBadge := rr(x+w-toggleW-connW-20, y+18, connW, 28)
		rounded(d.Hdc, connBadge, color(20, 62, 50), green, 8)
		drawLine(d.Hdc, "● Conectada", connBadge, smallFont, green, 0x1|0x4|0x20)
	}
	textW := w - 66 - toggleW - connW - 28
	if textW < 180 {
		textW = 180
	}
	uiText(d.Hdc, row.Group.DisplayName, left, y+8, textW, 26, sectionFont, fg)
	summary := row.Group.Email + "  ·  " + workspaceCountLabel(len(row.Group.Workspaces))
	if badges := accountPlanSummary(row.Group.Workspaces); badges != "" {
		summary += "  ·  " + badges
	}
	uiText(d.Hdc, summary, left, y+37, textW, 21, smallFont, teal)

	toggleText := "▸ Expandir"
	toggleCol := muted
	if row.Expanded {
		toggleText = "▾ Recolher"
		toggleCol = teal
	}
	pill := rr(x+w-toggleW-12, y+17, toggleW, 30)
	rounded(d.Hdc, pill, field, border, 8)
	drawLine(d.Hdc, toggleText, pill, smallFont, toggleCol, 0x1|0x4|0x20|0x8000)
}

func drawOverviewWorkspaceCard(d *drawItem, row AccountListRow) {
	p := row.Profile
	r := d.Rect
	connX := int(float64(r.L)/scale) + 14
	topY := int(float64(r.T) / scale)
	botY := int(float64(r.B) / scale)
	midY := (topY + botY) / 2
	if row.IsLastChild {
		strokeLine(d.Hdc, connX, topY, connX, midY, border, 1)
	} else {
		strokeLine(d.Hdc, connX, topY, connX, botY, border, 1)
	}
	strokeLine(d.Hdc, connX, midY, connX+10, midY, border, 1)

	r.L += int32(px(26))
	r.R -= int32(px(4))
	r.T += int32(px(2))
	if row.IsLastChild {
		r.B -= int32(px(6))
	} else {
		r.B -= int32(px(2))
	}
	fill, stroke := field, border
	if d.ItemState&1 != 0 {
		fill, stroke = color(28, 48, 46), accent
	}
	rounded(d.Hdc, r, fill, stroke, 10)
	x, y, w, h := int(float64(r.L)/scale), int(float64(r.T)/scale), int(float64(r.R-r.L)/scale), int(float64(r.B-r.T)/scale)

	planCol := amber
	wsBadge := "W"
	if isPersonalPlan(p.Plan) {
		planCol = teal
		wsBadge = "P"
	} else if planKey(p.Plan) == "business" {
		planCol = purple
		wsBadge = "B"
	}
	rounded(d.Hdc, rr(x+6, y+10, 4, h-20), planCol, planCol, 4)

	iconBox := rr(x+16, y+14, 26, 26)
	rounded(d.Hdc, iconBox, color(22, 26, 34), planCol, 7)
	drawLine(d.Hdc, wsBadge, iconBox, smallFont, planCol, 0x1|0x4|0x20)

	half := w * 46 / 100
	left := x + 50
	leftW := half - 54
	right := x + half + 10
	rw := w - half - 24

	uiText(d.Hdc, p.Workspace, left, y+8, leftW, 25, sectionFont, fg)
	uiText(d.Hdc, planBadge(p.Plan), left, y+36, leftW, 20, smallFont, planCol)

	snap, _ := profileCardSnapshot(p)
	if snap == nil || historyError != "" {
		statusLine := "Sem leitura vinculada"
		if current != nil && current.Type == "chatgpt" && currentError == "" && canon(p.Email) == canon(current.Email) && planKey(p.Plan) == planKey(current.Plan) {
			if lbl, _ := describeMatch(catalog, p, current); lbl == "Workspace identificado" {
				statusLine = "CLI ativo · sem leitura de uso"
			}
		}
		uiText(d.Hdc, statusLine, left, y+59, leftW, 20, smallFont, muted)
		uiText(d.Hdc, "5h e semanal: não informados", right, y+34, rw, 24, baseFont, muted)
		return
	}
	s := *snap
	caption := overviewSourceCaption(s, time.Now())
	captionCol := muted
	if current != nil && current.Type == "chatgpt" && currentError == "" && canon(p.Email) == canon(current.Email) && planKey(p.Plan) == planKey(current.Plan) {
		if lbl, _ := describeMatch(catalog, p, current); lbl == "Workspace identificado" {
			caption = "CLI ativo · " + caption
			captionCol = green
		}
	}
	uiText(d.Hdc, caption, left, y+59, leftW, 20, smallFont, captionCol)

	for i, item := range []struct {
		period int64
		label  string
		c      uintptr
	}{{300, "5h", cyan}, {10080, "7d", teal}} {
		yy := y + 10 + i*39
		v, ok := windowOf(s, item.period)
		value := "Indisponível"
		if ok {
			value = usagePercent(v) + " usado"
			if windowExpired(v, time.Now()) {
				value += " · vencido"
			}
		}
		uiText(d.Hdc, item.label+"  |  "+value, right, yy, rw, 19, smallFont, muted)
		rounded(d.Hdc, rr(right, yy+22, rw, 7), navy, navy, 5)
		if ok && !v.Below && v.Used > 0 {
			bw := int(float64(rw) * v.Used / 100)
			if bw < 1 {
				bw = 1
			}
			col := item.c
			if s.Source == adminSource || windowExpired(v, time.Now()) {
				col = amber
			}
			rounded(d.Hdc, rr(right, yy+22, bw, 7), col, col, 5)
		}
	}
}
