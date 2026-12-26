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
$i = Find-Line $l 'buildDisasmPane\(mainWin\)' 0
$l.InsertRange($i + 1, [string[]]@("`tbuildBuildPane(mainWin)"))
$i = Find-Line $l 'showGroup\(otherGroup' 0
$l[$i] = $l[$i].Replace('pane != "Disasm")', 'pane != "Disasm" && pane != "Build Runner")')
$l.InsertRange($i + 1, [string[]]@("`tshowGroup(buildGroup, pane == `"Build Runner`")"))
$i = Find-Line $l 'if !isInspector && pane != "Disasm" \{' 0
$l[$i] = $l[$i].Replace('pane != "Disasm" {', 'pane != "Disasm" && pane != "Build Runner" {')
$i = Find-Line $l '^\tcase id == idGuideBtn:' 0
$l.InsertRange($i, [string[]]@(
"`tcase id == 632:",
"`t`tbrowseBuildDir()",
"`tcase id == 635:",
"`t`tsetText(buildOut, `"`")",
"`t`tbuildSetState(`"empty`")",
"`tcase id == 636:",
"`t`tcopyToClipboard(getText(buildOut))",
"`tcase id == 637:",
"`t`topenArtifacts()"))
$i = Find-Line $l '^\tcase "Strings":' 0
$l.InsertRange($i, [string[]]@(
"`tcase `"Build Runner`":",
"`t`treturn `"Project build - Local only - No cloud`""))
Save $p $l
"PATCH OK"
