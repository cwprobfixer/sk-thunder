$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
if ($l -match 'disasmBoxWndProc') { "skip: subclass" } else {
  $i = ($l | Select-String -SimpleMatch 'func buildOutWndProc(hwnd uintptr').LineNumber
  if (-not $i) { throw "buildOutWndProc nahi mila" }
  $add=@(
  'var disasmBoxOldProc uintptr',
  'var disasmBoxProcCallback = syscall.NewCallback(disasmBoxWndProc)',
  '',
  'func disasmBoxWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {',
  "`tswitch message {",
  "`tcase 0x020A:",
  "`t`td := int(int16(wParam >> 16))",
  "`t`tif d > 0 {",
  "`t`t`tscrollDisasm(-3)",
  "`t`t} else {",
  "`t`t`tscrollDisasm(3)",
  "`t`t}",
  "`t`treturn 0",
  "`tcase 0x0100:",
  "`t`tswitch wParam {",
  "`t`tcase 0x21:",
  "`t`t`tscrollDisasm(-disasmPageRows)",
  "`t`t`treturn 0",
  "`t`tcase 0x22:",
  "`t`t`tscrollDisasm(disasmPageRows)",
  "`t`t`treturn 0",
  "`t`tcase 0x24:",
  "`t`t`tscrollDisasm(-1 << 24)",
  "`t`t`treturn 0",
  "`t`tcase 0x23:",
  "`t`t`tscrollDisasm(1 << 24)",
  "`t`t`treturn 0",
  "`t`t}",
  "`t}",
  "`tr, _, _ := procCallWindowProcW.Call(disasmBoxOldProc, hwnd, uintptr(message), wParam, lParam)",
  "`treturn r",
  '}',
  ''
  )
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
if ($d -match 'func scrollDisasm\(') { "skip: scrollDisasm" } else {
  $i = ($d | Select-String -SimpleMatch 'func disasmPage(').LineNumber
  if (-not $i) { throw "disasmPage nahi mila" }
  $add=@(
  'func scrollDisasm(rows int) {',
  "`tif parsed == nil {",
  "`t`treturn",
  "`t}",
  "`toff := disasmOffset + rows*thunder.RowBytes",
  "`tif off < 0 {",
  "`t`toff = 0",
  "`t}",
  "`tif m := len(parsed.Data) - 1; off > m {",
  "`t`toff = m",
  "`t}",
  "`tdisasmOffset = (off / thunder.RowBytes) * thunder.RowBytes",
  "`trenderDisasm()",
  '}',
  ''
  )
  $n=@(); $n+=$d[0..($i-1)]; $n+=$add; $n+=$d[$i..($d.Count-1)]
  Set-Content -LiteralPath $p -Value $n -Encoding UTF8
}
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmBox = control(parent, "RICHEDIT50W"').LineNumber
if (-not $i) { throw "disasmBox nahi mila" }
$d[$i-1] = $d[$i-1] -replace 'esReadOnly\|wsVScroll', 'esReadOnly'
if ($d -match 'disasmBoxOldProc, _, _ =') { "skip: hook" } else {
  $n=@(); $n+=$d[0..($i-1)]; $n+="`tdisasmBoxOldProc, _, _ = procSetWindowLongPtrW.Call(disasmBox, 3, disasmBoxProcCallback)"; $n+=$d[$i..($d.Count-1)]
  Set-Content -LiteralPath $p -Value $n -Encoding UTF8
}
"PATCH OK"
