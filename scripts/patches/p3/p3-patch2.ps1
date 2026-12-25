$ErrorActionPreference = "Stop"

function Load($p) { [System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

# --- disasm_pane.go: headers ko data ke sath align ---
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '"ADDRESS", 282, 222' 0
$l.RemoveRange($i, 5)
$l.InsertRange($i, [string[]]@(
"`t`tmutedLabel(parent, `"  ADDRESS`", 282, 222, 100, 20),",
"`t`tmutedLabel(parent, `"  BYTES`", 366, 222, 150, 20),",
"`t`tmutedLabel(parent, `"  ASCII`", 716, 222, 100, 20),",
"`t`tmutedLabel(parent, `"  INSTRUCTION`", 849, 222, 130, 20),",
"`t`tmutedLabel(parent, `"  OPERANDS`", 926, 222, 200, 20))"))
Save $p $l

# --- disasm.go: clips chhote ---
$p = "internal\thunder\disasm.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'Clip\(mnem, 12\)' 0
$l[$i] = $l[$i].Replace("Clip(mnem, 12)", "Clip(mnem, 10)")
$i = Find-Line $l 'Clip\(strings.Join\(ops, "; "\), 46\)' 0
$l[$i] = $l[$i].Replace('Clip(strings.Join(ops, "; "), 46)', 'Clip(strings.Join(ops, "; "), 34)')
Save $p $l

# --- main_windows.go: risk status sirf Disasm ke bahar ---
$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\tsetText\(readyLabel, fmt.Sprintf\("v1.3  ●  risk %d/100' 0
$l.InsertRange($i, [string[]]@("`tif flagPane != `"Disasm`" {"))
$l.InsertRange($i + 3, [string[]]@("`t}"))
Save $p $l

"PATCH OK"
