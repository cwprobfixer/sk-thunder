$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
$seen=@{}; $n=@()
foreach($x in $l){ if($x -match '^\s*proc(GetCursorPos|ScreenToClient|GetClientRect)\s+='){ $k=$x.Trim(); if($seen[$k]){continue}; $seen[$k]=1 }; $n+=$x }
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$l = Get-Content -LiteralPath $m
if ($l -match '^\s*case "map":') { "skip: case map" } else {
  $i = ($l | Select-String -Pattern '^\s*case "secondary":').LineNumber
  if (-not $i) { throw "case secondary nahi mila" }
  $n=@(); $n+=$l[0..($i-2)]; $n+="`tcase `"map`":"; $n+="`t`tbrush = brushBg"; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'if kind == "map"') { "skip: map draw" } else {
  $i = ($l | Select-String -SimpleMatch 'procFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&di.rcItem)), brush)').LineNumber
  if (-not $i) { throw "fillRect nahi mila" }
  $add=@("`tif kind == `"map`" {","`t`tdrawMap(di)","`t`treturn","`t}")
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match '^func drawMap\(') { "skip: drawMap" } else {
  $fn=@(
  'func drawMap(di *drawItem) {',
  "`tif parsed == nil {",
  "`t`treturn",
  "`t}",
  "`tr := di.rcItem",
  "`th := int(r.bottom - r.top)",
  "`tif h <= 0 {",
  "`t`treturn",
  "`t}",
  "`tn := len(parsed.Data)",
  "`tif n <= 0 {",
  "`t`treturn",
  "`t}",
  "`tfor _, hit := range disasmHits {",
  "`t`ty := r.top + int32(float64(hit)/float64(n)*float64(h))",
  "`t`trr := rect{left: r.left + 3, top: y, right: r.right - 3, bottom: y + 1}",
  "`t`tprocFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)",
  "`t}",
  "`ttop := r.top + int32(float64(disasmOffset)/float64(n)*float64(h))",
  "`tview := int32(float64(disasmPageRows*thunder.RowBytes) / float64(n) * float64(h))",
  "`tif view < 3 {",
  "`t`tview = 3",
  "`t}",
  "`trr := rect{left: r.left, top: top, right: r.right, bottom: top + view}",
  "`tprocFrameRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)",
  '}',
  '',
  'func mapJump() {',
  "`tif parsed == nil || mapBox == 0 {",
  "`t`treturn",
  "`t}",
  "`tvar pt struct{ x, y int32 }",
  "`tprocGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))",
  "`tprocScreenToClient.Call(mapBox, uintptr(unsafe.Pointer(&pt)))",
  "`tvar rc rect",
  "`tprocGetClientRect.Call(mapBox, uintptr(unsafe.Pointer(&rc)))",
  "`th := int(rc.bottom)",
  "`tif h <= 0 {",
  "`t`treturn",
  "`t}",
  "`toff := int(float64(pt.y) / float64(h) * float64(len(parsed.Data)))",
  "`tdisasmOffset = (off / thunder.RowBytes) * thunder.RowBytes",
  "`tjumpMark = disasmOffset",
  "`tdisasmSel = -1",
  "`trenderDisasm()",
  '}',
  ''
  )
  $i = ($l | Select-String -SimpleMatch 'func wndProc(hwnd uintptr').LineNumber
  if (-not $i) { throw "wndProc nahi mila" }
  $n=@(); $n+=$l[0..($i-2)]; $n+=$fn; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'case id == 650:') { "skip: case 650" } else {
  $i = ($l | Select-String -SimpleMatch 'case id == 648:').LineNumber
  if (-not $i) { throw "case 648 nahi mila" }
  $n=@(); $n+=$l[0..($i-1)]; $n+="`tcase id == 650:"; $n+="`t`tmapJump()"; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
if ($d -match 'mapBox\s+uintptr') { "skip: mapBox var" } else {
  $i = ($d | Select-String -SimpleMatch 'logLines     []string').LineNumber
  if (-not $i) { throw "var block nahi mila" }
  $n=@(); $n+=$d[0..($i-1)]; $n+="`tmapBox       uintptr"; $n+=$d[$i..($d.Count-1)]
  Set-Content -LiteralPath $p -Value $n -Encoding UTF8
}
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmBox = control(parent, "RICHEDIT50W"').LineNumber
if (-not $i) { throw "disasmBox nahi mila" }
if ($d[$i-1] -match '950, 516') { $d[$i-1] = $d[$i-1] -replace '950, 516', '924, 516' }
if ($d -match 'mapBox = button') { "skip: mapBox ctrl" } else {
  $n=@(); $n+=$d[0..($i-1)]; $n+="`tmapBox = button(parent, `"`", 1212, 246, 24, 516, 650, `"map`")"; $n+=$d[$i..($d.Count-1)]
  $d = $n
}
$i = ($d | Select-String -SimpleMatch 'g = append(g, disasmBox').LineNumber
if (-not $i) { throw "group append nahi mila" }
if ($d[$i-1] -notmatch 'mapBox') { $d[$i-1] = $d[$i-1] -replace 'g = append\(g, disasmBox', 'g = append(g, disasmBox, mapBox' }
Set-Content -LiteralPath $p -Value $d -Encoding UTF8
"PATCH OK"
