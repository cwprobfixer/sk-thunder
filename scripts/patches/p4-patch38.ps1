$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
$l = [System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)
for ($k = 0; $k -lt $l.Count; $k++) {
    if ($l[$k] -match 'exec.Command\("cmd"') {
        $l[$k] = $l[$k].Replace('"start", ", be.File)', '"start", "", be.File)')
        break
    }
}
Set-Content $p -Value $l -Encoding UTF8
"PATCH OK"
