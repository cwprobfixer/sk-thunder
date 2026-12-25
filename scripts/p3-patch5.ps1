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
$i = Find-Line $l '^\tfor _, in := range r\.Insts\[1:\] \{' 0
if (($l[$i+2] -match '^\t\}$') -and ($l[$i+3] -match '^\t\}$')) { $l.RemoveAt($i+3); "extra brace hataya" }
Save $p $l
"PATCH OK"
