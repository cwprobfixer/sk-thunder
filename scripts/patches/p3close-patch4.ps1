$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\disasm_pane.go"
Copy-Item $p "$p.bak" -Force
$d = Get-Content -LiteralPath $p
$fn = @(
'func disasmEmptyState() {',
"`tsetText(disasmBox, `"Koi file nahi khuli.`r`n`r`nDisasm pane file ke bytes dikhata hai, 16 per line, offset aur ASCII ke sath.`r`n`r`n1. Inspector me PE file kholo dabao.`r`n2. File chun lo, phir yahan wapas aao.`r`n3. AOB box me pattern likho, masalan 48 8B ?? ?? - live search chalti hai.`")",
"`tsetText(countLbl, `"Showing 0 of 0`")",
"`tsetText(xrefLbl, `"Xrefs: -`")",
"`tif prevBtn != 0 {",
"`t`tprocEnableWindow.Call(prevBtn, 0)",
"`t}",
"`tif nextBtn != 0 {",
"`t`tprocEnableWindow.Call(nextBtn, 0)",
"`t}",
'}',
'',
'func disasmLoadingState(name string) {',
"`tsetText(disasmBox, name+`" parh raha hun...`r`n`r`nBytes load hone ke baad grid khud bhar jayegi.`")",
"`tsetText(countLbl, `"Showing 0 of 0`")",
"`tif prevBtn != 0 {",
"`t`tprocEnableWindow.Call(prevBtn, 0)",
"`t}",
"`tif nextBtn != 0 {",
"`t`tprocEnableWindow.Call(nextBtn, 0)",
"`t}",
'}',
'',
'func disasmErrorState(name, msg string) {',
"`tsetText(disasmBox, name+`" parse nahi hui.`r`n`r`n`"+msg+`"`r`n`r`nKya karein:`r`n - file truncated lagti hai, dobara export karo`r`n - Inspector me doosri file kholo`r`n - phir Disasm par wapas aao`")",
"`tsetText(countLbl, `"Showing 0 of 0`")",
"`tsetText(xrefLbl, `"Xrefs: -`")",
'}',
''
)
$i = ($d | Select-String -SimpleMatch 'func renderDisasm() {').LineNumber
if (-not $i) { throw "renderDisasm nahi mila" }
$n = @(); $n += $d[0..($i-2)]; $n += $fn; $n += $d[($i-1)..($d.Count-1)]
Set-Content -LiteralPath $p -Value $n -Encoding UTF8
$d = Get-Content -LiteralPath $p
$a = ($d | Select-String -SimpleMatch 'setText(disasmBox, "Koi file nahi - Inspector me PE file kholo, phir wapas aao")').LineNumber
if (-not $a) { throw "nil branch nahi mili" }
$d[$a-1] = "`t`tdisasmEmptyState()"
$b = ($d | Select-String -SimpleMatch '`tsetText(countLbl, "Showing 0 of 0")').LineNumber
$b = ($b | Select-Object -Last 1)
Set-Content -LiteralPath $p -Value $d -Encoding UTF8
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$k = Get-Content -LiteralPath $m
$i = ($k | Select-String -SimpleMatch 'parseProg, parseDone = thunder.InspectAsync(ctx, path)').LineNumber
if (-not $i) { throw "startParsePath nahi mila" }
$add = @("`tdisasmLoadingState(filepath.Base(path))")
$n = @(); $n += $k[0..($i-1)]; $n += $add; $n += $k[$i..($k.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
$k = Get-Content -LiteralPath $m
$i = ($k | Select-String -SimpleMatch 'setText(readyLabel, "v1.3   ●  Parse error').LineNumber
if (-not $i) { throw "parse error nahi mila" }
$add = @("`t`t`tdisasmErrorState(filepath.Base(flagFile), res.Err.Error())")
$n = @(); $n += $k[0..($i-1)]; $n += $add; $n += $k[$i..($k.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
"PATCH OK"
