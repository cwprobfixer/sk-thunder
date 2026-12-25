param(
    [string]$Patch = "",
    [string]$Note = "",
    [int]$MaxLines = 200
)

$ErrorActionPreference = "Continue"
$repo = "E:\SKThunder"
Set-Location $repo
$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
New-Item -ItemType Directory -Force logs | Out-Null
$out = Join-Path $repo "logs\collect-$stamp.txt"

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
    try {
        $r = & $block 2>&1 | Out-String
        W (Clip $r $max)
    } catch {
        W ("EXCEPTION: " + $_.Exception.Message)
    }
}

Section "HEADER"
W ("time      : " + (Get-Date -Format "yyyy-MM-dd HH:mm:ss"))
W ("repo      : " + $repo)
W ("user      : " + $env:USERNAME + " @ " + $env:COMPUTERNAME)
W ("os        : " + [System.Environment]::OSVersion.VersionString)
W ("ps        : " + $PSVersionTable.PSVersion.ToString())
W ("patch     : " + $Patch)
W ("note      : " + $Note)

Section "TOOLS"
Run "go version" { go version } 5
Run "git version" { git --version } 5

Section "GIT"
Run "branch" { git rev-parse --abbrev-ref HEAD } 5
Run "status" { git status --porcelain=v1 -b } 200
Run "diff --stat" { git diff --stat } 60
Run "diff --cached --stat" { git diff --cached --stat } 60
Run "log" { git log --oneline -8 } 20
Run "stash" { git stash list } 10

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
    foreach ($p in $paths) {
        W ""
        W ("--- FILE: " + $p + " ---")
        $fi = Get-Item -LiteralPath $p
        $lines = @(Get-Content -LiteralPath $p)
        W ("lines: " + $lines.Count + "  bytes: " + $fi.Length)
        if ($fi.Length -le 60000 -and $lines.Count -le 1500) {
            $i = 0
            foreach ($ln in $lines) { $i++; W ("{0,5}: {1}" -f $i, $ln) }
        } else {
            W "(bara file - sirf diff hunks)"
            W (Clip (git diff -- $p) 300)
        }
    }
} catch { W ("EXCEPTION files: " + $_.Exception.Message) }

Section "BUILD"
Run "go build ./..." { go build ./... } 200

Section "VET"
Run "go vet ./..." { go vet ./... } 200

Section "TEST"
Run "go test ./..." { go test ./... } 200

Section "FIXTURES"
if (Test-Path demo\broken) {
    W "demo\broken maujood hai - vet todega"
    Run "demo\broken\broken.go" { Get-Content demo\broken\broken.go } 40
} else { W "demo\broken nahi hai (theek)" }

Section "BUILD LOG"
if (Test-Path logs\build.log) {
    Run "logs\build.log tail" { Get-Content logs\build.log -Tail 120 } 130
} else { W "(logs\build.log nahi)" }

Section "PATCHES"
Run "recent patches" { Get-ChildItem scripts\patches\p4-patch*.ps1 | Sort-Object LastWriteTime -Descending | Select-Object -First 8 Name, Length, LastWriteTime | Format-Table -AutoSize } 40

Section "END"
W ("collect file: " + $out)
W "=== END COLLECT ==="
