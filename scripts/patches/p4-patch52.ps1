$ErrorActionPreference = "Stop"
$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Get-Content -LiteralPath $p
function Ins($lines, $afterMatch) {
    $i = ($l | Select-String -SimpleMatch $afterMatch | Select-Object -First 1).LineNumber
    if (-not $i) { throw ("anchor nahi mila: " + $afterMatch) }
    $script:n = @(); $script:n += $l[0..($i-1)]; $script:n += $lines; $script:n += $l[$i..($l.Count-1)]
    $script:l = $script:n
}
Ins @("`thistory       *thunder.History", "`tbuildStartedCmd string", "`tbuildStartedDir string") "buildCancel  uintptr"
Ins @('func buildRecord(state string, code int, arts int) {', "`tif history == nil {", "`t`t_ = os.MkdirAll(`"logs`", 0o755)", "`t`th, err := thunder.OpenHistory(filepath.Join(`"logs`", `"history.db`"))", "`t`tif err != nil {", "`t`t`treturn", "`t`t}", "`t`thistory = h", "`t}", "`t_, _ = history.Add(thunder.RunRecord{Command: buildStartedCmd, Dir: buildStartedDir, ExitCode: code, State: state, StartedAt: buildStartAt, EndedAt: time.Now(), Artifacts: arts})", '}', '', 'func buildShowHistory() {', "`tbuildRecord(`"`", 0, 0)", "`trecs, err := history.Recent(20)", "`tif err != nil {", "`t`tbuildAppend(`"[warn] history: `" + err.Error())", "`t`treturn", "`t}", "`tif len(recs) == 0 {", "`t`tbuildAppend(`"[hist] koi purana run nahi`")", "`t`treturn", "`t}", "`tbuildAppend(fmt.Sprintf(`"[hist] aakhri %d run:`", len(recs)))", "`tfor _, r := range recs {", "`t`tbuildAppend(fmt.Sprintf(`"[hist] #%d %s  %s  exit %d  art %d  %s`", r.ID, r.StartedAt.Format(`"2006-01-02 15:04`"), r.State, r.ExitCode, r.Artifacts, r.Command))", "`t}", '}', '') "func buildFinish(code int) {"
Ins @("`tbuildRecord(`"pass`", 0, len(arts))") 'buildAppend("[done] exit code 0")'
Ins @("`t`tbuildRecord(`"fail`", code, 0)") 'buildAppend(fmt.Sprintf("[done] exit code %d", code))'
Ins @("`tbuildRecord(reason, -1, 0)") 'buildAppend("[warn] build " + reason)'
Ins @("`tbuildStartedCmd = cmdline", "`tbuildStartedDir = dir") "buildTimeout = to"
Ins @("`thistBtn := button(parent, `"History`", 912, 730, 90, 30, 648, `"secondary`")") 'saveLogBtn := button(parent, "Save log"'
$l = $l -replace 'saveLogBtn\)', 'saveLogBtn, histBtn)'
Set-Content -LiteralPath $p -Value $l -Encoding UTF8
$m = "cmd\skthunder\main_windows.go"
Copy-Item $m "$m.bak" -Force
$k = Get-Content -LiteralPath $m
$i = ($k | Select-String -SimpleMatch 'case id == 647:').LineNumber
if (-not $i) { throw "case 647 nahi mila" }
$n = @(); $n += $k[0..($i-1)]; $n += @("`tcase id == 648:", "`t`tbuildShowHistory()"); $n += $k[$i..($k.Count-1)]
Set-Content -LiteralPath $m -Value $n -Encoding UTF8
"PATCH OK"
