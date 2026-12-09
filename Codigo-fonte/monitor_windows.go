//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const monitorTimerID = uintptr(22)

var prefs MonitorPrefs
var prefsError bool
var trayHidden, trayAdded bool
var lastMonitorReading *UsageSnapshot
var alerted = map[string]bool{}
var notifyIcon = proc(syscall.NewLazyDLL("shell32.dll"), "Shell_NotifyIconW")

type notifyData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

func initMonitorControls() {
	add("monitorInterval", "COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|0x0003, ID_REFRESH_INTERVAL, baseFont)
	for _, n := range monitorIntervals {
		label := fmt.Sprintf("Atualizar CLI a cada %d min", n)
		if n == 0 {
			label = "Atualização automática: desligada"
		}
		send.Call(controls["monitorInterval"], CB_ADDSTRING, 0, ptr(u16(label)))
	}
	send.Call(controls["monitorInterval"], CB_SETCURSEL, 0, 0)
	button("monitorNotify", "Alertas: desligados", ID_NOTIFY)
}
func monitorPath() (string, error) {
	p, e := dataPath()
	return filepath.Join(filepath.Dir(p), "monitor-settings.json"), e
}
func loadMonitorPrefs() {
	p, e := monitorPath()
	if e != nil {
		prefsError = true
		return
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return
	}
	if e == nil && len(b) <= 4096 {
		prefs, e = decodeMonitor(b)
	}
	if e != nil || len(b) > 4096 {
		prefs = MonitorPrefs{}
		prefsError = true
		mb("Preferências de monitoramento indisponíveis. Atualização automática desativada; arquivo preservado.", 0x30)
		return
	}
	for i, n := range monitorIntervals {
		if prefs.Minutes == n {
			send.Call(controls["monitorInterval"], CB_SETCURSEL, uintptr(i), 0)
		}
	}
	updateNotifyLabel()
	applyMonitorTimer()
}
func saveMonitorPrefs(next MonitorPrefs) error {
	if prefsError {
		return fmt.Errorf("Arquivo de preferências não legível; preserve-o e revise a pasta de dados.")
	}
	p, e := monitorPath()
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), "monitor-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(next)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	ok, _, err := moveFile.Call(ptr(u16(f.Name())), ptr(u16(p)), 9)
	if ok == 0 {
		return err
	}
	return nil
}
func applyMonitorTimer() {
	proc(user, "KillTimer").Call(hwnd, monitorTimerID)
	if prefs.Minutes > 0 {
		r, _, _ := proc(user, "SetTimer").Call(hwnd, monitorTimerID, uintptr(prefs.Minutes*60*1000), 0)
		if r == 0 {
			mb("Não foi possível iniciar o temporizador. Use Atualizar uso manualmente.", 0x30)
		}
	}
}
func updateMonitorInterval() {
	i, _, _ := send.Call(controls["monitorInterval"], CB_GETCURSEL, 0, 0)
	if i >= uintptr(len(monitorIntervals)) {
		return
	}
	next := prefs
	next.Minutes = monitorIntervals[i]
	if next == prefs {
		return
	}
	if e := saveMonitorPrefs(next); e != nil {
		mb(e.Error(), 0x30)
		for j, n := range monitorIntervals {
			if n == prefs.Minutes {
				send.Call(controls["monitorInterval"], CB_SETCURSEL, uintptr(j), 0)
			}
		}
		return
	}
	prefs = next
	applyMonitorTimer()
}
func updateNotifyLabel() {
	s := "Alertas: desligados"
	if prefs.Notify {
		s = "Alertas: ligados (90%)"
	}
	text(controls["monitorNotify"], s)
}
func toggleNotify() {
	next := prefs
	next.Notify = !prefs.Notify
	if e := saveMonitorPrefs(next); e != nil {
		mb(e.Error(), 0x30)
		return
	}
	prefs = next
	updateNotifyLabel()
	if !prefs.Notify && !trayHidden {
		removeTray()
	}
}
func monitorTick() {
	if busy || signingIn || activePage == editPage || previewBatch != nil || current == nil || currentError != "" || historyError != "" {
		return
	}
	refreshAccount(true)
}
func trayData() notifyData {
	d := notifyData{Hwnd: hwnd, ID: 1, Icon: appIcon, Callback: WM_TRAY}
	d.Size = uint32(unsafe.Sizeof(d))
	copy(d.Tip[:], syscall.StringToUTF16("Lonely Accounts · monitoramento local"))
	return d
}
func ensureTray() bool {
	if trayAdded {
		return true
	}
	d := trayData()
	d.Flags = 1 | 2 | 4
	v, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&d)))
	trayAdded = v != 0
	return trayAdded
}
func removeTray() {
	if !trayAdded {
		return
	}
	d := trayData()
	notifyIcon.Call(2, uintptr(unsafe.Pointer(&d)))
	trayAdded = false
}
func hideToTray() {
	if !ensureTray() {
		mb("A bandeja do Windows não está disponível.", 0x30)
		return
	}
	trayHidden = true
	show.Call(hwnd, 0)
}
func restoreTray() {
	trayHidden = false
	show.Call(hwnd, 9)
	proc(user, "SetForegroundWindow").Call(hwnd)
	if !prefs.Notify {
		removeTray()
	}
	refreshOverview()
}
func handleTray(l uintptr) {
	switch uint32(l & 0xffff) {
	case 0x203, 0x202, 0x405:
		restoreTray()
	case 0x205:
		menu, _, _ := proc(user, "CreatePopupMenu").Call()
		if menu == 0 {
			return
		}
		defer proc(user, "DestroyMenu").Call(menu)
		appendMenu := proc(user, "AppendMenuW")
		appendMenu.Call(menu, 0, ID_TRAY_SHOW, ptr(u16("Abrir Lonely Accounts")))
		appendMenu.Call(menu, 0, ID_TRAY_EXIT, ptr(u16("Encerrar aplicativo")))
		var pt point
		proc(user, "GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
		proc(user, "SetForegroundWindow").Call(hwnd)
		id, _, _ := proc(user, "TrackPopupMenu").Call(menu, 0x100|2, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
		if id == ID_TRAY_SHOW {
			restoreTray()
		} else if id == ID_TRAY_EXIT {
			restoreTray()
			post.Call(hwnd, WM_CLOSE, 0, 0)
		}
		post.Call(hwnd, 0, 0, 0)
	}
}
func monitorNotify() {
	s := lastMonitorReading
	lastMonitorReading = nil
	if !prefs.Notify || s == nil {
		return
	}
	keys := alertKeys(*s, time.Now())
	var newKeys []string
	for _, k := range keys {
		if !alerted[k] {
			newKeys = append(newKeys, k)
		}
	}
	if len(newKeys) == 0 || !ensureTray() {
		return
	}
	d := trayData()
	d.Flags = 0x10
	d.InfoFlags = 1
	copy(d.Title[:], syscall.StringToUTF16("Lonely Accounts · uso elevado"))
	copy(d.Info[:], syscall.StringToUTF16("Uma cota do contexto atual do CLI atingiu 90% de utilização. Confira o painel oficial e planeje o uso restante."))
	v, _, _ := notifyIcon.Call(1, uintptr(unsafe.Pointer(&d)))
	if v != 0 {
		for _, k := range newKeys {
			alerted[k] = true
		}
	}
}
