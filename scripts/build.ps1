# SK Thunder build script (Windows PowerShell) — ek command, koi manual step nahi.
# Usage: scripts\build.ps1            (default Release)
#        scripts\build.ps1 -Config Debug
# Output: dist\SK-Thunder.exe aur dist\SK-Thunder-Demo.exe
param([ValidateSet("Debug","Release")][string]$Config = "Release")
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot -Parent)
Write-Host "SK Thunder $Config build shuru..."
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
  Write-Host "Go nahi mila. https://go.dev/dl se Go 1.23+ lagao, phir dobara chalao."
  exit 1
}
function Run-Step([string]$Name, [scriptblock]$Cmd) {
  Write-Host "== $Name =="
  & $Cmd
  if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: $Name (exit $LASTEXITCODE)"; exit $LASTEXITCODE }
}
Run-Step "go version" { go version }
Run-Step "go vet" { go vet ./... }
Run-Step "go test" { go test ./... -count=1 }
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force dist | Out-Null
$sha = "dev"
if (Get-Command git -ErrorAction SilentlyContinue) {
  $g = git rev-parse --short HEAD 2>$null
  if ($LASTEXITCODE -eq 0 -and $g) { $sha = $g.Trim() }
}
Write-Host "Version stamp: $sha"
$ld = if ($Config -eq "Release") { "-H windowsgui -s -w -X main.version=$sha" } else { "-H windowsgui -X main.version=$sha" }
Run-Step "build SK-Thunder.exe" { go build -ldflags $ld -o dist\SK-Thunder.exe .\cmd\skthunder }
Run-Step "build SK-Thunder-Demo.exe" { go build -o dist\SK-Thunder-Demo.exe .\demo }
Write-Host "Build mukammal: dist\SK-Thunder.exe aur dist\SK-Thunder-Demo.exe"
Get-ChildItem dist | Format-Table Name, Length
