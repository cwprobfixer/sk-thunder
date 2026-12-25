$ErrorActionPreference = "Stop"
$p="cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l=Get-Content $p
$r=($l|Select-String -SimpleMatch 'func buildRecord(').LineNumber
if(-not $r){throw "buildRecord nahi mila"}
$blk=@("`tif !ensureHistory() {","`t`treturn","`t}")
$n=@(); $n += $l[0..($r-1)]; $n += $blk; $n += $l[($r+8)..($l.Count-1)]
Set-Content $p -Value $n -Encoding UTF8
$l=Get-Content $p
$r=($l|Select-String -SimpleMatch 'func buildRecord(').LineNumber
$fn=@('func ensureHistory() bool {',"`tif history != nil {","`t`treturn true","`t}","`t_ = os.MkdirAll(`"logs`", 0o755)","`th, err := thunder.OpenHistory(filepath.Join(`"logs`", `"history.db`"))","`tif err != nil {","`t`treturn false","`t}","`thistory = h","`treturn true",'}','')
$n=@(); $n += $l[0..($r-2)]; $n += $fn; $n += $l[($r-1)..($l.Count-1)]
Set-Content $p -Value $n -Encoding UTF8
$l=Get-Content $p
for($i=0;$i -lt $l.Count;$i++){ if($l[$i] -match 'buildRecord\("", 0, 0\)'){ $l[$i] = "`tif !ensureHistory() {"; $l = $l[0..$i] + @("`t`tbuildAppend(`"[warn] history khul nahi rahi`")","`t`treturn","`t}") + $l[($i+1)..($l.Count-1)]; break } }
Set-Content $p -Value $l -Encoding UTF8
$s="scripts\suite.ps1"; $q=Get-Content $s
$i=($q|Select-String -SimpleMatch 'NATEEJA: PASS=').LineNumber
$blk2=@('W ""','W "===== F: history ====="','Reset','[void][S32]::PostMessage($mainH, 0x0111, [IntPtr]648, [IntPtr]::Zero)','Start-Sleep 1','$t = Box','Chk "history lines" ($t -match ''\[hist\]'') ""','Chk "history db" (Test-Path logs\history.db) ""','')
$n2=@(); $n2 += $q[0..($i-2)]; $n2 += $blk2; $n2 += $q[($i-1)..($q.Count-1)]
Set-Content $s -Value $n2 -Encoding UTF8
"PATCH OK"
