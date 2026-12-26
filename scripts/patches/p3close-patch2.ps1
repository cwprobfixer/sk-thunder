$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
$i = ($l | Select-String -SimpleMatch 'procBringToTop       = user32.NewProc').LineNumber
if (-not $i) { throw "procBringToTop nahi mila" }
$n = @(); $n += $l[0..($i-1)]; $n += "`tprocLoadCursorW     = user32.NewProc(`"LoadCursorW`")"; $n += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$l = Get-Content -LiteralPath $m
$i = ($l | Select-String -SimpleMatch 'wc := wndClassEx{').LineNumber
if (-not $i) { throw "wc line nahi mili" }
$n = @(); $n += $l[0..($i-2)]; $n += "`tcursor, _, _ := procLoadCursorW.Call(0, 32512)"; $n += ($l[$i-1] -replace 'hbrBackground: brushBg,', 'hbrBackground: brushBg, hCursor: cursor,'); $n += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
"PATCH OK"
