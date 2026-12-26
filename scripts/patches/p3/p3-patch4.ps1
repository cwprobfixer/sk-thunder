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
$i = Find-Line $l 'return fmt\.Sprintf\("0x%08X' 0
$l[$i] = "`treturn fmt.Sprintf(`"0x%08X  %s| %s | %-12s %s`", r.Offset, hex.String(), ascii, Clip(mnem, 10), Clip(strings.Join(ops, `"; `"), 26))"
$i = Find-Line $l '^\tvar ops \[\]string$' 0
if ($l[$i+1] -notmatch 'len\(r\.Insts\)') {
    $l.RemoveRange($i, 3)
    $l.InsertRange($i, [string[]]@(
"`tvar ops []string",
"`tif len(r.Insts) > 0 && r.Insts[0].Ops != `"`" {",
"`t`tops = append(ops, r.Insts[0].Ops)",
"`t}",
"`tfor _, in := range r.Insts[1:] {",
"`t`tops = append(ops, strings.TrimSpace(in.Mnem+`" `"+in.Ops))",
"`t}"))
}
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'b\.WriteString\(' 0
$l[$i] = "`t`t`tb.WriteString(`"> `")"
$i = Find-Line $l 'logBox = control' 0
$l[$i] = $l[$i].Replace("1588, 34,", "1588, 44,")
Save $p $l

"PATCH OK"
