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
$i = Find-Line $l '^\tASCII  string$' 0
$l.InsertRange($i + 1, [string[]]@("`tHit    bool"))
$i = Find-Line $l 'return fmt\.Sprintf\("0x%08X  %s\| %s \| %-24s %s"' 0
$l[$i] = "`tmark := `"   `"`r`n`tif r.Hit {`r`n`t`tmark = `">  `"`r`n`t}`r`n`treturn fmt.Sprintf(`"%s%4d  0x%08X  %s| %s | %-22s %s`", mark, r.Offset/RowBytes+1, r.Offset, hex.String(), ascii, Clip(first, 22), Clip(strings.Join(rest, `"; `"), 20))"
Save $p $l

$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'disasmBox = control' 0
$l[$i] = $l[$i].Replace(", 950, 516, 0, fontMono)", ", 950, 516, idDisasmBox, fontMono)")
$i = Find-Line $l '"  ADDRESS", 282' 0
$l.RemoveRange($i, 5)
$l.InsertRange($i, [string[]]@(
"`t`tmutedLabel(parent, `"HIT`", 282, 222, 40, 20),",
"`t`tmutedLabel(parent, `"ROW`", 303, 222, 40, 20),",
"`t`tmutedLabel(parent, `"ADDRESS`", 345, 222, 100, 20),",
"`t`tmutedLabel(parent, `"BYTES`", 429, 222, 150, 20),",
"`t`tmutedLabel(parent, `"ASCII`", 779, 222, 100, 20),",
"`t`tmutedLabel(parent, `"INSTRUCTION`", 912, 222, 130, 20),",
"`t`tmutedLabel(parent, `"OPERANDS`", 1059, 222, 200, 20))"))
$i = Find-Line $l 'for _, r := range rows \{' 0
$l.RemoveRange($i, 19)
$l.InsertRange($i, [string[]]@(
"`tfor i := range rows {",
"`t`tfor _, h := range disasmHits {",
"`t`t`tif h >= rows[i].Offset && h < rows[i].Offset+thunder.RowBytes {",
"`t`t`t`trows[i].Hit = true",
"`t`t`t`tbreak",
"`t`t`t}",
"`t`t}",
"`t`tb.WriteString(thunder.FormatRow(rows[i]))",
"`t`tif len(rows[i].Insts) > 0 && rows[i].Insts[len(rows[i].Insts)-1].Cont {",
"`t`t`tb.WriteString(`" >`")",
"`t`t}",
"`t`tb.WriteString(`"\r\n`")",
"`t}"))
$i = Find-Line $l '^const disasmPageRows' 0
$l.InsertRange($i, [string[]]@("const idDisasmBox = 604", ""))
$l.AddRange([string[]]@(
"",
"func selFromSelection() {",
"`tline, _, _ := procSendMessageW.Call(disasmBox, 0x00C9, ^uintptr(0), 0)",
"`tn := int(int32(line))",
"`tif n < 0 {",
"`t`treturn",
"`t}",
"`toff := disasmOffset + n*thunder.RowBytes",
"`tsetText(countLbl, fmt.Sprintf(`"Row %d - 0x%08X`", n+1, off))",
"`tsetText(readyLabel, fmt.Sprintf(`"v1.3  -  row %d - 0x%08X - %s`", n+1, off, sectionOf(off)))",
"}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l '^\tcase wmCommand:' 0
$l.InsertRange($i + 1, [string[]]@(
"`t`tif int(wParam&0xffff) == idDisasmBox && (wParam>>16)&0xffff == 0x0702 {",
"`t`t`tselFromSelection()",
"`t`t`treturn 0",
"`t`t}"))
Save $p $l

"PATCH OK"
