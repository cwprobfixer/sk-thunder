$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
for ($k = 0; $k -lt $l.Count; $k++) {
    $l[$k] = $l[$k].Replace("370, 146, 420, 30", "370, 146, 380, 30")
    $l[$k] = $l[$k].Replace("`"Dir`", 806, 150", "`"Dir`", 756, 150")
    $l[$k] = $l[$k].Replace("buildDir = edit(parent, `".`", 806, 146, 160, 30, 631)", "buildDir = edit(parent, `".`", 800, 146, 160, 30, 631)")
}
Save $p $l
"PATCH OK"
