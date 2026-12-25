$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$map = @(
 @("262, 126, 1310, 760", "262, 126, 1000, 760"),
 @("370, 146, 380, 30", "370, 146, 300, 30"),
 @("`"Dir`", 756, 150", "`"Dir`", 676, 150"),
 @("800, 146, 160, 30", "712, 146, 110, 30"),
 @("974, 146, 70, 30", "830, 146, 60, 30"),
 @("1052, 150, 70, 24", "898, 150, 70, 24"),
 @("1122, 146, 55, 30", "968, 146, 45, 30"),
 @("1184, 146, 80, 30", "1020, 146, 70, 30"),
 @("1272, 150, 120, 22", "1096, 150, 100, 22"),
 @("1180, 188, 380, 22", "900, 188, 340, 22"),
 @("282, 186, 1280, 26", "282, 186, 980, 26"),
 @("282, 218, 1280, 500", "282, 218, 980, 500")
)
foreach ($m in $map) { for ($k = 0; $k -lt $l.Count; $k++) { $l[$k] = $l[$k].Replace($m[0], $m[1]) } }
for ($k = 0; $k -lt $l.Count; $k++) {
    if ($l[$k] -match 'exec.Command\("cmd"') {
        $l[$k] = "`t" + 'c := exec.Command("cmd", "/c", "start", "", "notepad.exe", be.File)'
        break
    }
}
Save $p $l
"PATCH OK"
