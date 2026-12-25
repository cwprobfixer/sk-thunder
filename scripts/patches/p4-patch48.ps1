$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Get-Content -LiteralPath $p
if ($l[278] -notmatch 'func buildOpenErrorAt') { throw "line 279 buildOpenErrorAt nahi: $($l[278])" }
$new = @(
'func buildOpenErrorAt() {',
"`tline, _, _ := procSendMessageW.Call(buildOut, 0x00C9, ^uintptr(0), 0)",
"`tn := int(int32(line))",
"`tbe, ok := buildErrs[n]",
"`tif !ok {",
"`t`tif len(buildErrs) == 0 {",
"`t`t`tsetText(readyLabel, `"v1.3  -  koi error line nahi`")",
"`t`t`treturn",
"`t`t}",
"`t`tbest := -1",
"`t`tfor k := range buildErrs {",
"`t`t`tif best < 0 || k < best {",
"`t`t`t`tbest = k",
"`t`t`t}",
"`t`t}",
"`t`tn = best",
"`t`tbe, ok = buildErrs[n]",
"`t}",
"`tif !ok {",
"`t`tsetText(readyLabel, `"v1.3  -  error line map fail`")",
"`t`treturn",
"`t}",
"`tabs := be.File",
"`tif !filepath.IsAbs(abs) {",
"`t`tif d := strings.TrimSpace(getText(buildDir)); d != `"`" {",
"`t`t`tabs = filepath.Join(d, be.File)",
"`t`t}",
"`t}",
"`tif a, err := filepath.Abs(abs); err == nil {",
"`t`tabs = a",
"`t}",
"`tsetText(readyLabel, fmt.Sprintf(`"v1.3  -  line %d: %s`", n, be.File))",
"`tc := exec.Command(`"notepad.exe`", abs)",
"`tif err := c.Start(); err != nil {",
"`t`tsetText(readyLabel, `"v1.3  -  notepad fail: `"+err.Error())",
"`t`treturn",
"`t}",
"`tsetText(readyLabel, fmt.Sprintf(`"v1.3  -  khola %s:%d`", be.File, be.Line))",
'}',
''
)
$out = @()
$out += $l[0..277]
$out += $new
$out += $l[298..($l.Count - 1)]
Set-Content -LiteralPath $p -Value $out -Encoding UTF8
"PATCH OK"
