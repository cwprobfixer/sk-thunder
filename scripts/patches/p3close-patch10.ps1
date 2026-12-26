$ErrorActionPreference = "Stop"
$w = "cmd\skthunder\main_windows.go"
Copy-Item $w "$w.bak" -Force
$l = Get-Content -LiteralPath $w
if ($l -match 'wheel loop') { "skip: loop" } else {
  $i = ($l | Select-String -SimpleMatch 'if m.message == 0x0100 && m.wParam == 13 && currentPane == "Disasm" {').LineNumber
  if (-not $i) { throw "enter block nahi mila" }
  $add=@(
  "`t`t// wheel loop: subclass par bharosa nahi, seedha yahan pakadte hain.",
  "`t`tif m.message == 0x020A && currentPane == `"Disasm`" && parsed != nil {",
  "`t`t`td := int(int16(m.wParam >> 16))",
  "`t`t`tif d > 0 {",
  "`t`t`t`tscrollDisasm(-3)",
  "`t`t`t} else {",
  "`t`t`t`tscrollDisasm(3)",
  "`t`t`t}",
  "`t`t`tcontinue",
  "`t`t}",
  "`t`tif m.message == 0x0100 && currentPane == `"Disasm`" && parsed != nil {",
  "`t`t`tswitch m.wParam {",
  "`t`t`tcase 0x21:",
  "`t`t`t`tscrollDisasm(-disasmPageRows)",
  "`t`t`t`tcontinue",
  "`t`t`tcase 0x22:",
  "`t`t`t`tscrollDisasm(disasmPageRows)",
  "`t`t`t`tcontinue",
  "`t`t`tcase 0x24:",
  "`t`t`t`tscrollDisasm(-1 << 24)",
  "`t`t`t`tcontinue",
  "`t`t`tcase 0x23:",
  "`t`t`t`tscrollDisasm(1 << 24)",
  "`t`t`t`tcontinue",
  "`t`t`t}",
  "`t`t}"
  )
  $n=@(); $n+=$l[0..($i-2)]; $n+=$add; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $w -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $w
if ($l -match 'Pointer\(&r\)\), brushAcc\)') { "skip: border" } else {
  $i = ($l | Select-String -SimpleMatch 'procFrameRect.Call(di.hDC, uintptr(unsafe.Pointer(&r)), brushAccD)').LineNumber
  if (-not $i) { throw "map frame nahi mila" }
  $l[$i-1] = $l[$i-1] -replace 'brushAccD', 'brushAcc'
  Set-Content -LiteralPath $w -Value $l -Encoding UTF8
}
"PATCH OK"
