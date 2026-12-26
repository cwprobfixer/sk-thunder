$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
$s = ($l | Select-String -SimpleMatch 'func drawMap(di *drawItem) {').LineNumber
$e = ($l | Select-String -SimpleMatch 'func mapJump() {').LineNumber
if (-not $s -or -not $e) { throw "drawMap/mapJump nahi mila main_windows me" }
$new = @(
'func drawMap(di *drawItem) {',
"`tr := di.rcItem",
"`tprocFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&r)), brushBg)",
"`tedge := rect{left: r.left, top: r.top, right: r.left + 1, bottom: r.bottom}",
"`tprocFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&edge)), brushPan2)",
"`tif parsed == nil {",
"`t`treturn",
"`t}",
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
"`t`trr := rect{left: r.left + 4, top: y, right: r.right - 3, bottom: y + 2}",
"`t`tprocFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)",
"`t}",
"`ttop := r.top + int32(float64(disasmOffset)/float64(n)*float64(h))",
"`tview := int32(float64(disasmPageRows*thunder.RowBytes) / float64(n) * float64(h))",
"`tif view < 3 {",
"`t`tview = 3",
"`t}",
"`tif top+view > r.bottom {",
"`t`ttop = r.bottom - view",
"`t}",
"`trr := rect{left: r.left, top: top, right: r.right, bottom: top + view}",
"`tprocFrameRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)",
'}',
''
)
$n = @(); $n += $l[0..($s-2)]; $n += $new; $n += $l[($e-1)..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
if ($d -match 'procInvalidateRect.Call\(mapBox') { "skip: invalidate" } else {
  $i = ($d | Select-String -Pattern '^func renderDisasm\(').LineNumber
  if (-not $i) { throw "renderDisasm nahi mila" }
  $add = @("`tif mapBox != 0 {", "`t`tprocInvalidateRect.Call(mapBox, 0, 0)", "`t}")
  $n2 = @(); $n2 += $d[0..($i-1)]; $n2 += $add; $n2 += $d[$i..($d.Count-1)]
  Set-Content -LiteralPath $p -Value $n2 -Encoding UTF8
}
"PATCH OK"
