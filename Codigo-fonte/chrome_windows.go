//go:build windows

package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func locateChrome() string {
	candidates := []string{}
	if pf := os.Getenv("ProgramFiles"); filepath.IsAbs(pf) {
		candidates = append(candidates, filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"))
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); filepath.IsAbs(pf86) {
		candidates = append(candidates, filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"))
	}
	if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
		candidates = append(candidates, filepath.Join(local, "Google", "Chrome", "Application", "chrome.exe"))
	}
	for _, p := range candidates {
		if s, err := os.Stat(p); err == nil && !s.IsDir() {
			return p
		}
	}
	return ""
}

func loadChromeProfiles() []ChromeProfile {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" || !filepath.IsAbs(local) {
		return nil
	}
	f, err := os.Open(filepath.Join(local, "Google", "Chrome", "User Data", "Local State"))
	if err != nil {
		return nil
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 4<<20))
	if err != nil {
		return nil
	}
	return parseChromeProfiles(b)
}

func focusChromeProfile(email string) (ChromeProfile, bool) {
	chromeExe := locateChrome()
	if chromeExe == "" {
		return ChromeProfile{}, false
	}
	prof, ok := matchChromeProfile(loadChromeProfiles(), email)
	if !ok {
		return ChromeProfile{}, false
	}
	cmd := exec.Command(chromeExe, "--profile-directory="+prof.Dir)
	if err := cmd.Start(); err != nil {
		return ChromeProfile{}, false
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	time.Sleep(700 * time.Millisecond)
	return prof, true
}
