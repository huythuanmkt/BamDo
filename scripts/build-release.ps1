$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$version = "2.0.0"
$outDir = Join-Path $root "dist\release"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

$env:CGO_ENABLED = "0"
& go build -trimpath -ldflags="-H=windowsgui -s -w" -o dist\BamDo.exe ./cmd/deckhop
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$zipPath = Join-Path $outDir "BamDo-v$version-windows-amd64-portable.zip"
if (Test-Path $zipPath) { Remove-Item -Force $zipPath }
Compress-Archive -Path (Join-Path $root "dist\BamDo.exe"), (Join-Path $root "README.md") -DestinationPath $zipPath
Write-Host "Built portable release: $zipPath"

$iscc = Get-Command iscc.exe -ErrorAction SilentlyContinue
if ($iscc) {
  & $iscc.Source (Join-Path $root "scripts\installer.iss")
  Write-Host "Built Inno Setup installer in $outDir"
} else {
  Write-Host "Inno Setup (iscc.exe) not installed — scripts\installer.iss is ready whenever Inno Setup is available."
}
