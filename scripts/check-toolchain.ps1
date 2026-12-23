# SK Thunder P0 — toolchain check (Windows)
# Wajah: build se pehle saaf pata chale kya mila, kya missing, kya fix chahiye.
# Ye script kuch install nahi karti, sirf check + report karti hai.
param([string]$OutFile = "")

$results = @()
function Add-Result($Name, $Found, $Detail, $Fix) {
    $script:results += [pscustomobject]@{
        Tool = $Name; Status = $(if ($Found) { "MIL GAYA" } else { "MISSING" })
        Detail = $Detail; Fix = $(if ($Found) { "-" } else { $Fix })
    }
}
function Get-CmdVersion($Cmd, $ArgsList) {
    $c = Get-Command $Cmd -ErrorAction SilentlyContinue
    if (-not $c) { return $null }
    try { $v = & $Cmd @ArgsList 2>&1 | Select-Object -First 1; return "$($c.Source) | $v" }
    catch { return $c.Source }
}

# 1) MSVC cl.exe — PATH par ya VS install ke andar (vswhere)
$cl = Get-CmdVersion "cl" @()
if (-not $cl) {
    $vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
    if (Test-Path $vswhere) {
        $vs = & $vswhere -latest -products * -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath 2>$null
        if ($vs) {
            $clExe = Get-ChildItem "$vs\VC\Tools\MSVC" -Recurse -Filter cl.exe -ErrorAction SilentlyContinue |
                     Where-Object { $_.FullName -match 'Hostx64\\x64' } | Select-Object -First 1
            if ($clExe) { $cl = $clExe.FullName }
        }
    }
}
Add-Result "MSVC cl.exe" ([bool]$cl) $(if ($cl) { $cl } else { "PATH/VS me nahi mila" }) `
    "Visual Studio 2022 ya Build Tools lagao, workload: Desktop development with C++ (winget install Microsoft.VisualStudio.2022.BuildTools)"

# 2) Windows SDK
$sdkRoot = "${env:ProgramFiles(x86)}\Windows Kits\10\Include"
$sdk = $null
if (Test-Path $sdkRoot) {
    $sdk = Get-ChildItem $sdkRoot -Directory -ErrorAction SilentlyContinue |
           Sort-Object Name -Descending | Select-Object -First 1
}
Add-Result "Windows SDK" ([bool]$sdk) $(if ($sdk) { "$sdkRoot\$($sdk.Name)" } else { "Windows Kits\10 nahi mila" }) `
    "VS Installer se Windows 11 SDK component lagao (C++ workload ke saath aata hai)"

# 3) vcpkg — VCPKG_ROOT ya PATH
$vcpkg = $null
if ($env:VCPKG_ROOT -and (Test-Path "$env:VCPKG_ROOT\vcpkg.exe")) { $vcpkg = "$env:VCPKG_ROOT\vcpkg.exe" }
else { $vcpkg = Get-CmdVersion "vcpkg" @("version") }
Add-Result "vcpkg" ([bool]$vcpkg) $(if ($vcpkg) { $vcpkg } else { "VCPKG_ROOT set nahi, PATH me bhi nahi" }) `
    "git clone https://github.com/microsoft/vcpkg C:\vcpkg; C:\vcpkg\bootstrap-vcpkg.bat; VCPKG_ROOT=C:\vcpkg set karo"

# 4) CMake
$cmake = Get-CmdVersion "cmake" @("--version")
Add-Result "CMake" ([bool]$cmake) $(if ($cmake) { $cmake } else { "PATH me nahi" }) `
    "winget install Kitware.CMake (ya VS ke saath aane wala CMake use karo)"

# 5) git
$git = Get-CmdVersion "git" @("--version")
Add-Result "git" ([bool]$git) $(if ($git) { $git } else { "PATH me nahi" }) `
    "winget install Git.Git"

# 6) Admin state — install ke liye chahiye, roz ke build ke liye nahi
$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
           ).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
Add-Result "Admin (UAC)" $true $(if ($isAdmin) { "Admin hai" } else { "Admin nahi — build ke liye theek hai, Setup install par UAC Yes karna hoga" }) "-"

# Report
$lines = @()
$lines += "SK Thunder P0 Toolchain Report — $(Get-Date -Format 'yyyy-MM-dd HH:mm') — $env:COMPUTERNAME"
$lines += ("-" * 72)
foreach ($r in $results) {
    $lines += ("[{0}] {1}" -f $r.Status, $r.Tool)
    $lines += ("    Detail: {0}" -f $r.Detail)
    if ($r.Fix -ne "-") { $lines += ("    Fix   : {0}" -f $r.Fix) }
}
$missing = @($results | Where-Object { $_.Status -eq "MISSING" }).Count
$lines += ("-" * 72)
$lines += $(if ($missing -eq 0) { "Natija: sab mil gaya, P1 build ke liye tayyar." }
            else { "Natija: $missing cheez missing hai — oopar Fix wale steps karo, phir script dobara chalao." })
$report = $lines -join "`r`n"
Write-Host $report
if ($OutFile) { Set-Content -Path $OutFile -Value $report -Encoding UTF8 }
exit $(if ($missing -eq 0) { 0 } else { 1 })
