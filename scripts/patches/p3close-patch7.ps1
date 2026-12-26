$ErrorActionPreference = "Stop"
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$l = Get-Content -LiteralPath $m
if ($l -match 'stringsGroup\s+\[\]uintptr') { "skip: vars" } else {
  $i = ($l | Select-String -Pattern '^\s*otherGroup\s+\[\]uintptr').LineNumber
  if (-not $i) { throw "var block nahi mila" }
  $add=@("`tstringsGroup   []uintptr","`tstringRows2    []uintptr","`tedFilterS      uintptr","`tstringsCountLbl  uintptr","`tstringsFooterLbl uintptr","`tinspStrCountLbl  uintptr","`tinspStrFootLbl   uintptr")
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'inspStrCountLbl = mutedLabel') { "skip: insp count" } else {
  $i = ($l | Select-String -SimpleMatch 'mutedLabel(mainWin, "1,284 found"').LineNumber
  if (-not $i) { throw "count label nahi mila" }
  $new=@("func() uintptr {","`t`tinspStrCountLbl = mutedLabel(mainWin, `"1,284 found`", 370, 640, 100, 22)","`t`treturn inspStrCountLbl","`t}(),")
  $n=@(); $n+=$l[0..($i-2)]; $n+=$new; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'inspStrFootLbl = mutedLabel') { "skip: insp foot" } else {
  $i = ($l | Select-String -SimpleMatch 'mutedLabel(mainWin, "Showing 6 of 1,284"').LineNumber
  if (-not $i) { throw "footer label nahi mila" }
  $new=@("func() uintptr {","`t`tinspStrFootLbl = mutedLabel(mainWin, `"Showing 6 of 1,284`", 282, 842, 180, 22)","`t`treturn inspStrFootLbl","`t}(),")
  $n=@(); $n+=$l[0..($i-2)]; $n+=$new; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'stringsGroup = append') { "skip: strings layout" } else {
  $i = ($l | Select-String -SimpleMatch 'otherGroup = []uintptr{panelLabel(mainWin, "", 262, 126, 818, 560, fontMain)').LineNumber
  if (-not $i) { throw "otherGroup line nahi mili" }
  $blk=@(
  "`tstringsGroup = append(stringsGroup,",
  "`t`tpanelLabel(mainWin, `"`", 262, 126, 818, 720, fontMain),",
  "`t`tpanelLabel(mainWin, `"Strings`", 282, 140, 100, 26, fontMain),",
  "`t`tfunc() uintptr {",
  "`t`t`tstringsCountLbl = mutedLabel(mainWin, `"0 found`", 370, 144, 200, 22)",
  "`t`t`treturn stringsCountLbl",
  "`t`t}(),",
  "`t)",
  "`tedFilterS = edit(mainWin, `"`", 800, 138, 240, 28, 651)",
  "`tstringsGroup = append(stringsGroup,",
  "`t`tedFilterS,",
  "`t`tlabel(mainWin, `"Filter strings...`", 812, 143, 160, 20, fontSmall, colMuted, brushEdit),",
  "`t`tmutedLabel(mainWin, `"ADDRESS`", 282, 174, 110, 20),",
  "`t`tmutedLabel(mainWin, `"STRING`", 410, 174, 300, 20),",
  "`t`tmutedLabel(mainWin, `"TYPE`", 850, 174, 80, 20),",
  "`t`tmutedLabel(mainWin, `"LENGTH`", 970, 174, 80, 20),",
  "`t)",
  "`tfor i := 0; i < 14; i++ {",
  "`t`thw := button(mainWin, `"`", 282, 200+i*26, 778, 24, 520+i, `"row`")",
  "`t`tprocSendMessageW.Call(hw, wmSetFont, fontMono, 1)",
  "`t`tstringRows2 = append(stringRows2, hw)",
  "`t`tstringsGroup = append(stringsGroup, hw)",
  "`t}",
  "`tstringsGroup = append(stringsGroup,",
  "`t`tfunc() uintptr {",
  "`t`t`tstringsFooterLbl = mutedLabel(mainWin, `"Showing 0 of 0`", 282, 588, 220, 22)",
  "`t`t`treturn stringsFooterLbl",
  "`t`t}(),",
  "`t`tbutton(mainWin, `"Copy`", 760, 584, 90, 30, idCopyString, `"secondary`"),",
  "`t`tbutton(mainWin, `"Send to AOB`", 862, 584, 130, 30, idSendAOB, `"secondary`"),",
  "`t`tlabel(mainWin, `"View all strings  ›`", 1000, 588, 70, 22, fontSmall, colAccent, brushPanel),",
  "`t)"
  )
  $n=@(); $n+=$l[0..($i-1)]; $n+=$blk; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
$s = ($l | Select-String -SimpleMatch 'func applyStringRows(').LineNumber
$e = ($l | Select-String -SimpleMatch 'func selectedStringValue()').LineNumber
if (-not $s -or -not $e) { throw "applyStringRows nahi mila" }
$fn=@(
'func applyStringRows(list []thunder.FoundString) {',
"`tparsedStrings = list",
"`tfor i, hw := range stringRows {",
"`t`tif i < len(list) {",
"`t`t`tst := list[i]",
"`t`t`tv := st.Value",
"`t`t`tif len(v) > 58 {",
"`t`t`t`tv = v[:58]",
"`t`t`t}",
"`t`t`tsetText(hw, fmt.Sprintf(`"0x%08X     %-58s %-10s %d`", st.Offset, v, st.Type, st.Length))",
"`t`t} else {",
"`t`t`tsetText(hw, `"`")",
"`t`t}",
"`t}",
"`tfor i, hw := range stringRows2 {",
"`t`tif i < len(list) {",
"`t`t`tst := list[i]",
"`t`t`tv := st.Value",
"`t`t`tif len(v) > 66 {",
"`t`t`t`tv = v[:66]",
"`t`t`t}",
"`t`t`tsetText(hw, fmt.Sprintf(`"0x%08X     %-66s %-10s %d`", st.Offset, v, st.Type, st.Length))",
"`t`t} else {",
"`t`t`tsetText(hw, `"`")",
"`t`t}",
"`t}",
"`tcnt := commaNum(len(list)) + `" found`"",
"`tsetText(inspStrCountLbl, cnt)",
"`tsetText(stringsCountLbl, cnt)",
"`tn := len(list)",
"`tif n > len(stringRows2) {",
"`t`tn = len(stringRows2)",
"`t}",
"`tfoot := fmt.Sprintf(`"Showing %d of %s`", n, commaNum(len(list)))",
"`tsetText(inspStrFootLbl, foot)",
"`tsetText(stringsFooterLbl, foot)",
'}',
''
)
$n=@(); $n+=$l[0..($s-2)]; $n+=$fn; $n+=$l[($e-1)..($l.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$l = Get-Content -LiteralPath $m
if ($l -match 'showGroup\(stringsGroup') { "skip: setPane" } else {
  $i = ($l | Select-String -SimpleMatch 'showGroup(dummyGroup, isInspector && loaded)').LineNumber
  if (-not $i) { throw "showGroup dummy nahi mila" }
  $l[$i-1] = $l[$i-1] -replace 'isInspector', 'pane == "Inspector"'
  $n=@(); $n+=$l[0..($i-1)]; $n+="`tshowGroup(stringsGroup, pane == `"Strings`" && loaded)"; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match 'case id >= 520 && id < 534') { "skip: select case" } else {
  $i = ($l | Select-String -SimpleMatch 'case id >= idStringBase && id < idStringBase+len(thunder.DummyStrings)').LineNumber
  if (-not $i) { throw "string select case nahi mila" }
  $n=@(); $n+=$l[0..($i-1)]; $n+="`tcase id >= 520 && id < 534:"; $n+="`t`tselectedStr = id - 520"; $n+="`t`tsetText(readyLabel, `"v1.3   ●  String selected: `"+selectedStringValue())"; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
$l = Get-Content -LiteralPath $m
if ($l -match '== 651 &&') { "skip: filter branch" } else {
  $i = ($l | Select-String -SimpleMatch 'if int(wParam&0xffff) == idFilter && (wParam>>16)&0xffff == 0x300 {').LineNumber
  if (-not $i) { throw "filter branch nahi mila" }
  $add=@("`t`tif int(wParam&0xffff) == 651 && (wParam>>16)&0xffff == 0x300 {","`t`t`tif parseMode && parsed != nil {","`t`t`t`tapplyStringRows(thunder.FilterStrings(parsed.Strings, getText(edFilterS)))","`t`t`t}","`t`t`treturn 0","`t`t}")
  $n=@(); $n+=$l[0..($i-1)]; $n+=$add; $n+=$l[$i..($l.Count-1)]
  Set-Content -LiteralPath $m -Value $n -Encoding UTF8
}
"PATCH OK"
