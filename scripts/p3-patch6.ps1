$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "internal\thunder\disasm.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'var ops \[\]string' 0
"mil gaya line: " + ($i + 1)
$j = Find-Line $l 'return fmt\.Sprintf\("0x%08X' 0
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"`tfirst := `"`"",
"`tvar rest []string",
"`tif len(r.Insts) > 0 {",
"`t`tfirst = strings.TrimSpace(r.Insts[0].Mnem + `" `" + r.Insts[0].Ops)",
"`t`tfor _, in := range r.Insts[1:] {",
"`t`t`trest = append(rest, strings.TrimSpace(in.Mnem+`" `"+in.Ops))",
"`t`t}",
"`t}",
"`treturn fmt.Sprintf(`"0x%08X  %s| %s | %-24s %s`", r.Offset, hex.String(), ascii, Clip(first, 24), Clip(strings.Join(rest, `"; `"), 26))"))
$i = Find-Line $l 'len\(hits\) >= 5000' 0
$l[$i] = $l[$i].Replace("5000", "500")
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '"fmt"' 0
$l.InsertRange($i + 1, [string[]]@("`t`"path/filepath`""))
$i = Find-Line $l 'OPERANDS", 926' 0
$l[$i] = $l[$i].Replace('926', '1035')
$i = Find-Line $l 'disasmOffset = hits\[0\] - hits\[0\]%thunder\.RowBytes' 0
$l.InsertRange($i + 1, [string[]]@("`tsetText(disasmTitle, fmt.Sprintf(`"%s  hit 0x%08X`", filepath.Base(parsed.Path), hits[0]))"))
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
