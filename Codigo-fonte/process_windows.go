//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Read only executable paths from the OS. No process memory or credentials are read.
type processEntry struct {
	Size, Usage, ProcessID      uint32
	HeapID                      uintptr
	ModuleID, Threads, ParentID uint32
	Priority                    int32
	Flags                       uint32
	Name                        [260]uint16
}

func runningPackagedCodex() []string {
	root := os.Getenv("ProgramFiles")
	if !filepath.IsAbs(root) {
		return nil
	}
	root = filepath.Join(root, "WindowsApps")
	snapshot := kernel.NewProc("CreateToolhelp32Snapshot")
	first := kernel.NewProc("Process32FirstW")
	next := kernel.NewProc("Process32NextW")
	open := kernel.NewProc("OpenProcess")
	image := kernel.NewProc("QueryFullProcessImageNameW")
	snap, _, _ := snapshot.Call(2, 0)
	if snap == 0 || snap == ^uintptr(0) {
		return nil
	}
	defer closeHandle.Call(snap)
	e := processEntry{Size: uint32(unsafe.Sizeof(processEntry{}))}
	ok, _, _ := first.Call(snap, uintptr(unsafe.Pointer(&e)))
	seen := map[string]bool{}
	var result []string
	for ok != 0 {
		name := strings.ToLower(syscall.UTF16ToString(e.Name[:]))
		if name == "codex.exe" || name == "chatgpt.exe" {
			h, _, _ := open.Call(0x1000, 0, uintptr(e.ProcessID))
			if h != 0 {
				buf := make([]uint16, 32768)
				n := uint32(len(buf))
				r, _, _ := image.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
				closeHandle.Call(h)
				if r != 0 && n < uint32(len(buf)) {
					path := syscall.UTF16ToString(buf[:n])
					rel, err := filepath.Rel(root, path)
					if err == nil {
						parts := strings.Split(rel, string(filepath.Separator))
						if len(parts) >= 3 && strings.HasPrefix(strings.ToLower(parts[0]), "openai.codex_") && strings.EqualFold(parts[1], "app") {
							candidate := filepath.Join(root, parts[0], "app", "resources", "codex.exe")
							if f, err := os.Stat(candidate); err == nil && !f.IsDir() {
								k := strings.ToLower(candidate)
								if !seen[k] {
									seen[k] = true
									result = append(result, candidate)
								}
							}
						}
					}
				}
			}
		}
		ok, _, _ = next.Call(snap, uintptr(unsafe.Pointer(&e)))
	}
	return result
}
