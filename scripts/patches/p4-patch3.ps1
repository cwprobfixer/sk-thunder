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
$i = Find-Line $l 'Dummy offset view' 0
$l[$i] = "`t`treturn `"PE Disasm - File bytes only - No process`""
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'disasmGroup = g' 0
$l.InsertRange($i + 1, [string[]]@("`trenderDisasm()"))
$i = Find-Line $l 'setText\(disasmBox, `"Koi file nahi' 0
$l[$i] = "`t`tsetText(disasmBox, `"Koi file nahi - Inspector me PE file kholo, phir wapas aao`")"
Save $p $l

"PATCH OK"
