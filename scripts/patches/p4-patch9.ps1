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
$i = Find-Line $l 'title := panelLabel' 0
$l.RemoveAt($i)
$i = Find-Line $l 'g = append\(g, p, title,' 0
$l[$i] = $l[$i].Replace("p, title,", "p,")
foreach ($pair in @(@("186, 340", "146, 340"), @("186, 280", "146, 280"), @("186, 80", "146, 80"), @("186, 60", "146, 60"), @("186, 90", "146, 90"), @("226, 1588, 26", "186, 1588, 26"), @("258, 1588, 460", "218, 1588, 500"))) {
    for ($k = 0; $k -lt $l.Count; $k++) { $l[$k] = $l[$k].Replace($pair[0], $pair[1]) }
}
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\t\} else if parseMode && parsed != nil \{' 0
$l.InsertRange($i, [string[]]@("`t} else if pane == `"Build Runner`" {", "`t`tsetText(readyLabel, `"v1.3  -  build runner`")"))
Save $p $l
"PATCH OK"
