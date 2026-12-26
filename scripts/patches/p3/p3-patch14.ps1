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
$i = Find-Line $l 'lastErr      string' 0
$l.InsertRange($i + 1, [string[]]@("`tdisasmSel    int"))
$i = Find-Line $l 'n := int\(int32\(line\)\)' 0
$l.InsertRange($i + 1, [string[]]@("`tdisasmSel = n"))
$i = Find-Line $l 'setText\(readyLabel, fmt\.Sprintf\("v1\.3  -  row %d' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(explainBox, explainText())"))
$i = Find-Line $l 'disasmOffset = next' 0
$l.InsertRange($i + 1, [string[]]@("`tdisasmSel = -1"))
$i = Find-Line $l '^\tcase lastErr != ""' 0
$l.InsertRange($i, [string[]]@(
"`tcase disasmSel >= 0 && lastErr == `"`":",
"`t`trow := disasmOffset + disasmSel*thunder.RowBytes",
"`t`tend := row + thunder.RowBytes",
"`t`tif end > len(parsed.Data) {",
"`t`t`tend = len(parsed.Data)",
"`t`t}",
"`t`tb = append(b, `"`", fmt.Sprintf(`"Row %d chuni hui hai, offset 0x%08X.`", disasmSel+1, row))",
"`t`tb = append(b, analyseAOB(parsed.Data, row, end)...)"))
$l.AddRange([string[]]@(
"",
"func analyseAOB(data []byte, from, to int) []string {",
"`tout := []string{`"`", `"Achay pattern ke liye:`",",
"`t`t`" - 2 se 3 instructions chuno, 8 se 16 bytes`",",
"`t`t`" - relative call/jump ke bytes ?? karo, warna doosre version me nahi milenge`",",
"`t`t`" - pattern kisi call target ki shuruaat se na lo`",",
"`t`t`" - Build AOB dabao, phir ?? wale bytes khud check karo`",",
"`t`t`" - Search AOB se pakka karo ke sirf 1 hit rehta hai`"}",
"`trel, pad := 0, 0",
"`tfor i := from; i < to && i < len(data); i++ {",
"`t`tc := data[i]",
"`t`tif c == 0xE8 || c == 0xE9 || c == 0xEB || (c >= 0x70 && c <= 0x7F) {",
"`t`t`trel++",
"`t`t}",
"`t`tif c == 0xCC || c == 0x90 {",
"`t`t`tpad++",
"`t`t}",
"`t}",
"`tn := to - from",
"`tif rel > 0 {",
"`t`tout = append(out, fmt.Sprintf(`"Is row me %d relative opcode hain, inhe ?? karo.`", rel))",
"`t}",
"`tif n > 0 && pad > n/2 {",
"`t`tout = append(out, `"Row zyada tar padding (CC/90) hai, akeli kaam nahi karegi.`")",
"`t}",
"`tif n < 8 {",
"`t`tout = append(out, `"8 se kam bytes hain, agli row bhi shamil karo.`")",
"`t}",
"`treturn out",
"}"))
Save $p $l

"PATCH OK"
