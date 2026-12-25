param([string]$Cmd = "go build .\demo\broken")

$ErrorActionPreference = "Continue"
Set-Location "E:\SKThunder"
New-Item -ItemType Directory -Force logs | Out-Null
$rep = Join-Path "E:\SKThunder" ("logs\diag-" + (Get-Date -Format "yyyyMMdd-HHmmss") + ".txt")
$script:t1 = $false; $script:t2 = $false; $script:t3 = $false
function W($t) { $t | Tee-Object -FilePath $rep -Append }

Add-Type -TypeDefinition @"
using System;
using System.Text;
using System.Runtime.InteropServices;
public class W32 {
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h, int id);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, EntryPoint = "SendMessageW")] public static extern IntPtr SendMessageSB(IntPtr h, uint m, IntPtr w, StringBuilder l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowTextLength(IntPtr h);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassNameW(IntPtr h, StringBuilder c, int n);
  public static string Text(IntPtr h) {
    var sb = new StringBuilder(4000);
    SendMessageSB(h, 0x000D, (IntPtr)4000, sb);
    return sb.ToString();
  }
  public static void SetText(IntPtr h, string s) { SendMessageSB(h, 0x000C, IntPtr.Zero, new StringBuilder(s)); }
  public static string Cls(IntPtr h) { var sb = new StringBuilder(128); GetClassNameW(h, sb, 128); return sb.ToString(); }
}
"@

function Basen() { return @(Get-Process notepad -ErrorAction SilentlyContinue | ForEach-Object { $_.Id }) }
function NewNp($before) { return @(Get-Process notepad -ErrorAction SilentlyContinue | ForEach-Object { $_.Id } | Where-Object { $before -notcontains $_ }) }
function FindBtn($txtRe) {
    for ($id = 1; $id -le 900; $id++) {
        $h = [W32]::GetDlgItem($mainH, $id)
        if ($h -eq 0) { continue }
        if ([W32]::Cls($h) -notmatch 'BUTTON') { continue }
        if ([W32]::Text($h) -match $txtRe) { return $h }
    }
    return 0
}

Get-Process SK-Thunder -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 900
Start-Process "E:\SKThunder\dist\SK-Thunder.exe"
Start-Sleep -Seconds 4
$proc = Get-Process SK-Thunder -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if (-not $proc) { W "app nahi chal rahi"; return }
$mainH = $proc.MainWindowHandle
W ("pid=" + $proc.Id + " hwnd=" + $mainH)

$box = [W32]::GetDlgItem($mainH, 646)
$cmdBox = [W32]::GetDlgItem($mainH, 630)
$openBtn = [W32]::GetDlgItem($mainH, 647)
$nav = [W32]::GetDlgItem($mainH, 203)
W ("box=" + $box + " cmd=" + $cmdBox + " open=" + $openBtn + " nav=" + $nav)
if ($box -eq 0 -or $cmdBox -eq 0) { W "zaroori control nahi mila"; return }

[W32]::SetText($box, "probe")
if (([W32]::Text($box)) -eq "probe") { W "box probe OK" } else { W "box probe FAIL - galat instance" ; return }

[void][W32]::PostMessage($mainH, 0x0111, [IntPtr]203, $nav)
Start-Sleep -Milliseconds 900
$primary = FindBtn 'Build\s*$|STOP'
if ($primary -eq 0) { $primary = [W32]::GetDlgItem($mainH, 304) }
$status = FindBtn 'v1\.3'
W ("primary=" + $primary + " text=[" + [W32]::Text($primary) + "] status=" + $status)

if (-not (Test-Path demo\broken\broken.go)) {
    New-Item -ItemType Directory -Force demo\broken | Out-Null
    Set-Content demo\broken\broken.go -Value @('package main','','func main() {',"`tx := 1",'}') -Encoding UTF8
}
[W32]::SetText($cmdBox, $Cmd)
W "===== BUILD ====="
[void][W32]::PostMessage($mainH, 0x0111, [IntPtr]304, $primary)
$prev = -1
for ($k = 0; $k -lt 40; $k++) {
    Start-Sleep -Milliseconds 600
    $len = ([W32]::Text($box)).Length
    if (([W32]::Text($primary)) -notmatch 'STOP' -and $len -eq $prev -and $len -gt 0) { break }
    $prev = $len
}
$txt = [W32]::Text($box)
W ("output len=" + $txt.Length + "  primary=[" + [W32]::Text($primary) + "]")
W "--- tail ---"
W (($txt -split "`r?`n" | Select-Object -Last 8) -join "`n")
if ($txt -match '\[done\] exit code 0') {
  W "===== ARTIFACTS ====="
  $d = Get-ChildItem artifacts -Directory -ErrorAction SilentlyContinue | Sort-Object Name | Select-Object -Last 1
  if ($d) {
    W ("dir=" + $d.FullName)
    Get-ChildItem $d.FullName | ForEach-Object { W ("  " + $_.Name + "  " + $_.Length) }
    if (Test-Path (Join-Path $d.FullName 'sha256sums.txt')) { W "SUMS:"; W (Get-Content (Join-Path $d.FullName 'sha256sums.txt')) } else { W "SUMS FILE NAHI" }
  } else { W "artifacts dir nahi" }
  W "=== END ==="
  return
}
if ($txt -notmatch '\[!\]') { W "VERDICT: marker nahi bana"; W "=== END ==="; return }

$lines = $txt -split "`r?`n"
$errLine = -1
for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -match '\[!\]') { $errLine = $i; break } }
$charIdx = [int][W32]::SendMessage($box, 0x00BB, [IntPtr]$errLine, [IntPtr]::Zero)
W ("errLine=" + $errLine + " charIdx=" + $charIdx)

W "===== TEST1 caret + EN_SELCHANGE ====="
[void][W32]::SendMessage($box, 0x00B1, [IntPtr]$charIdx, [IntPtr]$charIdx)
$b = Basen
[void][W32]::PostMessage($mainH, 0x0111, [IntPtr]((0x0702 -shl 16) -bor 646), $box)
Start-Sleep 2
$n = NewNp $b
$script:t1 = ($n.Count -gt 0)
W ("TEST1=" + $script:t1 + " new=" + ($n -join ","))
if ($status -ne 0) { W ("  status=[" + [W32]::Text($status) + "]") }

W "===== TEST2 asli mouse click ====="
$b = Basen
$lp = [IntPtr](((($errLine + 1) * 15) -shl 16) -bor 40)
[void][W32]::SendMessage($box, 0x0201, [IntPtr]1, $lp)
[void][W32]::SendMessage($box, 0x0202, [IntPtr]0, $lp)
Start-Sleep 2
$n = NewNp $b
$script:t2 = ($n.Count -gt 0)
W ("TEST2=" + $script:t2 + " new=" + ($n -join ","))
if ($status -ne 0) { W ("  status=[" + [W32]::Text($status) + "]") }

W "===== TEST3 Open button 647 ====="
$b = Basen
[void][W32]::PostMessage($mainH, 0x0111, [IntPtr]647, $openBtn)
Start-Sleep 2
$n = NewNp $b
$script:t3 = ($n.Count -gt 0)
W ("TEST3=" + $script:t3 + " new=" + ($n -join ","))
if ($status -ne 0) { W ("  status=[" + [W32]::Text($status) + "]") }

W ""
if ($script:t1 -and $script:t2) { W "VERDICT: sab theek" }
elseif ($script:t1 -and -not $script:t2) { W "VERDICT: handler theek, mouse click notify nahi karta -> subclass lagao" }
elseif (-not $script:t1 -and $script:t3) { W "VERDICT: handler theek, EN_SELCHANGE nahi aata -> subclass lagao" }
elseif (-not $script:t1 -and -not $script:t2 -and -not $script:t3) { W "VERDICT: handler khud toota -> buildOpenErrorAt dobara dekho" }
else { W ("VERDICT: mubham t1=" + $script:t1 + " t2=" + $script:t2 + " t3=" + $script:t3) }
W ("report: " + $rep)
W "=== END ==="
