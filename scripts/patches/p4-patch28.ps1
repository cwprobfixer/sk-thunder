$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
$p = "internal\thunder\buildrunner.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
foreach ($imp in @('"crypto/sha256"', '"encoding/hex"', '"io"')) {
    for ($k = 0; $k -lt $l.Count; $k++) {
        if ($l[$k].Trim() -eq $imp) { $l.RemoveAt($k); break }
    }
}
for ($k = 0; $k -lt $l.Count; $k++) { $l[$k] = $l[$k].Replace("errLineRe", "errBuildRe") }
Save $p $l
"PATCH OK"
