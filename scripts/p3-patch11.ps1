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
$i = Find-Line $l 'pat = append\(pat, pb\{wild: true\}\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`t`tcontinue",
"`t}",
"`tp = strings.TrimPrefix(strings.TrimPrefix(p, `"0x`"), `"0X`")"))
$l.RemoveRange($i + 4, 2)
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'explainBox uintptr' 0
$l.InsertRange($i + 1, [string[]]@("`tlastPat      string", "`tlastErr      string"))
$i = Find-Line $l '"YE KYA HAI"' 0
$l[$i] = $l[$i].Replace("YE KYA HAI", "SK AI - MADAD")
$i = Find-Line $l '"ROW", 303' 0
$l[$i] = $l[$i].Replace("303", "310")
$i = Find-Line $l 'resBox = control' 0
$l[$i] = $l[$i].Replace("610, 400,", "610, 240,")
$i = Find-Line $l 'explainBox = control' 0
$l[$i] = $l[$i].Replace("1272, 610, 610, 196,", "1272, 448, 610, 362,")
$i = Find-Line $l 'panelLabel\(parent, `"SK AI - MADAD`", 1272, 582' 0
$l[$i] = $l[$i].Replace("1272, 582", "1272, 420")
$i = Find-Line $l 'pat := strings.TrimSpace\(getText\(edAOB\)\)' 0
$l.InsertRange($i + 1, [string[]]@("`tlastPat = pat"))
$i = Find-Line $l 'disasmHits = nil' 0
$l.InsertRange($i + 1, [string[]]@("`t`tlastErr = err.Error()"))
$i = Find-Line $l 'disasmLog\("WARN", err\.Error\(\)\)' 0
$l.InsertRange($i + 1, [string[]]@("`t`tsetText(explainBox, explainText())"))
$i = Find-Line $l 'disasmHits = hits' 0
$l.InsertRange($i + 1, [string[]]@("`tlastErr = `"`""))
$i = Find-Line $l 'disasmLog\("WARN", `"0 hits' 0
$l.InsertRange($i + 1, [string[]]@("`t`tsetText(explainBox, explainText())"))
$i = Find-Line $l 'disasmLog\("NEXT", fmt\.Sprintf\("%d hits' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(explainBox, explainText())"))
$i = Find-Line $l 'func explainText\(\) string \{' 0
$l.RemoveRange($i, $l.Count - $i)
$l.AddRange([string[]]@(
"func explainText() string {",
"`tb := []string{`"Sajid, ye panel khud bolta hai - jo hua wo parhta hai aur agla qadam batata hai.`"}",
"`tif parsed == nil {",
"`t`treturn strings.Join(append(b, `"`", `"Abhi koi file nahi khuli.`", `"Inspector me PE file kholo, phir wapas aao.`"), `"\r\n`")",
"`t}",
"`tswitch {",
"`tcase lastErr != `"`":",
"`t`tb = append(b, `"`", `"Pattern samajh nahi aaya: `"+lastErr)",
"`t`tb = append(b, `"`", `"Suggestion:`", `" - 0x hata do, sirf hex bytes ya ?? likho`", `" - masalan: 48 8B ?? ??`", `" - har byte ke beech space rakho`")",
"`tcase lastPat != `"`" && len(disasmHits) == 0:",
"`t`tb = append(b, `"`", `"Pattern: `"+lastPat)",
"`t`tb = append(b, `"`", `"0 hits - ye bytes is file me nahi mile.`")",
"`t`tb = append(b, `"`", `"Suggestion:`", `" - pattern chhota karo`", `" - badalte bytes ki jagah ?? lagao`", `" - Build AOB se row ka pattern banao`")",
"`tcase len(disasmHits) > 0:",
"`t`tb = append(b, `"`", fmt.Sprintf(`"%d hits mile. Pehla 0x%08X, section %s.`", len(disasmHits), disasmHits[0], sectionOf(disasmHits[0])))",
"`t`tif len(disasmHits) == 1 {",
"`t`t`tb = append(b, `"Yeh akela hit hai. Copy karke bundle me daal sakte ho.`")",
"`t`t} else if len(disasmHits) > 100 {",
"`t`t`tb = append(b, `"Bohot hits hain. Pattern lamba karo taake sirf kaam wali jagah bache.`")",
"`t`t} else {",
"`t`t`tb = append(b, `"F3 agla hit, Shift+F3 pichla. HIT column me > nishan dekho.`")",
"`t`t}",
"`t`tb = append(b, `"`", fmt.Sprintf(`"Base offset 0x%08X, length %d bytes, section %s.`", disasmHits[0], len(strings.Fields(lastPat)), sectionOf(disasmHits[0])))",
"`tdefault:",
"`t`tb = append(b, `"`", `"Abhi kuch nahi chala.`", `"AOB box me pattern likho aur Search AOB dabao, ya kisi row pe click karo.`")",
"`t}",
"`treturn strings.Join(b, `"\r\n`")",
"}"))
Save $p $l

"PATCH OK"
