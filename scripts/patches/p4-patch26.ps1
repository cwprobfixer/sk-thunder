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
$i = Find-Line $l 'buildAppend\(`"\[info\] naya project`"\)' 0
$l.InsertRange($i, [string[]]@(
"`tbuildLog = nil",
"`tsetText(buildOut, `"`")",
"`tbuildSetState(`"empty`")",
"`tsetText(readyLabel, `"v1.3  -  naya project`")"))
$i = Find-Line $l 'func projectClose\(\) \{' 0
$l.InsertRange($i + 2, [string[]]@("`tsetText(readyLabel, `"v1.3  -  project band`")"))
$i = Find-Line $l 'buildAppend\(`"\[info\] project save: `"' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(readyLabel, `"v1.3  -  project save`")"))
$i = Find-Line $l 'buildAppend\(`"\[info\] project khula: `"' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(readyLabel, `"v1.3  -  project khula`")"))
Save $p $l
"PATCH OK"
