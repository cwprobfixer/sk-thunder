$ErrorActionPreference = "Stop"
function Load($p) { ,([System.Collections.ArrayList]@(Get-Content $p -Encoding UTF8)) }
function Save($p, $l) { Set-Content $p -Value $l -Encoding UTF8 }
function Find-Line($lines, $pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}
$p = "cmd\skthunder\main_windows.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'procGetOpenFileNameW' 0
$l.InsertRange($i + 1, [string[]]@("`tprocGetSaveFileNameW = syscall.NewLazyDLL(`"comdlg32.dll`").NewProc(`"GetSaveFileNameW`")"))
$i = Find-Line $l '^\tcase id == 637:' 0
$l.InsertRange($i + 4, [string[]]@(
"`tcase id == 638:",
"`t`tbuildSaveCfg()",
"`tcase id == 639:",
"`t`tbuildLoadCfg()",
"`tcase id == 640:",
"`t`tbuildSaveLog()"))
Save $p $l

$p = "cmd\skthunder\build_pane.go"
Copy-Item $p "$p.bak" -Force
$l = Load $p
$i = Find-Line $l 'import \(' 0
$l.InsertRange($i + 1, [string[]]@(
"`t`"encoding/json`"",
"`t`"syscall`"",
"`t`"unsafe`""))
$i = Find-Line $l 'artBtn := button' 0
$l.InsertRange($i + 1, [string[]]@(
"`tsaveCfgBtn := button(parent, `"Save config`", 592, 730, 100, 30, 638, `"secondary`")",
"`tloadCfgBtn := button(parent, `"Load config`", 702, 730, 100, 30, 639, `"secondary`")",
"`tsaveLogBtn := button(parent, `"Save log`", 812, 730, 90, 30, 640, `"secondary`")"))
$i = Find-Line $l 'buildOut, clearBtn, copyBtn, artBtn\)' 0
$l[$i] = $l[$i].Replace("artBtn)", "artBtn, saveCfgBtn, loadCfgBtn, saveLogBtn)")
$l.AddRange([string[]]@(
"",
"func saveDialog(title, defExt string) string {",
"`tbuf := make([]uint16, 1024)",
"`tofn := openFileName{",
"`t`tlStructSize: uint32(unsafe.Sizeof(openFileName{})),",
"`t`thwndOwner:   mainWin,",
"`t`tlpstrFile:   &buf[0],",
"`t`tnMaxFile:    uint32(len(buf)),",
"`t`tlpstrTitle:  utf16(title),",
"`t`tlpstrDefExt: utf16(defExt),",
"`t`tflags:       0x00000002 | 0x00000800,",
"`t}",
"`tr, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))",
"`tif r == 0 {",
"`t`treturn `"`"",
"`t}",
"`treturn syscall.UTF16ToString(buf)",
"}",
"",
"func buildSaveCfg() {",
"`tp := saveDialog(`"Build config save karo`", `"json`")",
"`tif p == `"`" {",
"`t`treturn",
"`t}",
"`tcfg := map[string]string{`"command`": getText(buildCmd), `"dir`": getText(buildDir), `"timeout`": getText(buildTO)}",
"`tb, _ := json.MarshalIndent(cfg, `"`", `"  `")",
"`tif err := os.WriteFile(p, b, 0o644); err != nil {",
"`t`tbuildAppend(`"[err] `" + err.Error())",
"`t`treturn",
"`t}",
"`tbuildAppend(`"[info] config save: `" + p)",
"}",
"",
"func buildLoadCfg() {",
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
"`t`tbuildAppend(`"[err] config kharab: `" + err.Error())",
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
"`tbuildAppend(`"[info] config load: `" + p)",
"}",
"",
"func buildSaveLog() {",
"`tp := saveDialog(`"Build log save karo`", `"log`")",
"`tif p == `"`" {",
"`t`treturn",
"`t}",
"`tif err := os.WriteFile(p, []byte(strings.Join(buildLog, `"\r\n`")), 0o644); err != nil {",
"`t`tbuildAppend(`"[err] `" + err.Error())",
"`t`treturn",
"`t}",
"`tbuildAppend(`"[info] log save: `" + p)",
"}"))
Save $p $l
"PATCH OK"
