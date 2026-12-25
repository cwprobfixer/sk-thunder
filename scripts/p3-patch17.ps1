$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^func openGuideText' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func openGuideText(title, body string) {",
"`tif guideWin == 0 {",
"`t`tguideWin = createWindow(`"SKThunderGuide`", `"SK Thunder - Guide`", wsOverlappedWindow, 240, 120, 780, 780, 0, 0)",
"`t`tif guideWin == 0 {",
"`t`t`treturn",
"`t`t}",
"`t`tguideBox = control(guideWin, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 16, 16, 730, 700, 0, fontMain)",
"`t}",
"`tsetText(guideWin, `"SK Thunder - `"+title)",
"`tsetText(guideBox, strings.ReplaceAll(body, `"\n`", `"\r\n`"))",
"`tguideOpen = true",
"`tprocShowWindow.Call(guideWin, swShow)",
"`tprocBringToTop.Call(guideWin)",
"`tprocSendMessageW.Call(guideBox, 0x00B1, ^uintptr(0), ^uintptr(0))",
"}"))
$i = Find-Line $l '^func closeGuide' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func closeGuide() {",
"`tguideOpen = false",
"`tif guideWin != 0 {",
"`t`tprocDestroyWindow.Call(guideWin)",
"`t`tguideWin = 0",
"`t}",
"}"))
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'analyseAOB\(parsed\.Data, row, end\)' 0
$l.InsertRange($i + 1, [string[]]@("`t`tb = append(b, observe(parsed.Data, row, end)...)"))
$l.AddRange([string[]]@(
"",
"func observe(data []byte, from, to int) []string {",
"`tvar out []string",
"`tprintable := 0",
"`tfor i := from; i < to && i < len(data); i++ {",
"`t`tif data[i] >= 32 && data[i] < 127 {",
"`t`t`tprintable++",
"`t`t}",
"`t}",
"`tif printable >= 8 {",
"`t`tout = append(out, `"`", `"Is row me text dikh raha hai:`")",
"`t`tout = append(out, `"  `"+strings.TrimSpace(string(data[from:to])))",
"`t`tout = append(out, `"Text wale bytes aksar stable hote hain, pattern ke liye achay hain.`")",
"`t}",
"`tif s := sectionOf(from); s != `"-`" {",
"`t`tout = append(out, `"`", `"Section: `"+s)",
"`t}",
"`treturn out",
"}"))
Save $p $l

"PATCH OK"
