$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "internal\thunder\disasm.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'Clip\(first, 22\)' 0
$l[$i] = $l[$i].Replace("Clip(first, 22)", "Clip(first, 18)")
$i = Find-Line $l 'Clip\(strings.Join\(rest, "; "\), 20\)' 0
$l[$i] = $l[$i].Replace("), 20)", "), 18)")
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'logBox\s+uintptr' 0
$l.InsertRange($i + 1, [string[]]@("`texplainBox uintptr"))
$i = Find-Line $l 'resBox = control' 0
$l[$i] = $l[$i].Replace("610, 630, 0, fontMono)", "610, 400, 0, fontMono)")
$l.InsertRange($i + 1, [string[]]@(
"`tpanelLabel(parent, `"YE KYA HAI`", 1272, 582, 300, 24, fontMain)",
"`texplainBox = control(parent, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 1272, 610, 610, 196, 0, fontSmall)",
"`tsetText(explainBox, explainText())",
"`tdisasmGroup = append(disasmGroup, explainBox)"))
$l.AddRange([string[]]@(
"",
"func explainText() string {",
"`treturn strings.Join([]string{",
"`t`t`"Ye kya hai?`",",
"`t`t`"Right panel har action ka nateeja dikhata hai, is waqt AOB search.`",",
"`t`t`"AOB matches: kitni jagah pattern mila.`",",
"`t`t`"Base offset: pehla hit, grid usi pe khulta hai.`",",
"`t`t`"Length: pattern ke bytes. Section: hit kis section me hai.`",",
"`t`t`"`",",
"`t`t`"Kaam kaise karta hai?`",",
"`t`t`"AOB box me pattern likho, ?? wildcard hai.`",",
"`t`t`"Search AOB dabao ya Enter. F3 agla, Shift+F3 pichla.`",",
"`t`t`"HIT column me > nishan hit row pe lagta hai.`",",
"`t`t`"ROW pe click karo, status bar me offset dikhega.`",",
"`t`t`"Build AOB row ke 16 bytes se pattern banata hai.`",",
"`t`t`"`",",
"`t`t`"0 hits ka matlab pattern file me nahi hai, bytes badal kar try karo.`",",
"`t}, `"\r\n`")",
"}"))
Save $p $l

"PATCH OK"
