param([switch]$KeepOpen)
$ErrorActionPreference = "Continue"
Set-Location "E:\SKThunder"
New-Item -ItemType Directory -Force logs | Out-Null
$rep = Join-Path "E:\SKThunder" ("logs\suite-" + (Get-Date -Format "yyyyMMdd-HHmmss") + ".txt")
$script:pc = 0; $script:fc = 0
function W($t) { $t | Tee-Object -FilePath $rep -Append }
function Chk($n, $ok, $d) { if ($ok) { $script:pc++; W ("[PASS] " + $n + "  " + $d) } else { $script:fc++; W ("[FAIL] " + $n + "  " + $d) } }

Add-Type -TypeDefinition @"
using System;
using System.Text;
using System.Runtime.InteropServices;
using System.Collections.Generic;
public class S32 {
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h, int id);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, EntryPoint = "SendMessageW")] public static extern IntPtr SendMessageSB(IntPtr h, uint m, IntPtr w, StringBuilder l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassNameW(IntPtr h, StringBuilder c, int n);
  public static string Text(IntPtr h) { var sb = new StringBuilder(200000); SendMessageSB(h, 0x000D, (IntPtr)200000, sb); return sb.ToString(); }
  public static void SetText(IntPtr h, string s) { SendMessageSB(h, 0x000C, IntPtr.Zero, new StringBuilder(s)); }
  public static string Cls(IntPtr h) { var sb = new StringBuilder(128); GetClassNameW(h, sb, 128); return sb.ToString(); }
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr p, EnumProc cb, IntPtr l);
  public static List<IntPtr> Children(IntPtr p) { var list = new List<IntPtr>(); EnumChildWindows(p, (h, l) => { list.Add(h); return true; }, IntPtr.Zero); return list; }
}
"@

function FindTxt($cls, $re) {
    foreach ($h in [S32]::Children($mainH)) {
        if ([S32]::Cls($h) -notmatch $cls) { continue }
        if ([S32]::Text($h) -match $re) { return $h }
    }
    return 0
}
function Box { return [S32]::Text($box) }
function Reset { [void][S32]::PostMessage($mainH, 0x0111, [IntPtr]641, [IntPtr]::Zero); Start-Sleep -Milliseconds 400 }
function RunCmd($c) { [S32]::SetText($cmdBox, $c); [void][S32]::PostMessage($mainH, 0x0111, [IntPtr]304, $primary) }
function WaitBuild {
    $prev = -1
    for ($k = 0; $k -lt 60; $k++) {
        Start-Sleep -Milliseconds 500
        $len = (Box).Length
        if (([S32]::Text($primary)) -notmatch 'STOP' -and $len -eq $prev -and $len -gt 0) { return }
        $prev = $len
    }
}
function Np { return @(Get-CimInstance Win32_Process -Filter "Name='notepad.exe'" -ErrorAction SilentlyContinue) }

W "===== STATIC ====="
$bp = Get-Content -LiteralPath "cmd\skthunder\build_pane.go" -Raw
$mw = Get-Content -LiteralPath "cmd\skthunder\main_windows.go" -Raw
$br = Get-Content -LiteralPath "internal\thunder\buildrunner.go" -Raw
Chk "handler 646 EN_SELCHANGE" ($mw -match '== 646 && \(wParam>>16\)&0xffff == 0x0702') ""
Chk "buildOut subclass" ($mw -match 'buildOutWndProc' -and $bp -match 'procSetWindowLongPtrW') ""
Chk "cleanErrFile" ($bp -match 'func cleanErrFile') ""
Chk "notepad abs path" ($bp -match 'filepath\.Abs' -and $bp -match 'notepad\.exe') ""
Chk "artifact sha verify" ($br -match 'sha mismatch' -and $br -match 'sha256sums\.txt') ""

Get-Process SK-Thunder -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 800
Start-Process "E:\SKThunder\dist\SK-Thunder.exe"
Start-Sleep -Seconds 4
$proc = Get-Process SK-Thunder -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if (-not $proc) { W "app nahi chal rahi"; W "=== END ==="; return }
$mainH = $proc.MainWindowHandle
$box = [S32]::GetDlgItem($mainH, 646)
$cmdBox = [S32]::GetDlgItem($mainH, 630)
$toBox = [S32]::GetDlgItem($mainH, 633)
$nav = [S32]::GetDlgItem($mainH, 203)
$primary = [S32]::GetDlgItem($mainH, 304)
[void][S32]::PostMessage($mainH, 0x0111, [IntPtr]203, $nav)
Start-Sleep -Milliseconds 800
[void][S32]::SetText($box, "probe")
Chk "controls + probe" (([S32]::Text($box)) -eq "probe") ("box=" + $box + " primary=" + $primary)

W ""
W "===== B: fail build + click ====="
New-Item -ItemType Directory -Force demo\broken | Out-Null
Set-Content demo\broken\broken.go -Value @('package main','','func main() {',"`tx := 1",'}') -Encoding UTF8
Get-Process notepad -ErrorAction SilentlyContinue | Stop-Process -Force
Reset
RunCmd 'go build .\demo\broken'
WaitBuild
$t = Box
Chk "fail state" ($t -match '\[done\] exit code 1') ""
Chk "marker [!]" ($t -match '\[!\]') ""
$chip = FindTxt 'STATIC' '^\d+ errors$'
Chk "errors chip" ($chip -ne 0 -and ([S32]::Text($chip)) -match '^[1-9]') ([S32]::Text($chip))
$lines = $t -split "`r?`n"
$el = -1
for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -match '\[!\]') { $el = $i; break } }
$ci = [int][S32]::SendMessage($box, 0x00BB, [IntPtr]$el, [IntPtr]::Zero)
[void][S32]::SendMessage($box, 0x00B1, [IntPtr]$ci, [IntPtr]$ci)
$lp = [IntPtr](((($el + 1) * 15) -shl 16) -bor 40)
[void][S32]::SendMessage($box, 0x0201, [IntPtr]1, $lp)
[void][S32]::SendMessage($box, 0x0202, [IntPtr]0, $lp)
Start-Sleep 2
    $np = @(Np)
Chk "click se notepad" ($np.Count -gt 0) ("count=" + $np.Count)
$okPath = $false
foreach ($n in $np) { if ($n.CommandLine -match 'broken\.go' -and $n.CommandLine -notmatch '\[err\]') { $okPath = $true } }
Chk "notepad sahi path" $okPath (($np | ForEach-Object { $_.CommandLine }) -join " || ")
Get-Process notepad -ErrorAction SilentlyContinue | Stop-Process -Force

W ""
W "===== C: cancel ====="
Reset
RunCmd 'ping -n 30 127.0.0.1'
Start-Sleep 2
Chk "running me STOP" (([S32]::Text($primary)) -match 'STOP') ([S32]::Text($primary))
[void][S32]::PostMessage($mainH, 0x0111, [IntPtr]304, $primary)
Start-Sleep 2
$t = Box
Chk "cancelled" ($t -match 'cancelled') ""
Chk "Build wapas" (([S32]::Text($primary)) -notmatch 'STOP') ([S32]::Text($primary))

W ""
W "===== D: timeout ====="
Reset
[S32]::SetText($toBox, "2")
RunCmd 'ping -n 10 127.0.0.1'
Start-Sleep 6
$t = Box
Chk "timeout" ($t -match 'timeout') ""
[S32]::SetText($toBox, "300")

W ""
W "===== E: pass + artifact ====="
Remove-Item demo\broken -Recurse -Force
Reset
RunCmd 'go build -o dist\suite-probe.exe .\cmd\skthunder'
WaitBuild
$t = Box
Chk "pass" ($t -match '\[done\] exit code 0') ""
$d = Get-ChildItem artifacts -Directory -ErrorAction SilentlyContinue | Sort-Object Name | Select-Object -Last 1
Chk "artifact dir" ($d -ne $null) ""
if ($d) {
    $sums = Join-Path $d.FullName 'sha256sums.txt'
    Chk "sha256sums.txt" (Test-Path $sums) ""
    if (Test-Path $sums) {
        $first = (Get-Content $sums | Select-Object -First 1)
        $hf = ($first -split '\s+')[0]
        $fn = ($first -split '\s+')[-1]
        $real = (Get-FileHash (Join-Path $d.FullName $fn) -Algorithm SHA256).Hash.ToLower()
        Chk "hash match" ($hf -eq $real) ($fn)
    }
}
Chk "verify line" ($t -match 'sha256 verify') ""

W ""
W ""
W "===== F: history ====="
Reset
[void][S32]::PostMessage($mainH, 0x0111, [IntPtr]648, [IntPtr]::Zero)
Start-Sleep 1
$t = Box
Chk "history lines" ($t -match '\[hist\]') ""
Chk "history db" (Test-Path logs\history.db) ""

W ("NATEEJA: PASS=" + $script:pc + "  FAIL=" + $script:fc)
W ("report: " + $rep)
W "=== END ==="
if (-not $KeepOpen) { }
if ($script:fc -gt 0) { exit 1 } else { exit 0 }
