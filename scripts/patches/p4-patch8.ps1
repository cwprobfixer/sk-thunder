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
$i = Find-Line $l '^\tcase "Build Runner":' 0
$l.RemoveRange($i, 2)
$i = Find-Line $l 'PE Inspector' 0
$l.InsertRange($i - 1, [string[]]@(
"`tcase `"Build Runner`":",
"`t`treturn `"Project build - Local only - No cloud`""))
Save $p $l
"PATCH OK"
