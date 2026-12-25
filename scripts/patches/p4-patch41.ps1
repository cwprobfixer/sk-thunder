$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
$l = [System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)
$l[169] = "`t" + 'c := exec.Command("cmd", "/c", cmdline)'
Set-Content $p -Value $l -Encoding UTF8
"SET: " + $l[169]
