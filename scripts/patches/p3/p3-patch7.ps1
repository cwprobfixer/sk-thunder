$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '"ADDRESS", 282' 0
$l.RemoveRange($i, 5)
$l.InsertRange($i, [string[]]@(
"`t`tmutedLabel(parent, `"  ADDRESS`", 282, 222, 100, 20),",
"`t`tmutedLabel(parent, `"  BYTES`", 366, 222, 150, 20),",
"`t`tmutedLabel(parent, `"  ASCII`", 716, 222, 100, 20),",
"`t`tmutedLabel(parent, `"  INSTRUCTION`", 849, 222, 130, 20),",
"`t`tmutedLabel(parent, `"  OPERANDS`", 1024, 222, 200, 20))"))
$i = Find-Line $l 'disasmOffset = hits\[0\] - hits\[0\]%thunder\.RowBytes' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(disasmTitle, fmt.Sprintf(`"%s  hit 0x%08X`", filepath.Base(parsed.Path), hits[0]))"))
$i = Find-Line $l '^\t"fmt"$' 0
$l.InsertRange($i + 1, [string[]]@("`t`"path/filepath`""))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\t\tdisasmOffset = int\(sec\.RawPtr\)' 0
$l.InsertRange($i + 1, [string[]]@(
"`t`tlogLines = nil",
"`t`tdisasmLog(`"NEXT`", fmt.Sprintf(`"File loaded · %d bytes`", len(info.Data)))"))
Save $p $l

"PATCH OK"
