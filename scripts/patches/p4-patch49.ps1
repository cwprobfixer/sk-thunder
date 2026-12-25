$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Get-Content -LiteralPath $p
$pi = ($l | Select-String -SimpleMatch 'if be, ok := thunder.ParseErrorLine(line); ok {').LineNumber
if (-not $pi) { throw "parse line nahi mili" }
$l[$pi-1] = "`tif be, ok := thunder.ParseErrorLine(cleanErrFile(line)); ok {"
$ai = ($l | Select-String -SimpleMatch 'func buildAppend(line string) {').LineNumber
if (-not $ai) { throw "buildAppend nahi mila" }
$fn = @(
'func cleanErrFile(s string) string {',
"`ts = strings.TrimSpace(s)",
"`tfor {",
"`t`tchanged := false",
"`t`tfor _, pre := range []string{`"> [!]`", `"[err]`", `"[warn]`", `"[info]`", `"[run]`", `"[done]`"} {",
"`t`t`tif strings.HasPrefix(s, pre) {",
"`t`t`t`ts = strings.TrimSpace(strings.TrimPrefix(s, pre))",
"`t`t`t`tchanged = true",
"`t`t`t}",
"`t`t}",
"`t`tif len(s) > 9 && s[2] == 0x3A && s[5] == 0x3A {",
"`t`t`ts = strings.TrimSpace(s[8:])",
"`t`t`tchanged = true",
"`t`t}",
"`t`tif !changed {",
"`t`t`tbreak",
"`t`t}",
"`t}",
"`treturn s",
'}',
''
)
$new = @(); $new += $l[0..($ai-2)]; $new += $fn; $new += $l[($ai-1)..($l.Count-1)]
Set-Content -LiteralPath $p -Value $new -Encoding UTF8
"PATCH OK"
