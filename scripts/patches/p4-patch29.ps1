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
$i = Find-Line $l 'buildTimerLbl uintptr' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbuildErrChip uintptr",
"`tbuildErrs    map[int]thunder.BuildError",
"`tlastArtifacts string"))
$i = Find-Line $l '^\t"time"$' 0
$l.InsertRange($i + 1, [string[]]@("", "`t`"skthunder/internal/thunder`""))
$i = Find-Line $l 'buildOut = control' 0
$l[$i] = $l[$i].Replace(", 500, 0, fontMono)", ", 500, 646, fontMono)")
$i = Find-Line $l 'buildTimerLbl = mutedLabel' 0
$l.InsertRange($i + 1, [string[]]@("`tbuildErrChip = mutedLabel(parent, `"`", 1272, 150, 120, 22)"))
$i = Find-Line $l 'cancelBtn, buildTimerLbl' 0
$l[$i] = $l[$i].Replace("cancelBtn, buildTimerLbl", "cancelBtn, buildErrChip, buildTimerLbl")
$i = Find-Line $l 'buildLog = append\(buildLog' 0
$l.InsertRange($i, [string[]]@(
"`tprefix := `"`"",
"`tif be, ok := thunder.ParseErrorLine(line); ok {",
"`t`tif buildErrs == nil {",
"`t`t`tbuildErrs = map[int]thunder.BuildError{}",
"`t`t}",
"`t`tbuildErrs[len(buildLog)] = be",
"`t`tprefix = `"> [!] `"",
"`t`tsetText(buildErrChip, fmt.Sprintf(`"%d errors`", len(buildErrs)))",
"`t}"))
$i = Find-Line $l 'time.Now\(\).Format\("15:04:05"\)\+"  "\+line' 0
$l[$i] = $l[$i].Replace('+"  "+line', '+"  "+prefix+line')
$i = Find-Line $l 'buildLog = nil' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbuildErrs = nil",
"`tsetText(buildErrChip, `"`")"))
$i = Find-Line $l 'buildSetState\("pass"\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`tdir := filepath.Join(`"artifacts`", time.Now().Format(`"20060102-150405`"))",
"`tif arts, err := thunder.CopyArtifacts([]string{`"dist`", `"out`"}, dir, buildStartAt); err == nil {",
"`t`tfor _, a := range arts {",
"`t`t`tbuildAppend(`"[art] `" + a.String())",
"`t`t}",
"`t`tlastArtifacts = dir",
"`t}"))
$i = Find-Line $l 'func openArtifacts' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func openArtifacts() {",
"`tdir := lastArtifacts",
"`tif dir == `"`" {",
"`t`tdir = `"artifacts`"",
"`t}",
"`tabs, _ := filepath.Abs(dir)",
"`t_ = os.MkdirAll(abs, 0o755)",
"`tc := exec.Command(`"explorer.exe`", abs)",
"`t_ = c.Start()",
"}",
"",
"func buildOpenErrorAt() {",
"`tline, _, _ := procSendMessageW.Call(buildOut, 0x00C9, ^uintptr(0), 0)",
"`tn := int(int32(line))",
"`tbe, ok := buildErrs[n]",
"`tif !ok {",
"`t`treturn",
"`t}",
"`tcopyToClipboard(fmt.Sprintf(`"%s:%d`", be.File, be.Line))",
"`tc := exec.Command(`"notepad.exe`", be.File)",
"`t_ = c.Start()",
"`tsetText(readyLabel, fmt.Sprintf(`"v1.3  -  %s:%d`", be.File, be.Line))",
"}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'idDisasmBox && \(wParam>>16\)&0xffff == 0x0702' 0
$j = Find-Line $l '^\t\t\}$' ($i + 1)
$l.InsertRange($j + 1, [string[]]@(
"`t`tif int(wParam&0xffff) == 646 && (wParam>>16)&0xffff == 0x0702 {",
"`t`t`tbuildOpenErrorAt()",
"`t`t`treturn 0",
"`t`t}"))
Save $p $l
"PATCH OK"
