# scripts/edit.ps1 - safe line helpers. $i 0-based hai, is liye off-by-one nahi hota.
function Read-Lines($p) { return @(Get-Content -LiteralPath $p -Encoding UTF8) }
function Save-Lines($p, $d) { Set-Content -LiteralPath $p -Value $d -Encoding UTF8 }
function Find-Line($d, $anchor) {
    for ($i = 0; $i -lt $d.Count; $i++) { if ($d[$i].Contains($anchor)) { return $i } }
    return -1
}
function Has-Line($p, $anchor) {
    $d = Read-Lines $p
    return ((Find-Line $d $anchor) -ge 0)
}
function Ins-Before($p, $anchor, [string[]]$new) {
    $d = Read-Lines $p
    $i = Find-Line $d $anchor
    if ($i -lt 0) { throw "anchor nahi mila: $anchor" }
    $out = @()
    if ($i -gt 0) { $out += $d[0..($i - 1)] }
    $out += $new
    $out += $d[$i..($d.Count - 1)]
    Save-Lines $p $out
    return $i
}
function Ins-After($p, $anchor, [string[]]$new) {
    $d = Read-Lines $p
    $i = Find-Line $d $anchor
    if ($i -lt 0) { throw "anchor nahi mila: $anchor" }
    $out = @()
    $out += $d[0..$i]
    $out += $new
    if ($i + 1 -le $d.Count - 1) { $out += $d[($i + 1)..($d.Count - 1)] }
    Save-Lines $p $out
    return $i
}
function Set-Line($p, $anchor, [string]$new) {
    $d = Read-Lines $p
    $i = Find-Line $d $anchor
    if ($i -lt 0) { throw "anchor nahi mila: $anchor" }
    $d[$i] = $new
    Save-Lines $p $d
    return $i
}
function Del-Line($p, $anchor) {
    $d = Read-Lines $p
    $i = Find-Line $d $anchor
    if ($i -lt 0) { throw "anchor nahi mila: $anchor" }
    $out = @()
    if ($i -gt 0) { $out += $d[0..($i - 1)] }
    if ($i + 1 -le $d.Count - 1) { $out += $d[($i + 1)..($d.Count - 1)] }
    Save-Lines $p $out
    return $i
}
function SelfTest-Edit {
    $tmp = Join-Path $env:TEMP "edittest.txt"
    Set-Content $tmp -Value @("a", "b", "c") -Encoding UTF8
    Ins-After $tmp "a" @("x") | Out-Null
    $d = Get-Content $tmp
    if ($d[1] -ne "x") { throw "Ins-After FAIL" }
    Set-Content $tmp -Value @("a", "b", "c") -Encoding UTF8
    Ins-Before $tmp "b" @("y") | Out-Null
    $d = Get-Content $tmp
    if ($d[1] -ne "y") { throw "Ins-Before FAIL" }
    Remove-Item $tmp -Force
    "edit.ps1 self-test PASS"
}
