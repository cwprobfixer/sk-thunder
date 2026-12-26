$ErrorActionPreference = "Stop"
$m = "internal\thunder\thunder.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
if ($l -match 'hdrCursor') { "skip: layout" } else {
  $i = ($l | Select-String -SimpleMatch 'for i := 0; i < nSec; i++ {').LineNumber
  if (-not $i) { throw "section loop nahi mila" }
  $add=@("`thdrCursor := int(info.SizeOfHeaders)","`tif hdrCursor <= 0 || hdrCursor > len(data) {","`t`thdrCursor = 0x400","`t}")
  $n=@(); $n+=$l[0..($i-2)]; $n+=$add; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'sz := int\(vsz\)') { "skip: synth" } else {
  $i = ($l | Select-String -SimpleMatch 'chars := binary.LittleEndian.Uint32(data[off+36:])').LineNumber
  if (-not $i) { throw "chars line nahi mili" }
  $add=@(
  "`t`tif rawSz == 0 || rawPtr == 0 {",
  "`t`t`tsz := int(vsz)",
  "`t`t`tif sz > len(data)-hdrCursor {",
  "`t`t`t`tsz = len(data) - hdrCursor",
  "`t`t`t}",
  "`t`t`tif sz < 0 {",
  "`t`t`t`tsz = 0",
  "`t`t`t}",
  "`t`t`trawPtr = uint32(hdrCursor)",
  "`t`t`trawSz = uint32(sz)",
  "`t`t}",
  "`t`tif int(rawPtr)+int(rawSz) > hdrCursor {",
  "`t`t`thdrCursor = int(rawPtr) + int(rawSz)",
  "`t`t}"
  )
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
$s = ($l | Select-String -SimpleMatch 'func detectCompiler(data []byte, info *PEInfo) string {').LineNumber
$e = ($l | Select-String -SimpleMatch 'func (i *PEInfo) String() string {').LineNumber
if (-not $s -or -not $e) { throw "detectCompiler nahi mila" }
$fn=@(
'func detectCompiler(data []byte, info *PEInfo) string {',
"`tswitch {",
"`tcase info.HasCLR:",
"`t`treturn `".NET (CLR)`"",
"`tcase bytes.Contains(data, []byte(`"Go buildinf:`")) && bytes.Contains(data, []byte(`"runtime.goexit`")):",
"`t`treturn `"Go`"",
"`tcase bytes.Contains(data, []byte(`"Embarcadero`")) || bytes.Contains(data, []byte(`"Borland`")) ||",
"`t`tbytes.Contains(data, []byte(`"Delphi`")) || bytes.Contains(data, []byte(`"System.pas`")):",
"`t`treturn `"Delphi / Embarcadero`"",
"`tcase bytes.Contains(data, []byte(`"RSDS`")) && bytes.Contains(data, []byte(`".pdb`")):",
"`t`treturn `"MSVC (Visual Studio)`"",
"`tcase bytes.Contains(data, []byte(`"GCC:`")) || bytes.Contains(data, []byte(`"mingw`")):",
"`t`treturn `"GCC / MinGW`"",
"`tcase bytes.Contains(data, []byte(`"rustc`")):",
"`t`treturn `"Rust`"",
"`tcase bytes.Contains(data, []byte(`"qtmetad`")) || bytes.Contains(data, []byte(`"QWidget`")):",
"`t`treturn `"C++ / Qt`"",
"`t}",
"`treturn `"Maloom nahi (signature nahi mila)`"",
'}',
''
)
$n=@(); $n+=$l[0..($s-2)]; $n+=$fn; $n+=$l[($e-1)..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$w = "cmd\skthunder\main_windows.go"
Copy-Item $w "$w.bak" -Force
$l = Get-Content -LiteralPath $w
if ($l -match 'compNameLbl\s+uintptr') { "skip: vars" } else {
  $i = ($l | Select-String -Pattern '^\s*riskRows\s+\[\]uintptr').LineNumber
  if (-not $i) { throw "var block nahi mila" }
  $add=@("`tcompIconLbl  uintptr","`tcompNameLbl  uintptr","`tcompVerLbl   uintptr","`tcompConfLbl  uintptr")
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $w -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $w
$pairs = @(
  @('label(mainWin, "go", 1112, 492','compIconLbl','label(mainWin, "?", 1112, 492, 52, 44, fontTitle, colAccent, brushPanel)'),
  @('panelLabel(mainWin, "Go", 1180, 490','compNameLbl','panelLabel(mainWin, "Maloom nahi", 1180, 490, 220, 28, fontMain)'),
  @('mutedLabel(mainWin, "Go 1.22.5','compVerLbl','mutedLabel(mainWin, "", 1180, 520, 180, 22)'),
  @('panelLabel(mainWin, "98%", 1460, 512','compConfLbl','panelLabel(mainWin, "—", 1460, 512, 80, 30, fontTitle)')
)
foreach ($pr in $pairs) {
  if ($l -match ($pr[1] + ' = ')) { continue }
  $i = ($l | Select-String -SimpleMatch $pr[0]).LineNumber
  if (-not $i) { throw ("label nahi mili: " + $pr[0]) }
  $new=@("func() uintptr {","`t`t" + $pr[1] + " = " + $pr[2],"`t`treturn " + $pr[1],"`t}(),")
  $n=@(); $n+=$l[0..($i-2)]; $n+=$new; $n+=$l[$i..($l.Count-1)]
  $l = $n
}
Set-Content -LiteralPath $w -Value $l -Encoding UTF8
$l = Get-Content -LiteralPath $w
if ($l -match 'func compilerIcon') { "skip: icon" } else {
  $i = ($l | Select-String -SimpleMatch 'func applyParsed(info *thunder.PEInfo) {').LineNumber
  if (-not $i) { throw "applyParsed nahi mila" }
  $add=@(
  'func compilerIcon(c string) string {',
  "`tswitch {",
  "`tcase c == `"Go`":",
  "`t`treturn `"go`"",
  "`tcase strings.HasPrefix(c, `"Delphi`"):",
  "`t`treturn `"D`"",
  "`tcase strings.HasPrefix(c, `"MSVC`"):",
  "`t`treturn `"MS`"",
  "`tcase strings.HasPrefix(c, `".NET`"):",
  "`t`treturn `".N`"",
  "`tcase strings.HasPrefix(c, `"Rust`"):",
  "`t`treturn `"rs`"",
  "`tcase strings.HasPrefix(c, `"C++`"):",
  "`t`treturn `"C++`"",
  "`t}",
  "`treturn `"?`"",
  '}',
  ''
  )
  $n=@(); $n+=$l[0..($i-2)]; $n+=$add; $n+=$l[($i-1)..($l.Count-1)]
  Set-Content -LiteralPath $w -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $w
if ($l -match 'compilerIcon\(info.Compiler\)') { "skip: set" } else {
  $i = ($l | Select-String -SimpleMatch 'setText(filePathLbl, info.Path)').LineNumber
  if (-not $i) { throw "applyParsed anchor nahi mila" }
  $add=@(
  "`tsetText(compIconLbl, compilerIcon(info.Compiler))",
  "`tsetText(compNameLbl, info.Compiler)",
  "`tsetText(compVerLbl, `"`")",
  "`tif strings.HasPrefix(info.Compiler, `"Maloom`") {",
  "`t`tsetText(compConfLbl, `"—`")",
  "`t} else {",
  "`t`tsetText(compConfLbl, `"85%`")",
  "`t}"
  )
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $w -Value $n -Encoding UTF8
}
"PATCH OK"
