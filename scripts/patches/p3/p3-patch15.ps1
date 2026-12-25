$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'disasmSel    int' 0
$l.InsertRange($i + 1, [string[]]@("`thitIdx        int", "`tprevBtn       uintptr", "`tnextBtn       uintptr", "`tjumpBox       uintptr"))
$i = Find-Line $l '"path/filepath"' 0
$l.InsertRange($i + 1, [string[]]@("`t`"strconv`""))
$i = Find-Line $l 'prev := button\(parent, "Prev Page"' 0
$l[$i] = $l[$i].Replace("prev := button", "prevBtn = button")
$i = Find-Line $l 'next := button\(parent, "Next Page"' 0
$l[$i] = $l[$i].Replace("next := button", "nextBtn = button")
$i = Find-Line $l 'disasmGroup = append\(disasmGroup, disasmBox' 0
$l[$i] = $l[$i].Replace("prev, next,", "prevBtn, nextBtn,")
$i = Find-Line $l 'disasmBox = control' 0
$l.InsertRange($i, [string[]]@(
"`tpanelLabel(parent, `"Jump`", 950, 188, 40, 24, fontMain)",
"`tjumpBox = edit(parent, `"`", 996, 184, 110, 30, 607)",
"`tgoBtn := button(parent, `"Go`", 1112, 184, 50, 30, 608, `"secondary`")",
"`tdisasmGroup = append(disasmGroup, jumpBox, goBtn)"))
$i = Find-Line $l 'disasmHits = hits' 0
$l.InsertRange($i + 1, [string[]]@("`thitIdx = 0"))
$i = Find-Line $l 'if readyLabel != 0 \{' 0
$l.InsertRange($i, [string[]]@(
"`tif prevBtn != 0 {",
"`t`tif disasmOffset <= 0 {",
"`t`t`tprocEnableWindow.Call(prevBtn, 0)",
"`t`t} else {",
"`t`t`tprocEnableWindow.Call(prevBtn, 1)",
"`t`t}",
"`t}",
"`tif nextBtn != 0 {",
"`t`tif end >= len(data) {",
"`t`t`tprocEnableWindow.Call(nextBtn, 0)",
"`t`t} else {",
"`t`t`tprocEnableWindow.Call(nextBtn, 1)",
"`t`t}",
"`t}"))
$l.AddRange([string[]]@(
"",
"func nextHit(dir int) {",
"`tif len(disasmHits) == 0 {",
"`t`tdisasmLog(`"WARN`", `"Pehle Search AOB karo`")",
"`t`treturn",
"`t}",
"`thitIdx += dir",
"`tif hitIdx < 0 {",
"`t`thitIdx = len(disasmHits) - 1",
"`t}",
"`tif hitIdx >= len(disasmHits) {",
"`t`thitIdx = 0",
"`t}",
"`tcur := disasmHits[hitIdx]",
"`tdisasmOffset = cur - cur%thunder.RowBytes",
"`tdisasmSel = -1",
"`tsetText(resBox, fmt.Sprintf(`"Hit %d / %d\r\nOffset 0x%08X\r\nSection %s`", hitIdx+1, len(disasmHits), cur, sectionOf(cur)))",
"`tdisasmLog(`"NEXT`", fmt.Sprintf(`"hit %d / %d`", hitIdx+1, len(disasmHits)))",
"`tsetText(explainBox, explainText())",
"`trenderDisasm()",
"}",
"",
"func jumpTo() {",
"`ttxt := strings.TrimSpace(getText(jumpBox))",
"`ttxt = strings.TrimPrefix(strings.TrimPrefix(txt, `"0x`"), `"0X`")",
"`tv, err := strconv.ParseUint(txt, 16, 32)",
"`tif err != nil {",
"`t`tdisasmLog(`"WARN`", `"jump offset hex me likho, masalan 401000`")",
"`t`treturn",
"`t}",
"`tdisasmOffset = int(v) &^ 15",
"`tdisasmSel = -1",
"`trenderDisasm()",
"}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\tcase id == 605:' 0
$l.InsertRange($i, [string[]]@(
"`tcase id == 607, id == 608:",
"`t`tjumpTo()"))
$i = Find-Line $l 'm\.wParam == 27 && guideOpen' 0
$l.InsertRange($i, [string[]]@(
"`t`tif m.message == 0x0100 && m.wParam == 0x72 && currentPane == `"Disasm`" {",
"`t`t`tks, _, _ := procGetKeyState.Call(0x10)",
"`t`t`tif int16(ks) < 0 {",
"`t`t`t`tnextHit(-1)",
"`t`t`t} else {",
"`t`t`t`tnextHit(1)",
"`t`t`t}",
"`t`t`tcontinue",
"`t`t}"))
Save $p $l

"PATCH OK"
