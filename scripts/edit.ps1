# scripts/edit.ps1 v2 - whitespace tolerant, idempotent, ambiguity-safe
function Read-Lines([string]$p) {
    $full = (Resolve-Path -LiteralPath $p).Path
    $txt = [IO.File]::ReadAllText($full) -replace "`r`n", "`n"
    ,@($txt -split "`n")
}
function Write-Lines([string]$p, $lines) {
    $full = (Resolve-Path -LiteralPath $p).Path
    Copy-Item -LiteralPath $full -Destination "$full.bak" -Force
    [IO.File]::WriteAllText($full, ($lines -join "`r`n"), (New-Object System.Text.UTF8Encoding($false)))
}
function Norm([string]$s) { if ($null -eq $s) { return '' }; ($s.Trim() -replace '\s+', ' ') }
function Has-Line([string]$p, [string]$text) {
    $t = Norm $text; $lines = Read-Lines $p
    for ($i = 0; $i -lt $lines.Count; $i++) { if ((Norm $lines[$i]) -eq $t) { return $true } }
    $false
}
function Test-All([string]$p, $items) {
    foreach ($it in @($items)) { if (-not (Has-Line $p $it)) { return $false } }
    $true
}
function Find-Line([string]$p, [string]$anchor) {
    $lines = Read-Lines $p
    $a = Norm $anchor
    if ($a -eq '') { throw 'anchor khali hai' }
    $hits = @()
    for ($i = 0; $i -lt $lines.Count; $i++) { if ((Norm $lines[$i]) -eq $a) { $hits += $i } }
    if ($hits.Count -eq 0) {
        $core = ((($a -split ' ') | ForEach-Object { [regex]::Escape($_) }) -join '\s+')
        for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -match ('^\s*' + $core)) { $hits += $i } }
        if ($hits.Count -eq 0) { for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -match $core) { $hits += $i } } }
    }
    if ($hits.Count -eq 0) { throw "anchor nahi mila: $anchor" }
    ,$hits
}
function Pick-Index([string]$p, [string]$anchor, [switch]$First) {
    $h = Find-Line $p $anchor
    if ($h.Count -gt 1 -and -not $First) {
        throw ("anchor ambiguous (" + $h.Count + " hits, lines " + (($h | ForEach-Object { $_ + 1 }) -join ',') + "): $anchor")
    }
    $h[0]
}
function Ins-Before([string]$p, [string]$anchor, $new, [switch]$First, [switch]$SkipIfPresent) {
    $new = @($new)
    if ($SkipIfPresent -and (Test-All $p $new)) { Write-Host "skip: $anchor"; return }
    $lines = Read-Lines $p
    $i = Pick-Index $p $anchor -First:$First
    $out = @()
    if ($i -gt 0) { $out += @($lines[0..($i - 1)]) }
    $out += $new
    $out += @($lines[$i..($lines.Count - 1)])
    Write-Lines $p $out
    Write-Host ("ins-before line " + ($i + 1) + ": " + $anchor)
}
function Ins-After([string]$p, [string]$anchor, $new, [switch]$First, [switch]$SkipIfPresent) {
    $new = @($new)
    if ($SkipIfPresent -and (Test-All $p $new)) { Write-Host "skip: $anchor"; return }
    $lines = Read-Lines $p
    $i = Pick-Index $p $anchor -First:$First
    $out = @()
    if ($i -gt 0) { $out += @($lines[0..($i - 1)]) }
    $out += @($lines[$i])
    $out += $new
    if ($i -lt $lines.Count - 1) { $out += @($lines[($i + 1)..($lines.Count - 1)]) }
    Write-Lines $p $out
    Write-Host ("ins-after line " + ($i + 1) + ": " + $anchor)
}
function Set-Line([string]$p, [string]$anchor, [string]$text, [switch]$First, [switch]$SkipIfPresent) {
    if ($SkipIfPresent -and (Has-Line $p $text)) { Write-Host "skip: $anchor"; return }
    $lines = Read-Lines $p
    $i = Pick-Index $p $anchor -First:$First
    $lines[$i] = $text
    Write-Lines $p $lines
    Write-Host ("set line " + ($i + 1) + ": " + $anchor)
}
function Del-Line([string]$p, [string]$anchor, [switch]$First) {
    $lines = Read-Lines $p
    $i = Pick-Index $p $anchor -First:$First
    $out = @()
    if ($i -gt 0) { $out += @($lines[0..($i - 1)]) }
    if ($i -lt $lines.Count - 1) { $out += @($lines[($i + 1)..($lines.Count - 1)]) }
    Write-Lines $p $out
    Write-Host ("del line " + ($i + 1) + ": " + $anchor)
}
function SelfTest-Edit {
    $t = Join-Path $env:TEMP ('edit-st-' + [guid]::NewGuid().ToString('N') + '.txt')
    $body = @('package x', '', 'var (', "`tfilePathLbl   uintptr", "`tfileSizeLbl   uintptr", ')', '', 'func f() {', "`tcase A:", '}')
    [IO.File]::WriteAllText($t, ($body -join "`r`n"))
    $ok = $true
    try {
        if ((Pick-Index $t 'filePathLbl uintptr') -ne 3) { throw 'tab tolerance fail' }
        Ins-After $t 'filePathLbl uintptr' @("`tfileArchLbl   uintptr")
        if (-not (Has-Line $t 'fileArchLbl uintptr')) { throw 'insert fail' }
        Ins-After $t 'filePathLbl uintptr' @("`tfileArchLbl   uintptr") -SkipIfPresent
        if ((Get-Content $t).Count -ne 11) { throw 'dup insert' }
        Set-Line $t 'filePathLbl uintptr' "`tfilePathLblX uintptr" -SkipIfPresent
        if (-not (Has-Line $t 'filePathLblX uintptr')) { throw 'set fail' }
        Set-Line $t 'filePathLbl uintptr' "`tfilePathLblX uintptr" -SkipIfPresent
        Ins-Before $t 'package x' @('DUP')
        Ins-Before $t 'package x' @('DUP')
        $amb = $false
        try { Pick-Index $t 'DUP' } catch { if ("$_" -like '*ambiguous*') { $amb = $true } }
        if (-not $amb) { throw 'ambiguity guard fail' }
        Del-Line $t 'fileArchLbl uintptr'
        if (Has-Line $t 'fileArchLbl uintptr') { throw 'del fail' }
    } catch { $ok = $false; Write-Host ("SELFTEST FAIL: " + $_) }
    finally { Remove-Item $t -Force -ErrorAction SilentlyContinue; Remove-Item "$t.bak" -Force -ErrorAction SilentlyContinue }
    if ($ok) { Write-Host 'SELFTEST OK 8/8' } else { throw 'selftest fail - patch rok diya' }
}
