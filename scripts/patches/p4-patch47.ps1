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
$i = Find-Line $l 'buildErrChip = mutedLabel' 0
$l.InsertRange($i + 1, [string[]]@("`topenErrBtn := button(parent, `"Open`", 1200, 146, 60, 30, 647, `"secondary`")"))
$i = Find-Line $l 'buildCancel, buildErrChip,' 0
$l[$i] = $l[$i].Replace("buildErrChip,", "buildErrChip, openErrBtn,")
$i = Find-Line $l 'n := int\(int32\(line\)\)' 0
$l.InsertRange($i + 1, [string[]]@("`tbuildAppend(fmt.Sprintf(`"[dbg] openError line=%d errs=%d`", n, len(buildErrs)))"))
$i = Find-Line $l '^\tif !ok \{$' 1
$l.InsertRange($i + 1, [string[]]@("`t`tbuildAppend(`"[dbg] is line pe error nahi mila`")"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\tcase id == 641:' 0
$l.InsertRange($i, [string[]]@("`tcase id == 647:", "`t`tbuildOpenErrorAt()"))
Save $p $l
"PATCH OK"
