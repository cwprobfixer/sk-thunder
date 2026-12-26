$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$l.AddRange([string[]]@(
"",
"var projectPath string",
"",
"func projectNew() {",
"`tprojectPath = `"`"",
"`tsetText(buildCmd, `"powershell -ExecutionPolicy Bypass -File .\\scripts\\build.ps1`")",
"`tsetText(buildDir, `".`")",
"`tsetText(buildTO, `"300`")",
"`tsetText(mainWin, `"SK Thunder by Sajid Khan v1.3 - CW ProbFixer`")",
"`tbuildAppend(`"[info] naya project`")",
"}",
"",
"func projectOpen() {",
"`tp := openPEDialog()",
"`tif p == `"`" {",
"`t`treturn",
"`t}",
"`tb, err := os.ReadFile(p)",
"`tif err != nil {",
"`t`tbuildAppend(`"[err] `" + err.Error())",
"`t`treturn",
"`t}",
"`tvar cfg map[string]string",
"`tif err := json.Unmarshal(b, &cfg); err != nil {",
"`t`tbuildAppend(`"[err] project kharab: `" + err.Error())",
"`t`treturn",
"`t}",
"`tif v, ok := cfg[`"command`"]; ok {",
"`t`tsetText(buildCmd, v)",
"`t}",
"`tif v, ok := cfg[`"dir`"]; ok {",
"`t`tsetText(buildDir, v)",
"`t}",
"`tif v, ok := cfg[`"timeout`"]; ok {",
"`t`tsetText(buildTO, v)",
"`t}",
"`tprojectPath = p",
"`tsetText(mainWin, `"SK Thunder - `"+filepath.Base(p))",
"`tbuildAppend(`"[info] project khula: `" + p)",
"}",
"",
"func projectSaveAs() {",
"`tp := saveDialog(`"Project save karo`", `"json`")",
"`tif p == `"`" {",
"`t`treturn",
"`t}",
"`tprojectPath = p",
"`tprojectSave()",
"}",
"",
"func projectSave() {",
"`tif projectPath == `"`" {",
"`t`tprojectSaveAs()",
"`t`treturn",
"`t}",
"`tb, _ := json.MarshalIndent(projectData(), `"`", `"  `")",
"`tif err := os.WriteFile(projectPath, b, 0o644); err != nil {",
"`t`tbuildAppend(`"[err] `" + err.Error())",
"`t`treturn",
"`t}",
"`tsetText(mainWin, `"SK Thunder - `"+filepath.Base(projectPath))",
"`tbuildAppend(`"[info] project save: `" + projectPath)",
"}",
"",
"func projectData() map[string]string {",
"`treturn map[string]string{`"command`": getText(buildCmd), `"dir`": getText(buildDir), `"timeout`": getText(buildTO)}",
"}",
"",
"func projectClose() {",
"`tprojectNew()",
"`tbuildAppend(`"[info] project band`")",
"}"))
Save $p $l

$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'Ctrl  K", 965' 0
$l.InsertRange($i + 1, [string[]]@(
"`tbutton(mainWin, `"New`", 1050, 8, 60, 30, 641, `"secondary`")",
"`tbutton(mainWin, `"Open`", 1116, 8, 60, 30, 642, `"secondary`")",
"`tbutton(mainWin, `"Save`", 1182, 8, 60, 30, 643, `"secondary`")",
"`tbutton(mainWin, `"Save as`", 1248, 8, 70, 30, 644, `"secondary`")",
"`tbutton(mainWin, `"Close`", 1324, 8, 60, 30, 645, `"secondary`")"))
$i = Find-Line $l '^\tcase id == 638:' 0
$l.InsertRange($i, [string[]]@(
"`tcase id == 641:",
"`t`tprojectNew()",
"`tcase id == 642:",
"`t`tprojectOpen()",
"`tcase id == 643:",
"`t`tprojectSave()",
"`tcase id == 644:",
"`t`tprojectSaveAs()",
"`tcase id == 645:",
"`t`tprojectClose()"))
Save $p $l
"PATCH OK"
