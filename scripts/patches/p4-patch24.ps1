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
$i = Find-Line $l 'procEnableWindow.Call\(primaryBtn, 0\)' 0
$l[$i] = "`t_ = 0"
$i = Find-Line $l 'buildTimerLbl = mutedLabel' 0
$l[$i] = $l[$i].Replace("1200, 190, 360, 22", "1180, 188, 380, 22")
Save $p $l
"PATCH OK"
