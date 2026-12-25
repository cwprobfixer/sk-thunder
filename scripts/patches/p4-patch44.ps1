$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
$l = [System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)
$l[169] = "`t" + 'c := exec.Command("cmd", "/c", cmdline)'
$l[285] = "`t" + 'c := exec.Command("cmd", "/c", "start", "", "notepad.exe", be.File)'
Set-Content $p -Value $l -Encoding UTF8
"SET 169: " + $l[169]
"SET 285: " + $l[285]
