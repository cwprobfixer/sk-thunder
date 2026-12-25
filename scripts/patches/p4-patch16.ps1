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
$i = Find-Line $l 'procGetKeyState      = user32.NewProc' 0
$l.InsertRange($i + 1, [string[]]@("`tprocGetFocus         = user32.NewProc(`"GetFocus`")"))
$i = Find-Line $l "m\.wParam == 'K'" 0
$l.InsertRange($i, [string[]]@(
"`t`tif m.message == 0x0100 && m.wParam == 0x41 {",
"`t`t`tks, _, _ := procGetKeyState.Call(0x11)",
"`t`t`tif int16(ks) < 0 {",
"`t`t`t`tfoc, _, _ := procGetFocus.Call()",
"`t`t`t`tif foc != 0 {",
"`t`t`t`t`tprocSendMessageW.Call(foc, 0x00B1, 0, ^uintptr(0))",
"`t`t`t`t}",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t}"))
$i = Find-Line $l 'case id == 636:' 0
$l.InsertRange($i + 1, [string[]]@("`t`tsetText(readyLabel, `"v1.3  -  log copy ho gaya`")"))
Save $p $l
"PATCH OK"
