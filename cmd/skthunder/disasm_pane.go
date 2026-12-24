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
	logLines     []string
)

const disasmPageRows = 40

func buildDisasmPane(parent uintptr) {
	p := panelLabel(parent, "", 262, 126, 1640, 760, fontMain)
	disasmTitle = panelLabel(parent, "Disasm", 282, 150, 640, 28, fontMain)
	edAOB = edit(parent, "48 8B ?? ??", 326, 184, 340, 30, idSearchAOB)
	panelLabel(parent, "AOB", 282, 188, 40, 24, fontMain)
	searchBtn := button(parent, "Search AOB", 676, 184, 130, 30, idSearchAOB, "primary")
	buildBtn := button(parent, "Build AOB", 816, 184, 120, 30, 603, "secondary")
	disasmGroup = append(disasmGroup, p, disasmTitle, edAOB, searchBtn, buildBtn,
		mutedLabel(parent, "  ADDRESS", 282, 222, 100, 20),
		mutedLabel(parent, "  BYTES", 366, 222, 150, 20),
		mutedLabel(parent, "  ASCII", 716, 222, 100, 20),
		mutedLabel(parent, "  INSTRUCTION", 849, 222, 130, 20),
		mutedLabel(parent, "  OPERANDS", 1024, 222, 200, 20))
	disasmBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 246, 950, 516, 0, fontMono)
	xrefLbl = panelLabel(parent, "Xrefs: —", 282, 770, 700, 24, fontMain)
	countLbl = mutedLabel(parent, "Showing 0 of 0", 1000, 772, 220, 22)
	prev := button(parent, "Prev Page", 282, 800, 110, 30, 601, "secondary")
	next := button(parent, "Next Page", 402, 800, 110, 30, 602, "secondary")
	logBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 838, 1588, 44, 0, fontSmall)
	resPanel = panelLabel(parent, "", 1252, 126, 650, 700, fontMain)
	panelLabel(parent, "ACTION & RESULTS", 1272, 140, 320, 24, fontMain)
	resBox = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 1272, 172, 610, 630, 0, fontMono)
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
	for _, r := range rows {
		hit := false
		for _, h := range disasmHits {
			if h >= r.Offset && h < r.Offset+thunder.RowBytes {
				hit = true
				break
			}
		}
		if hit {
			b.WriteString("> ")
		} else {
			b.WriteString("  ")
		}
		b.WriteString(thunder.FormatRow(r))
		if len(r.Insts) > 0 && r.Insts[len(r.Insts)-1].Cont {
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
	renderDisasm()
}

func searchAOB() {
	if parsed == nil {
		disasmLog("WARN", "Pehle PE file kholo")
		return
	}
	pat := strings.TrimSpace(getText(edAOB))
	hits, err := thunder.AOBHits(parsed.Data, pat)
	if err != nil {
		disasmHits = nil
		setText(resBox, "0 hits · pattern teko\r\n"+err.Error())
		disasmLog("WARN", err.Error())
		renderDisasm()
		return
	}
	disasmHits = hits
	if len(hits) == 0 {
		setText(resBox, "0 hits · pattern teko\r\n"+pat)
		disasmLog("WARN", "0 hits · "+pat)
		renderDisasm()
		return
	}
	disasmOffset = hits[0] - hits[0]%thunder.RowBytes
	setText(disasmTitle, fmt.Sprintf("%s  hit 0x%08X", filepath.Base(parsed.Path), hits[0]))
	setText(resBox, fmt.Sprintf("AOB matches: %d found\r\nBase offset: 0x%08X\r\nLength: %d bytes\r\nSection: %s\r\n\r\n%s",
		len(hits), hits[0], len(strings.Fields(pat)), sectionOf(hits[0]), pat))
	disasmLog("NEXT", fmt.Sprintf("%d hits · pehla 0x%08X", len(hits), hits[0]))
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
