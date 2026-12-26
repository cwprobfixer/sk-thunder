$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
$i = ($l | Select-String -SimpleMatch 'const cfmColor = 0x40000000').LineNumber
if (-not $i) { throw "cfmColor nahi mila" }
$add = @('const cfmBackColor = 0x04000000', '', 'func setCharBack(hw uintptr, from, to int, col uintptr) {', "`tif hw == 0 || to <= from {", "`t`treturn", "`t}", "`tcr := charRange{cpMin: int32(from), cpMax: int32(to)}", "`tprocSendMessageW.Call(hw, 0x0437, 0, uintptr(unsafe.Pointer(&cr)))", "`tcf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmBackColor, crBackColor: uint32(col)}", "`tprocSendMessageW.Call(hw, 0x0444, 1, uintptr(unsafe.Pointer(&cf)))", '}', '')
$n = @(); $n += $l[0..($i-1)]; $n += $add; $n += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'logLines     []string').LineNumber
if (-not $i) { throw "var block nahi mila" }
$n = @(); $n += $d[0..($i-1)]; $n += "`tjumpMark     = -1"; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'for _, ln := range lines {').LineNumber
if (-not $i) { throw "loop nahi mila" }
$d[$i-1] = "`tfor idx, ln := range lines {"
$hl = @(
"`t`t`trowOff := disasmOffset + idx*thunder.RowBytes",
"`t`t`thitRow := false",
"`t`t`tfor _, h := range disasmHits {",
"`t`t`t`tif h >= rowOff && h < rowOff+thunder.RowBytes {",
"`t`t`t`t`thitRow = true",
"`t`t`t`t`tbreak",
"`t`t`t`t}",
"`t`t`t}",
"`t`t`tif hitRow {",
"`t`t`t`tsetCharBack(disasmBox, pos, pos+n, rgb(20, 48, 64))",
"`t`t`t}",
"`t`t`tif jumpMark >= 0 && jumpMark == rowOff {",
"`t`t`t`tsetCharBack(disasmBox, pos, pos+n, rgb(30, 70, 90))",
"`t`t`t}"
)
$n = @(); $n += $d[0..($i-1)]; $n += $hl; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmOffset = int(v) &^ 15').LineNumber
if (-not $i) { throw "jump line nahi mili" }
$n = @(); $n += $d[0..($i-1)]; $n += "`tjumpMark = disasmOffset"; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmOffset = next').LineNumber
if (-not $i) { throw "page line nahi mili" }
$n = @(); $n += $d[0..($i-1)]; $n += "`tjumpMark = -1"; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
"PATCH OK"
