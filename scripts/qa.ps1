param([switch]$KeepOpen)
$ErrorActionPreference = "Continue"
Set-Location "E:\SKThunder"
New-Item -ItemType Directory -Force logs | Out-Null
$rep = Join-Path "E:\SKThunder" ("logs\qa-" + (Get-Date -Format "yyyyMMdd-HHmmss") + ".txt")
$script:pc = 0; $script:fc = 0
function W($t) { Write-Host $t; Add-Content -LiteralPath $rep -Value $t -Encoding UTF8 }
function Chk($n, $ok, $d) { if ($ok) { $script:pc++; W ("[PASS] " + $n + "  " + $d) } else { $script:fc++; W ("[FAIL] " + $n + "  " + $d) } }

Add-Type -TypeDefinition @"
using System;
using System.Text;
using System.Runtime.InteropServices;
using System.Collections.Generic;
public class Q32 {
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h, int id);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, EntryPoint = "SendMessageW")] public static extern IntPtr SendMessageSB(IntPtr h, uint m, IntPtr w, StringBuilder l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassNameW(IntPtr h, StringBuilder c, int n);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  public static string Text(IntPtr h) { var sb = new StringBuilder(300000); SendMessageSB(h, 0x000D, (IntPtr)300000, sb); return sb.ToString(); }
  public static void SetText(IntPtr h, string s) { SendMessageSB(h, 0x000C, IntPtr.Zero, new StringBuilder(s)); }
  public static string Cls(IntPtr h) { var sb = new StringBuilder(128); GetClassNameW(h, sb, 128); return sb.ToString(); }
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr p, EnumProc cb, IntPtr l);
  public static List<IntPtr> Children(IntPtr p) { var list = new List<IntPtr>(); EnumChildWindows(p, (h, l) => { list.Add(h); return true; }, IntPtr.Zero); return list; }
}
"@

Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public class Q33 {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L,T,R,B; }
  [StructLayout(LayoutKind.Sequential)] public struct POINT { public int X,Y; }
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool ScreenToClient(IntPtr h, ref POINT p);
}
"@

function FindTxt($cls, $re) {
    foreach ($h in [Q32]::Children($mainH)) {
        if ([Q32]::Cls($h) -notmatch $cls) { continue }
        if ([Q32]::Text($h) -match $re) { return $h }
    }
    return 0
}
function Visible { return @([Q32]::Children($mainH) | Where-Object { [Q32]::IsWindowVisible($_) }) }
function Dump-UI($tag) {
    W ("--- DUMP " + $tag + " ---")
    $n = 0
    foreach ($h in (Visible)) {
        if ($n -ge 250) { W "  (250 se zyada, baaki chhode)"; break }
        $n++
        $r = New-Object Q33+RECT
        if (-not [Q33]::GetWindowRect($h, [ref]$r)) { continue }
        $pt = New-Object Q33+POINT
        $pt.X = $r.L; $pt.Y = $r.T
        [void][Q33]::ScreenToClient($mainH, [ref]$pt)
        $tx = [Q32]::Text($h) -replace "\r?\n", " / "
        if ($tx.Length -gt 110) { $tx = $tx.Substring(0,110) + "~" }
        W ("  " + $h + " " + [Q32]::Cls($h) + " @" + $pt.X + "," + $pt.Y + " " + ($r.R - $r.L) + "x" + ($r.B - $r.T) + " :: " + $tx)
    }
}
function AllTxt { ($(Visible) | ForEach-Object { [Q32]::Text($_) }) -join "`n" }
function Nav($id) { [void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]$id, [IntPtr]::Zero); Start-Sleep -Milliseconds 500 }
function Pane($id, $name, $must) {
    Nav $id
    $vis = Visible
    $t = AllTxt
    Chk ("pane " + $name + " khula") (($t -match [regex]::Escape($name)) -and ($vis.Count -ge 5)) ("vis=" + $vis.Count)
    Chk ("pane " + $name + " marker") ($t -match $must) $must
    Chk ("pane " + $name + " mojibake") ($t -notmatch 'â|Â|Ã') ""
    Dump-UI $name
}

W "===== BUILD ====="
$b = & go build -o dist\SK-Thunder.exe .\cmd\skthunder 2>&1 | Out-String
Chk "go build" ($LASTEXITCODE -eq 0) $b.Trim()
$v = & go vet ./... 2>&1 | Out-String
Chk "go vet" ($LASTEXITCODE -eq 0) $v.Trim()

Get-Process SK-Thunder -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 700
Start-Process "E:\SKThunder\dist\SK-Thunder.exe" -ArgumentList "-parse", "-file", "C:\DFTPRO\DFT_Pro.exe"
Start-Sleep -Seconds 7
$proc = Get-Process SK-Thunder -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if (-not $proc) { W "app nahi chal rahi"; W ("NATEEJA: PASS=" + $script:pc + "  FAIL=" + $script:fc); exit 1 }
$mainH = $proc.MainWindowHandle
Chk "app launch" ($mainH -ne 0) ("hwnd=" + $mainH)
Dump-UI "startup"

W ""
W "===== PANES ====="
Pane 200 "Inspector" "Sections"
Pane 201 "Disasm" "AOB"
Pane 202 "Strings" "ADDRESS"
Pane 203 "Build Runner" "Command"
Pane 204 "Test Deck" "Project folder"
Pane 205 "Report" "Target file"
Pane 206 "Vault" "Vault"
Pane 207 "Handoff" "HANDOFF"
Pane 208 "Packs" "Pack"
Nav 300
Chk "pane Settings khula" ((AllTxt) -match 'Settings') ""

W ""
W "===== STRINGS ALAG LAYOUT ====="
Nav 200; $insp = AllTxt
Nav 202; $strs = AllTxt
Chk "Inspector me Imports" ($insp -match 'Imports') ""
Chk "Strings me Imports nahi" ($strs -notmatch 'Imports') ""
$cnt = FindTxt 'STATIC' 'found$'
Chk "strings count label" ($cnt -ne 0) ([Q32]::Text($cnt))
$filt = [Q32]::GetDlgItem($mainH, 651)
Chk "strings filter box" ($filt -ne 0) ""

W ""
W "===== DISASM ====="
Nav 201
$aob = [Q32]::GetDlgItem($mainH, 649)
$dbox = [Q32]::GetDlgItem($mainH, 604)
$map = [Q32]::GetDlgItem($mainH, 650)
Chk "disasm box" ($dbox -ne 0) ""
Chk "minimap button" ($map -ne 0) ""
Chk "disasm data" (([Q32]::Text($dbox)).Length -gt 500) ("len=" + ([Q32]::Text($dbox)).Length)
[Q32]::SetText($aob, "4D 5A")
[void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]310, [IntPtr]::Zero)
Start-Sleep 2
$res = FindTxt 'EDIT' 'AOB matches: \d+ found'
if ($res) { Chk "AOB hits > 0" (([Q32]::Text($res)) -match "AOB matches: [1-9]") "" }
Chk "AOB search natija" ($res -ne 0) $(if ($res) { ([Q32]::Text($res)) -split "`r?`n" | Select-Object -First 1 } else { "" })
[void][Q32]::PostMessage($dbox, 0x020A, [IntPtr](120 -shl 16), [IntPtr]::Zero)
Start-Sleep -Milliseconds 400
Chk "wheel crash nahi" ((Get-Process -Id $proc.Id -ErrorAction SilentlyContinue) -ne $null) ""

W ""
W "===== TEST DECK ====="
Nav 204
$tdir = [Q32]::GetDlgItem($mainH, 654)
[Q32]::SetText($tdir, "E:\SKThunder")
[void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]652, [IntPtr]::Zero)
Start-Sleep -Seconds 20
$sum = FindTxt 'STATIC' 'pass ·'
Chk "test summary" ($sum -ne 0) $(if ($sum) { [Q32]::Text($sum) } else { "" })
if ($sum) {
    $s = [Q32]::Text($sum)
    Chk "test fail 0" ($s -match ' 0 fail') $s
    Chk "test exit 0" ($s -match 'exit 0') $s
}

W ""
W "===== REPORT ====="
Nav 205
$tgt = [Q32]::GetDlgItem($mainH, 657)
Chk "report target bhar gaya" (([Q32]::Text($tgt)).Length -gt 5) ([Q32]::Text($tgt))
[void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]655, [IntPtr]::Zero)
Start-Sleep 3
$prev = FindTxt 'RICHEDIT50W' 'SK Thunder Report'
Chk "report preview" ($prev -ne 0) ""
if ($prev) {
    $pt = [Q32]::Text($prev)
    Chk "report sections" ($pt -match 'Sections') ""
    Chk "report entropy bar" ($pt -match '\[[█░]') ""
    Chk "report n/a raw" ($pt -match 'n/a') ""
    for ($k = 0; $k -lt 10; $k++) { [void][Q32]::SendMessage($prev, 0x0115, [IntPtr]1, [IntPtr]::Zero) }
    Start-Sleep -Milliseconds 400
    Chk "report scroll ke baad zinda" (([Q32]::Text($prev)).Length -gt 500) ""
}

W ""
W ""
W "===== VAULT ====="
$tf = Join-Path (Get-Location) "logs\qa-target.txt"
Set-Content $tf -Value "qa target" -Encoding UTF8
Nav 206
$vp = [Q32]::GetDlgItem($mainH, 658)
Chk "vault path box" ($vp -ne 0) ""
[Q32]::SetText($vp, $tf)
[void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]660, [IntPtr]::Zero)
Start-Sleep 1
$vl = FindTxt "RICHEDIT50W" "Vault tayyar"
Chk "vault log" ($vl -ne 0) ""
if ($vl) {
    $vt = [Q32]::Text($vl)
    Chk "checkpoint OK" ($vt -match "\[OK\]") ""
    [void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]662, [IntPtr]::Zero)
    Start-Sleep 1
    $vt = [Q32]::Text($vl)
    Chk "undo OK" ($vt -match "Undo ho gaya") ""
    [void][Q32]::PostMessage($mainH, 0x0111, [IntPtr]663, [IntPtr]::Zero)
    Start-Sleep 1
    $vt = [Q32]::Text($vl)
    Chk "stx export OK" ($vt -match "\.stx") ""
    Chk "vault me FAIL nahi" ($vt -notmatch "\[FAIL\]") (($vt -split "`r?`n" | Select-String "FAIL") -join " ")
}
W "===== BOUNDS ====="
$wr = New-Object Q33+RECT
[void][Q33]::GetClientRect($mainH, [ref]$wr)
$cw = $wr.R; $ch = $wr.B
$bad = @()
foreach ($h in (Visible)) {
    $r = New-Object Q33+RECT
    if (-not [Q33]::GetWindowRect($h, [ref]$r)) { continue }
    if (($r.R - $r.L) -le 0 -or ($r.B - $r.T) -le 0) { continue }
    $pt = New-Object Q33+POINT
    $pt.X = $r.L; $pt.Y = $r.T
    [void][Q33]::ScreenToClient($mainH, [ref]$pt)
    if ($pt.X -lt -2 -or $pt.Y -lt -2 -or $pt.X -gt $cw -or $pt.Y -gt $ch) { $bad += ($h.ToString() + "@" + $pt.X + "," + $pt.Y) }
}
Chk "sab controls window ke andar" ($bad.Count -eq 0) (($bad | Select-Object -First 5) -join " ")
Chk "client size theek" ($cw -gt 1000 -and $ch -gt 600) ("client=" + $cw + "x" + $ch)

W ("NATEEJA: PASS=" + $script:pc + "  FAIL=" + $script:fc)
W ("report: " + $rep)
W "=== END ==="
if (-not $KeepOpen) { Get-Process SK-Thunder -ErrorAction SilentlyContinue | Stop-Process -Force }
if ($script:fc -gt 0) { exit 1 } else { exit 0 }
