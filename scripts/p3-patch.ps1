$ErrorActionPreference = "Stop"
$path = "cmd\skthunder\main_windows.go"
Copy-Item $path "$path.bak" -Force
$lines = [System.Collections.ArrayList]@(Get-Content $path -Encoding UTF8)

function Find-Line($pattern, $from) {
    for ($i = $from; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { return $i }
    }
    throw "anchor nahi mila: $pattern"
}

$i = Find-Line 'Disasm pane \(section row click' 0
$lines.RemoveRange($i, 6)
$lines.InsertRange($i, [string[]]@("`tbuildDisasmPane(mainWin)"))

$i = Find-Line 'aobLabel := panelLabel' 0
$lines.RemoveRange($i, 8)

$i = Find-Line 'case id == idGuideBtn:' 0
$lines.InsertRange($i, [string[]]@(
"`tcase id == idSearchAOB:",
"`t`tsearchAOB()",
"`tcase id == 601:",
"`t`tdisasmPage(-1)",
"`tcase id == 602:",
"`t`tdisasmPage(1)",
"`tcase id == 603:",
"`t`tbuildAOBFromSelection()"))

$i = Find-Line 'risk %d/100 \(%s\)' 0
$lines.RemoveRange($i - 1, 1)
$lines.InsertRange($i - 1, [string[]]@(
"`tif pane == `"Disasm`" {",
"`t`tsetText(readyLabel, disasmStatusText())",
"`t} else if parseMode && parsed != nil {"))

$i = Find-Line '^\s*if flagDecode \{' 0
$lines.RemoveRange($i, 5)
$lines.InsertRange($i, [string[]]@(
"`t`tdisasmOffset = int(sec.RawPtr)",
"`t`trenderDisasm()"))

$i = Find-Line 'BytePreview\(parsed.Data' 0
$lines.RemoveRange($i, 2)
$lines.InsertRange($i, [string[]]@(
"`t`t`tdisasmOffset = int(sec.RawPtr)",
"`t`t`trenderDisasm()"))

Set-Content $path -Value $lines -Encoding UTF8
"PATCH OK"
