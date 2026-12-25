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
$i = Find-Line $l 'be, ok := buildErrs\[n\]' 0
$l.InsertRange($i + 1, [string[]]@(
"`tif !ok {",
"`t`tlines := strings.Split(getText(buildOut), `"\r\n`")",
"`t`tif n >= 0 && n < len(lines) {",
"`t`t`tbe, ok = thunder.ParseErrorLine(lines[n])",
"`t`t}",
"`t}"))
Save $p $l
"PATCH OK"
