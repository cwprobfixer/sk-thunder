$ErrorActionPreference = "Stop"
$w = "cmd\skthunder\main_windows.go"
Copy-Item $w "$w.bak" -Force
$d = Get-Content -LiteralPath $w
$i = ($d | Select-String -SimpleMatch 'func drawMap(di *drawItem) {').LineNumber
if (-not $i) { throw "drawMap nahi mila" }
if ($d[$i] -notmatch 'brushPan2') {
  $d[$i] = $d[$i] -replace 'brushBg', 'brushPan2'
  $d[$i+2] = $d[$i+2] -replace 'brushPan2', 'brushAcc'
  Set-Content -LiteralPath $w -Value $d -Encoding UTF8
  "map bg aur edge badal diye"
} else { "pehle se badla hua" }
"PATCH OK"
