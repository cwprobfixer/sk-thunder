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
$i = Find-Line $l 'case "Inspector":\r?$' 0
while ($l[$i] -notmatch 'case id == idPrimaryBtn') { $i = Find-Line $l 'case "Inspector":\r?$' ($i + 1) }
$i = Find-Line $l '^\t\tcase "Inspector":' $i
$l.InsertRange($i, [string[]]@("`t`tcase `"Build Runner`":", "`t`t`tbuildStart()"))
Save $p $l
"PATCH OK"
