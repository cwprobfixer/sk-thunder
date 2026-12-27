//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"skthunder/internal/thunder"
)

var (
	disasmOffset int
	disasmHits   []int
	countLbl     uintptr
	xrefLbl      uintptr
	resPanel     uintptr
	resBox       uintptr
	logBox       uintptr
	explainBox   uintptr
	lastPat      string
	lastErr      string
	disasmSel    int
	hitIdx       int
	prevBtn      uintptr
	nextBtn      uintptr
	jumpBox      uintptr
	logLines     []string
	mapBox       uintptr
	jumpMark     = -1
)

const idDisasmBox = 604

const disasmPageRows = 40

func buildDisasmPane(parent uintptr) {
	var g []uintptr
	p := panelLabel(parent, "", 262, 126, 1640, 760, fontMain)
	disasmTitle = panelLabel(parent, "Disasm", 282, 150, 640, 28, fontMain)
	aobLbl := panelLabel(parent, "AOB", 282, 188, 40, 24, fontMain)
	edAOB = edit(parent, "48 8B ?? ??", 326, 184, 340, 30, 649)
	searchBtn := button(parent, "Search AOB", 676, 184, 130, 30, idSearchAOB, "primary")
	buildBtn := button(parent, "Build AOB", 816, 184, 120, 30, 603, "secondary")
	jumpLbl := panelLabel(parent, "Jump", 950, 188, 40, 24, fontMain)
	jumpBox = edit(parent, "", 996, 184, 110, 30, 607)
	goBtn := button(parent, "Go", 1112, 184, 50, 30, 608, "secondary")
	g = append(g, p, disasmTitle, aobLbl, edAOB, searchBtn, buildBtn, jumpLbl, jumpBox, goBtn,
		mutedLabel(parent, "HIT", 282, 222, 40, 20),
		mutedLabel(parent, "ROW", 310, 222, 40, 20),
		mutedLabel(parent, "ADDRESS", 345, 222, 100, 20),
		mutedLabel(parent, "BYTES", 429, 222, 150, 20),
		mutedLabel(parent, "ASCII", 779, 222, 100, 20),
		mutedLabel(parent, "INSTRUCTION", 912, 222, 130, 20),
		mutedLabel(parent, "OPERANDS", 1059, 222, 200, 20))
	disasmBox = control(parent, "RICHEDIT50W", "", esMultiline|esReadOnly|0x80, 282, 246, 924, 516, idDisasmBox, fontMono)
	disasmBoxOldProc, _, _ = procSetWindowLongPtrW.Call(disasmBox, 3, disasmBoxProcCallback)
	mapBox = button(parent, "", 1212, 246, 24, 516, 650, "map")
	procSendMessageW.Call(disasmBox, 0x0443, 0, colEdit)
	setCharFormatAll(disasmBox, colText)
	xrefLbl = panelLabel(parent, "Xrefs: -", 282, 770, 700, 24, fontMain)
	countLbl = mutedLabel(parent, "Showing 0 of 0", 930, 772, 290, 22)
	prevBtn = button(parent, "Prev Page", 282, 800, 110, 30, 601, "secondary")
	nextBtn = button(parent, "Next Page", 402, 800, 110, 30, 602, "secondary")
	logBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 838, 1588, 44, 0, fontSmall)
	resPanel = panelLabel(parent, "", 1252, 126, 650, 700, fontMain)
	resLbl := panelLabel(parent, "ACTION & RESULTS", 1272, 140, 320, 24, fontMain)
	resBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 1272, 172, 610, 240, 0, fontMono)
	setText(resBox, "Koi action nahi chala. Pattern likho aur Search AOB dabao.")
	aiLbl := panelLabel(parent, "SK AI - MADAD", 1272, 420, 300, 24, fontMain)
	explainBox = control(parent, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 1272, 448, 610, 330, 0, fontSmall)
	copyBtn := button(parent, "Copy", 1272, 784, 90, 26, 605, "secondary")
	guideBtn := button(parent, "Poori guide", 1372, 784, 120, 26, 606, "secondary")
	g = append(g, disasmBox, mapBox, xrefLbl, countLbl, prevBtn, nextBtn, logBox, resPanel, resLbl, resBox, aiLbl, explainBox, copyBtn, guideBtn)
	setText(explainBox, explainText())
	disasmGroup = g
	disasmSel = -1
	renderDisasm()
}

func disasmLog(kind, msg string) {
	logLines = append(logLines, "["+kind+"] "+msg)
	if len(logLines) > 60 {
		logLines = logLines[len(logLines)-60:]
	}
	setText(logBox, strings.Join(logLines, "\r\n"))
}

func disasmStatusText() string {
	return fmt.Sprintf("v1.3  ●  PE · file bytes · no process · 0x%08X", disasmOffset)
}

func sectionOf(off int) string {
	if parsed == nil {
		return "-"
	}
	for _, s := range parsed.Sections {
		if off >= int(s.RawPtr) && off < int(s.RawPtr+s.RawSz) {
			return s.Name
		}
	}
	return "-"
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f') || c == 'x'
}

func colorizeDisasm() {
	if disasmBox == 0 {
		return
	}
	text := getText(disasmBox)
	lines := strings.Split(text, "\r\n")
	pos := 0
	for idx, ln := range lines {
		n := len(ln)
		if n > 90 {
			rowOff := disasmOffset + idx*thunder.RowBytes
			for _, h := range disasmHits {
				if h >= rowOff && h < rowOff+thunder.RowBytes {
					bi := h - rowOff
					cc := 21 + bi*3
					if cc+2 <= 69 {
						setCharBack(disasmBox, pos+cc, pos+cc+2, rgb(0, 96, 120))
					}
				}
			}
			if jumpMark >= 0 && jumpMark == rowOff {
				setCharBack(disasmBox, pos, pos+n, rgb(30, 70, 90))
			}
			seg := func(a, b int, col uintptr) {
				if a < 0 {
					a = 0
				}
				if b > n {
					b = n
				}
				setCharColor(disasmBox, pos+a, pos+b, col)
			}
			seg(0, 19, colMuted)
			seg(21, 69, rgb(120, 142, 158))
			seg(71, 87, rgb(146, 168, 146))
			seg(90, 105, colAccent)
			seg(106, n, colText)
			for k := 106; k < n; k++ {
				if isHexDigit(ln[k]) {
					j := k
					for j < n && isHexDigit(ln[j]) {
						j++
					}
					if j-k >= 2 {
						setCharColor(disasmBox, pos+k, pos+j, colAmber)
					}
					k = j
				}
			}
		}
		pos += n + 2
	}
}

func disasmEmptyState() {
	setText(disasmBox, "Koi file nahi khuli.\r\n\r\nDisasm pane file ke bytes dikhata hai, 16 per line, offset aur ASCII ke sath.\r\n\r\n1. Inspector me PE file kholo dabao.\r\n2. File chun lo, phir yahan wapas aao.\r\n3. AOB box me pattern likho, masalan 48 8B ?? ?? - live search chalti hai.")
	setText(countLbl, "Showing 0 of 0")
	setText(xrefLbl, "Xrefs: -")
	if prevBtn != 0 {
		procEnableWindow.Call(prevBtn, 0)
	}
	if nextBtn != 0 {
		procEnableWindow.Call(nextBtn, 0)
	}
}

func disasmLoadingState(name string) {
	setText(disasmBox, name+" parh raha hun...\r\n\r\nBytes load hone ke baad grid khud bhar jayegi.")
	setText(countLbl, "Showing 0 of 0")
	if prevBtn != 0 {
		procEnableWindow.Call(prevBtn, 0)
	}
	if nextBtn != 0 {
		procEnableWindow.Call(nextBtn, 0)
	}
}

func disasmErrorState(name, msg string) {
	setText(disasmBox, name+" parse nahi hui.\r\n\r\n"+msg+"\r\n\r\nKya karein:\r\n - file truncated lagti hai, dobara export karo\r\n - Inspector me doosri file kholo\r\n - phir Disasm par wapas aao")
	setText(countLbl, "Showing 0 of 0")
	setText(xrefLbl, "Xrefs: -")
}

func renderDisasm() {
	if mapBox != 0 {
		procInvalidateRect.Call(mapBox, 0, 0)
	}
	if parsed == nil {
		disasmEmptyState()
		setText(countLbl, "Showing 0 of 0")
		setText(xrefLbl, "Xrefs: —")
		return
	}
	data := parsed.Data
	rows := thunder.DecodeRows(data, disasmOffset, disasmPageRows)
	var b strings.Builder
	for i := range rows {
		for _, h := range disasmHits {
			if h >= rows[i].Offset && h < rows[i].Offset+thunder.RowBytes {
				rows[i].Hit = true
				break
			}
		}
		b.WriteString(thunder.FormatRow(rows[i]))
		if len(rows[i].Insts) > 0 && rows[i].Insts[len(rows[i].Insts)-1].Cont {
			b.WriteString(" >")
		}
		b.WriteString("\r\n")
	}
	setText(disasmBox, b.String())
	colorizeDisasm()
	end := disasmOffset + len(rows)*thunder.RowBytes
	if end > len(data) {
		end = len(data)
	}
	setText(countLbl, fmt.Sprintf("Showing %d–%d of %d", disasmOffset, end, len(data)))
	xr := thunder.Xrefs(data, disasmOffset)
	if len(xr) == 0 {
		setText(xrefLbl, "Xrefs: —")
	} else {
		var parts []string
		for i, x := range xr {
			if i >= 8 {
				parts = append(parts, "…")
				break
			}
			parts = append(parts, fmt.Sprintf("0x%08X", x))
		}
		setText(xrefLbl, fmt.Sprintf("Xrefs (%d): %s", len(xr), strings.Join(parts, "  ")))
	}
	if prevBtn != 0 {
		if disasmOffset <= 0 {
			procEnableWindow.Call(prevBtn, 0)
		} else {
			procEnableWindow.Call(prevBtn, 1)
		}
	}
	if nextBtn != 0 {
		if end >= len(data) {
			procEnableWindow.Call(nextBtn, 0)
		} else {
			procEnableWindow.Call(nextBtn, 1)
		}
	}
	if readyLabel != 0 {
		setText(readyLabel, disasmStatusText())
		if explainBox != 0 {
			setText(explainBox, explainText())
		}
	}
}

func scrollDisasm(rows int) {
	if parsed == nil {
		return
	}
	off := disasmOffset + rows*thunder.RowBytes
	if off < 0 {
		off = 0
	}
	if m := len(parsed.Data) - 1; off > m {
		off = m
	}
	disasmOffset = (off / thunder.RowBytes) * thunder.RowBytes
	renderDisasm()
}

func disasmPage(dir int) {
	if parsed == nil {
		return
	}
	step := disasmPageRows * thunder.RowBytes
	next := disasmOffset + dir*step
	if next < 0 {
		next = 0
	}
	if next > len(parsed.Data) {
		next = ((len(parsed.Data) - 1) / step) * step
	}
	disasmOffset = next
	jumpMark = -1
	disasmSel = -1
	renderDisasm()
}

func searchAOB() {
	if parsed == nil {
		disasmLog("WARN", "Pehle PE file kholo")
		return
	}
	pat := strings.TrimSpace(getText(edAOB))
	lastPat = pat
	hits, err := thunder.AOBHits(parsed.Data, pat)
	if err != nil {
		disasmHits = nil
		lastErr = err.Error()
		setText(resBox, "0 hits · pattern teko\r\n"+err.Error())
		disasmLog("WARN", err.Error())
		setText(explainBox, explainText())
		renderDisasm()
		return
	}
	disasmHits = hits
	hitIdx = 0
	lastErr = ""
	if len(hits) == 0 {
		setText(resBox, "0 hits · pattern teko\r\n"+pat)
		disasmLog("WARN", "0 hits · "+pat)
		setText(explainBox, explainText())
		renderDisasm()
		return
	}
	disasmOffset = hits[0] - hits[0]%thunder.RowBytes
	setText(disasmTitle, fmt.Sprintf("%s  hit 0x%08X", filepath.Base(parsed.Path), hits[0]))
	setText(resBox, fmt.Sprintf("AOB matches: %d found\r\nBase offset: 0x%08X\r\nLength: %d bytes\r\nSection: %s\r\n\r\n%s",
		len(hits), hits[0], len(strings.Fields(pat)), sectionOf(hits[0]), pat))
	disasmLog("NEXT", fmt.Sprintf("%d hits · pehla 0x%08X", len(hits), hits[0]))
	setText(explainBox, explainText())
	renderDisasm()
}

func buildAOBFromSelection() {
	if parsed == nil {
		return
	}
	end := disasmOffset + thunder.RowBytes
	if end > len(parsed.Data) {
		end = len(parsed.Data)
	}
	var parts []string
	for _, c := range parsed.Data[disasmOffset:end] {
		parts = append(parts, fmt.Sprintf("%02X", c))
	}
	pat := strings.Join(parts, " ")
	setText(edAOB, pat)
	setText(resBox, "AOB built from 0x"+fmt.Sprintf("%08X", disasmOffset)+"\r\n"+pat)
	disasmLog("NEXT", "AOB built · Search AOB dabao")
}

func selFromSelection() {
	line, _, _ := procSendMessageW.Call(disasmBox, 0x00C9, ^uintptr(0), 0)
	n := int(int32(line))
	disasmSel = n
	if n < 0 {
		return
	}
	off := disasmOffset + n*thunder.RowBytes
	setText(countLbl, fmt.Sprintf("Row %d - 0x%08X", n+1, off))
	setText(readyLabel, fmt.Sprintf("v1.3  -  row %d - 0x%08X - %s", n+1, off, sectionOf(off)))
	setText(explainBox, explainText())
}

func explainText() string {
	b := []string{"Sajid, ye panel khud bolta hai - jo hua wo parhta hai aur agla qadam batata hai."}
	b = append(b, "",
		"AOB kya hai:",
		"Bytes ka pattern, ?? wildcard ke sath. File me wahi jagah dhoondhta hai.",
		"",
		"Bundle me kahan:",
		"patterns.json me pattern jata hai, manifest.json ke hooks[] usay refer karte hain. Address badle to bhi pattern wahi jagah pakadta hai.")
	if parsed == nil {
		return strings.Join(append(b, "", "Abhi koi file nahi khuli.", "Inspector me PE file kholo, phir wapas aao."), "\r\n")
	}
	switch {
	case disasmSel >= 0 && lastErr == "":
		row := disasmOffset + disasmSel*thunder.RowBytes
		end := row + thunder.RowBytes
		if end > len(parsed.Data) {
			end = len(parsed.Data)
		}
		b = append(b, "", fmt.Sprintf("Row %d chuni hui hai, offset 0x%08X.", disasmSel+1, row))
		b = append(b, analyseAOB(parsed.Data, row, end)...)
		b = append(b, observe(parsed.Data, row, end)...)
		b = append(b, confidence(parsed.Data, row, end)...)
	case lastErr != "":
		b = append(b, "", "Pattern samajh nahi aaya: "+lastErr)
		b = append(b, "", "Suggestion:", " - 0x hata do, sirf hex bytes ya ?? likho", " - masalan: 48 8B ?? ??", " - har byte ke beech space rakho")
	case lastPat != "" && len(disasmHits) == 0:
		b = append(b, "", "Pattern: "+lastPat)
		b = append(b, "", "0 hits - ye bytes is file me nahi mile.")
		b = append(b, "", "Suggestion:", " - pattern chhota karo", " - badalte bytes ki jagah ?? lagao", " - Build AOB se row ka pattern banao")
	case len(disasmHits) > 0:
		n := len(disasmHits)
		b = append(b, "", fmt.Sprintf("%d hit mile. Pehla 0x%08X, section %s.", n, disasmHits[0], sectionOf(disasmHits[0])))
		if len(disasmHits) == 1 {
			b = append(b, "Yeh akela hit hai. Copy karke bundle me daal sakte ho.")
		} else if len(disasmHits) > 100 {
			b = append(b, "Bohot hits hain. Pattern lamba karo taake sirf kaam wali jagah bache.")
		} else {
			b = append(b, "F3 agla hit, Shift+F3 pichla. HIT column me > nishan dekho.")
		}
		b = append(b, "", fmt.Sprintf("Base offset 0x%08X, length %d bytes, section %s.", disasmHits[0], len(strings.Fields(lastPat)), sectionOf(disasmHits[0])))
	default:
		b = append(b, "", "Abhi kuch nahi chala.", "AOB box me pattern likho aur Search AOB dabao, ya kisi row pe click karo.")
	}
	if parsed != nil {
		b = append(b, "", "Faisla hit count aur 3 version test se karo.")
	}
	return strings.Join(b, "\r\n")
}

func analyseAOB(data []byte, from, to int) []string {
	out := []string{"", "Achay pattern ke liye:",
		" - 2 se 3 instructions chuno, 8 se 16 bytes",
		" - relative call/jump ke bytes ?? karo, warna doosre version me nahi milenge",
		" - pattern kisi call target ki shuruaat se na lo",
		" - Build AOB dabao, phir ?? wale bytes khud check karo",
		" - Search AOB se pakka karo ke sirf 1 hit rehta hai"}
	rel, pad := 0, 0
	for i := from; i < to && i < len(data); i++ {
		c := data[i]
		if c == 0xE8 || c == 0xE9 || c == 0xEB || (c >= 0x70 && c <= 0x7F) {
			rel++
		}
		if c == 0xCC || c == 0x90 {
			pad++
		}
	}
	n := to - from
	if rel > 0 {
		out = append(out, fmt.Sprintf("Is row me %d relative opcode hain, inhe ?? karo.", rel))
	}
	if n > 0 && pad > n/2 {
		out = append(out, "Row zyada tar padding (CC/90) hai, akeli kaam nahi karegi.")
	}
	if n < 8 {
		out = append(out, "8 se kam bytes hain, agli row bhi shamil karo.")
	}
	return out
}

func nextHit(dir int) {
	if len(disasmHits) == 0 {
		disasmLog("WARN", "Pehle Search AOB karo")
		return
	}
	hitIdx += dir
	if hitIdx < 0 {
		hitIdx = len(disasmHits) - 1
	}
	if hitIdx >= len(disasmHits) {
		hitIdx = 0
	}
	cur := disasmHits[hitIdx]
	disasmOffset = cur - cur%thunder.RowBytes
	disasmSel = -1
	setText(resBox, fmt.Sprintf("Hit %d / %d\r\nOffset 0x%08X\r\nSection %s", hitIdx+1, len(disasmHits), cur, sectionOf(cur)))
	disasmLog("NEXT", fmt.Sprintf("hit %d / %d", hitIdx+1, len(disasmHits)))
	setText(explainBox, explainText())
	renderDisasm()
}

func jumpTo() {
	txt := strings.TrimSpace(getText(jumpBox))
	txt = strings.TrimPrefix(strings.TrimPrefix(txt, "0x"), "0X")
	v, err := strconv.ParseUint(txt, 16, 32)
	if err != nil {
		disasmLog("WARN", "jump offset hex me likho, masalan 401000")
		return
	}
	disasmOffset = int(v) &^ 15
	jumpMark = disasmOffset
	disasmSel = -1
	renderDisasm()
}

func disasmGuide() string {
	return strings.Join([]string{
		"Disasm pane kya hai",
		"Chuni hui file ke bytes, 16 per line, offset aur ASCII ke sath. Koi process attach nahi hota, file read-only rehti hai.",
		"",
		"Column",
		"HIT - pattern milne ka nishan. ROW - line number. ADDRESS - file offset. BYTES - asal bytes. ASCII - wohi bytes text ki tarah, non-printable pe dot. INSTRUCTION aur OPERANDS - decoded x86.",
		"",
		"AOB kis liye",
		"AOB bytes ka pattern hai jis me ?? wildcard hota hai. Tool ka code update ho kar address badal jaye to bhi pattern wohi jagah pakadta hai. Hardcoded offset isi liye nahi chalte.",
		"",
		"Bundle me kahan",
		"1. Pattern patterns.json me daalo.",
		"2. manifest.json ke hooks[] me us pattern ka naam likho.",
		"3. sk_core.dll runtime pe pattern dhoondh kar wohi jagah hook karti hai.",
		"4. Har bundle 3 versions pe test hota hai.",
		"",
		"Tareeqa",
		"Row pe click karo, offset status bar me aata hai. Build AOB us row ke bytes se pattern banata hai. Jo bytes badalte hain un ki jagah ?? lagao, phir Search AOB se pakka karo ke sirf 1 hit rehta hai.",
		"",
		"Ghaltiyan",
		"0x chal jata hai magar space zaroori hai. 0 hits ka matlab pattern file me nahi. 100 se zyada hits ka matlab pattern chhota hai.",
	}, "\r\n")
}

func observe(data []byte, from, to int) []string {
	var out []string
	printable := 0
	for i := from; i < to && i < len(data); i++ {
		if data[i] >= 32 && data[i] < 127 {
			printable++
		}
	}
	if printable >= 8 {
		out = append(out, "", "Is row me text dikh raha hai:")
		out = append(out, "  "+strings.TrimSpace(string(data[from:to])))
		out = append(out, "Text wale bytes aksar stable hote hain, pattern ke liye achay hain.")
	}
	if s := sectionOf(from); s != "-" {
		out = append(out, "", "Section: "+s)
	}
	return out
}

func confidence(data []byte, from, to int) []string {
	var out []string
	sec := sectionOf(from)
	exec := false
	if parsed != nil {
		for _, s := range parsed.Sections {
			if s.Name == sec {
				exec = s.Executable
			}
		}
	}
	rel, pad := 0, 0
	for i := from; i < to && i < len(data); i++ {
		c := data[i]
		if c == 0xE8 || c == 0xE9 || c == 0xEB || (c >= 0x70 && c <= 0x7F) {
			rel++
		}
		if c == 0xCC || c == 0x90 {
			pad++
		}
	}
	n := to - from
	switch {
	case !exec:
		out = append(out, "", "YAKEEN: KAMZOR - ye section code nahi hai, decode galat ho sakta hai.")
	case n > 0 && pad > n/2:
		out = append(out, "", "YAKEEN: KAMZOR - row zyada tar padding hai.")
	case rel > 0:
		out = append(out, "", "YAKEEN: ANDAZA - relative bytes hain, ?? karne ke baad dobara check karo.")
	default:
		out = append(out, "", "YAKEEN: ACHAY - koi relative byte nahi, magar test phir bhi zaroori hai.")
	}
	return out
}
