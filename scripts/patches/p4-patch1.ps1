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
$i = Find-Line $l '^func buildDisasmPane' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func buildDisasmPane(parent uintptr) {",
"`tvar g []uintptr",
"`tp := panelLabel(parent, `"`", 262, 126, 1640, 760, fontMain)",
"`tdisasmTitle = panelLabel(parent, `"Disasm`", 282, 150, 640, 28, fontMain)",
"`taobLbl := panelLabel(parent, `"AOB`", 282, 188, 40, 24, fontMain)",
"`tedAOB = edit(parent, `"48 8B ?? ??`", 326, 184, 340, 30, idSearchAOB)",
"`tsearchBtn := button(parent, `"Search AOB`", 676, 184, 130, 30, idSearchAOB, `"primary`")",
"`tbuildBtn := button(parent, `"Build AOB`", 816, 184, 120, 30, 603, `"secondary`")",
"`tjumpLbl := panelLabel(parent, `"Jump`", 950, 188, 40, 24, fontMain)",
"`tjumpBox = edit(parent, `"`", 996, 184, 110, 30, 607)",
"`tgoBtn := button(parent, `"Go`", 1112, 184, 50, 30, 608, `"secondary`")",
"`tg = append(g, p, disasmTitle, aobLbl, edAOB, searchBtn, buildBtn, jumpLbl, jumpBox, goBtn,",
"`t`tmutedLabel(parent, `"HIT`", 282, 222, 40, 20),",
"`t`tmutedLabel(parent, `"ROW`", 310, 222, 40, 20),",
"`t`tmutedLabel(parent, `"ADDRESS`", 345, 222, 100, 20),",
"`t`tmutedLabel(parent, `"BYTES`", 429, 222, 150, 20),",
"`t`tmutedLabel(parent, `"ASCII`", 779, 222, 100, 20),",
"`t`tmutedLabel(parent, `"INSTRUCTION`", 912, 222, 130, 20),",
"`t`tmutedLabel(parent, `"OPERANDS`", 1059, 222, 200, 20))",
"`tdisasmBox = control(parent, `"EDIT`", `"`", esMultiline|esReadOnly|wsVScroll|0x80, 282, 246, 950, 516, idDisasmBox, fontMono)",
"`txrefLbl = panelLabel(parent, `"Xrefs: -`", 282, 770, 700, 24, fontMain)",
"`tcountLbl = mutedLabel(parent, `"Showing 0 of 0`", 1000, 772, 220, 22)",
"`tprevBtn = button(parent, `"Prev Page`", 282, 800, 110, 30, 601, `"secondary`")",
"`tnextBtn = button(parent, `"Next Page`", 402, 800, 110, 30, 602, `"secondary`")",
"`tlogBox = control(parent, `"EDIT`", `"`", esMultiline|esReadOnly|wsVScroll|0x80, 282, 838, 1588, 44, 0, fontSmall)",
"`tresPanel = panelLabel(parent, `"`", 1252, 126, 650, 700, fontMain)",
"`tresLbl := panelLabel(parent, `"ACTION & RESULTS`", 1272, 140, 320, 24, fontMain)",
"`tresBox = control(parent, `"EDIT`", `"`", esMultiline|esReadOnly|wsVScroll|0x80, 1272, 172, 610, 240, 0, fontMono)",
"`taiLbl := panelLabel(parent, `"SK AI - MADAD`", 1272, 420, 300, 24, fontMain)",
"`texplainBox = control(parent, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 1272, 448, 610, 330, 0, fontSmall)",
"`tcopyBtn := button(parent, `"Copy`", 1272, 784, 90, 26, 605, `"secondary`")",
"`tguideBtn := button(parent, `"Poori guide`", 1372, 784, 120, 26, 606, `"secondary`")",
"`tg = append(g, disasmBox, xrefLbl, countLbl, prevBtn, nextBtn, logBox, resPanel, resLbl, resBox, aiLbl, explainBox, copyBtn, guideBtn)",
"`tsetText(explainBox, explainText())",
"`tdisasmGroup = g",
"}"))
Save $p $l

"PATCH OK"
