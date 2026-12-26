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
$i = Find-Line $l 'observe\(parsed\.Data, row, end\)' 0
$l.InsertRange($i + 1, [string[]]@("`t`tb = append(b, confidence(parsed.Data, row, end)...)"))
$i = Find-Line $l '^\treturn strings\.Join\(b,' 0
$l.InsertRange($i, [string[]]@(
"`tif parsed != nil {",
"`t`tb = append(b, `"`", `"Faisla hit count aur 3 version test se karo.`")",
"`t}"))
$l.AddRange([string[]]@(
"",
"func confidence(data []byte, from, to int) []string {",
"`tvar out []string",
"`tsec := sectionOf(from)",
"`texec := false",
"`tif parsed != nil {",
"`t`tfor _, s := range parsed.Sections {",
"`t`t`tif s.Name == sec {",
"`t`t`t`texec = s.Executable",
"`t`t`t}",
"`t`t}",
"`t}",
"`trel, pad := 0, 0",
"`tfor i := from; i < to && i < len(data); i++ {",
"`t`tc := data[i]",
"`t`tif c == 0xE8 || c == 0xE9 || c == 0xEB || (c >= 0x70 && c <= 0x7F) {",
"`t`t`trel++",
"`t`t}",
"`t`tif c == 0xCC || c == 0x90 {",
"`t`t`tpad++",
"`t`t}",
"`t}",
"`tn := to - from",
"`tswitch {",
"`tcase !exec:",
"`t`tout = append(out, `"`", `"YAKEEN: KAMZOR - ye section code nahi hai, decode galat ho sakta hai.`")",
"`tcase n > 0 && pad > n/2:",
"`t`tout = append(out, `"`", `"YAKEEN: KAMZOR - row zyada tar padding hai.`")",
"`tcase rel > 0:",
"`t`tout = append(out, `"`", `"YAKEEN: ANDAZA - relative bytes hain, ?? karne ke baad dobara check karo.`")",
"`tdefault:",
"`t`tout = append(out, `"`", `"YAKEEN: ACHAY - koi relative byte nahi, magar test phir bhi zaroori hai.`")",
"`t}",
"`treturn out",
"}"))
Save $p $l

"PATCH OK"
