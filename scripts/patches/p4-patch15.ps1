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
$i = Find-Line $l 'createNewGroup = 0x00000200' 0
$l.InsertRange($i + 1, [string[]]@("`tcreateNoWindow = 0x08000000"))
$i = Find-Line $l 'CreationFlags: createNewGroup' 0
$l[$i] = $l[$i].Replace("CreationFlags: createNewGroup", "CreationFlags: createNewGroup | createNoWindow")
$i = Find-Line $l 'exec.Command\("explorer.exe", dir\)' 0
Save $p $l
"PATCH OK"
