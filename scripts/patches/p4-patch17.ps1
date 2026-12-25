$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$map = @(
 @("262, 126, 1640, 760", "262, 126, 1310, 760"),
 @("370, 146, 560, 30", "370, 146, 420, 30"),
 @("990, 146, 220, 30", "806, 146, 160, 30"),
 @("1218, 146, 70, 30", "974, 146, 70, 30"),
 @("1300, 150, 70, 24", "1052, 150, 70, 24"),
 @("1372, 146, 55, 30", "1122, 146, 55, 30"),
 @("1436, 146, 80, 30", "1184, 146, 80, 30"),
 @("282, 186, 1588, 26", "282, 186, 1280, 26"),
 @("282, 218, 1588, 500", "282, 218, 1280, 500")
)
foreach ($m in $map) {
    for ($k = 0; $k -lt $l.Count; $k++) { $l[$k] = $l[$k].Replace($m[0], $m[1]) }
}
Save $p $l
"PATCH OK"
