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
$i = Find-Line $l 'func buildOpenErrorAt' 0
$j = Find-Line $l 'func saveDialog' 0
$l.RemoveRange($i, $j - $i)
$l.InsertRange($i, [string[]]@(
"func buildOpenErrorAt() {",
"`tline, _, _ := procSendMessageW.Call(buildOut, 0x00C9, ^uintptr(0), 0)",
"`tn := int(int32(line))",
"`tbe, ok := buildErrs[n]",
"`tif !ok {",
"`t`tlines := strings.Split(getText(buildOut), `"\r\n`")",
"`t`tif n >= 0 && n < len(lines) {",
"`t`t`tbe, ok = thunder.ParseErrorLine(lines[n])",
"`t`t}",
"`t}",
"`tif !ok {",
"`t`treturn",
"`t}",
"`tcopyToClipboard(fmt.Sprintf(`"%s:%d`", be.File, be.Line))",
"PLACEHOLDER",
"`t_ = c.Start()",
"`tsetText(readyLabel, fmt.Sprintf(`"v1.3  -  %s:%d`", be.File, be.Line))",
"}",
""))
$l[$i + 14] = "`t" + 'c := exec.Command("cmd", "/c", "start", "", "notepad.exe", be.File)'
Save $p $l
"SET: " + $l[$i + 14]
