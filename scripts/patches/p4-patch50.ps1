$ErrorActionPreference = "Stop"
$f = "cmd\skthunder\main_windows.go"
Copy-Item $f "$f.bak" -Force
$l = Get-Content -LiteralPath $f
$i = ($l | Select-String -SimpleMatch 'procDefWindowProcW' | Select-Object -First 1).LineNumber
if (-not $i) { throw "procDefWindowProcW nahi mila" }
$add = @("`tprocSetWindowLongPtrW = user32.NewProc(`"SetWindowLongPtrW`")", "`tprocCallWindowProcW   = user32.NewProc(`"CallWindowProcW`")")
$new = @(); $new += $l[0..($i-1)]; $new += $add; $new += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $f -Value $new -Encoding UTF8
$l = Get-Content -LiteralPath $f
$i = ($l | Select-String -SimpleMatch 'var wndProcCallback = syscall.NewCallback(wndProc)').LineNumber
if (-not $i) { throw "wndProcCallback nahi mila" }
$blk = @(
'',
'var buildOutOldProc uintptr',
'var buildOutProcCallback = syscall.NewCallback(buildOutWndProc)',
'',
'func buildOutWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {',
"`tr, _, _ := procCallWindowProcW.Call(buildOutOldProc, hwnd, uintptr(message), wParam, lParam)",
"`tif message == 0x0202 || message == 0x0203 {",
"`t`tbuildOpenErrorAt()",
"`t}",
"`treturn r",
'}'
)
$new = @(); $new += $l[0..($i-1)]; $new += $blk; $new += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $f -Value $new -Encoding UTF8
$g = "cmd\skthunder\build_pane.go"
Copy-Item $g "$g.bak" -Force
$m = Get-Content -LiteralPath $g
$j = ($m | Select-String -SimpleMatch 'buildOut = control(parent, "EDIT"').LineNumber
if (-not $j) { throw "buildOut creation nahi mili" }
$hook = @("`tbuildOutOldProc, _, _ = procSetWindowLongPtrW.Call(buildOut, ^uintptr(3), buildOutProcCallback)")
$new = @(); $new += $m[0..($j-1)]; $new += $hook; $new += $m[$j..($m.Count-1)]
Set-Content -LiteralPath $g -Value $new -Encoding UTF8
"PATCH OK"
