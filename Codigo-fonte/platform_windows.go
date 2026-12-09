//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var crypt = syscall.NewLazyDLL("crypt32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var protect = crypt.NewProc("CryptProtectData")
var unprotect = crypt.NewProc("CryptUnprotectData")
var localFree = kernel.NewProc("LocalFree")
var moveFile = kernel.NewProc("MoveFileExW")
var mutex = kernel.NewProc("CreateMutexW")
var closeHandle = kernel.NewProc("CloseHandle")
var shellExecute = shell.NewProc("ShellExecuteW")

type blob struct {
	Size uint32
	Data *byte
}

func u16(s string) *uint16  { p, _ := syscall.UTF16PtrFromString(s); return p }
func ptr(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }
func dpapi(b []byte, encrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("Dados vazios.")
	}
	in := blob{uint32(len(b)), &b[0]}
	var out blob
	f := protect
	if !encrypt {
		f = unprotect
	}
	ok, _, _ := f.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(b)
	if ok == 0 {
		return nil, errors.New("O Windows não conseguiu proteger ou ler o catálogo DPAPI.")
	}
	defer localFree.Call(uintptr(unsafe.Pointer(out.Data)))
	if out.Size == 0 || out.Size > 16<<20 {
		return nil, errors.New("Tamanho do catálogo inválido.")
	}
	return append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...), nil
}
func dataPath() (string, error) {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" || !filepath.IsAbs(root) {
		return "", errors.New("LOCALAPPDATA não encontrado.")
	}
	return filepath.Join(root, "LonelyAccounts", "profiles.dpapi"), nil
}
func loadCatalog() (Catalog, error) {
	p, e := dataPath()
	if e != nil {
		return Catalog{}, e
	}
	f, e := os.Open(p)
	if os.IsNotExist(e) {
		return Catalog{Schema: 1, Profiles: []Profile{}}, nil
	}
	if e != nil {
		return Catalog{}, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if e != nil || len(b) > 16<<20 {
		return Catalog{}, errors.New("Catálogo indisponível ou muito grande.")
	}
	b, e = dpapi(b, false)
	if e != nil {
		return Catalog{}, e
	}
	return decodeCatalog(b)
}
func saveCatalog(c Catalog) error {
	path, e := dataPath()
	if e != nil {
		return e
	}
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	b, e = dpapi(b, true)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), "profiles-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	ok, _, err := moveFile.Call(ptr(u16(f.Name())), ptr(u16(path)), 9)
	if ok == 0 {
		return fmt.Errorf("Não foi possível salvar com segurança: %v", err)
	}
	return nil
}
func acquireInstance() (uintptr, error) {
	h, _, e := mutex.Call(0, 0, ptr(u16("Local\\LonelyAccountsCatalogV1")))
	if h == 0 {
		return 0, errors.New("Não foi possível iniciar o aplicativo.")
	}
	if e == syscall.Errno(183) {
		closeHandle.Call(h)
		return 0, errors.New("O Lonely Accounts já está aberto nesta sessão do Windows.")
	}
	return h, nil
}
func openOfficial(hwnd uintptr, target string) error {
	// Only constant destinations chosen by the application, never user input.
	var r uintptr
	switch target {
	case "chatgpt":
		r, _, _ = shellExecute.Call(hwnd, ptr(u16("open")), ptr(u16("https://chatgpt.com/")), 0, 0, 1)
	case "codex":
		r, _, _ = shellExecute.Call(hwnd, ptr(u16("open")), ptr(u16("https://chatgpt.com/codex")), 0, 0, 1)
	case "help":
		r, _, _ = shellExecute.Call(hwnd, ptr(u16("open")), ptr(u16("https://help.openai.com/pt-br/articles/20001068-using-multiple-chatgpt-accounts-on-web-and-mobile")), 0, 0, 1)
	case "desktop":
		r, _, _ = shellExecute.Call(hwnd, ptr(u16("open")), ptr(u16(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"))), ptr(u16("shell:AppsFolder\\OpenAI.Codex_2p2nqsd0c76g0!App")), 0, 1)
	}
	if r <= 32 {
		return errors.New("Não foi possível abrir o destino oficial. Abra o Codex pelo menu Iniciar ou o ChatGPT pelo navegador.")
	}
	return nil
}
func locateCodex() (string, error) {
	running := runningPackagedCodex()
	if len(running) > 1 {
		return "", errors.New("Há mais de uma instalação ativa do Codex. Feche as versões duplicadas e confira novamente.")
	}
	if len(running) == 1 {
		return running[0], nil
	}
	// Recognized official installation layouts, followed by an absolute PATH executable.
	app := os.Getenv("APPDATA")
	candidates := []string{}
	if filepath.IsAbs(app) {
		for _, base := range []string{filepath.Join(app, "npm", "node_modules", "@openai", "codex", "node_modules", "@openai", "codex-win32-x64"), filepath.Join(app, "npm", "node_modules", "@openai", "codex")} {
			for _, sub := range []string{"bin", "codex"} {
				candidates = append(candidates, filepath.Join(base, "vendor", "x86_64-pc-windows-msvc", sub, "codex.exe"))
			}
		}
	}
	program := os.Getenv("ProgramFiles")
	if filepath.IsAbs(program) {
		if matches, e := filepath.Glob(filepath.Join(program, "WindowsApps", "OpenAI.Codex_*", "app", "resources", "codex.exe")); e == nil {
			for i := len(matches) - 1; i >= 0; i-- {
				candidates = append(candidates, matches[i])
			}
		}
	}
	if p, e := exec.LookPath("codex.exe"); e == nil && filepath.IsAbs(p) && strings.EqualFold(filepath.Base(p), "codex.exe") {
		candidates = append(candidates, p)
	}
	for _, p := range candidates {
		if s, e := os.Stat(p); e == nil && !s.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("Codex CLI não encontrado. Instale o CLI oficial ou disponibilize codex.exe no PATH. O catálogo e o seletor oficial continuam disponíveis.")
}
func queryCLIStatus(withUsage bool) (*Account, *UsageSnapshot, error, error) {
	exe, e := locateCodex()
	if e != nil {
		return nil, nil, nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "app-server", "--listen", "stdio://")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	// Respect the configured Codex environment, without overriding CODEX_HOME or policy.
	// Do not run from an arbitrary project or from the extracted app folder.
	if dir, e := os.UserHomeDir(); e == nil {
		cmd.Dir = dir
	}
	cmd.Stderr = io.Discard
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, nil, nil, errors.New("Não foi possível abrir a consulta.")
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, nil, nil, errors.New("Não foi possível ler a consulta.")
	}
	if e = cmd.Start(); e != nil {
		return nil, nil, nil, errors.New("Não foi possível iniciar o Codex CLI oficial.")
	}
	a, usage, usageErr, e := readCurrentSnapshot(in, out, withUsage)
	in.Close()
	out.Close()
	// Allow the official child to exit; the bounded context terminates only that child if needed.
	_ = cmd.Wait()
	if ctx.Err() != nil {
		return nil, nil, nil, errors.New("A consulta expirou. Abra o Codex e tente novamente.")
	}
	return a, usage, usageErr, e
}

// Only backs up this application's existing encrypted metadata catalog.
// Back up only this application's protected data. Never replace an existing backup.
func backupLocalDataOnce() error { return backupLocalDataAt("pre-v" + version) }
func backupLocalDataAt(suffix string) error {
	p, e := dataPath()
	if e != nil {
		return e
	}
	h, e := historyPath()
	if e != nil {
		return e
	}
	for _, path := range []string{p, h} {
		if e := backupProtectedFile(path, suffix); e != nil {
			return e
		}
	}
	return nil
}
func backupProtectedFile(path, suffix string) error {
	f, e := os.Open(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	defer f.Close()
	target := path + "." + suffix + ".bak"
	if _, e := os.Stat(target); e == nil {
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if e != nil {
		return e
	}
	if len(b) > 16<<20 {
		return errors.New("Arquivo muito grande para backup.")
	}
	out, e := os.CreateTemp(filepath.Dir(path), "backup-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(out.Name())
	if _, e = out.Write(b); e != nil {
		out.Close()
		return e
	}
	if e = out.Sync(); e != nil {
		out.Close()
		return e
	}
	if e = out.Close(); e != nil {
		return e
	}
	ok, _, e := moveFile.Call(ptr(u16(out.Name())), ptr(u16(target)), 8)
	if ok == 0 {
		return fmt.Errorf("Não foi possível criar o backup: %v", e)
	}
	return nil
}

// Use only the official, interactive login command. No token access, storage
// migration, automatic logout, or per-profile authentication state changes.
func officialLogin() error {
	exe, e := locateCodex()
	if e != nil {
		return e
	}
	cmd := exec.Command(exe, "login")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010}
	if dir, e := os.UserHomeDir(); e == nil {
		cmd.Dir = dir
	}
	if e = cmd.Run(); e != nil {
		return errors.New("O login oficial não foi concluído. Confira a janela do Codex ou tente pelo aplicativo oficial.")
	}
	return nil
}

func historyPath() (string, error) {
	p, e := dataPath()
	if e != nil {
		return "", e
	}
	return filepath.Join(filepath.Dir(p), "usage-history.dpapi"), nil
}
func loadHistory() (History, error) {
	p, e := historyPath()
	if e != nil {
		return History{}, e
	}
	f, e := os.Open(p)
	if os.IsNotExist(e) {
		return History{Schema: 1}, nil
	}
	if e != nil {
		return History{}, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if e != nil || len(b) > 16<<20 {
		return History{}, errors.New("Histórico indisponível ou muito grande.")
	}
	b, e = dpapi(b, false)
	if e != nil {
		return History{}, e
	}
	return decodeHistory(b)
}
func saveHistory(h History) error {
	p, e := historyPath()
	if e != nil {
		return e
	}
	b, e := json.Marshal(h)
	if e != nil {
		return e
	}
	b, e = dpapi(b, true)
	if e != nil {
		return e
	}
	if len(b) > 16<<20 {
		return errors.New("Histórico muito grande; original preservado.")
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), "history-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	ok, _, e := moveFile.Call(ptr(u16(f.Name())), ptr(u16(p)), 9)
	if ok == 0 {
		return fmt.Errorf("Não foi possível salvar histórico: %v", e)
	}
	return nil
}
