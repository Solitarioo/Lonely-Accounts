# Build from the included source. Does not change security settings or run the app.
$ErrorActionPreference = 'Stop'
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw 'Instale o Go pelo site oficial https://go.dev/dl/ antes de compilar.'
}
$src = Join-Path $PSScriptRoot 'Codigo-fonte'
$out = Join-Path $PSScriptRoot 'LonelyAccounts-local.exe'
Push-Location $src
$oldOS = $env:GOOS
$oldArch = $env:GOARCH
$oldCGO = $env:CGO_ENABLED
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw 'Os testes falharam. Nenhum novo executavel foi compilado.' }
    & go build -trimpath -ldflags '-s -w -H=windowsgui' -o $out .
    if ($LASTEXITCODE -ne 0) { throw 'Falha na compilacao.' }
    Get-FileHash -Algorithm SHA256 -LiteralPath $out
    Write-Host "Compilado: $out. Este arquivo nao esta assinado."
} finally {
    $env:GOOS = $oldOS
    $env:GOARCH = $oldArch
    $env:CGO_ENABLED = $oldCGO
    Pop-Location
}
