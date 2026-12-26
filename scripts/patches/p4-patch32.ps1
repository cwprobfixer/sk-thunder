$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '\[done\] exit code %d' 0
$l.InsertRange($i + 2, [string[]]@(
"`tbuttonKind[primaryBtn] = `"primary`"",
"`tsetText(primaryBtn, primaryText(`"Build Runner`"))",
"`tsetText(buildTimerLbl, `"`")"))
Save $p $l
"PATCH OK"
