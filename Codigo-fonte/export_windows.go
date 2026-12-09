//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type openFileName struct {
	Size                                             uint32
	Owner, Instance, Filter, CustomFilter            uintptr
	MaxCustomFilter, FilterIndex                     uint32
	File                                             uintptr
	MaxFile                                          uint32
	FileTitle                                        uintptr
	MaxFileTitle                                     uint32
	InitialDir, Title                                uintptr
	Flags                                            uint32
	FileOffset, FileExtension                        uint16
	DefaultExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                               uint32
}

func exportHistoryCSV(hwnd uintptr, records []UsageSnapshot) error {
	// Windows native Save As; explicit destination and overwrite confirmation.
	buf := make([]uint16, 32768)
	copy(buf, syscall.StringToUTF16("lonely-accounts-historico.csv"))
	filters := []uint16{'C', 'S', 'V', 0, '*', '.', 'c', 's', 'v', 0, 0}
	title, ext := u16("Exportar histórico local"), u16("csv")
	of := openFileName{Size: uint32(unsafe.Sizeof(openFileName{})), Owner: hwnd, Filter: uintptr(unsafe.Pointer(&filters[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), Title: ptr(title), Flags: 0x80000 | 0x800 | 0x2 | 0x8, DefaultExt: ptr(ext)}
	dll := syscall.NewLazyDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&of)))
	runtime.KeepAlive(filters)
	runtime.KeepAlive(title)
	runtime.KeepAlive(ext)
	runtime.KeepAlive(buf)
	if ok == 0 {
		n, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if n != 0 {
			return errors.New("Não foi possível abrir a janela de exportação.")
		}
		return nil
	}
	path := syscall.UTF16ToString(buf)
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		return errors.New("Escolha um arquivo com a extensão .csv.")
	}
	f, e := os.CreateTemp(filepath.Dir(path), "lonely-export-*.tmp")
	if e != nil {
		return errors.New("Não foi possível criar o CSV.")
	}
	defer os.Remove(f.Name())
	_, e = f.Write([]byte{0xef, 0xbb, 0xbf})
	if e == nil {
		e = writeHistoryCSV(f, records)
	}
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
	ok, _, moveErr := moveFile.Call(ptr(u16(f.Name())), ptr(u16(path)), 9)
	if ok == 0 {
		return fmt.Errorf("CSV não substituído: %v", moveErr)
	}
	return nil
}
