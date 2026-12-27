param(
    [string]$Patch = "",
    [string]$Msg = "",
    [switch]$Launch,
    [switch]$NoQa,
    [switch]$Suite
)
$ErrorActionPreference = "Continue"
Set-Location "E:\SKThunder"

if (Test-Path demo\broken) {
    Remove-Item demo\broken -Recurse -Force
    "demo\broken hataya (vet ke liye)"
}

$fail = $false
$skip = $false
if ($Patch) {
    $Patch = (Resolve-Path $Patch).Path
    $before = (git status --porcelain=v1 | Out-String)
    & powershell -ExecutionPolicy Bypass -File $Patch
    if ($LASTEXITCODE -ne 0) { $fail = $true }
    $after = (git status --porcelain=v1 | Out-String)
    if (-not $fail -and $before -eq $after) {
        "PATCH ALREADY APPLIED - koi change nahi, build skip"
        $skip = $true
    }
}

if (-not $fail -and -not $skip) {
    $b = & go build ./... 2>&1 | Out-String
    if ($LASTEXITCODE -ne 0) { "BUILD FAIL"; $b.TrimEnd(); $fail = $true }
    if (-not $fail) {
        $v = & go vet ./... 2>&1 | Out-String
        if ($LASTEXITCODE -ne 0) { "VET FAIL"; $v.TrimEnd(); $fail = $true }
    }
    if (-not $fail) {
        $t = & go test ./... 2>&1 | Out-String
        if ($LASTEXITCODE -ne 0) { "TEST FAIL"; $t.TrimEnd(); $fail = $true }
    }
    if (-not $fail) {
        git add -A
        if (git status --porcelain) {
            if (-not $Msg) { $Msg = "chore: verify" }
            git commit -m $Msg
            if ($LASTEXITCODE -ne 0) { $fail = $true }
        } else { "koi change nahi - commit skip" }
    }
    if (-not $fail) {
        git push -u origin HEAD
        if ($LASTEXITCODE -ne 0) { $fail = $true }
    }
}

if ($fail) {
    ""
    "########## FAIL - collect chalu ##########"
    & powershell -ExecutionPolicy Bypass -File .\scripts\collect.ps1 -Note "run.ps1 fail"
    ""
    ">>> logs\collect-*.txt ka poora content chat me paste kar do"
} else {
    "RUN OK"
    if ($Suite) {
    if (-not $NoQa) {
        "QA chalu..."
        powershell -ExecutionPolicy Bypass -File .\scripts\qa.ps1
        if ($LASTEXITCODE -ne 0) { "QA FAIL"; & powershell -ExecutionPolicy Bypass -File .\scripts\collect.ps1 -Note "qa fail" }
    }
        powershell -ExecutionPolicy Bypass -File .\scripts\suite.ps1
        if ($LASTEXITCODE -ne 0) { "SUITE FAIL"; & powershell -ExecutionPolicy Bypass -File .\scripts\collect.ps1 -Note "suite fail" }
    }
    if ($Launch) {
        Get-Process SK-Thunder -ErrorAction SilentlyContinue | Stop-Process -Force
        & go build -o dist\SK-Thunder.exe .\cmd\skthunder
        if (Test-Path dist\SK-Thunder.exe) { Start-Process dist\SK-Thunder.exe; "LAUNCH OK" }
    }
}
