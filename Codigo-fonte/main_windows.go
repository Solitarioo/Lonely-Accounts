//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")

func proc(d *syscall.LazyDLL, n string) *syscall.LazyProc { return d.NewProc(n) }

var create = proc(user, "CreateWindowExW")
var register = proc(user, "RegisterClassExW")
var defProc = proc(user, "DefWindowProcW")
var send = proc(user, "SendMessageW")
var post = proc(user, "PostMessageW")
var getMsg = proc(user, "GetMessageW")
var translate = proc(user, "TranslateMessage")
var dispatch = proc(user, "DispatchMessageW")
var show = proc(user, "ShowWindow")
var update = proc(user, "UpdateWindow")
var move = proc(user, "MoveWindow")
var destroy = proc(user, "DestroyWindow")
var quit = proc(user, "PostQuitMessage")
var getRect = proc(user, "GetClientRect")
var invalidate = proc(user, "InvalidateRect")
var beginPaint = proc(user, "BeginPaint")
var endPaint = proc(user, "EndPaint")
var roundRect = proc(gdi, "RoundRect")
var stock = proc(gdi, "GetStockObject")
var dcBrushColor = proc(gdi, "SetDCBrushColor")
var dcPenColor = proc(gdi, "SetDCPenColor")
var setText = proc(user, "SetWindowTextW")
var getText = proc(user, "GetWindowTextW")
var getLen = proc(user, "GetWindowTextLengthW")
var enable = proc(user, "EnableWindow")
var focus = proc(user, "SetFocus")
var messageBox = proc(user, "MessageBoxW")
var loadCursor = proc(user, "LoadCursorW")
var fillRect = proc(user, "FillRect")
var frameRect = proc(user, "FrameRect")
var drawText = proc(user, "DrawTextW")
var drawFocus = proc(user, "DrawFocusRect")
var isDialog = proc(user, "IsDialogMessageW")
var module = proc(kernel, "GetModuleHandleW")
var brush = proc(gdi, "CreateSolidBrush")
var textColor = proc(gdi, "SetTextColor")
var bkColor = proc(gdi, "SetBkColor")
var bkMode = proc(gdi, "SetBkMode")
var newFont = proc(gdi, "CreateFontW")
var selectObject = proc(gdi, "SelectObject")
var deleteObject = proc(gdi, "DeleteObject")
var createCompatibleDC = proc(gdi, "CreateCompatibleDC")
var deleteDC = proc(gdi, "DeleteDC")
var createCompatibleBitmap = proc(gdi, "CreateCompatibleBitmap")
var bitBlt = proc(gdi, "BitBlt")
var setViewportOrgEx = proc(gdi, "SetViewportOrgEx")

type paintInfo struct {
	DC                 uintptr
	Erase              int32
	Rect               rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClass struct {
	Size, Style                                                     uint32
	WndProc                                                         uintptr
	ClsExtra, WndExtra                                              int32
	Instance, Icon, Cursor, Background, MenuName, ClassName, IconSm uintptr
}
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	Hwnd, Hdc                                     uintptr
	Rect                                          rect
	Data                                          uintptr
}
type measureItem struct {
	CtlType, CtlID, ItemID, ItemWidth, ItemHeight uint32
	Data                                          uintptr
}
type minMax struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack point }

const (
	WM_DESTROY           = 0x0002
	WM_SIZE              = 0x0005
	WM_PAINT             = 0x000F
	WM_GETMINMAXINFO     = 0x0024
	WM_CLOSE             = 0x0010
	WM_COMMAND           = 0x0111
	WM_CTLCOLORSTATIC    = 0x0138
	WM_CTLCOLOREDIT      = 0x0133
	WM_CTLCOLORLISTBOX   = 0x0134
	WM_DRAWITEM          = 0x002B
	WM_MEASUREITEM       = 0x002C
	WM_DONE              = 0x8001
	WM_LOGIN_DONE        = 0x8002
	WS_CHILD             = 0x40000000
	WS_VISIBLE           = 0x10000000
	WS_TABSTOP           = 0x00010000
	WS_BORDER            = 0x00800000
	WS_VSCROLL           = 0x00200000
	LBS_NOTIFY           = 0x0001
	LBS_NOINTEGRALHEIGHT = 0x0100
	ES_AUTOHSCROLL       = 0x0080
	BS_OWNERDRAW         = 0x000B
	LB_ADDSTRING         = 0x180
	LB_RESETCONTENT      = 0x184
	LB_SETCURSEL         = 0x186
	LB_GETCURSEL         = 0x188
	CB_ADDSTRING         = 0x143
	CB_GETCURSEL         = 0x147
	CB_SETCURSEL         = 0x14E
	ID_SEARCH            = 100
	ID_LIST              = 101
	ID_NEW               = 102
	ID_SAVE              = 103
	ID_DELETE            = 104
	ID_VERIFY            = 105
	ID_CHAT              = 106
	ID_DESKTOP           = 107
	ID_WEB               = 108
	ID_HELP              = 109
	ID_NAME              = 110
	ID_EMAIL             = 111
	ID_WORKSPACE         = 112
	ID_PLAN              = 113
	ID_IMPORT            = 114
	ID_USAGE             = 115
	ID_LOGIN             = 116
	ID_SWITCH            = 117
	ID_CHECK             = 118
	ID_EXPORT            = 119
	ID_NAV_ACCOUNTS      = 120
	ID_NAV_HISTORY       = 121
	ID_NAV_SETTINGS      = 122
	ID_EDIT_PROFILE      = 123
	ID_CANCEL_EDIT       = 124
	ID_DATA_FOLDER       = 125
	ID_BACKUP            = 126
	ID_PROFILE_HISTORY   = 127
	ID_NAV_REPORTS       = 128
	ID_BIND_WORKSPACE    = 129
	ID_REPORT_WORKSPACE  = 130
	ID_REPORT_DATE       = 131
	ID_REPORT_ROWS       = 132
	ID_REPORT_IMPORT     = 133
	ID_HISTORY_SOURCE    = 134
	ID_NAV_OVERVIEW      = 135
	ID_OVERVIEW_LIST     = 136
	ID_OVERVIEW_FILTER   = 137
	ID_OVERVIEW_OPEN     = 138
	ID_REPORT_CANCEL     = 139
	ID_REPORT_IMAGE      = 140
	ID_REFRESH_INTERVAL  = 141
	ID_TRAY_HIDE         = 142
	ID_NOTIFY            = 143
	ID_TRAY_EXIT         = 144
	ID_TRAY_SHOW         = 145
	ID_OVERVIEW_SEARCH   = 146
	ID_OVERVIEW_TOGGLE   = 147
	WM_OCR_DONE          = 0x8003
	WM_TRAY              = 0x8004
)

func color(r, g, b uint32) uintptr { return uintptr(r | (g << 8) | (b << 16)) }

var bg = color(15, 17, 21)
var panel = color(24, 28, 35)
var field = color(33, 38, 47)
var cardHeaderBg = color(30, 35, 44)
var fg = color(243, 244, 246)
var muted = color(156, 163, 175)
var accent = color(16, 163, 127)
var border = color(48, 55, 68)
var green = color(52, 211, 153)
var purple = color(139, 92, 246)
var fieldBrush uintptr
var current *Account
var currentAt time.Time
var currentError string
var importAfter bool
var bgBrush, panelBrush, accentBrush, borderBrush, disabledBrush, pressBrush uintptr
var baseFont, titleFont, sectionFont, smallFont uintptr
var inst, hwnd uintptr
var controls = map[string]uintptr{}
var catalog Catalog
var history History
var historyError string
var setWindowLongPtr = proc(user, "SetWindowLongPtrW")
var callWindowProc = proc(user, "CallWindowProcW")
var origListProcs = map[uintptr]uintptr{}
var listSubclassProc = syscall.NewCallback(func(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x0201: // WM_LBUTTONDOWN
		res, _, _ := send.Call(h, 0x01A9, 0, l) // LB_ITEMFROMPOINT
		if res>>16 == 0 {
			idx := int(res & 0xffff)
			if h == controls["overviewList"] && idx < len(overviewRows) && overviewRows[idx].Kind == RowAccount {
				focus.Call(h)
				toggleOverviewAccount(overviewRows[idx].Group.Email)
				return 0
			}
			if h == controls["list"] && idx < len(accountListRows) && accountListRows[idx].Kind == RowAccount {
				focus.Call(h)
				toggleAccountList(accountListRows[idx].Group.Email)
				return 0
			}
		}
	case 0x020A: // WM_MOUSEWHEEL
		delta := int16(w >> 16)
		dir := uintptr(1) // SB_LINEDOWN
		if delta > 0 {
			dir = 0 // SB_LINEUP
		}
		send.Call(h, 0x0115, dir, 0) // WM_VSCROLL
		return 0
	case 0x0100: // WM_KEYDOWN
		cur, _, _ := send.Call(h, LB_GETCURSEL, 0, 0)
		if h == controls["overviewList"] && cur < uintptr(len(overviewRows)) {
			row := overviewRows[cur]
			if row.Kind == RowAccount && (w == 0x20 || w == 0x0D || (w == 0x25 && row.Expanded) || (w == 0x27 && !row.Expanded)) {
				toggleOverviewAccount(row.Group.Email)
				return 0
			}
			if row.Kind == RowWorkspace && w == 0x0D {
				openOverviewProfile()
				return 0
			}
		}
		if h == controls["list"] && cur < uintptr(len(accountListRows)) {
			row := accountListRows[cur]
			if row.Kind == RowAccount && (w == 0x20 || w == 0x0D || (w == 0x25 && row.Expanded) || (w == 0x27 && !row.Expanded)) {
				toggleAccountList(row.Group.Email)
				return 0
			}
		}
	}
	r, _, _ := callWindowProc.Call(origListProcs[h], h, uintptr(m), w, l)
	return r
})

func installListInteraction(h uintptr) {
	if h == 0 || origListProcs[h] != 0 {
		return
	}
	prev, _, _ := setWindowLongPtr.Call(h, ^uintptr(3), listSubclassProc)
	if prev != 0 {
		origListProcs[h] = prev
	}
}

var selected string
var accountListRows []AccountListRow
var accountCollapsed = map[string]bool{}
var busy, loading, signingIn bool
var loginTarget Profile
var appIcon uintptr
var loginResult = make(chan error, 1)
var readResult = make(chan result, 1)

type result struct {
	ID       string
	Snapshot Profile
	Account  *Account
	Usage    *UsageSnapshot
	UsageErr error
	Err      error
}

var scale = 1.0

func px(n int) int { return int(float64(n)*scale + 0.5) }
func str(h uintptr) string {
	n, _, _ := getLen.Call(h)
	if n > 4096 {
		n = 4096
	}
	b := make([]uint16, int(n)+1)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func text(h uintptr, s string) { setText.Call(h, ptr(u16(s))) }
func note(s string)            { text(controls["status"], s); invalidate.Call(hwnd, 0, 0) }
func mb(s string, flags uintptr) uintptr {
	r, _, _ := messageBox.Call(hwnd, ptr(u16(s)), ptr(u16("Lonely Accounts")), flags)
	return r
}
func setEnabled(k string, v bool) {
	n := uintptr(0)
	if v {
		n = 1
	}
	enable.Call(controls[k], n)
}
func font(size, weight int) uintptr {
	r, _, _ := newFont.Call(uintptr(int32(-px(size))), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(u16("Segoe UI")))
	return r
}
func add(k, cls, s string, style uintptr, id int, f uintptr) {
	h, _, _ := create.Call(0, ptr(u16(cls)), ptr(u16(s)), WS_CHILD|WS_VISIBLE|style, 0, 0, 0, 0, hwnd, uintptr(id), inst, 0)
	if h == 0 {
		panic("controle: " + k)
	}
	controls[k] = h
	send.Call(h, 0x30, f, 1)
}
func label(k, s string, f uintptr) { add(k, "STATIC", s, 0x80, 0, f) }
func button(k, s string, id int)   { add(k, "BUTTON", s, WS_TABSTOP|BS_OWNERDRAW, id, baseFont) }
func edit(k string, id int, limit int) {
	add(k, "EDIT", "", WS_BORDER|WS_TABSTOP|ES_AUTOHSCROLL, id, baseFont)
	send.Call(controls[k], 0xC5, uintptr(limit), 0)
}
func pos(k string, x, y, w, h int) {
	if v := controls[k]; v != 0 {
		move.Call(v, uintptr(px(x)), uintptr(px(y)), uintptr(px(w)), uintptr(px(h)), 1)
	}
}
func initUI() {
	label("brand", "Lonely Accounts", titleFont)
	label("sub", "Contas e workspaces  /  Histórico de uso", smallFont)
	label("version", "EDIÇÃO LOCAL  /  "+version, smallFont)
	label("activeLabel", "CONTA INFORMADA PELO CODEX CLI", smallFont)
	label("activeEmail", "Verificando...", sectionFont)
	label("activePlan", "Aguarde a leitura da conta atual", smallFont)
	label("activeUsage", "Uso atual: não consultado", smallFont)
	button("refresh", "Verificar conta", ID_VERIFY)
	button("import", "Importar do CLI", ID_IMPORT)
	button("usage", "Atualizar uso", ID_USAGE)
	label("leftTitle", "Seus perfis", sectionFont)
	label("count", "0 perfis", smallFont)
	edit("search", ID_SEARCH, 200)
	send.Call(controls["search"], 0x1501, 1, ptr(u16("Buscar por nome, e-mail ou workspace")))
	add("list", "LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT|0x20|0x40, ID_LIST, baseFont)
	installListInteraction(controls["list"])
	button("new", "+ Adicionar perfil", ID_NEW)
	button("delete", "Remover", ID_DELETE)
	label("formTitle", "Novo perfil", sectionFont)
	label("formSub", "Cadastro local. Confirme o workspace no cliente oficial.", smallFont)
	label("nameLabel", "Nome de exibição (sugestão automática)", smallFont)
	edit("name", ID_NAME, 80)
	label("emailLabel", "E-mail da conta", smallFont)
	edit("email", ID_EMAIL, 254)
	label("workspaceLabel", "Workspace • confirmar no Codex", smallFont)
	edit("workspace", ID_WORKSPACE, 120)
	send.Call(controls["workspace"], 0x1501, 1, ptr(u16("Pessoal ou nome da organização")))
	label("planLabel", "Plano deste workspace", smallFont)
	add("plan", "COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|0x0003|0x0010|0x0200, ID_PLAN, baseFont)
	for _, p := range plans {
		send.Call(controls["plan"], CB_ADDSTRING, 0, ptr(u16(p)))
	}
	send.Call(controls["plan"], 0x153, ^uintptr(0), uintptr(px(27)))
	button("save", "Salvar perfil", ID_SAVE)
	button("login", "Entrar na conta", ID_LOGIN)
	button("switch", "Abrir Codex", ID_SWITCH)
	button("check", "Verificar conta no CLI", ID_CHECK)
	label("resultTitle", "Identidade e workspace", sectionFont)
	label("status", "O perfil é um cadastro local. Confirme o workspace no seletor oficial.", baseFont)
	button("chat", "ChatGPT", ID_CHAT)
	button("desktop", "Codex Desktop", ID_DESKTOP)
	button("web", "Codex web", ID_WEB)
	button("help", "Ajuda oficial", ID_HELP)
	button("export", "Exportar CSV", ID_EXPORT)
	label("footer", "Dados locais protegidos  •  Histórico por e-mail + plano  •  Login oficial, sem troca automática", smallFont)
	initPages()
	rebuild("")
	clearForm()
	if len(catalog.Profiles) > 0 {
		p := catalog.Profiles[0]
		rebuild(p.ID)
		loadForm(p)
	}
	setEnabled("import", false)
	setEnabled("usage", false)
	layout()
}
func dimensions() (int, int) {
	var r rect
	getRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return int(float64(r.R) / scale), int(float64(r.B) / scale)
}

func layout() { layoutPages() }
func lookup(id string) (Profile, bool) {
	for _, p := range catalog.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}
func toggleAccountList(email string) {
	em := canon(email)
	accountCollapsed[em] = !accountCollapsed[em]
	rebuild(selected)
}

func rebuild(id string) {
	loading = true
	defer func() { loading = false }()
	if id != "" {
		if p, ok := lookup(id); ok {
			accountCollapsed[canon(p.Email)] = false
		}
	}
	topIdx, _, _ := send.Call(controls["list"], 0x018E, 0, 0) // LB_GETTOPINDEX
	send.Call(controls["list"], LB_RESETCONTENT, 0, 0)
	groups := buildAccountGroups(catalog, "", str(controls["search"]))
	if current != nil && current.Type == "chatgpt" && currentError == "" {
		groups = prioritizeConnectedAccount(groups, current.Email)
	}
	accountListRows = flattenAccountGroups(groups, accountCollapsed)
	at := -1
	totalShown := 0
	for i, row := range accountListRows {
		if row.Kind == RowAccount {
			send.Call(controls["list"], LB_ADDSTRING, 0, ptr(u16(row.Group.DisplayName+" ("+row.Group.Email+")")))
		} else {
			totalShown++
			if row.Profile.ID == id {
				at = i
			}
			send.Call(controls["list"], LB_ADDSTRING, 0, ptr(u16(row.Profile.Workspace+"  |  "+row.Profile.Plan)))
		}
	}
	if at >= 0 {
		send.Call(controls["list"], LB_SETCURSEL, uintptr(at), 0)
	}
	if int(topIdx) < len(accountListRows) {
		send.Call(controls["list"], 0x0197, topIdx, 0) // LB_SETTOPINDEX
	}
	refreshOverview()
	text(controls["count"], fmt.Sprintf("%d contas · %d de %d perfis", distinctAccounts(catalog), totalShown, len(catalog.Profiles)))
}
func clearForm() {
	loading = true
	defer func() { loading = false }()
	selected = ""
	send.Call(controls["list"], LB_SETCURSEL, ^uintptr(0), 0)
	for _, k := range []string{"name", "email", "workspace"} {
		text(controls[k], "")
	}
	send.Call(controls["plan"], CB_SETCURSEL, uintptr(len(plans)-1), 0)
	note("Cadastre um perfil. O login e a seleção de workspace continuam nos aplicativos oficiais.")
	setEnabled("delete", false)
	setEnabled("switch", false)
	setEnabled("check", false)
	text(controls["formTitle"], "Novo perfil")
	refreshHistoryView()
	updatePageActions()
	layoutPages()
}
func loadForm(p Profile) {
	loading = true
	defer func() { loading = false }()
	selected = p.ID
	text(controls["name"], p.Name)
	text(controls["email"], p.Email)
	text(controls["workspace"], p.Workspace)
	for i, s := range plans {
		if s == p.Plan {
			send.Call(controls["plan"], CB_SETCURSEL, uintptr(i), 0)
			break
		}
	}
	setEnabled("delete", true)
	setEnabled("switch", !signingIn && !busy)
	setEnabled("check", !signingIn && !busy)
	text(controls["formTitle"], "Detalhes do perfil")
	showMatch(p)
	chooseHistorySource()
	refreshHistoryView()
	updatePageActions()
	layoutPages()
}
func formProfile() Profile {
	i, _, _ := send.Call(controls["plan"], CB_GETCURSEL, 0, 0)
	pl := plans[len(plans)-1]
	if i < uintptr(len(plans)) {
		pl = plans[i]
	}
	p := Profile{ID: selected, Name: str(controls["name"]), Email: str(controls["email"]), Workspace: str(controls["workspace"]), Plan: pl}
	if old, ok := lookup(selected); ok && canon(old.Email) == canon(p.Email) && planKey(old.Plan) == planKey(p.Plan) && canon(old.Workspace) == canon(p.Workspace) {
		p.WorkspaceID = old.WorkspaceID
	}
	return p
}
func saveForm() {
	p, e := normalizeProfile(formProfile())
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	if old, ok := lookup(p.ID); ok && (canon(old.Email) != canon(p.Email) || planKey(old.Plan) != planKey(p.Plan) || canon(old.Workspace) != canon(p.Workspace)) {
		if mb("Alterar a identidade ou o plano deste cadastro?\nO histórico anterior continuará com sua identificação original. O vínculo do workspace será removido quando a identidade mudar.", 0x24) != 6 {
			return
		}
	}
	next, e := catalog.Upsert(p)
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	// Share the display name across all workspaces of the same e-mail.
	for i, q := range next.Profiles {
		if canon(q.Email) == canon(p.Email) && q.Name != p.Name {
			next.Profiles[i].Name = p.Name
		}
	}
	if e = saveCatalog(next); e != nil {
		mb("O perfil não foi salvo. "+e.Error(), 0x10)
		return
	}
	catalog = next
	text(controls["search"], "")
	rebuild(p.ID)
	loadForm(p)
	note("Perfil salvo. Nenhum login foi alterado. Confirme o workspace no Codex.")
	refreshHistoryView()
	setPage(accountsPage)
}
func deleteProfile() {
	if !confirmDiscard() {
		return
	}
	p, ok := lookup(selected)
	if !ok {
		return
	}
	if mb("Remover o cadastro de "+p.Name+"?\nO histórico por e-mail e plano será mantido. Isso não encerra a sessão nem exclui a conta no ChatGPT.", 0x24) != 6 {
		return
	}
	next := catalog.Remove(p.ID)
	if e := saveCatalog(next); e != nil {
		mb("O perfil não foi removido. "+e.Error(), 0x10)
		return
	}
	catalog = next
	rebuild("")
	clearForm()
	note("Cadastro removido. Nenhuma sessão oficial foi alterada.")
	if len(catalog.Profiles) > 0 {
		p := catalog.Profiles[0]
		rebuild(p.ID)
		loadForm(p)
	}
	setPage(accountsPage)
}
func showMatch(p Profile) {
	if currentAt.IsZero() || currentError != "" {
		note("Conta do CLI ainda não verificada. Atualize o painel para comparar.")
		return
	}
	title, detail := describeMatch(catalog, p, current)
	note(title + " • " + currentAt.Format("15:04") + "\r\n" + detail)
}
func refreshAccount(withUsage bool, importCurrent ...bool) {
	if busy || signingIn {
		return
	}
	lastMonitorReading = nil
	busy = true
	setEnabled("bindWorkspace", false)
	importAfter = len(importCurrent) > 0 && importCurrent[0]
	// Clear stale identity and usage while a fresh read is in progress.
	current = nil
	currentAt = time.Time{}
	currentError = ""
	setEnabled("refresh", false)
	setEnabled("switch", false)
	setEnabled("login", false)
	setEnabled("check", false)
	setEnabled("import", false)
	setEnabled("usage", false)
	setEnabled("overviewUpdate", false)
	text(controls["activeEmail"], "Consultando conta...")
	text(controls["activePlan"], "Leitura pelo CLI oficial")
	text(controls["activeUsage"], "Consultando; histórico salvo será preservado")
	note("Consultando a identidade no CLI. O histórico salvo permanece disponível.")
	invalidate.Call(controls["list"], 0, 1)
	go func(id string, snap Profile) {
		a, u, ue, e := queryCLIStatus(withUsage)
		readResult <- result{ID: id, Snapshot: snap, Account: a, Usage: u, UsageErr: ue, Err: e}
		post.Call(hwnd, WM_DONE, 0, 0)
	}(selected, formProfile())
}
func draftDirty() bool {
	f := formProfile()
	if selected != "" {
		p, ok := lookup(selected)
		return ok && f != p
	}
	return f.Name != "" || f.Email != "" || f.Workspace != "" || f.Plan != plans[len(plans)-1]
}
func confirmDiscard() bool {
	return !draftDirty() || mb("Descartar as alterações não salvas?", 0x24) == 6
}
func useDetected() {
	p, e := draftFromAccount(current)
	if e != nil {
		note(e.Error())
		return
	}
	matches := matchingProfiles(catalog, current)
	// Never infer the workspace, even when one candidate happens to match.
	// Offer a draft and filter existing candidates; the user chooses the name.
	editOrigin = selected
	text(controls["search"], "")
	clearForm()
	loading = true
	displayName := p.Name
	if existing := profilesForEmail(catalog, p.Email); len(existing) > 0 {
		displayName = sharedAccountName(existing, p.Email)
	}
	text(controls["name"], displayName)
	text(controls["email"], p.Email)
	if current != nil && current.WorkspaceName != "" {
		text(controls["workspace"], current.WorkspaceName)
	}
	for i, pl := range plans {
		if pl == p.Plan {
			send.Call(controls["plan"], CB_SETCURSEL, uintptr(i), 0)
			break
		}
	}
	loading = false
	if len(matches) > 0 {
		note("Há perfis com este e-mail/plano. Selecione o workspace na lista ou informe outro nome para cadastrar. Nenhum workspace foi presumido.")
	} else {
		note("Nome sugerido, e-mail e plano preenchidos. Confirme o nome do workspace no Codex e salve.")
	}
	setPage(editPage)
	focus.Call(controls["workspace"])
}
func finish() {
	select {
	case r := <-readResult:
		busy = false
		setEnabled("refresh", true)
		setEnabled("login", true)
		setEnabled("check", selected != "")
		setEnabled("switch", selected != "")
		currentAt = time.Now()
		if r.Err != nil {
			currentError = r.Err.Error()
			text(controls["activeEmail"], "Leitura indisponível")
			text(controls["activePlan"], "Abra o Codex e tente atualizar")
			text(controls["activeUsage"], "Uso atual: indisponível")
			note(r.Err.Error())
			invalidate.Call(controls["list"], 0, 1)
			refreshHistoryView()
			return
		}
		current = r.Account
		updatePageActions()
		p, e := draftFromAccount(current)
		if e != nil {
			text(controls["activeEmail"], "Nenhuma conta ChatGPT detectada")
			text(controls["activePlan"], "Confira a autenticação no Codex oficial")
			text(controls["activeUsage"], "Uso atual: indisponível; histórico preservado")
			note(e.Error())
			refreshHistoryView()
			return
		}
		text(controls["activeEmail"], p.Email)
		workspaceLabel := "Workspace não identificado"
		if current.WorkspaceID != "" {
			workspaceLabel = "ID do workspace informado"
		}
		if current.WorkspaceName != "" {
			workspaceLabel = current.WorkspaceName + " · " + workspaceLabel
		}
		text(controls["activePlan"], p.Plan+"  •  "+currentAt.Format("15:04")+"  •  "+workspaceLabel)
		if r.Usage != nil {
			saved := false
			if historyError == "" {
				next, err := history.Add(*r.Usage)
				if err == nil {
					err = saveHistory(next)
				}
				if err != nil {
					if !trayHidden {
						mb("A leitura foi concluída, mas não foi salva. O histórico anterior foi preservado.\n"+err.Error(), 0x30)
					} else {
						text(controls["activeUsage"], "Falha ao salvar; histórico preservado")
					}
				} else {
					history = next
					saved = true
					lastMonitorReading = r.Usage
				}
			} else {
				if !trayHidden {
					mb("Histórico indisponível. A leitura não será gravada para proteger o arquivo anterior.", 0x30)
				}
			}
			summary := r.Usage.Summary()
			if !saved {
				summary = "Leitura não salva • " + strings.TrimPrefix(summary, "Uso registrado • ")
			}
			text(controls["activeUsage"], summary)
		} else {
			past := history.For(p.Email, p.Plan)
			if current.WorkspaceID != "" {
				past = history.ProfileReadings(Profile{Email: p.Email, Plan: p.Plan, WorkspaceID: current.WorkspaceID}, "cli")
			}
			if len(past) > 0 {
				text(controls["activeUsage"], "Histórico: "+strings.TrimPrefix(past[len(past)-1].Summary(), "Uso registrado • "))
			} else {
				text(controls["activeUsage"], "Sem leitura registrada para esta conta/plano")
			}
			if r.UsageErr != nil {
				text(controls["activeUsage"], "Consulta de uso indisponível; histórico preservado")
			}
		}
		refreshHistoryView()
		setEnabled("import", true)
		setEnabled("usage", true)
		rebuild(selected)
		invalidate.Call(controls["list"], 0, 1)
		if loginTarget.ID != "" {
			target := loginTarget
			loginTarget = Profile{}
			if ok, warn := validateLoginMatch(catalog, target, current); !ok {
				mb(warn, 0x30)
			}
		}
		if selected == r.ID && formProfile() == r.Snapshot {
			if importAfter && activePage == accountsPage {
				useDetected()
			} else if p, ok := lookup(selected); ok && formProfile() == p {
				showMatch(p)
			} else {
				note("Conta detectada. Use o botão acima para preencher os dados sem alterar o login.")
			}
		} else if p, ok := lookup(selected); ok && formProfile() == p {
			showMatch(p)
		}
	default:
	}
}
func rounded(hdc uintptr, r rect, fill, stroke uintptr, radius int) {
	b, _, _ := stock.Call(18)
	pen, _, _ := stock.Call(19)
	ob, _, _ := selectObject.Call(hdc, b)
	op, _, _ := selectObject.Call(hdc, pen)
	dcBrushColor.Call(hdc, fill)
	dcPenColor.Call(hdc, stroke)
	roundRect.Call(hdc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(px(radius)), uintptr(px(radius)))
	selectObject.Call(hdc, op)
	selectObject.Call(hdc, ob)
}
func rr(x, y, w, h int) rect {
	return rect{int32(px(x)), int32(px(y)), int32(px(x + w)), int32(px(y + h))}
}
func paint(h uintptr) {
	var ps paintInfo
	dc, _, _ := beginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer endPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	paintPages(dc)
}
func drawLine(dc uintptr, s string, r rect, f, c uintptr, flags uintptr) {
	selectObject.Call(dc, f)
	bkMode.Call(dc, 1)
	textColor.Call(dc, c)
	drawText.Call(dc, ptr(u16(s)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|0x800)
}
func drawList(d *drawItem) {
	fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), panelBrush)
	if uint64(d.ItemID) >= uint64(len(accountListRows)) {
		return
	}
	row := accountListRows[d.ItemID]
	if row.Kind == RowAccount {
		r := d.Rect
		r.L += int32(px(2))
		r.R -= int32(px(3))
		r.T += int32(px(4))
		if row.Expanded {
			r.B -= int32(px(1))
		} else {
			r.B -= int32(px(4))
		}
		fill, stroke := cardHeaderBg, border
		if d.ItemState&1 != 0 {
			fill, stroke = color(28, 48, 46), accent
		}
		isConnected := current != nil && current.Type == "chatgpt" && currentError == "" && canon(row.Group.Email) == canon(current.Email)
		if isConnected && d.ItemState&1 == 0 {
			stroke = green
		}
		rounded(d.Hdc, r, fill, stroke, 11)
		avatar := rect{r.L + int32(px(10)), r.T + int32(px(14)), r.L + int32(px(44)), r.T + int32(px(48))}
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
		rounded(d.Hdc, avatar, av, av, 34)
		drawLine(d.Hdc, row.Group.Initial, avatar, sectionFont, fg, 0x1|0x4|0x20)

		chev := "▸"
		chevCol := muted
		if row.Expanded {
			chev = "▾"
			chevCol = teal
		}
		chevRect := rect{r.R - int32(px(28)), r.T + int32(px(8)), r.R - int32(px(8)), r.T + int32(px(30))}
		drawLine(d.Hdc, chev, chevRect, sectionFont, chevCol, 0x1|0x4|0x20)

		nameRight := r.R - int32(px(30))
		if isConnected {
			badge := rect{r.R - int32(px(116)), r.T + int32(px(8)), r.R - int32(px(30)), r.T + int32(px(26))}
			rounded(d.Hdc, badge, color(20, 62, 50), green, 8)
			drawLine(d.Hdc, "● Conectada", badge, smallFont, green, 0x1|0x4|0x20)
			nameRight = r.R - int32(px(122))
		}
		q1 := rect{r.L + int32(px(54)), r.T + int32(px(6)), nameRight, r.T + int32(px(30))}
		drawLine(d.Hdc, row.Group.DisplayName, q1, sectionFont, fg, 0x20|0x8000)
		q2 := rect{r.L + int32(px(54)), r.T + int32(px(30)), r.R - int32(px(10)), r.T + int32(px(49))}
		drawLine(d.Hdc, row.Group.Email, q2, smallFont, muted, 0x20|0x8000)
		q3 := rect{r.L + int32(px(54)), r.T + int32(px(49)), r.R - int32(px(10)), r.T + int32(px(68))}
		drawLine(d.Hdc, workspaceCountLabel(len(row.Group.Workspaces))+" · "+accountPlanSummary(row.Group.Workspaces), q3, smallFont, teal, 0x20|0x8000)
		return
	}

	p := row.Profile
	r := d.Rect
	connX := int(float64(r.L)/scale) + 10
	topY := int(float64(r.T) / scale)
	botY := int(float64(r.B) / scale)
	midY := (topY + botY) / 2
	if row.IsLastChild {
		strokeLine(d.Hdc, connX, topY, connX, midY, border, 1)
	} else {
		strokeLine(d.Hdc, connX, topY, connX, botY, border, 1)
	}
	strokeLine(d.Hdc, connX, midY, connX+8, midY, border, 1)

	r.L += int32(px(20))
	r.R -= int32(px(3))
	r.T += int32(px(2))
	if row.IsLastChild {
		r.B -= int32(px(5))
	} else {
		r.B -= int32(px(2))
	}
	fill, stroke := field, border
	if d.ItemState&1 != 0 {
		fill = color(33, 66, 65)
		stroke = accent
	}
	rounded(d.Hdc, r, fill, stroke, 10)

	planCol := amber
	if isPersonalPlan(p.Plan) {
		planCol = teal
	} else if planKey(p.Plan) == "business" {
		planCol = purple
	}
	bar := rect{r.L + int32(px(6)), r.T + int32(px(9)), r.L + int32(px(10)), r.B - int32(px(9))}
	rounded(d.Hdc, bar, planCol, planCol, 4)

	q1 := rect{r.L + int32(px(16)), r.T + int32(px(6)), r.R - int32(px(8)), r.T + int32(px(28))}
	drawLine(d.Hdc, p.Workspace, q1, baseFont, fg, 0x20|0x8000)
	q2 := rect{r.L + int32(px(16)), r.T + int32(px(27)), r.R - int32(px(8)), r.T + int32(px(46))}
	drawLine(d.Hdc, planBadge(p.Plan), q2, smallFont, planCol, 0x20|0x8000)

	q3 := rect{r.L + int32(px(16)), r.T + int32(px(46)), r.R - int32(px(8)), r.T + int32(px(65))}
	if current != nil && current.Type == "chatgpt" && currentError == "" && canon(p.Email) == canon(current.Email) && planKey(p.Plan) != "" && planKey(p.Plan) == planKey(current.Plan) {
		label, _ := describeMatch(catalog, p, current)
		col := green
		if label != "Workspace identificado" {
			col = amber
		}
		drawLine(d.Hdc, label, q3, smallFont, col, 0x20|0x8000)
	} else if snap, _ := profileCardSnapshot(p); snap != nil {
		drawLine(d.Hdc, sourceCaption(*snap), q3, smallFont, muted, 0x20|0x8000)
	} else {
		drawLine(d.Hdc, "Sem leitura salva", q3, smallFont, muted, 0x20|0x8000)
	}
	if snap, _ := profileCardSnapshot(p); snap != nil && historyError == "" {
		q4 := rect{r.L + int32(px(16)), r.T + int32(px(64)), r.R - int32(px(8)), r.T + int32(px(84))}
		drawLine(d.Hdc, compactUsage(*snap, time.Now()), q4, smallFont, muted, 0x20|0x8000)
	}
	if d.ItemState&0x10 != 0 {
		q := r
		q.L += 3
		q.T += 3
		q.R -= 3
		q.B -= 3
		drawFocus.Call(d.Hdc, uintptr(unsafe.Pointer(&q)))
	}
}
func drawBuffered(d *drawItem, fn func(*drawItem)) {
	w := d.Rect.R - d.Rect.L
	h := d.Rect.B - d.Rect.T
	if w <= 0 || h <= 0 {
		fn(d)
		return
	}
	memDC, _, _ := createCompatibleDC.Call(d.Hdc)
	if memDC == 0 {
		fn(d)
		return
	}
	bmp, _, _ := createCompatibleBitmap.Call(d.Hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		deleteDC.Call(memDC)
		fn(d)
		return
	}
	oldBmp, _, _ := selectObject.Call(memDC, bmp)
	setViewportOrgEx.Call(memDC, uintptr(int32(-d.Rect.L)), uintptr(int32(-d.Rect.T)), 0)
	buf := *d
	buf.Hdc = memDC
	fn(&buf)
	setViewportOrgEx.Call(memDC, 0, 0, 0)
	bitBlt.Call(d.Hdc, uintptr(d.Rect.L), uintptr(d.Rect.T), uintptr(w), uintptr(h), memDC, 0, 0, 0x00CC0020)
	selectObject.Call(memDC, oldBmp)
	deleteObject.Call(bmp)
	deleteDC.Call(memDC)
}

func draw(d *drawItem) {
	if d.CtlID == ID_OVERVIEW_LIST {
		drawBuffered(d, drawOverviewRow)
		return
	}
	if drawNav(d) {
		return
	}
	if d.CtlID == ID_LIST {
		drawBuffered(d, drawList)
		return
	}
	if d.CtlID == ID_PLAN || d.CtlID == ID_HISTORY_SOURCE {
		labels := plans
		if d.CtlID == ID_HISTORY_SOURCE {
			labels = sourceLabels
		}
		fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), fieldBrush)
		if d.ItemID < uint32(len(labels)) {
			q := d.Rect
			q.L += int32(px(6))
			c := fg
			if d.ItemState&1 != 0 {
				fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), accentBrush)
			}
			drawLine(d.Hdc, labels[d.ItemID], q, smallFont, c, 0x4|0x20|0x8000)
		}
		return
	}
	fillRect.Call(d.Hdc, uintptr(unsafe.Pointer(&d.Rect)), panelBrush)
	c, b, stroke := fg, field, border
	if d.CtlID == ID_OVERVIEW_OPEN || d.CtlID == ID_SAVE || d.CtlID == ID_IMPORT || d.CtlID == ID_NEW || d.CtlID == ID_LOGIN || d.CtlID == ID_USAGE || d.CtlID == ID_REPORT_IMPORT {
		b, stroke = accent, accent
	}

	if d.ItemState&4 != 0 {
		b, stroke, c = color(32, 35, 48), border, muted
	} else if d.ItemState&1 != 0 {
		b, stroke = color(30, 89, 86), accent
	}
	r := d.Rect
	r.R--
	r.B--
	rounded(d.Hdc, r, b, stroke, 10)
	drawLine(d.Hdc, str(d.Hwnd), r, baseFont, c, 0x1|0x4|0x20|0x8000)
	if d.ItemState&0x10 != 0 {
		r.L += 4
		r.T += 4
		r.R -= 4
		r.B -= 4
		drawFocus.Call(d.Hdc, uintptr(unsafe.Pointer(&r)))
	}
}
func windowProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case WM_PAINT:
		paint(h)
		return 0
	case WM_SIZE:
		if hwnd != 0 {
			layout()
		}
		return 0
	case WM_GETMINMAXINFO:
		if l != 0 {
			p := (*minMax)(unsafe.Pointer(l))
			p.MinTrack = point{int32(px(1120)), int32(px(820))}
		}
		return 0
	case WM_COMMAND:
		if loading {
			return 0
		}
		id := int(w & 0xffff)
		event := int((w >> 16) & 0xffff)
		if id == ID_OVERVIEW_FILTER && event == 1 || id == ID_OVERVIEW_SEARCH && event == 0x300 {
			refreshOverviewRows()
			return 0
		}
		if id == ID_REFRESH_INTERVAL && event == 1 {
			updateMonitorInterval()
			return 0
		}
		if id == ID_OVERVIEW_LIST && event == 2 {
			openOverviewProfile()
			return 0
		}
		if id == ID_HISTORY_SOURCE && event == 1 {
			refreshHistoryView()
			return 0
		}
		if id == ID_SEARCH && event == 0x300 {
			rebuild(selected)
			return 0
		}
		if id == ID_LIST && event == 1 {
			i, _, _ := send.Call(controls["list"], LB_GETCURSEL, 0, 0)
			if i < uintptr(len(accountListRows)) && accountListRows[i].Kind == RowWorkspace {
				p := accountListRows[i].Profile
				if p.ID != selected {
					if confirmDiscard() {
						loadForm(p)
					} else {
						rebuild(selected)
					}
				}
			}
			return 0
		}
		if (id == ID_NAME || id == ID_EMAIL || id == ID_WORKSPACE) && event == 0x300 || id == ID_PLAN && event == 1 {
			note("Alterações não salvas. Salve para atualizar a verificação.")
			return 0
		}
		if event != 0 {
			return 0
		}
		switch id {
		case ID_NEW:
			if confirmDiscard() {
				editOrigin = selected
				clearForm()
				setPage(editPage)
				focus.Call(controls["name"])
			}
		case ID_NAV_OVERVIEW:
			navigate(overviewPage)
		case ID_OVERVIEW_OPEN:
			openOverviewProfile()
		case ID_OVERVIEW_TOGGLE:
			toggleAllOverviewAccounts()
		case ID_REPORT_CANCEL:
			cancelReportPreview()
		case ID_REPORT_IMAGE:
			startImageImport()
		case ID_TRAY_HIDE:
			hideToTray()
		case ID_NOTIFY:
			toggleNotify()
		case ID_TRAY_SHOW:
			restoreTray()
		case ID_TRAY_EXIT:
			restoreTray()
			post.Call(hwnd, WM_CLOSE, 0, 0)
		case ID_NAV_ACCOUNTS:
			navigate(accountsPage)
		case ID_NAV_HISTORY, ID_PROFILE_HISTORY:
			navigate(historyPage)
		case ID_NAV_SETTINGS:
			navigate(settingsPage)
		case ID_NAV_REPORTS:
			navigate(reportsPage)
			if p, ok := lookup(selected); ok && planKey(p.Plan) == "business" && str(controls["reportWorkspace"]) == "" {
				text(controls["reportWorkspace"], p.Workspace)
			}
		case ID_BIND_WORKSPACE:
			bindCurrentWorkspace()
		case ID_REPORT_IMPORT:
			importReport()
		case ID_EDIT_PROFILE:
			if p, ok := lookup(selected); ok {
				editOrigin = selected
				loadForm(p)
				setPage(editPage)
				focus.Call(controls["name"])
			}
		case ID_CANCEL_EDIT:
			navigate(accountsPage)
		case ID_DATA_FOLDER:
			openDataFolder()
		case ID_BACKUP:
			manualBackup()
		case ID_SAVE:
			saveForm()
		case ID_DELETE:
			deleteProfile()
		case ID_VERIFY:
			refreshAccount(false)
		case ID_IMPORT:
			if confirmDiscard() {
				refreshAccount(false, true)
			}
		case ID_USAGE:
			refreshAccount(true)
		case ID_LOGIN:
			startOfficialLogin()
		case ID_SWITCH:
			openSelectedInOfficial()
		case ID_CHECK:
			refreshAccount(false)
		case ID_EXPORT:
			exportSelectedHistory()
		case ID_CHAT, ID_DESKTOP, ID_WEB, ID_HELP:
			target := map[int]string{ID_CHAT: "chatgpt", ID_DESKTOP: "desktop", ID_WEB: "codex", ID_HELP: "help"}[id]
			if e := openOfficial(h, target); e != nil {
				mb(e.Error(), 0x30)
			} else if id != ID_HELP {
				note("Comando de abertura enviado (sem trocar o login). Confirme o e-mail e o workspace no aplicativo oficial.")
			}
		}
		return 0
	case 0x0113: // WM_TIMER
		if w == monitorTimerID {
			monitorTick()
			return 0
		}
	case WM_OCR_DONE:
		finishImageImport()
		return 0
	case WM_TRAY:
		handleTray(l)
		return 0
	case WM_DONE:
		finish()
		refreshOverview()
		monitorNotify()
		return 0
	case WM_LOGIN_DONE:
		finishOfficialLogin()
		return 0
	case WM_CTLCOLORSTATIC:
		c := fg
		for _, k := range []string{"sub", "version", "activeLabel", "activePlan", "activeUsage", "count", "formSub", "nameLabel", "emailLabel", "workspaceLabel", "planLabel", "footer", "pageSub", "navLabel", "navFoot", "navLocal", "reportWorkspaceLabel", "reportDateLabel", "reportRowsLabel", "reportExample", "overviewStatus"} {
			if controls[k] == l {
				c = muted
				break
			}
		}
		textColor.Call(w, c)
		for _, k := range []string{"version", "footer", "pageHeading", "pageSub"} {
			if controls[k] == l {
				bkColor.Call(w, bg)
				return bgBrush
			}
		}
		for _, k := range []string{"brand", "sub", "navLabel", "navFoot", "navLocal"} {
			if controls[k] == l {
				bkColor.Call(w, panel)
				return panelBrush
			}
		}
		bkColor.Call(w, panel)
		return panelBrush
	case WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX:
		textColor.Call(w, fg)
		if l == controls["list"] || l == controls["overviewList"] {
			bkColor.Call(w, panel)
			return panelBrush
		}
		bkColor.Call(w, field)
		return fieldBrush
	case WM_MEASUREITEM:
		if l != 0 {
			d := (*measureItem)(unsafe.Pointer(l))
			if d.CtlID == ID_LIST {
				if d.ItemID < uint32(len(accountListRows)) && accountListRows[d.ItemID].Kind == RowAccount {
					d.ItemHeight = uint32(px(74))
				} else {
					d.ItemHeight = uint32(px(94))
				}
				return 1
			}
			if d.CtlID == ID_OVERVIEW_LIST {
				if d.ItemID < uint32(len(overviewRows)) && overviewRows[d.ItemID].Kind == RowAccount {
					d.ItemHeight = uint32(px(78))
				} else {
					d.ItemHeight = uint32(px(100))
				}
				return 1
			}
			if d.CtlID == ID_PLAN || d.CtlID == ID_HISTORY_SOURCE {
				d.ItemHeight = uint32(px(27))
				return 1
			}
		}
	case WM_DRAWITEM:
		if l != 0 {
			draw((*drawItem)(unsafe.Pointer(l)))
			return 1
		}
	case WM_CLOSE:
		if previewBatch != nil && mb("Há uma prévia não confirmada. Fechar sem importar?", 0x24) != 6 {
			return 0
		}
		if busy && mb("Há uma consulta em andamento. Fechar pode descartar a leitura ainda não salva. Fechar mesmo assim?", 0x24) != 6 {
			return 0
		}
		if !confirmDiscard() {
			return 0
		}
		if signingIn && mb("A autenticação oficial ainda está aberta. Fechar apenas o Lonely Accounts?", 0x24) != 6 {
			return 0
		}
		destroy.Call(h)
		return 0
	case WM_DESTROY:
		removeTray()
		proc(user, "KillTimer").Call(hwnd, monitorTimerID)
		quit.Call(0)
		return 0
	}
	r, _, _ := defProc.Call(h, uintptr(m), w, l)
	return r
}
func main() {
	runtime.LockOSThread()
	_ = proc(user, "SetProcessDPIAware").Find()
	proc(user, "SetProcessDPIAware").Call()
	dpi := proc(user, "GetDpiForSystem")
	if dpi.Find() == nil {
		if v, _, _ := dpi.Call(); v >= 96 && v <= 288 {
			scale = float64(v) / 96
		}
	}
	var work rect
	ok, _, _ := proc(user, "SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	workW, workH := 0, 0
	if ok != 0 {
		workW, workH = int(work.R-work.L), int(work.B-work.T)
		scale = fitScale(scale, workW, workH)
	}
	lock, e := acquireInstance()
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	defer closeHandle.Call(lock)
	if e := backupLocalDataOnce(); e != nil {
		mb("Não foi possível criar a cópia de segurança dos dados locais. Os originais não foram alterados.\n"+e.Error(), 0x30)
	}
	catalog, e = loadCatalog()
	if e != nil {
		mb("O catálogo não pôde ser lido. Ele não será substituído.\n"+e.Error(), 0x10)
		return
	}
	history, e = loadHistory()
	if e != nil {
		historyError = e.Error()
		history = History{Schema: 1}
		mb("O histórico não pôde ser lido. Ele não será sobrescrito.\n"+historyError, 0x30)
	}
	inst, _, _ = module.Call(0)
	appIcon, _, _ = proc(user, "LoadImageW").Call(inst, 1, 1, 0, 0, 0x40)
	if appIcon == 0 {
		appIcon, _, _ = proc(user, "LoadIconW").Call(inst, 1)
	}
	bgBrush, _, _ = brush.Call(bg)
	panelBrush, _, _ = brush.Call(panel)
	fieldBrush, _, _ = brush.Call(field)
	accentBrush, _, _ = brush.Call(accent)
	borderBrush, _, _ = brush.Call(border)
	disabledBrush, _, _ = brush.Call(color(38, 42, 55))
	pressBrush, _, _ = brush.Call(color(74, 65, 145))
	baseFont = font(15, 400)
	titleFont = font(28, 700)
	sectionFont = font(17, 600)
	smallFont = font(13, 400)
	for _, v := range []uintptr{bgBrush, panelBrush, fieldBrush, accentBrush, borderBrush, disabledBrush, pressBrush, baseFont, titleFont, sectionFont, smallFont} {
		defer deleteObject.Call(v)
	}
	cursor, _, _ := loadCursor.Call(0, 32512)
	class := u16("LonelyAccountsNativeWindow")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(windowProc), Instance: inst, Icon: appIcon, IconSm: appIcon, Cursor: cursor, Background: bgBrush, ClassName: ptr(class)}
	r, _, _ := register.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		mb("Falha ao criar a janela.", 0x10)
		return
	}
	initialW, initialH := px(1280), px(850)
	x, y := uintptr(0x80000000), uintptr(0x80000000)
	if workW > 0 && workH > 0 {
		if initialW > workW-12 {
			initialW = workW - 12
		}
		if initialH > workH-12 {
			initialH = workH - 12
		}
		x = uintptr(int(work.L) + (workW-initialW)/2)
		y = uintptr(int(work.T) + (workH-initialH)/2)
	}
	hwnd, _, _ = create.Call(0, ptr(class), ptr(u16("Lonely Accounts · v"+version)), 0x02CF0000, x, y, uintptr(initialW), uintptr(initialH), 0, 0, inst, 0)
	if hwnd == 0 {
		mb("Falha ao abrir a janela.", 0x10)
		return
	}
	// Dark caption where the Windows version supports it.
	var dark int32 = 1
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	}
	initUI()
	loadMonitorPrefs()
	setPage(overviewPage)
	show.Call(hwnd, 5)
	update.Call(hwnd)
	refreshAccount(true)
	var m msg
	for {
		v, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		handled, _, _ := isDialog.Call(hwnd, uintptr(unsafe.Pointer(&m)))
		if handled == 0 {
			translate.Call(uintptr(unsafe.Pointer(&m)))
			dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}

// User-initiated OAuth only. The official client handles its own cache.
func startOfficialLogin() {
	if signingIn || busy {
		return
	}
	loginTarget = Profile{}
	targetDesc := ""
	targetEmail := ""
	chromeHint := ""
	if p, ok := lookup(selected); ok {
		loginTarget = p
		targetEmail = p.Email
		targetDesc = " para " + p.Email + " (" + p.Workspace + ")"
		if cp, found := matchChromeProfile(loadChromeProfiles(), p.Email); found {
			chromeHint = " no perfil Chrome \"" + cp.Name + "\""
		}
	}
	signingIn = true
	setEnabled("bindWorkspace", false)
	current = nil
	currentAt = time.Time{}
	currentError = ""
	text(controls["activeEmail"], "Autenticação em andamento")
	text(controls["activePlan"], "Conclua no navegador oficial")
	text(controls["activeUsage"], "Uso atual: não consultado")
	invalidate.Call(controls["list"], 0, 1)
	for _, k := range []string{"login", "refresh", "import", "usage", "switch", "check"} {
		setEnabled(k, false)
	}
	note("Login oficial do Codex aberto" + targetDesc + chromeHint + ". Selecione a conta e o workspace no navegador.")
	go func(em string) {
		if em != "" {
			focusChromeProfile(em)
		}
		loginResult <- officialLogin()
		post.Call(hwnd, WM_LOGIN_DONE, 0, 0)
	}(targetEmail)
}
func finishOfficialLogin() {
	select {
	case e := <-loginResult:
		signingIn = false
		setEnabled("login", true)
		setEnabled("switch", selected != "")
		setEnabled("check", selected != "")
		setEnabled("refresh", true)
		if e != nil {
			loginTarget = Profile{}
			mb(e.Error(), 0x30)
			refreshAccount(false)
		} else {
			refreshAccount(true)
		}
	default:
	}
}
func openSelectedInOfficial() {
	if busy || signingIn {
		return
	}
	_, ok := lookup(selected)
	if !ok {
		return
	}
	if draftDirty() {
		mb("Salve as alterações do perfil antes de continuar.", 0x30)
		return
	}
	if e := openOfficial(hwnd, "desktop"); e != nil {
		mb(e.Error(), 0x30)
		return
	}
	note("Cliente aberto. Use o seletor oficial se precisar mudar de conta ou workspace. A sessão do Desktop não foi verificada.")
	refreshHistoryView()
}
