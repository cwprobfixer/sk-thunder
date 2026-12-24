//go:build windows

package main

import (
	"fmt"
	"path/filepath"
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
	explainBox uintptr
	lastPat      string
	lastErr      string
	disasmSel    int
	logLines     []string
)

const idDisasmBox = 604

const disasmPageRows = 40

func buildDisasmPane(parent uintptr) {
	p := panelLabel(parent, "", 262, 126, 1640, 760, fontMain)
	disasmTitle = panelLabel(parent, "Disasm", 282, 150, 640, 28, fontMain)
	edAOB = edit(parent, "48 8B ?? ??", 326, 184, 340, 30, idSearchAOB)
	panelLabel(parent, "AOB", 282, 188, 40, 24, fontMain)
	searchBtn := button(parent, "Search AOB", 676, 184, 130, 30, idSearchAOB, "primary")
	buildBtn := button(parent, "Build AOB", 816, 184, 120, 30, 603, "secondary")
	disasmGroup = append(disasmGroup, p, disasmTitle, edAOB, searchBtn, buildBtn,
		mutedLabel(parent, "HIT", 282, 222, 40, 20),
		mutedLabel(parent, "ROW", 310, 222, 40, 20),
		mutedLabel(parent, "ADDRESS", 345, 222, 100, 20),
		mutedLabel(parent, "BYTES", 429, 222, 150, 20),
		mutedLabel(parent, "ASCII", 779, 222, 100, 20),
		mutedLabel(parent, "INSTRUCTION", 912, 222, 130, 20),
		mutedLabel(parent, "OPERANDS", 1059, 222, 200, 20))
	disasmBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 246, 950, 516, idDisasmBox, fontMono)
	xrefLbl = panelLabel(parent, "Xrefs: —", 282, 770, 700, 24, fontMain)
	countLbl = mutedLabel(parent, "Showing 0 of 0", 1000, 772, 220, 22)
	prev := button(parent, "Prev Page", 282, 800, 110, 30, 601, "secondary")
	next := button(parent, "Next Page", 402, 800, 110, 30, 602, "secondary")
	logBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 838, 1588, 44, 0, fontSmall)
	resPanel = panelLabel(parent, "", 1252, 126, 650, 700, fontMain)
	panelLabel(parent, "ACTION & RESULTS", 1272, 140, 320, 24, fontMain)
	resBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 1272, 172, 610, 240, 0, fontMono)
	panelLabel(parent, "SK AI - MADAD", 1272, 420, 300, 24, fontMain)
	explainBox = control(parent, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 1272, 448, 610, 362, 0, fontSmall)
	setText(explainBox, explainText())
	disasmGroup = append(disasmGroup, explainBox)
	disasmGroup = append(disasmGroup, disasmBox, xrefLbl, countLbl, prev, next, logBox, resPanel, resBox)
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

func renderDisasm() {
	if parsed == nil {
		setText(disasmBox, "Koi file nahi · Load PE")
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
	if readyLabel != 0 {
		setText(readyLabel, disasmStatusText())
	}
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
		next = ((len(parsed.Data)-1)/step)*step
	}
	disasmOffset = next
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
	case lastErr != "":
		b = append(b, "", "Pattern samajh nahi aaya: "+lastErr)
		b = append(b, "", "Suggestion:", " - 0x hata do, sirf hex bytes ya ?? likho", " - masalan: 48 8B ?? ??", " - har byte ke beech space rakho")
	case lastPat != "" && len(disasmHits) == 0:
		b = append(b, "", "Pattern: "+lastPat)
		b = append(b, "", "0 hits - ye bytes is file me nahi mile.")
		b = append(b, "", "Suggestion:", " - pattern chhota karo", " - badalte bytes ki jagah ?? lagao", " - Build AOB se row ka pattern banao")
	case len(disasmHits) > 0:
		b = append(b, "", fmt.Sprintf("%d hits mile. Pehla 0x%08X, section %s.", len(disasmHits), disasmHits[0], sectionOf(disasmHits[0])))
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
