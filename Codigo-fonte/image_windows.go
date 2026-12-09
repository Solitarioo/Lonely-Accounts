//go:build windows

package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// Windows native OCR, opt-in on one user-selected local file. No external OCR
// service, browsing, clipboard surveillance, credential access, or network.
const windowsOCR = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null = [Windows.Storage.StorageFile,Windows.Storage,ContentType=WindowsRuntime]
$null = [Windows.Storage.FileAccessMode,Windows.Storage,ContentType=WindowsRuntime]
$null = [Windows.Storage.Streams.IRandomAccessStream,Windows.Storage.Streams,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.BitmapDecoder,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.SoftwareBitmap,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.BitmapPixelFormat,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.BitmapAlphaMode,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
$null = [Windows.Media.Ocr.OcrEngine,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Media.Ocr.OcrResult,Windows.Foundation,ContentType=WindowsRuntime]
$null = [Windows.Globalization.Language,Windows.Globalization,ContentType=WindowsRuntime]
$method = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethodDefinition -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1 } | Select-Object -First 1
function Await($operation, [Type]$type) {
  $task = $method.MakeGenericMethod($type).Invoke($null, @($operation))
  $task.GetAwaiter().GetResult()
}
$engine = [Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage([Windows.Globalization.Language]::new('pt-BR'))
if ($null -eq $engine) { $engine = [Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages() }
if ($null -eq $engine) { throw 'OCR language unavailable' }
$file = Await ([Windows.Storage.StorageFile]::GetFileFromPathAsync($env:LONELY_REPORT_IMAGE)) ([Windows.Storage.StorageFile])
$stream = Await ($file.OpenAsync([Windows.Storage.FileAccessMode]::Read)) ([Windows.Storage.Streams.IRandomAccessStream])
try {
  $decoder = Await ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($stream)) ([Windows.Graphics.Imaging.BitmapDecoder])
  if ($decoder.PixelWidth -gt [Windows.Media.Ocr.OcrEngine]::MaxImageDimension -or $decoder.PixelHeight -gt [Windows.Media.Ocr.OcrEngine]::MaxImageDimension) { throw 'Image too large' }
  $bitmap = Await ($decoder.GetSoftwareBitmapAsync([Windows.Graphics.Imaging.BitmapPixelFormat]::Bgra8,[Windows.Graphics.Imaging.BitmapAlphaMode]::Ignore)) ([Windows.Graphics.Imaging.SoftwareBitmap])
  try {
    $result = Await ($engine.RecognizeAsync($bitmap)) ([Windows.Media.Ocr.OcrResult])
    $words = @($result.Lines | ForEach-Object { $_.Words } | ForEach-Object { $r=$_.BoundingRect; [pscustomobject]@{text=$_.Text;X=$r.X;Y=$r.Y;W=$r.Width;H=$r.Height} })
    ConvertTo-Json -InputObject $words -Compress -Depth 4
  } finally { $bitmap.Dispose() }
} finally { $stream.Dispose() }
`

type imageResult struct {
	Draft      string
	Structured bool
	Err        error
}

var imageResults = make(chan imageResult, 1)
var imageBusy bool

func chooseReportImage() (string, error) {
	buf := make([]uint16, 32768)
	filter := utf16.Encode([]rune("Imagens PNG ou JPEG\x00*.png;*.jpg;*.jpeg\x00\x00"))
	title := u16("Escolha o print local do painel administrativo")
	of := openFileName{Size: uint32(unsafe.Sizeof(openFileName{})), Owner: hwnd, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), Title: ptr(title), Flags: 0x80000 | 0x1000 | 0x800 | 0x8}
	dll := syscall.NewLazyDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&of)))
	runtime.KeepAlive(buf)
	runtime.KeepAlive(filter)
	runtime.KeepAlive(title)
	if ok == 0 {
		n, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if n != 0 {
			return "", errors.New("Não foi possível abrir o seletor de imagem.")
		}
		return "", nil
	}
	return syscall.UTF16ToString(buf), nil
}
func readImageDraft(path string) imageResult {
	errResult := func(s string) imageResult { return imageResult{Err: errors.New(s)} }
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		return errResult("Selecione um PNG ou JPEG.")
	}
	f, e := os.Open(path)
	if e != nil {
		return errResult("Imagem indisponível.")
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 25<<20 {
		f.Close()
		return errResult("Selecione uma imagem local de até 25 MB.")
	}
	cfg, kind, e := image.DecodeConfig(f)
	f.Close()
	if e != nil || (kind != "png" && kind != "jpeg") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 {
		return errResult("Imagem inválida ou muito grande. Use um print PNG/JPEG de até 4096 pixels por lado.")
	}
	// Pass the selected path as data, never interpolate it into PowerShell.
	encoded := utf16.Encode([]rune(windowsOCR))
	bytes := make([]byte, len(encoded)*2)
	for i, v := range encoded {
		binary.LittleEndian.PutUint16(bytes[2*i:], v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	root := os.Getenv("SystemRoot")
	if root == "" {
		return errResult("Pasta do Windows indisponível.")
	}
	exe := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(bytes))
	cmd.Env = append(os.Environ(), "LONELY_REPORT_IMAGE="+path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, e := cmd.Output()
	if e != nil {
		return errResult("O OCR do Windows não conseguiu ler a imagem. Confira o recurso de idioma/OCR português ou cole o relatório em texto.")
	}
	if len(out) > 2<<20 {
		return errResult("Resultado de OCR muito grande.")
	}
	var words []OCRWord
	if e = json.Unmarshal(out, &words); e != nil {
		return errResult("Resultado de OCR não reconhecido.")
	}
	draft, structured := imageDraft(words)
	if strings.TrimSpace(draft) == "" {
		return errResult("Nenhum texto identificado na imagem.")
	}
	if len([]rune(draft)) > 24000 {
		return errResult("Texto extraído muito longo; use uma imagem menor.")
	}
	return imageResult{Draft: draft, Structured: structured}
}
func startImageImport() {
	if imageBusy || previewBatch != nil {
		return
	}
	if raw, _ := reportText(); strings.TrimSpace(raw) != "" && mb("Substituir o texto atual pelo rascunho da imagem?", 0x24) != 6 {
		return
	}
	path, e := chooseReportImage()
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	if path == "" {
		return
	}
	imageBusy = true
	setEnabled("reportImage", false)
	setEnabled("reportImport", false)
	send.Call(controls["reportRows"], 0xCF, 1, 0)
	text(controls["reportNote"], "Lendo imagem localmente com OCR do Windows…")
	go func() { imageResults <- readImageDraft(path); post.Call(hwnd, WM_OCR_DONE, 0, 0) }()
}
func finishImageImport() {
	select {
	case r := <-imageResults:
		imageBusy = false
		send.Call(controls["reportRows"], 0xCF, 0, 0)
		setEnabled("reportImage", true)
		setEnabled("reportImport", true)
		if r.Err != nil {
			text(controls["reportNote"], r.Err.Error())
			return
		}
		text(controls["reportRows"], r.Draft)
		note := "OCR: confira e-mails e percentuais com a imagem original; corrija o rascunho e revise antes de importar."
		if !r.Structured {
			note = "OCR retornou texto sem linhas confiáveis. Organize em e-mail;5h;semanal antes de revisar."
		}
		text(controls["reportNote"], note)
	default:
	}
}
