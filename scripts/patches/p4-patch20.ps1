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
$i = Find-Line $l '^\t"syscall"$' 0
$j = Find-Line $l '^\t"syscall"$' ($i + 1)
$l.RemoveAt($j)
$i = Find-Line $l 'buildStrip   uintptr' 0
$l.InsertRange($i + 1, [string[]]@("`tbuildTimerLbl uintptr"))
$i = Find-Line $l 'buildOut = control' 0
$l.InsertRange($i, [string[]]@("`tbuildTimerLbl = mutedLabel(parent, `"`", 1200, 190, 360, 22)"))
$i = Find-Line $l 'cancelBtn, buildStrip' 0
$l[$i] = $l[$i].Replace("cancelBtn, buildStrip", "cancelBtn, buildTimerLbl, buildStrip")
$i = Find-Line $l 'buildSetState\("running"\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbuttonKind[primaryBtn] = `"danger`"",
"`tsetText(primaryBtn, `"■  Stop`")",
"`tprocInvalidateRect.Call(primaryBtn, 0, 1)"))
$i = Find-Line $l 'buildSetState\(reason\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbuttonKind[primaryBtn] = `"primary`"",
"`tsetText(primaryBtn, primaryText(`"Build Runner`"))",
"`tsetText(buildTimerLbl, `"`")"))
$i = Find-Line $l 'buildSetState\("pass"\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbuttonKind[primaryBtn] = `"primary`"",
"`tsetText(primaryBtn, primaryText(`"Build Runner`"))",
"`tsetText(buildTimerLbl, `"`")"))
$i = Find-Line $l 'if buildTimeout > 0 && time.Since' 0
$l.InsertRange($i, [string[]]@(
"`tif buildTimerLbl != 0 {",
"`t`tel := int(time.Since(buildStartAt).Seconds())",
"`t`trem := buildTimeout - el",
"`t`tif rem < 0 {",
"`t`t`trem = 0",
"`t`t}",
"`t`tsetText(buildTimerLbl, fmt.Sprintf(`"chal raha %ds - baqi %ds`", el, rem))",
"`t}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'brushAccD  uintptr' 0
$l.InsertRange($i + 1, [string[]]@("`tbrushRed   uintptr"))
$i = Find-Line $l 'brushAccD, _, _ = procCreateSolidBrush.Call\(colAccentD\)' 0
$l.InsertRange($i + 1, [string[]]@("`t`tbrushRed, _, _ = procCreateSolidBrush.Call(colRed)"))
$i = Find-Line $l '^\tcase "secondary":' 0
$l.InsertRange($i, [string[]]@(
"`tcase `"danger`":",
"`t`tbrush = brushRed",
"`t`ttextCol = rgb(40, 8, 8)"))
$i = Find-Line $l '^\t`t`tbuildStart\(\)$' 0
$l.InsertRange($i, [string[]]@(
"`t`t`tif buildState == `"running`" {",
"`t`t`t`tbuildKill(`"cancelled`")",
"`t`t`t} else {",
"`t`t`t`tbuildStart()",
"`t`t`t}"))
$l.RemoveAt($i + 5)
Save $p $l
"PATCH OK"
