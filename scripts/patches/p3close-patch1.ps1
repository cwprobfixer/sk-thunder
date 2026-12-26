$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
$i = ($l | Select-String -SimpleMatch 'func registerClass(name string) {').LineNumber
if (-not $i) { throw "registerClass nahi mila" }
$blk = @(
'type charRange struct{ cpMin, cpMax int32 }',
'type charFormat2 struct {',
"`tcbSize          uint32",
"`tdwMask          uint32",
"`tdwEffects       uint32",
"`tyHeight         int32",
"`tyOffset         int32",
"`tcrTextColor     uint32",
"`tbCharSet        byte",
"`tbPitchAndFamily byte",
"`tszFaceName      [32]uint16",
"`tdwWeight        uint16",
"`tsSpacing        uint16",
"`tcrBackColor     uint32",
"`tlcid            uint32",
"`tdwReserved      uint32",
"`tsStyle          int16",
"`twKerning        uint16",
"`tbUnderlineType  byte",
"`tbAnimation      byte",
"`tbRevAuthor      byte",
"`tbUnderlineColor byte",
'}',
'',
'const cfmColor = 0x40000000',
'',
'func setCharColor(hw uintptr, from, to int, col uintptr) {',
"`tif hw == 0 || to <= from {",
"`t`treturn",
"`t}",
"`tcr := charRange{cpMin: int32(from), cpMax: int32(to)}",
"`tprocSendMessageW.Call(hw, 0x0437, 0, uintptr(unsafe.Pointer(&cr)))",
"`tcf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmColor, crTextColor: uint32(col)}",
"`tprocSendMessageW.Call(hw, 0x0444, 1, uintptr(unsafe.Pointer(&cf)))",
'}',
'',
'func setCharFormatAll(hw uintptr, col uintptr) {',
"`tcf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmColor, crTextColor: uint32(col)}",
"`tprocSendMessageW.Call(hw, 0x0444, 4, uintptr(unsafe.Pointer(&cf)))",
'}',
'',
'func loadRichEdit() {',
"`t_, _ = syscall.LoadLibrary(`"Msftedit.dll`")",
'}',
''
)
$n = @(); $n += $l[0..($i-1)]; $n += $blk; $n += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$l = Get-Content -LiteralPath $m
$i = ($l | Select-String -SimpleMatch 'registerClass("SKThunderMain")').LineNumber
if (-not $i) { throw "registerClass call nahi mila" }
$n = @(); $n += $l[0..($i-1)]; $n += "`tloadRichEdit()"; $n += $l[$i..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'disasmBox = control(parent, "EDIT"').LineNumber
if (-not $i) { throw "disasmBox creation nahi mili" }
$d[$i-1] = "`tdisasmBox = control(parent, `"RICHEDIT50W`", `"`", esMultiline|esReadOnly|wsVScroll|0x80, 282, 246, 950, 516, idDisasmBox, fontMono)"
$add = @("`tprocSendMessageW.Call(disasmBox, 0x0443, 0, colEdit)", "`tsetCharFormatAll(disasmBox, colText)")
$n = @(); $n += $d[0..($i-1)]; $n += $add; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$i = ($d | Select-String -SimpleMatch 'setText(disasmBox, b.String())').LineNumber
if (-not $i) { throw "render setText nahi mila" }
$n = @(); $n += $d[0..($i-1)]; $n += "`tcolorizeDisasm()"; $n += $d[$i..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$fn = @(
'func isHexDigit(c byte) bool {',
"`treturn (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f') || c == 'x'",
'}',
'',
'func colorizeDisasm() {',
"`tif disasmBox == 0 {",
"`t`treturn",
"`t}",
"`ttext := getText(disasmBox)",
"`tlines := strings.Split(text, `"\r\n`")",
"`tpos := 0",
"`tfor _, ln := range lines {",
"`t`tn := len(ln)",
"`t`tif n > 90 {",
"`t`t`tseg := func(a, b int, col uintptr) {",
"`t`t`t`tif a < 0 {",
"`t`t`t`t`ta = 0",
"`t`t`t`t}",
"`t`t`t`tif b > n {",
"`t`t`t`t`tb = n",
"`t`t`t`t}",
"`t`t`t`tsetCharColor(disasmBox, pos+a, pos+b, col)",
"`t`t`t}",
"`t`t`tseg(0, 19, colMuted)",
"`t`t`tseg(21, 69, rgb(120, 142, 158))",
"`t`t`tseg(71, 87, rgb(146, 168, 146))",
"`t`t`tseg(90, 105, colAccent)",
"`t`t`tseg(106, n, colText)",
"`t`t`tfor k := 106; k < n; k++ {",
"`t`t`t`tif isHexDigit(ln[k]) {",
"`t`t`t`t`tj := k",
"`t`t`t`t`tfor j < n && isHexDigit(ln[j]) {",
"`t`t`t`t`t`tj++",
"`t`t`t`t`t}",
"`t`t`t`t`tif j-k >= 2 {",
"`t`t`t`t`t`tsetCharColor(disasmBox, pos+k, pos+j, colAmber)",
"`t`t`t`t`t}",
"`t`t`t`t`tk = j",
"`t`t`t`t}",
"`t`t`t}",
"`t`t}",
"`t`tpos += n + 2",
"`t}",
'}',
''
)
$i = ($d | Select-String -SimpleMatch 'func renderDisasm() {').LineNumber
if (-not $i) { throw "renderDisasm nahi mila" }
$n = @(); $n += $d[0..($i-2)]; $n += $fn; $n += $d[($i-1)..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
"PATCH OK"
