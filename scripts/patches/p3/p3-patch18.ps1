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
$i = Find-Line $l '^\tguideOpen     bool' 0
$l.InsertRange($i + 1, [string[]]@("`tstepsBox      uintptr"))
$i = Find-Line $l '^func openGuideText' 0
$j = Find-Line $l '^\}$' ($i + 1)
$l.RemoveRange($i, $j - $i + 1)
$l.InsertRange($i, [string[]]@(
"func openGuideText(title, body string) {",
"`tif guideWin == 0 {",
"`t`tguideWin = createWindow(`"SKThunderGuide`", `"SK Thunder - `"+title, wsOverlappedWindow, 180, 80, 1180, 820, 0, 0)",
"`t`tif guideWin == 0 {",
"`t`t`treturn",
"`t`t}",
"`t`tguideBox = control(guideWin, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 16, 16, 590, 740, 0, fontMain)",
"`t`tlabel(guideWin, `"AGAR YE HO TO`", 620, 16, 520, 28, fontTitle, colText, brushBg)",
"`t`tstepsBox = control(guideWin, `"EDIT`", `"`", wsBorder|esMultiline|esReadOnly|wsVScroll, 620, 52, 528, 704, 0, fontMain)",
"`t`tsetText(stepsBox, stepsText())",
"`t}",
"`tsetText(guideWin, `"SK Thunder - `"+title)",
"`tsetText(guideBox, strings.ReplaceAll(body, `"\n`", `"\r\n`"))",
"`tguideOpen = true",
"`tprocShowWindow.Call(guideWin, swShow)",
"`tprocBringToTop.Call(guideWin)",
"`tprocSendMessageW.Call(guideBox, 0x00B1, ^uintptr(0), ^uintptr(0))",
"}",
"",
"func stepsText() string {",
"`treturn strings.Join([]string{",
"`t`t`"Har soorat ka apna agla qadam hai.`",",
"`t`t`"`",",
"`t`t`"AGAR 0 hits aaye`",",
"`t`t`"TO: pattern chhota karo, ya agli row shamil karo.`",",
"`t`t`"`",",
"`t`t`"AGAR 100 se zyada hits aaye`",",
"`t`t`"TO: pattern lamba karo, badalte bytes ?? karo.`",",
"`t`t`"`",",
"`t`t`"AGAR pattern samajh na aaye`",",
"`t`t`"TO: 0x hata do, har byte ke baad space rakho.`",",
"`t`t`"`",",
"`t`t`"AGAR hit sirf CC ya 90 padding pe ho`",",
"`t`t`"TO: agla asal instruction chuno, padding akele kaam nahi karti.`",",
"`t`t`"`",",
"`t`t`"AGAR hit kisi call ya jmp target pe ho`",",
"`t`t`"TO: us se agla offset chuno, warna doosre version me na milega.`",",
"`t`t`"`",",
"`t`t`"AGAR bilkul 1 hit bache`",",
"`t`t`"TO: Build AOB, Copy, phir patterns.json me daalo aur manifest hooks[] me naam likho.`",",
"`t`t`"`",",
"`t`t`"AGAR bytes text niklen (path, message)`",",
"`t`t`"TO: achay candidate hain, magar poora text lo, aadha nahi.`",",
"`t`t`"`",",
"`t`t`"AGAR tool ka version badal jaye`",",
"`t`t`"TO: wohi pattern dobara Search karo. 1 hit na mile to bundle unsupported likho.`",",
"`t`t`"`",",
"`t`t`"AGAR pata na chale ke kya karna hai`",",
"`t`t`"TO: SK AI panel dekho, wahan maujooda row ka analysis likha hota hai.`",",
"`t}, `"\r\n`")",
"}"))
Save $p $l

"PATCH OK"
