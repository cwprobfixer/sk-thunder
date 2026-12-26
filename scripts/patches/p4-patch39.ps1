$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
$l = [System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)
for ($k = 0; $k -lt $l.Count; $k++) {
    if ($l[$k] -match '"start"') {
        $l[$k] = "`t" + 'c := exec.Command("cmd", "/c", "start", "", be.File)'
        break
    }
}
Set-Content $p -Value $l -Encoding UTF8
"PATCH OK"
