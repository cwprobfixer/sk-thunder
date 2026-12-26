param(
    [string]$Patch = "",
    [string]$Note = "",
    [string]$Grep = "",
    [int]$MaxLines = 200
)

$ErrorActionPreference = "Continue"
$repo = "E:\SKThunder"
Set-Location $repo
New-Item -ItemType Directory -Force logs | Out-Null
$out = Join-Path $repo ("logs\collect-" + (Get-Date -Format "yyyyMMdd-HHmmss") + ".txt")

function W($text) { $text | Tee-Object -FilePath $out -Append }
function Section($name) { W ""; W "===== $name =====" }
function Clip($text, $max = 200) {
    $s = ($text | Out-String)
    if ([string]::IsNullOrWhiteSpace($s)) { return "(no output)" }
    $arr = @($s -split "`r?`n")
    if ($arr.Count -le $max) { return $s.TrimEnd() }
    return (($arr[0..($max - 1)] -join "`n") + "`n... [" + ($arr.Count - $max) + " lines cut]")
}
function Run($label, $block, $max = 200) {
    W ""
    W "--- $label ---"
    try { W (Clip (& $block 2>&1 | Out-String) $max) } catch { W ("EXCEPTION: " + $_.Exception.Message) }
}

Add-Type -TypeDefinition @"
using System;
using System.Text;
using System.Runtime.InteropServices;
public class CW {
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h, int id);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode, EntryPoint = "SendMessageW")] public static extern IntPtr SendMessageSB(IntPtr h, uint m, IntPtr w, StringBuilder l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetWindowTextLength(IntPtr h);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassNameW(IntPtr h, StringBuilder c, int n);
  public static string Text(IntPtr h) {
    int n = GetWindowTextLength(h);
    if (n <= 0) return "";
    var sb = new StringBuilder(n + 2);
    SendMessageSB(h, 0x000D, (IntPtr)(n + 1), sb);
    return sb.ToString();
  }
  public static string Cls(IntPtr h) { var sb = new StringBuilder(128); GetClassNameW(h, sb, 128); return sb.ToString(); }
}
"@

Section "HEADER"
W ("time   : " + (Get-Date -Format "yyyy-MM-dd HH:mm:ss"))
W ("repo   : " + $repo)
W ("user   : " + $env:USERNAME + " @ " + $env:COMPUTERNAME)
W ("os     : " + [System.Environment]::OSVersion.VersionString)
W ("ps     : " + $PSVersionTable.PSVersion.ToString())
W ("patch  : " + $Patch)
W ("grep   : " + $Grep)
W ("note   : " + $Note)

Section "TOOLS"
Run "go version" { go version } 3
Run "git version" { git --version } 3

Section "UI MAP"
$proc = Get-Process SK-Thunder -ErrorAction SilentlyContinue
if (-not $proc) { W "app nahi chal rahi" }
else {
    $mh = $proc.MainWindowHandle
    W ("hwnd=" + $mh)
    if ($mh -ne 0) {
        for ($id = 1; $id -le 900; $id++) {
            $h = [CW]::GetDlgItem($mh, $id)
            if ($h -eq 0) { continue }
            $c = [CW]::Cls($h)
            $t = [CW]::Text($h)
            if ($t.Length -gt 70) { $t = $t.Substring(0, 70) }
            W ("{0,4} {1,-12} {2}" -f $id, $c, ($t -replace "`r?`n", " / "))
        }
    }
}

Section "UI STATE"
if ($proc -and $mh -ne 0) {
    Run "primary button" { [CW]::Text([CW]::GetDlgItem($mh, 304)) } 3
    Run "status bar" { [CW]::Text([CW]::GetDlgItem($mh, 900)) } 3
    Run "errors chip" { [CW]::Text([CW]::GetDlgItem($mh, 649)) } 3
    Run "buildOut tail" { ([CW]::Text([CW]::GetDlgItem($mh, 646)) -split "`r?`n" | Select-Object -Last 25) -join "`n" } 30
} else { W "(app band hai)" }

if ($Grep) {
    Section "STATIC GREP"
    Run "grep: $Grep" { Select-String -Path cmd\skthunder\*.go, internal\thunder\*.go -Pattern $Grep | ForEach-Object { "{0}:{1}: {2}" -f $_.Filename, $_.LineNumber, $_.Line.Trim() } } 80
}

Section "GIT"
Run "branch" { git rev-parse --abbrev-ref HEAD } 3
Run "status" { git status --porcelain=v1 -b } 200
Run "diff --stat" { git diff --stat } 60
Run "log" { git log --oneline -8 } 20

Section "DIFF"
Run "unstaged diff" { git diff } 400
Run "staged diff" { git diff --cached } 400

Section "CHANGED FILES"
try {
    $paths = @(git status --porcelain=v1 | ForEach-Object {
        $raw = $_.Substring(3).Trim('"')
        if ($raw -match " -> ") { $raw = ($raw -split " -> ")[-1].Trim('"') }
        $raw
    } | Where-Object { $_ -and (Test-Path -LiteralPath $_) } | Select-Object -Unique)
    if ($paths.Count -eq 0) { W "(koi changed file nahi)" }
    foreach ($pp in $paths) {
        W ""
        W ("--- FILE: " + $pp + " ---")
        $fi = Get-Item -LiteralPath $pp
        $lines = @(Get-Content -LiteralPath $pp)
        W ("lines: " + $lines.Count + "  bytes: " + $fi.Length)
        if ($fi.Length -le 60000 -and $lines.Count -le 1500) {
            $i = 0
            foreach ($ln in $lines) { $i++; W ("{0,5}: {1}" -f $i, $ln) }
        } else { W "(bara file - sirf diff hunks)"; W (Clip (git diff -- $pp) 300) }
    }
} catch { W ("EXCEPTION files: " + $_.Exception.Message) }

Section "BUILD"
Run "go build ./..." { go build ./... } 200
Section "VET"
Run "go vet ./..." { go vet ./... } 200
Section "TEST"
Run "go test ./..." { go test ./... } 200

Section "FIXTURES"
if (Test-Path demo\broken) { W "demo\broken maujood (vet todega)"; Run "broken.go" { Get-Content demo\broken\broken.go } 40 } else { W "demo\broken nahi (theek)" }

Section "BUILD LOG"
if (Test-Path logs\build.log) { Run "tail" { Get-Content logs\build.log -Tail 120 } 130 } else { W "(logs\build.log nahi)" }

Section "END"
W ("collect: " + $out)
W "=== END COLLECT ==="
