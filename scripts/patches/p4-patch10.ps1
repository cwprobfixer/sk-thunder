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
$i = Find-Line $l '^\t\tpollParse\(\)' 0
$l.InsertRange($i + 1, [string[]]@("`t`tpollBuild()"))
$i = Find-Line $l '^\tcase id == 635:' 0
$l.InsertRange($i, [string[]]@(
"`tcase id == 634:",
"`t`tif buildState == `"running`" {",
"`t`t`tbuildKill(`"cancelled`")",
"`t`t}"))
Save $p $l
"PATCH OK"
