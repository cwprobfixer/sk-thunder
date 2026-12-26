param([string]$Patch, [string]$Msg = "p3 fix")
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force scripts\patches | Out-Null
$out = powershell -ExecutionPolicy Bypass -File $Patch
$out | Write-Host
if (-not ($out -match "PATCH OK")) { throw "PATCH FAIL - kuch nahi badla" }
go build ./...
if ($LASTEXITCODE -ne 0) { throw "BUILD FAIL - commit nahi hui" }
go vet ./...
if ($LASTEXITCODE -ne 0) { throw "VET FAIL - commit nahi hui" }
go test ./...
if ($LASTEXITCODE -ne 0) { throw "TEST FAIL - commit nahi hui" }
git add -A
git commit -m $Msg
if ($LASTEXITCODE -ne 0) { throw "COMMIT FAIL" }
git push -u origin HEAD
if ($LASTEXITCODE -ne 0) { throw "PUSH FAIL" }
Stop-Process -Name SK-Thunder -Force -ErrorAction SilentlyContinue
powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1
if ($LASTEXITCODE -ne 0) { throw "RELEASE BUILD FAIL" }
Start-Process .\dist\SK-Thunder.exe -ArgumentList "-parse -decode -file E:\SKThunder\dist\SK-Thunder.exe -pane disasm"
"ALL OK - app khul rahi hai"

