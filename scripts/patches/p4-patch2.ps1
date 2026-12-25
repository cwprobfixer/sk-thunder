$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'setText\(readyLabel, fmt\.Sprintf' 700
$l.RemoveRange($i, 2)
$l.InsertRange($i, [string[]]@(
"`tif flagPane != `"Disasm`" {",
"`t`tsetText(readyLabel, fmt.Sprintf(`"v1.3  risk %d/100 (%s), %d sections`", info.RiskScore, thunder.RiskLabel(info.RiskScore), len(info.Sections)))",
"`t}"))
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'setText\(readyLabel, disasmStatusText\(\)\)' 0
$l.InsertRange($i + 1, [string[]]@("`t}"))
$l.InsertRange($i + 1, [string[]]@("`t`tsetText(explainBox, explainText())"))
$l.InsertRange($i + 1, [string[]]@("`tif explainBox != 0 {"))
$i = Find-Line $l '610, 240, 0, fontMono\)' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(resBox, `"Koi action nahi chala. Pattern likho aur Search AOB dabao.`")"))
Save $p $l

"PATCH OK"
