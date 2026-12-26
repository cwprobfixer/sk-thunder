$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmBox = control(parent, "RICHEDIT50W"').LineNumber
if (-not $i) { throw "disasmBox nahi mila" }
"ab: " + $d[$i-1]
if ($d[$i-1] -match '\b950\b') { $d[$i-1] = $d[$i-1] -replace '\b950\b', '924' }
Set-Content -LiteralPath $p -Value $d -Encoding UTF8
$d = Get-Content -LiteralPath $p
if ($d -match 'brushBg\)\s*$' -and $d -match 'di.rcItem' ) { " " }
$s = ($d | Select-String -SimpleMatch 'func drawMap(di *drawItem) {').LineNumber
$e = ($d | Select-String -SimpleMatch 'func mapJump() {').LineNumber
if (-not $s -or -not $e) { throw "drawMap/mapJump nahi mila" }
$new = @(
'func drawMap(di *drawItem) {',
"`tr := di.rcItem",
"`tprocFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&r)), brushBg)",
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
''
)
$n = @(); $n += $d[0..($s-2)]; $n += $new; $n += $d[($e-1)..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
"PATCH OK"
