//go:build windows

// SK Thunder by Sajid Khan v1.1 — apni binaries/projects ka workbench.
// Founder: Sajid Ali Khan Baloch · CW ProbFixer · WhatsApp 03000241525
// Scope: sirf apni app parhna, build, test, report. Koi hook/patch/inject nahi.
// Halki native Windows app, light laptop par load kam, zero cost, offline.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"skthunder/internal/thunder"
)

// version build time par -ldflags "-X main.version=<sha>" se stamp hota hai.
var version = "dev"

func init() { runtime.LockOSThread() }

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procSetWindowTextW   = user32.NewProc("SetWindowTextW")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	procSendMessageW     = user32.NewProc("SendMessageW")
	procMessageBoxW      = user32.NewProc("MessageBoxW")
	procSetTimer         = user32.NewProc("SetTimer")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procCreateFontW      = gdi32.NewProc("CreateFontW")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSetBkColor       = gdi32.NewProc("SetBkColor")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")
	procSetFocus         = user32.NewProc("SetFocus")
	procGetKeyState      = user32.NewProc("GetKeyState")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsBorder           = 0x00800000
	wsVScroll          = 0x00200000
	wsTabStop          = 0x00010000
	esAutoHScroll      = 0x0080
	esMultiline        = 0x0004
	esReadOnly         = 0x0800
	esPassword         = 0x0020
	bsPushButton       = 0x0000
	bsAutoCheckbox     = 0x0003
	cbsDropdownList    = 0x0003
	wmDestroy          = 0x0002
	wmCommand          = 0x0111
	wmTimer            = 0x0113
	wmCtlColorStatic   = 0x0138
	wmCtlColorEdit     = 0x0133
	wmCtlColorBtn      = 0x0135
	wmSetFont          = 0x0030
	cbAddString        = 0x0143
	cbSetCurSel        = 0x014E
	cbGetCurSel        = 0x0147
	bmGetCheck         = 0x00F0
	emSetSel           = 0x00B1
	emScrollCaret      = 0x00B7
)

func utf16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}
type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

var (
	colBg     = rgb(9, 18, 32)
	colPanel  = rgb(16, 34, 54)
	colEdit   = rgb(22, 44, 66)
	colText   = rgb(238, 248, 252)
	colSub    = rgb(165, 210, 224)
	brushBg   uintptr
	brushEdit uintptr
	fontMain  uintptr
	fontTitle uintptr
	fontSmall uintptr
)

func makeFont(size int, bold bool) uintptr {
	w := 400
	if bold {
		w = 700
	}
	f, _, _ := procCreateFontW.Call(uintptr(-size), 0, 0, 0, uintptr(w), 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	return f
}

var wndProcCallback = syscall.NewCallback(wndProc)

func registerClass(name string) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	if brushBg == 0 {
		brushBg, _, _ = procCreateSolidBrush.Call(colBg)
		brushEdit, _, _ = procCreateSolidBrush.Call(colEdit)
	}
	wc := wndClassEx{cbSize: uint32(unsafe.Sizeof(wndClassEx{})), lpfnWndProc: wndProcCallback, hInstance: hInst, hbrBackground: brushBg, lpszClassName: utf16(name)}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
}

func createWindow(class, title string, style uint32, x, y, w, h int, parent uintptr, id int) uintptr {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	hw, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(title))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), hInst, 0)
	return hw
}
func control(parent uintptr, class, text string, style uint32, x, y, w, h, id int, font uintptr) uintptr {
	hw := createWindow(class, text, wsChild|wsVisible|style, x, y, w, h, parent, id)
	if font != 0 && hw != 0 {
		procSendMessageW.Call(hw, wmSetFont, font, 1)
	}
	return hw
}
func label(parent uintptr, text string, x, y, w, h int, font uintptr) uintptr {
	return control(parent, "STATIC", text, 0, x, y, w, h, 0, font)
}
func edit(parent uintptr, text string, x, y, w, id int) uintptr {
	return control(parent, "EDIT", text, wsBorder|wsTabStop|esAutoHScroll, x, y, w, 27, id, fontMain)
}
func button(parent uintptr, text string, x, y, w, id int) uintptr {
	return control(parent, "BUTTON", text, wsTabStop|bsPushButton, x, y, w, 34, id, fontMain)
}
func combo(parent uintptr, items []string, x, y, w, id int) uintptr {
	hw := control(parent, "COMBOBOX", "", cbsDropdownList|wsVScroll|wsTabStop, x, y, w, 220, id, fontMain)
	for _, it := range items {
		procSendMessageW.Call(hw, cbAddString, 0, uintptr(unsafe.Pointer(utf16(it))))
	}
	procSendMessageW.Call(hw, cbSetCurSel, 0, 0)
	return hw
}
func setText(hw uintptr, s string) {
	if hw != 0 {
		procSetWindowTextW.Call(hw, uintptr(unsafe.Pointer(utf16(s))))
	}
}
func getText(hw uintptr) string {
	n, _, _ := procGetWindowTextLen.Call(hw)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hw, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}
func comboSel(hw uintptr, items []string) string {
	i, _, _ := procSendMessageW.Call(hw, cbGetCurSel, 0, 0)
	if int(i) >= 0 && int(i) < len(items) {
		return items[i]
	}
	return items[0]
}
func msgBox(parent uintptr, title, text string) {
	procMessageBoxW.Call(parent, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), 0x40)
}
func openPath(path string) {
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16(path))), 0, 0, 1)
}
func copyToClipboard(text string) {
	u, _ := syscall.UTF16FromString(text)
	h, _, _ := procGlobalAlloc.Call(0x0042, uintptr(len(u)*2)) // GMEM_MOVEABLE|ZEROINIT
	if h == 0 {
		return
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return
	}
	procRtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)*2))
	procGlobalUnlock.Call(h)
	if r, _, _ := procOpenClipboard.Call(mainWin); r != 0 {
		procEmptyClipboard.Call()
		procSetClipboardData.Call(13, h) // CF_UNICODETEXT
		procCloseClipboard.Call()
	}
}

// --- App state ---
const (
	idNavBase = 200
	idTarget  = 300 + iota
	idProject
	idCommand
	idAOB
	idPalette
	idInspect
	idStrings
	idDisasm
	idAOBSearch
	idDemoTarget
	idCheckpoint
	idUndo
	idRecycle
	idBuild
	idCancel
	idRunTest
	idDiff
	idSaveVault
	idExportSTX
	idImportSTX
	idHandoff
	idScanPacks
	idDummyPack
	idAdvisor
	idReport
	idSelfDiag
	idFieldGuide
	idRoleBrief
	idOpenData
	idCopyOutput
	idAbout
	idLog
	idProgress
	idModuleTitle
	idPackScan2
	idPackDummy2
	idPackClose
	idGuide
	idSettings
	idUpdateCheck
	idFilter
	idStatusBar
	idGuideClose
	idSetAutosave
	idSetGuide
	idSetPacks
	idSetUpdate
	idSetClose
)

var (
	app         *thunder.App
	mainWin     uintptr
	packWin     uintptr
	guideWin    uintptr
	settingsWin uintptr
	statusBar   uintptr
	edFilter    uintptr
	logBox      uintptr
	progressBox uintptr
	moduleTitle uintptr
	edTarget    uintptr
	edProject   uintptr
	edCommand   uintptr
	edAOB       uintptr
	edPalette   uintptr
	modules     = []string{"Storm Core", "Inspector", "Disasm / AOB", "Build Runner", "Test Deck", "Vault", "Field Guide", "Role Split", "Handoff", "Packs", "Advisor", "Report"}
	moduleHelp  = map[string]string{
		"Storm Core":   "Event journal, checkpoint, 50-step undo, recycle bin. Bina snapshot waar nahi.",
		"Inspector":    "Apni exe/dll ka path likho, Inspect PE (primary) dabao: headers, sections entropy bars, imports group, TLS callbacks, packer, signature, risk breakdown. ? guide bhi hai. Sirf parhta hai.",
		"Disasm / AOB": "Entry hex view aur AOB pattern search (48 8B ?? ??). Read-only, koi patch nahi.",
		"Build Runner": "Project folder + command (go build ./... / msbuild) — live output, error file:line, Cancel.",
		"Test Deck":    "Apni exe chalao: exit code, timing, PASS/FAIL, before/after diff.",
		"Vault":        "Save/resume, autosave 10s, Export/Import .stx doosri machine ke liye.",
		"Field Guide":  "Har pane ki madad aur Urdu glossary. ? drawer ka kaam yahi button karta hai.",
		"Role Split":   "AUTO / YOU / AI tag, sirf mera kaam filter, AI brief copy-ready.",
		"Handoff":      "HANDOFF.md + context.json + adr + manifest + checksums ek click me.",
		"Packs":        "packs/ scan, pack.json, dummy example pack button+panel. Kharab pack chhup jata hai, crash nahi.",
		"Advisor":      "Toolchain version check aur upgrade mashwara. Kuch install nahi karta.",
		"Report":       "Markdown + JSON report, checksums, zip export.",
	}
	mu         sync.Mutex
	logQueue   []string
	progText   string
	busy       bool
	tickCount  int
	beforeSnap map[string]string
)

func queueLog(s string) {
	mu.Lock()
	logQueue = append(logQueue, time.Now().Format("15:04:05")+"  "+s)
	mu.Unlock()
}
func queueProg(msg string) {
	mu.Lock()
	progText = msg
	mu.Unlock()
}
func flushLog() {
	mu.Lock()
	lines := logQueue
	logQueue = nil
	prog := progText
	mu.Unlock()
	if len(lines) > 0 && logBox != 0 {
		cur := getText(logBox)
		if cur != "" {
			cur += "\r\n"
		}
		cur += strings.Join(lines, "\r\n")
		if len(cur) > 60000 {
			cur = cur[len(cur)-60000:]
		}
		setText(logBox, cur)
		procSendMessageW.Call(logBox, emSetSel, uintptr(len(cur)), uintptr(len(cur)))
		procSendMessageW.Call(logBox, emScrollCaret, 0, 0)
	}
	if prog != "" {
		setText(progressBox, prog)
	}
}

func runAsync(name string, fn func() (string, error)) {
	mu.Lock()
	if busy {
		mu.Unlock()
		queueLog("Ek kaam pehle se chal raha hai. Cancel dabao ya intezar karo.")
		return
	}
	busy = true
	mu.Unlock()
	queueLog(name + " shuru...")
	queueProg(name + " chal raha hai... (Cancel button se rukega)")
	go func() {
		defer func() {
			mu.Lock()
			busy = false
			mu.Unlock()
		}()
		out, err := fn()
		if out != "" {
			queueLog(out)
		}
		if err != nil {
			queueLog("ERROR: " + err.Error())
			queueProg("Error - log dekho, retry kar sakte ho")
			return
		}
		queueProg(name + " mukammal")
	}()
}

func syncInputs() {
	app.WS.TargetPath = strings.TrimSpace(getText(edTarget))
	app.WS.ProjectDir = strings.TrimSpace(getText(edProject))
	app.WS.BuildCommand = strings.TrimSpace(getText(edCommand))
	app.WS.AOBPattern = strings.TrimSpace(getText(edAOB))
}

func onCommand(id int) {
	target := strings.TrimSpace(getText(edTarget))
	project := strings.TrimSpace(getText(edProject))
	command := strings.TrimSpace(getText(edCommand))
	aob := strings.TrimSpace(getText(edAOB))
	switch {
	case id >= idNavBase && id < idNavBase+len(modules):
		m := modules[id-idNavBase]
		setText(moduleTitle, m)
		queueLog(m + ": " + moduleHelp[m])
		if m == "Packs" {
			openPacks()
		}
		if m == "Field Guide" {
			queueLog(thunder.FieldGuide())
		}
	case id == idDemoTarget:
		exe, _ := os.Executable()
		setText(edTarget, exe)
		queueLog("Demo target: yehi SK Thunder exe apni binary ke tor par set ho gayi. Ab Inspect dabao.")
	case id == idInspect:
		runAsync("Inspector", func() (string, error) {
			info, err := app.InspectWithProgress(target, func(pct int, msg string) {
				queueProg(fmt.Sprintf("Inspector %d%% — %s (Cancel se rukega)", pct, msg))
			})
			if err != nil {
				return "", err
			}
			return info.String(), nil
		})
	case id == idStrings:
		filter := strings.TrimSpace(getText(edFilter))
		runAsync("Strings", func() (string, error) { return thunder.StringsFiltered(target, 200, filter) })
	case id == idGuide:
		openGuide()
	case id == idSettings:
		openSettings()
	case id == idUpdateCheck:
		runAsync("Update Check", func() (string, error) {
			manifest := filepath.Join(app.DataDir, "update-manifest.json")
			if _, err := os.Stat(manifest); err != nil {
				return app.WriteUpdateManifestExample()
			}
			return thunder.CheckUpdateManifest(manifest)
		})
	case id == idDisasm:
		runAsync("Disasm", func() (string, error) { return thunder.HexDisasm(target, 128) })
	case id == idAOBSearch:
		runAsync("AOB search", func() (string, error) { return thunder.AOBSearch(target, aob) })
	case id == idCheckpoint:
		runAsync("Checkpoint", func() (string, error) { return app.Checkpoint(target) })
	case id == idUndo:
		runAsync("Undo", func() (string, error) { return app.Undo() })
	case id == idRecycle:
		runAsync("Recycle", func() (string, error) { return app.Recycle(target) })
	case id == idBuild:
		syncInputs()
		runAsync("Build", func() (string, error) {
			return app.Build(project, command, func(line string) { queueLog(line) })
		})
	case id == idCancel:
		queueLog(app.CancelCurrent())
	case id == idRunTest:
		runAsync("Test Deck", func() (string, error) {
			return app.RunTest(target, "", 0, func(line string) { queueLog(line) })
		})
	case id == idDiff:
		runAsync("Diff", func() (string, error) {
			dir := project
			if dir == "" {
				dir = filepath.Dir(target)
			}
			now, err := thunder.SnapshotHashes(dir)
			if err != nil {
				return "", err
			}
			if beforeSnap == nil {
				beforeSnap = now
				return fmt.Sprintf("Before snapshot le liya (%d files). Kaam ke baad Diff dobara dabao.", len(now)), nil
			}
			out := thunder.DiffHashes(beforeSnap, now)
			beforeSnap = now
			return out, nil
		})
	case id == idSaveVault:
		syncInputs()
		if err := app.Save(); err != nil {
			queueLog("ERROR: " + err.Error())
		} else {
			queueLog("Vault save ho gaya: " + app.DataDir)
		}
	case id == idExportSTX:
		syncInputs()
		runAsync("Export .stx", func() (string, error) { return app.ExportSTX() })
	case id == idImportSTX:
		// Import ke liye .stx ka path Target wali jagah likho
		runAsync("Import .stx", func() (string, error) { return app.ImportSTX(target) })
	case id == idHandoff:
		syncInputs()
		runAsync("Handoff", func() (string, error) { return app.Handoff() })
	case id == idScanPacks:
		_, summary := app.ScanPacks()
		queueLog(summary)
	case id == idDummyPack:
		queueLog(app.DummyPackAction())
	case id == idAdvisor:
		runAsync("Advisor", func() (string, error) { return thunder.Advisor(), nil })
	case id == idReport:
		runAsync("Report", func() (string, error) { return app.Report(target) })
	case id == idSelfDiag:
		runAsync("Self-Diag", func() (string, error) { return app.SelfDiag() })
	case id == idFieldGuide:
		queueLog(thunder.FieldGuide())
	case id == idRoleBrief:
		brief := thunder.RoleBrief(command)
		queueLog(brief)
		copyToClipboard(brief)
		queueLog("AI brief clipboard par copy ho gaya.")
	case id == idOpenData:
		openPath(app.DataDir)
	case id == idCopyOutput:
		copyToClipboard(getText(logBox))
		queueLog("Output clipboard par copy ho gaya.")
	case id == idAbout:
		msgBox(mainWin, "SK Thunder by Sajid Khan",
			"SK Thunder by Sajid Khan v1.1\nApni binaries/projects ka workbench: parho, build, test, report.\nFounder: Sajid Ali Khan Baloch\nCW ProbFixer, Super Market Depalpur\nWhatsApp: 03000241525\n\nScope: koi hook/patch/inject nahi. Sirf apni app.")
	}
}

// Command palette (Ctrl+K): naam likho, Enter ki jagah Run dabao ya Ctrl+K phir naam.
func runPalette() {
	q := strings.ToLower(strings.TrimSpace(getText(edPalette)))
	if q == "" {
		procSetFocus.Call(edPalette)
		queueLog("Command palette: inspect / build / test / report / packs / advisor / guide likho.")
		return
	}
	switch {
	case strings.Contains(q, "inspect"):
		onCommand(idInspect)
	case strings.Contains(q, "build"):
		onCommand(idBuild)
	case strings.Contains(q, "test"):
		onCommand(idRunTest)
	case strings.Contains(q, "report"):
		onCommand(idReport)
	case strings.Contains(q, "pack"):
		onCommand(idScanPacks)
	case strings.Contains(q, "advisor"):
		onCommand(idAdvisor)
	case strings.Contains(q, "guide"):
		onCommand(idFieldGuide)
	case strings.Contains(q, "handoff"):
		onCommand(idHandoff)
	case strings.Contains(q, "undo"):
		onCommand(idUndo)
	case strings.Contains(q, "settings"):
		onCommand(idSettings)
	case strings.Contains(q, "update"):
		onCommand(idUpdateCheck)
	case strings.Contains(q, "guide") || q == "?":
		onCommand(idGuide)
	default:
		queueLog("Palette: ye command nahi mili: " + q + " (inspect/build/test/report/packs/advisor/guide/handoff/undo)")
	}
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCommand:
		id := int(wParam & 0xffff)
		if id == idPackScan2 || id == idPackDummy2 || id == idPackClose {
			onPackCommand(id)
			return 0
		}
		if id == idGuideClose {
			procDestroyWindow.Call(guideWin)
			guideWin = 0
			return 0
		}
		if id >= idSetAutosave && id <= idSetClose {
			onSettingsCommand(id)
			return 0
		}
		onCommand(id)
		return 0
	case wmTimer:
		flushLog()
		if statusBar != 0 && app != nil {
			setText(statusBar, app.StatusLine())
		}
		tickCount++
		if tickCount%40 == 0 && app.WS.Flags["autosave"] { // 250ms x 40 = 10s autosave
			syncInputs()
			_ = app.Save()
		}
		return 0
	case wmCtlColorStatic, wmCtlColorBtn:
		procSetTextColor.Call(wParam, colText)
		procSetBkMode.Call(wParam, 1)
		return brushBg
	case wmCtlColorEdit:
		procSetTextColor.Call(wParam, colText)
		procSetBkColor.Call(wParam, colEdit)
		return brushEdit
	case wmDestroy:
		if hwnd == mainWin {
			syncInputs()
			_ = app.Save()
			procPostQuitMessage.Call(0)
		}
		if hwnd == packWin {
			packWin = 0
		}
		if hwnd == guideWin {
			guideWin = 0
		}
		if hwnd == settingsWin {
			settingsWin = 0
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

// --- Packs / Extensions window ---
func openPacks() {
	if packWin != 0 {
		procShowWindow.Call(packWin, 5)
		procUpdateWindow.Call(packWin)
		return
	}
	packWin = createWindow("SKThunderPacks", "SK Thunder - Packs / Extensions", wsOverlappedWindow, 260, 140, 640, 420, 0, 0)
	if packWin == 0 {
		_, summary := app.ScanPacks()
		msgBox(mainWin, "SK Thunder Packs", summary)
		return
	}
	label(packWin, "Packs (declarative, koi DLL/inject nahi)", 20, 16, 560, 26, fontTitle)
	_, summary := app.ScanPacks()
	control(packWin, "EDIT", summary, wsBorder|esMultiline|esReadOnly|wsVScroll, 20, 52, 590, 250, 0, fontSmall)
	button(packWin, "Scan Packs", 20, 320, 170, idPackScan2)
	button(packWin, "Dummy Pack Button", 210, 320, 200, idPackDummy2)
	button(packWin, "Band Karo", 430, 320, 150, idPackClose)
	procShowWindow.Call(packWin, 5)
	procUpdateWindow.Call(packWin)
}

func onPackCommand(id int) {
	switch id {
	case idPackScan2:
		_, summary := app.ScanPacks()
		queueLog(summary)
		msgBox(packWin, "Packs", summary)
	case idPackDummy2:
		msgBox(packWin, "Dummy Panel", app.DummyPackAction())
	case idPackClose:
		procDestroyWindow.Call(packWin)
		packWin = 0
	}
}

// --- Inspector ? Guide drawer ---
func openGuide() {
	if guideWin != 0 {
		procShowWindow.Call(guideWin, 5)
		procUpdateWindow.Call(guideWin)
		return
	}
	guideWin = createWindow("SKThunderGuide", "SK Thunder - Inspector Guide ?", wsOverlappedWindow, 300, 120, 680, 560, 0, 0)
	if guideWin == 0 {
		msgBox(mainWin, "Inspector Guide", thunder.InspectorGuide())
		return
	}
	label(guideWin, "Inspector Guide ? — Roman Urdu", 20, 14, 560, 28, fontTitle)
	control(guideWin, "EDIT", thunder.InspectorGuide(), wsBorder|esMultiline|esReadOnly|wsVScroll, 20, 50, 625, 420, 0, fontSmall)
	button(guideWin, "Band Karo", 20, 486, 160, idGuideClose)
	procShowWindow.Call(guideWin, 5)
	procUpdateWindow.Call(guideWin)
}

// --- Settings alag pane ---
func settingsText() string {
	f := app.WS.Flags
	return fmt.Sprintf("Settings (feature flags — naya behavior flag ke baghair nahi)\n\nAutosave: %v\nField Guide: %v\nPacks: %v\nUpdate Check: %v\nInspector Deep: %v\n\nData sirf isi PC par: %s\nKoi cloud nahi, koi key hardcode nahi.\nUpdater src/custom aur packs ko kabhi nahi chhoota.",
		f["autosave"], f["fieldGuide"], f["packs"], f["updateCheck"], f["inspectorDeep"], app.DataDir)
}
func openSettings() {
	if settingsWin != 0 {
		procShowWindow.Call(settingsWin, 5)
		procUpdateWindow.Call(settingsWin)
		return
	}
	settingsWin = createWindow("SKThunderSettings", "SK Thunder - Settings", wsOverlappedWindow, 320, 140, 640, 500, 0, 0)
	if settingsWin == 0 {
		msgBox(mainWin, "Settings", settingsText())
		return
	}
	label(settingsWin, "Settings", 20, 14, 400, 28, fontTitle)
	control(settingsWin, "EDIT", settingsText(), wsBorder|esMultiline|esReadOnly|wsVScroll, 20, 50, 585, 260, 0, fontSmall)
	button(settingsWin, "Autosave On/Off", 20, 330, 180, idSetAutosave)
	button(settingsWin, "Guide On/Off", 215, 330, 180, idSetGuide)
	button(settingsWin, "Packs On/Off", 410, 330, 180, idSetPacks)
	button(settingsWin, "Update Check On/Off", 20, 386, 220, idSetUpdate)
	button(settingsWin, "Band Karo", 410, 386, 180, idSetClose)
	procShowWindow.Call(settingsWin, 5)
	procUpdateWindow.Call(settingsWin)
}
func onSettingsCommand(id int) {
	toggle := func(key string) {
		app.WS.Flags[key] = !app.WS.Flags[key]
		_ = app.Save()
		queueLog("Settings: " + key + " = " + fmt.Sprint(app.WS.Flags[key]))
		msgBox(settingsWin, "Settings", settingsText())
	}
	switch id {
	case idSetAutosave:
		toggle("autosave")
	case idSetGuide:
		toggle("fieldGuide")
	case idSetPacks:
		toggle("packs")
	case idSetUpdate:
		toggle("updateCheck")
	case idSetClose:
		procDestroyWindow.Call(settingsWin)
		settingsWin = 0
	}
}

func main() {
	for _, a := range os.Args[1:] {
		if a == "--version" || a == "-version" {
			fmt.Println("SK Thunder by Sajid Khan", version)
			return
		}
	}
	defer func() {
		if r := recover(); r != nil && app != nil {
			// Crash journal: minidump ki jagah saaf crash report (honest limit)
			_ = os.WriteFile(filepath.Join(app.DataDir, "logs", "crash.txt"),
				[]byte(fmt.Sprintf("SK Thunder crash: %v\nWaqt: %s\n", r, time.Now())), 0o644)
			msgBox(0, "SK Thunder", fmt.Sprintf("App band ho gaya, crash report logs folder me hai: %v", r))
		}
	}()
	var err error
	app, err = thunder.Open()
	if err != nil {
		msgBox(0, "SK Thunder", "Data folder nahi bana: "+err.Error())
		return
	}
	fontMain = makeFont(15, false)
	fontTitle = makeFont(21, true)
	fontSmall = makeFont(13, false)
	// Har createWindow class lazmi register (regression test isay check karta hai)
	registerClass("SKThunderMain")
	registerClass("SKThunderPacks")
	registerClass("SKThunderGuide")
	registerClass("SKThunderSettings")
	mainWin = createWindow("SKThunderMain", "SK Thunder by Sajid Khan v1.1 - CW ProbFixer", wsOverlappedWindow, 40, 30, 1380, 840, 0, 0)
	if mainWin == 0 {
		msgBox(0, "SK Thunder", "Window nahi bani.")
		return
	}
	// Left sidebar (pane 1)
	label(mainWin, "SK Thunder", 16, 12, 170, 30, fontTitle)
	label(mainWin, "by Sajid Khan", 16, 42, 170, 22, fontSmall)
	// Grouped sidebar hard-lock: Analysis / Build / Verify / Keep, flat nahi.
	y := 74
	for _, g := range thunder.SidebarGroups() {
		label(mainWin, "— "+g.Group+" —", 16, y, 170, 20, fontSmall)
		y += 22
		for _, m := range g.Modules {
			idx := 0
			for i, mm := range modules {
				if mm == m {
					idx = i
				}
			}
			button(mainWin, m, 16, y, 170, idNavBase+idx)
			y += 38
		}
		y += 6
	}
	button(mainWin, "Settings", 16, y+4, 170, idSettings)
	label(mainWin, "Founder: Sajid Ali\nKhan Baloch\nCW ProbFixer\n03000241525", 16, 690, 170, 80, fontSmall)
	// Center workspace (pane 2)
	moduleTitle = label(mainWin, "Inspector", 210, 12, 360, 30, fontTitle)
	button(mainWin, "? Guide", 580, 10, 110, idGuide)
	label(mainWin, "Ek accent, ek primary button: Inspect PE", 705, 14, 260, 24, fontSmall)
	label(mainWin, "Apni exe/dll path", 210, 50, 150, 24, fontMain)
	edTarget = edit(mainWin, app.WS.TargetPath, 365, 48, 600, idTarget)
	label(mainWin, "Project folder", 210, 84, 150, 24, fontMain)
	edProject = edit(mainWin, app.WS.ProjectDir, 365, 82, 600, idProject)
	label(mainWin, "Build command", 210, 118, 150, 24, fontMain)
	edCommand = edit(mainWin, app.WS.BuildCommand, 365, 116, 380, idCommand)
	label(mainWin, "AOB pattern", 760, 118, 95, 24, fontMain)
	edAOB = edit(mainWin, app.WS.AOBPattern, 858, 116, 107, idAOB)
	label(mainWin, "Ctrl+K palette", 210, 152, 150, 24, fontMain)
	edPalette = edit(mainWin, "", 365, 150, 380, idPalette)
	label(mainWin, "Strings filter", 760, 152, 95, 24, fontMain)
	edFilter = edit(mainWin, "", 858, 150, 107, idFilter)
	actions := []struct {
		text string
		id   int
	}{
		{"Demo Target (apni exe)", idDemoTarget}, {"▶ Inspect PE", idInspect}, {"Strings", idStrings}, {"Disasm / Hex", idDisasm},
		{"AOB Search", idAOBSearch}, {"Checkpoint", idCheckpoint}, {"Undo", idUndo}, {"Recycle File", idRecycle},
		{"Build", idBuild}, {"Cancel", idCancel}, {"Run Test", idRunTest}, {"Diff Snapshot", idDiff},
		{"Save Vault", idSaveVault}, {"Export .stx", idExportSTX}, {"Import .stx", idImportSTX}, {"Handoff Pack", idHandoff},
		{"Scan Packs", idScanPacks}, {"Dummy Pack", idDummyPack}, {"Advisor", idAdvisor}, {"Report", idReport},
		{"Self-Diag", idSelfDiag}, {"Field Guide ?", idFieldGuide}, {"Role Brief Copy", idRoleBrief}, {"Open Data Folder", idOpenData},
		{"Copy Output", idCopyOutput}, {"Update Check", idUpdateCheck}, {"About / WhatsApp", idAbout},
	}
	for i, a := range actions {
		x := 210 + (i%4)*192
		y := 196 + (i/4)*42
		button(mainWin, a.text, x, y, 182, a.id)
	}
	statusBar = label(mainWin, app.StatusLine(), 210, 196+7*42, 755, 44, fontSmall)
	// Right inspector (pane 3)
	label(mainWin, "Inspector / Log", 990, 12, 340, 30, fontTitle)
	progressBox = label(mainWin, "Ready - Demo Target dabao, phir Inspect", 990, 48, 350, 44, fontSmall)
	logBox = control(mainWin, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 990, 100, 355, 560, idLog, fontSmall)
	label(mainWin, "Autosave har 10s\nData: Documents\\SK Thunder\nCtrl+K = command palette", 990, 672, 350, 60, fontSmall)

	procSetTimer.Call(mainWin, 1, 250, 0)
	procShowWindow.Call(mainWin, 3) // SW_MAXIMIZE
	procUpdateWindow.Call(mainWin)
	queueLog("SK Thunder tayyar hai. Pehla test: Demo Target dabao, phir Inspect PE — apni hi exe ki report aayegi.")
	queueLog("Build ke liye project folder + command likho. Data folder: " + app.DataDir)
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 {
			break
		}
		// Ctrl+K command palette
		if m.message == 0x0100 && m.wParam == 'K' { // WM_KEYDOWN
			ks, _, _ := procGetKeyState.Call(0x11) // VK_CONTROL
			if int16(ks) < 0 {
				runPalette()
				continue
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
