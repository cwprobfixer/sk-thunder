$ErrorActionPreference = "Stop"
$b = "internal\thunder\buildrunner.go"
Copy-Item $b "$b.bak" -Force
$l = Get-Content -LiteralPath $b
if (-not ($l | Select-String -SimpleMatch '"strings"')) {
    $ii = ($l | Select-String -SimpleMatch 'import (' | Select-Object -First 1).LineNumber
    if (-not $ii) { throw "import block nahi mila" }
    $new = @(); $new += $l[0..($ii-1)]; $new += "`t`"strings`""; $new += $l[$ii..($l.Count-1)]
    Set-Content -LiteralPath $b -Value $new -Encoding UTF8
    $l = Get-Content -LiteralPath $b
}
$s = ($l | Select-String -SimpleMatch 'func CopyArtifacts(').LineNumber
if (-not $s) { throw "CopyArtifacts nahi mila" }
$e = -1
for ($k = $s; $k -lt $l.Count; $k++) { if ($l[$k] -eq '}') { $e = $k + 1; break } }
if ($e -lt 0) { throw "function ka band brace nahi mila" }
$fn = @(
'func CopyArtifacts(srcDirs []string, dst string, since time.Time) ([]Artifact, error) {',
"`tif err := os.MkdirAll(dst, 0o755); err != nil {",
"`t`treturn nil, err",
"`t}",
"`tvar out []Artifact",
"`tvar errs []string",
"`tfor _, d := range srcDirs {",
"`t`tentries, err := os.ReadDir(d)",
"`t`tif err != nil {",
"`t`t`tcontinue",
"`t`t}",
"`t`tfor _, e := range entries {",
"`t`t`tif e.IsDir() {",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tinfo, err := e.Info()",
"`t`t`tif err != nil || info.ModTime().Before(since) {",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tsrc := filepath.Join(d, e.Name())",
"`t`t`tcp := filepath.Join(dst, e.Name())",
"`t`t`tsrcSum, err := sha256File(src)",
"`t`t`tif err != nil {",
"`t`t`t`terrs = append(errs, `"hash src `"+e.Name()+`": `"+err.Error())",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tif err := copyFile(src, cp); err != nil {",
"`t`t`t`terrs = append(errs, `"copy `"+e.Name()+`": `"+err.Error())",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tcpSum, err := sha256File(cp)",
"`t`t`tif err != nil {",
"`t`t`t`terrs = append(errs, `"hash cp `"+e.Name()+`": `"+err.Error())",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tif cpSum != srcSum {",
"`t`t`t`terrs = append(errs, `"sha mismatch `"+e.Name())",
"`t`t`t`tcontinue",
"`t`t`t}",
"`t`t`tout = append(out, Artifact{Path: cp, Size: info.Size(), SHA: cpSum})",
"`t`t}",
"`t}",
"`tif len(out) > 0 {",
"`t`tvar sb strings.Builder",
"`t`tfor _, a := range out {",
"`t`t`tsb.WriteString(a.SHA + `"  `" + filepath.Base(a.Path) + `"`n`")",
"`t`t}",
"`t`t_ = os.WriteFile(filepath.Join(dst, `"sha256sums.txt`"), []byte(sb.String()), 0o644)",
"`t}",
"`tif len(errs) > 0 {",
"`t`treturn out, fmt.Errorf(`"%s`", strings.Join(errs, `"; `"))",
"`t}",
"`treturn out, nil",
'}'
)
$new = @(); $new += $l[0..($s-2)]; $new += $fn; if ($e -lt $l.Count) { $new += $l[$e..($l.Count-1)] }
Set-Content -LiteralPath $b -Value $new -Encoding UTF8
$g = "cmd\skthunder\build_pane.go"
Copy-Item $g "$g.bak" -Force
$m = Get-Content -LiteralPath $g
$u = ($m | Select-String -SimpleMatch 'dir := filepath.Join("artifacts"').LineNumber
if (-not $u) { throw "artifact block nahi mila" }
$blk = @(
"`tdir := filepath.Join(`"artifacts`", time.Now().Format(`"20060102-150405`"))",
"`tarts, aerr := thunder.CopyArtifacts([]string{`"dist`", `"out`"}, dir, buildStartAt)",
"`tif aerr != nil {",
"`t`tbuildAppend(`"[warn] artifacts: `" + aerr.Error())",
"`t}",
"`tif len(arts) > 0 {",
"`t`tfor _, a := range arts {",
"`t`t`tbuildAppend(`"[art] `" + a.String())",
"`t`t}",
"`t`tbuildAppend(fmt.Sprintf(`"[art] %d file copy + sha256 verify -> %s`", len(arts), dir))",
"`t`tlastArtifacts = dir",
"`t} else if aerr == nil {",
"`t`tbuildAppend(`"[art] koi naya artifact nahi mila`")",
"`t}"
)
$new = @(); $new += $m[0..($u-2)]; $new += $blk; if (($u+6) -lt $m.Count) { $new += $m[($u+6)..($m.Count-1)] }
Set-Content -LiteralPath $g -Value $new -Encoding UTF8
"PATCH OK"
