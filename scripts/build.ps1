param(
    [string]$OutDir = "dist"
)

$ErrorActionPreference = "Stop"

$goExe = "go"
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    if (Test-Path "C:\Program Files\Go\bin\go.exe") {
        $goExe = "C:\Program Files\Go\bin\go.exe"
    } else {
        throw "Go toolchain not found. Install Go first (winget install GoLang.Go)."
    }
}

Write-Host "==> Generating Windows manifest resource..."
& $goExe generate ./cmd/deckhop
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> Running Go tests..."
& $goExe test ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> Running Node.js UI tests..."
node --test internal/server/web/deck.test.mjs cmd/deckhop/studio/studio.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$outPath = Join-Path $OutDir "BamDo.exe"

Write-Host "==> Building $outPath..."
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
& $goExe build -trimpath -ldflags="-H=windowsgui -s -w" -o $outPath ./cmd/deckhop
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$sizeMB = [Math]::Round((Get-Item $outPath).Length / 1MB, 2)
Write-Host "==> Built $outPath ($sizeMB MB)"
