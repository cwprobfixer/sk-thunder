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
$i = Find-Line $l 'explainBox = control' 0
$l[$i] = $l[$i].Replace("1272, 448, 610, 362,", "1272, 448, 610, 330,")
$l.InsertRange($i + 1, [string[]]@(
"`tcopyBtn := button(parent, `"Copy`", 1272, 784, 90, 26, 605, `"secondary`")",
"`tguideBtn := button(parent, `"Poori guide`", 1372, 784, 120, 26, 606, `"secondary`")",
"`tdisasmGroup = append(disasmGroup, copyBtn, guideBtn)"))
$i = Find-Line $l 'b := \[\]string\{' 0
$l.InsertRange($i + 1, [string[]]@(
"`tb = append(b, `"`",",
"`t`t`"AOB kya hai:`",",
"`t`t`"Bytes ka pattern, ?? wildcard ke sath. File me wahi jagah dhoondhta hai.`",",
"`t`t`"`",",
"`t`t`"Bundle me kahan:`",",
"`t`t`"patterns.json me pattern jata hai, manifest.json ke hooks[] usay refer karte hain. Address badle to bhi pattern wahi jagah pakadta hai.`")"))
$i = Find-Line $l 'fmt\.Sprintf\("%d hits mile\.' 0
$l[$i] = "`t`tn := len(disasmHits)"
$l.InsertRange($i + 1, [string[]]@("`t`tb = append(b, `"`", fmt.Sprintf(`"%d hit mile. Pehla 0x%08X, section %s.`", n, disasmHits[0], sectionOf(disasmHits[0])))"))
$l.AddRange([string[]]@(
"",
"func disasmGuide() string {",
"`treturn strings.Join([]string{",
"`t`t`"Disasm pane kya hai`",",
"`t`t`"Chuni hui file ke bytes, 16 per line, offset aur ASCII ke sath. Koi process attach nahi hota, file read-only rehti hai.`",",
"`t`t`"`",",
"`t`t`"Column`",",
"`t`t`"HIT - pattern milne ka nishan. ROW - line number. ADDRESS - file offset. BYTES - asal bytes. ASCII - wohi bytes text ki tarah, non-printable pe dot. INSTRUCTION aur OPERANDS - decoded x86.`",",
"`t`t`"`",",
"`t`t`"AOB kis liye`",",
"`t`t`"AOB bytes ka pattern hai jis me ?? wildcard hota hai. Tool ka code update ho kar address badal jaye to bhi pattern wohi jagah pakadta hai. Hardcoded offset isi liye nahi chalte.`",",
"`t`t`"`",",
"`t`t`"Bundle me kahan`",",
"`t`t`"1. Pattern patterns.json me daalo.`",",
"`t`t`"2. manifest.json ke hooks[] me us pattern ka naam likho.`",",
"`t`t`"3. sk_core.dll runtime pe pattern dhoondh kar wohi jagah hook karti hai.`",",
"`t`t`"4. Har bundle 3 versions pe test hota hai.`",",
"`t`t`"`",",
"`t`t`"Tareeqa`",",
"`t`t`"Row pe click karo, offset status bar me aata hai. Build AOB us row ke bytes se pattern banata hai. Jo bytes badalte hain un ki jagah ?? lagao, phir Search AOB se pakka karo ke sirf 1 hit rehta hai.`",",
"`t`t`"`",",
"`t`t`"Ghaltiyan`",",
"`t`t`"0x chal jata hai magar space zaroori hai. 0 hits ka matlab pattern file me nahi. 100 se zyada hits ka matlab pattern chhota hai.`",",
"`t}, `"\r\n`")",
"}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\tcase id == idGuideBtn:' 0
$l.InsertRange($i, [string[]]@(
"`tcase id == 605:",
"`t`tcopyToClipboard(explainText())",
"`t`tdisasmLog(`"NEXT`", `"SK AI text copy ho gaya`")",
"`tcase id == 606:",
"`t`topenGuideText(`"Disasm guide`", disasmGuide())",
"`tcase id == 607, id == 608:",
"`t`tjumpTo()"))
$i = Find-Line $l '^func openGuide\(\) \{' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func openGuideText(title, body string) {",
"`tif guidePanel == 0 {",
"`t`tguidePanel = panelLabel(mainWin, `"`", 1022, 126, 320, 760, fontMain)",
"`t`tguideTitle = panelLabel(mainWin, `"`", 1042, 138, 280, 28, fontMain)",
"`t`tguideBox = control(mainWin, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 1042, 172, 280, 690, 0, fontMain)",
"`t}",
"`tsetText(guideTitle, title)",
"`tsetText(guideBox, strings.ReplaceAll(body, `"\n`", `"\r\n`"))",
"`tguideOpen = true",
"`tfor _, hw := range []uintptr{guidePanel, guideTitle, guideBox} {",
"`t`tprocShowWindow.Call(hw, swShow)",
"`t`tprocBringToTop.Call(hw)",
"`t}",
"`tprocSendMessageW.Call(guideBox, 0x00B1, ^uintptr(0), ^uintptr(0))",
"}",
"",
"func openGuide() {",
"`tif guideOpen {",
"`t`tcloseGuide()",
"`t`treturn",
"`t}",
"`tif currentPane == `"Disasm`" {",
"`t`topenGuideText(`"Disasm guide`", disasmGuide())",
"`t`treturn",
"`t}",
"`topenGuideText(currentPane+`" guide`", thunder.PaneGuide(currentPane))",
"}"))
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
