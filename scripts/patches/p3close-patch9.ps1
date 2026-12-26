$ErrorActionPreference = "Stop"
$w = "cmd\skthunder\main_windows.go"
Copy-Item $w "$w.bak" -Force
$l = Get-Content -LiteralPath $w
if ($l -match ', \^uintptr\(3\), disasmBoxProcCallback') { "skip: index" } else {
  $i = ($l | Select-String -SimpleMatch ', 3, disasmBoxProcCallback').LineNumber
  if ($i) { $l[$i-1] = $l[$i-1] -replace ', 3, disasmBoxProcCallback', ', ^uintptr(3), disasmBoxProcCallback' }
  $j = ($l | Select-String -SimpleMatch ', 3, buildOutProcCallback').LineNumber
  if ($j) { $l[$j-1] = $l[$j-1] -replace ', 3, buildOutProcCallback', ', ^uintptr(3), buildOutProcCallback' }
  Set-Content -LiteralPath $w -Value $l -Encoding UTF8
}
$l = Get-Content -LiteralPath $w
if ($l -match 'Wheel fallback') { "skip: wheel" } else {
  $i = ($l | Select-String -SimpleMatch 'case wmDrawItem:').LineNumber
  if (-not $i) { throw "wmDrawItem nahi mila" }
  $add=@(
  "`tcase 0x020A: // Wheel fallback: box focus na ho to bhi scroll chale.",
  "`t`tif currentPane == `"Disasm`" && parsed != nil {",
  "`t`t`td := int(int16(wParam >> 16))",
  "`t`t`tif d > 0 {",
  "`t`t`t`tscrollDisasm(-3)",
  "`t`t`t} else {",
  "`t`t`t`tscrollDisasm(3)",
  "`t`t`t}",
  "`t`t`treturn 0",
  "`t`t}"
  )
  $n=@(); $n+=$l[0..($i-2)]; $n+=$add; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $w -Value $n -Encoding UTF8
}
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'countLbl = mutedLabel(parent, "Showing 0 of 0"').LineNumber
if ($i -and ($d[$i-1] -notmatch '930, 772')) { $d[$i-1] = $d[$i-1] -replace '1000, 772, 220, 22', '930, 772, 290, 22'; Set-Content -LiteralPath $p -Value $d -Encoding UTF8 }
"PATCH OK"
