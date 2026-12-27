//go:build windows

// SK Thunder by Sajid Khan v1.3 — P1 layout wahi, P2 parsing -parse flag ke peeche (default off, off ho to dummy).
// Founder: Sajid Ali Khan Baloch · CW ProbFixer · WhatsApp 03000241525
// Scope: sirf apni app. Is phase me koi parsing nahi, koi hook/patch/inject nahi.
// Layout dono binding images jaisa: grouped sidebar, center Inspector,
// right Risk/Compiler/TLS, neeche status bar. Redesign nahi.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"skthunder/internal/thunder"
)

var version = "dev"

func init() { runtime.LockOSThread() }

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procRegisterClassExW  = user32.NewProc("RegisterClassExW")
	procCreateWindowExW   = user32.NewProc("CreateWindowExW")
	procDefWindowProcW    = user32.NewProc("DefWindowProcW")
	procSetWindowLongPtrW = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW   = user32.NewProc("CallWindowProcW")
	procGetMessageW       = user32.NewProc("GetMessageW")
	procTranslateMessage  = user32.NewProc("TranslateMessage")
	procDispatchMessageW  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage   = user32.NewProc("PostQuitMessage")
	procSetWindowTextW    = user32.NewProc("SetWindowTextW")
	procGetWindowTextW    = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen  = user32.NewProc("GetWindowTextLengthW")
	procSendMessageW      = user32.NewProc("SendMessageW")
	procMessageBoxW       = user32.NewProc("MessageBoxW")
	procSetTimer          = user32.NewProc("SetTimer")
	procShowWindow        = user32.NewProc("ShowWindow")
	procUpdateWindow      = user32.NewProc("UpdateWindow")
	procDestroyWindow     = user32.NewProc("DestroyWindow")
	procGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	procCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
	procCreateFontW       = gdi32.NewProc("CreateFontW")
	procSetTextColor      = gdi32.NewProc("SetTextColor")
	procSetBkColor        = gdi32.NewProc("SetBkColor")
	procSetBkMode         = gdi32.NewProc("SetBkMode")
	procFillRect          = user32.NewProc("FillRect")
	procDrawTextW         = user32.NewProc("DrawTextW")
	procSetFocus          = user32.NewProc("SetFocus")
	procGetKeyState       = user32.NewProc("GetKeyState")
	procGetFocus          = user32.NewProc("GetFocus")
	procOpenClipboard     = user32.NewProc("OpenClipboard")
	procEmptyClipboard    = user32.NewProc("EmptyClipboard")
	procSetClipboardData  = user32.NewProc("SetClipboardData")
	procCloseClipboard    = user32.NewProc("CloseClipboard")
	procGlobalAlloc       = kernel32.NewProc("GlobalAlloc")
	procGlobalLock        = kernel32.NewProc("GlobalLock")
	procGlobalUnlock      = kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory     = kernel32.NewProc("RtlMoveMemory")
	procInvalidateRect    = user32.NewProc("InvalidateRect")
	procEnableWindow      = user32.NewProc("EnableWindow")
	procFrameRect         = user32.NewProc("FrameRect")
	procSetWindowPos      = user32.NewProc("SetWindowPos")
	procBringToTop        = user32.NewProc("BringWindowToTop")
	procLoadCursorW       = user32.NewProc("LoadCursorW")
	procGetCursorPos      = user32.NewProc("GetCursorPos")
	procScreenToClient    = user32.NewProc("ScreenToClient")
	procGetClientRect     = user32.NewProc("GetClientRect")
	procGetOpenFileNameW  = syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW")
	procGetSaveFileNameW  = syscall.NewLazyDLL("comdlg32.dll").NewProc("GetSaveFileNameW")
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
	bsOwnerDraw        = 0x000B
	wmDestroy          = 0x0002
	wmCommand          = 0x0111
	wmTimer            = 0x0113
	wmDrawItem         = 0x002B
	wmCtlColorStatic   = 0x0138
	wmCtlColorEdit     = 0x0133
	wmSetFont          = 0x0030
	dtCenter           = 0x0001
	dtVCenter          = 0x0004
	dtSingleLine       = 0x0020
	dtLeft             = 0x0000
	swHide             = 0
	swShow             = 5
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
type rect struct{ left, top, right, bottom int32 }
type drawItem struct {
	ctlType, ctlID, itemID, itemAction, itemState uint32
	hwndItem, hDC                                 uintptr
	rcItem                                        rect
	itemData                                      uintptr
}

func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

// Ek hi accent rang (teal), baqi dark panel rang binding image walay.
var (
	colBg      = rgb(11, 15, 20)
	colPanel   = rgb(18, 24, 31)
	colPanel2  = rgb(24, 33, 43)
	colEdit    = rgb(16, 22, 29)
	colText    = rgb(232, 238, 242)
	colMuted   = rgb(139, 152, 165)
	colAccent  = rgb(20, 184, 166)
	colAccentD = rgb(13, 59, 58)
	colGreen   = rgb(52, 211, 153)
	colAmber   = rgb(251, 191, 36)
	colRed     = rgb(248, 113, 113)
	brushBg    uintptr
	brushPanel uintptr
	brushEdit  uintptr
	brushAcc   uintptr
	brushAccD  uintptr
	brushRed   uintptr
	brushPan2  uintptr
	fontMain   uintptr
	fontTitle  uintptr
	fontSmall  uintptr
	fontMono   uintptr
	fontBig    uintptr
)

func makeFont(size int, bold bool, face string) uintptr {
	w := 400
	if bold {
		w = 700
	}
	f, _, _ := procCreateFontW.Call(uintptr(-size), 0, 0, 0, uintptr(w), 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16(face))))
	return f
}

var wndProcCallback = syscall.NewCallback(wndProc)

var buildOutOldProc uintptr
var buildOutProcCallback = syscall.NewCallback(buildOutWndProc)

var disasmBoxOldProc uintptr
var disasmBoxProcCallback = syscall.NewCallback(disasmBoxWndProc)

func disasmBoxWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case 0x020A:
		d := int(int16(wParam >> 16))
		if d > 0 {
			scrollDisasm(-3)
		} else {
			scrollDisasm(3)
		}
		return 0
	case 0x0100:
		switch wParam {
		case 0x21:
			scrollDisasm(-disasmPageRows)
			return 0
		case 0x22:
			scrollDisasm(disasmPageRows)
			return 0
		case 0x24:
			scrollDisasm(-1 << 24)
			return 0
		case 0x23:
			scrollDisasm(1 << 24)
			return 0
		}
	}
	r, _, _ := procCallWindowProcW.Call(disasmBoxOldProc, hwnd, uintptr(message), wParam, lParam)
	return r
}

func buildOutWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procCallWindowProcW.Call(buildOutOldProc, hwnd, uintptr(message), wParam, lParam)
	if message == 0x0202 || message == 0x0203 {
		buildOpenErrorAt()
	}
	return r
}

type charRange struct{ cpMin, cpMax int32 }
type charFormat2 struct {
	cbSize          uint32
	dwMask          uint32
	dwEffects       uint32
	yHeight         int32
	yOffset         int32
	crTextColor     uint32
	bCharSet        byte
	bPitchAndFamily byte
	szFaceName      [32]uint16
	dwWeight        uint16
	sSpacing        uint16
	crBackColor     uint32
	lcid            uint32
	dwReserved      uint32
	sStyle          int16
	wKerning        uint16
	bUnderlineType  byte
	bAnimation      byte
	bRevAuthor      byte
	bUnderlineColor byte
}

const cfmColor = 0x40000000
const cfmBackColor = 0x04000000

func setCharBack(hw uintptr, from, to int, col uintptr) {
	if hw == 0 || to <= from {
		return
	}
	cr := charRange{cpMin: int32(from), cpMax: int32(to)}
	procSendMessageW.Call(hw, 0x0437, 0, uintptr(unsafe.Pointer(&cr)))
	cf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmBackColor, crBackColor: uint32(col)}
	procSendMessageW.Call(hw, 0x0444, 1, uintptr(unsafe.Pointer(&cf)))
}

func setCharColor(hw uintptr, from, to int, col uintptr) {
	if hw == 0 || to <= from {
		return
	}
	cr := charRange{cpMin: int32(from), cpMax: int32(to)}
	procSendMessageW.Call(hw, 0x0437, 0, uintptr(unsafe.Pointer(&cr)))
	cf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmColor, crTextColor: uint32(col)}
	procSendMessageW.Call(hw, 0x0444, 1, uintptr(unsafe.Pointer(&cf)))
}

func setCharFormatAll(hw uintptr, col uintptr) {
	cf := charFormat2{cbSize: uint32(unsafe.Sizeof(charFormat2{})), dwMask: cfmColor, crTextColor: uint32(col)}
	procSendMessageW.Call(hw, 0x0444, 4, uintptr(unsafe.Pointer(&cf)))
}

func loadRichEdit() {
	_, _ = syscall.LoadLibrary("Msftedit.dll")
}

func registerClass(name string) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	if brushBg == 0 {
		brushBg, _, _ = procCreateSolidBrush.Call(colBg)
		brushPanel, _, _ = procCreateSolidBrush.Call(colPanel)
		brushPan2, _, _ = procCreateSolidBrush.Call(colPanel2)
		brushEdit, _, _ = procCreateSolidBrush.Call(colEdit)
		brushAcc, _, _ = procCreateSolidBrush.Call(colAccent)
		brushAccD, _, _ = procCreateSolidBrush.Call(colAccentD)
		brushRed, _, _ = procCreateSolidBrush.Call(colRed)
	}
	cursor, _, _ := procLoadCursorW.Call(0, 32512)
	wc := wndClassEx{cbSize: uint32(unsafe.Sizeof(wndClassEx{})), lpfnWndProc: wndProcCallback, hInstance: hInst, hbrBackground: brushBg, hCursor: cursor, lpszClassName: utf16(name)}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
}

func createWindow(class, title string, style uint32, x, y, w, h int, parent uintptr, id int) uintptr {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	hw, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(title))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), hInst, 0)
	return hw
}

var (
	labelColor = map[uintptr]uintptr{}
	labelBrush = map[uintptr]uintptr{}
	buttonKind = map[uintptr]string{} // primary / secondary / nav / row
)

func control(parent uintptr, class, text string, style uint32, x, y, w, h, id int, font uintptr) uintptr {
	hw := createWindow(class, text, wsChild|wsVisible|style, x, y, w, h, parent, id)
	if font != 0 && hw != 0 {
		procSendMessageW.Call(hw, wmSetFont, font, 1)
	}
	return hw
}
func label(parent uintptr, text string, x, y, w, h int, font uintptr, color, brush uintptr) uintptr {
	hw := control(parent, "STATIC", text, 0, x, y, w, h, 0, font)
	labelColor[hw] = color
	labelBrush[hw] = brush
	return hw
}
func panelLabel(parent uintptr, text string, x, y, w, h int, font uintptr) uintptr {
	return label(parent, text, x, y, w, h, font, colText, brushPanel)
}
func labelNoWrap(parent uintptr, text string, x, y, w, h int) uintptr {
	// SS_LEFTNOWORDWRAP 0x0C: lamba label agli row par nahi chadhta.
	hw := control(parent, "STATIC", text, 0x0C, x, y, w, h, 0, fontSmall)
	labelColor[hw] = colMuted
	labelBrush[hw] = brushPanel
	return hw
}
func mutedLabel(parent uintptr, text string, x, y, w, h int) uintptr {
	return label(parent, text, x, y, w, h, fontSmall, colMuted, brushPanel)
}
func edit(parent uintptr, text string, x, y, w, h, id int) uintptr {
	return control(parent, "EDIT", text, wsBorder|wsTabStop|esAutoHScroll, x, y, w, h, id, fontMain)
}
func button(parent uintptr, text string, x, y, w, h, id int, kind string) uintptr {
	hw := control(parent, "BUTTON", text, wsTabStop|bsOwnerDraw, x, y, w, h, id, fontMain)
	buttonKind[hw] = kind
	return hw
}
func setText(hw uintptr, s string) {
	if hw != 0 {
		procSetWindowTextW.Call(hw, uintptr(unsafe.Pointer(utf16(s))))
		procInvalidateRect.Call(hw, 0, 1)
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
func msgBox(parent uintptr, title, text string) {
	procMessageBoxW.Call(parent, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), 0x40)
}
func copyToClipboard(text string) {
	u, _ := syscall.UTF16FromString(text)
	h, _, _ := procGlobalAlloc.Call(0x0042, uintptr(len(u)*2))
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
		procSetClipboardData.Call(13, h)
		procCloseClipboard.Call()
	}
}
func showGroup(group []uintptr, show bool) {
	cmd := uintptr(swHide)
	if show {
		cmd = swShow
	}
	for _, hw := range group {
		procShowWindow.Call(hw, cmd)
	}
}

const (
	idNavBase     = 200
	idSettingsBtn = 300 + iota
	idGuideBtn
	idExportBtn
	idPrimaryBtn
	idOpenPEBtn
	idPalette
	idFilter
	idCopyString
	idSendAOB
	idSearchAOB
	idGuideClose
	idSectionBase = 400
	idStringBase  = 420
)

var (
	app              *thunder.App
	mainWin          uintptr
	guideWin         uintptr
	guidePanel       uintptr
	guideTitle       uintptr
	guideBox         uintptr
	guideOpen        bool
	stepsBox         uintptr
	titleLabel       uintptr
	subtitleLabel    uintptr
	primaryBtn       uintptr
	statusLabel      uintptr
	readyLabel       uintptr
	edPalette        uintptr
	edFilter         uintptr
	edAOB            uintptr
	disasmTitle      uintptr
	disasmBox        uintptr
	otherTitle       uintptr
	otherBox         uintptr
	modules          = []string{"Inspector", "Disasm", "Strings", "Build Runner", "Test Deck", "Report", "Vault", "Handoff", "Packs"}
	currentPane      = "Inspector"
	loaded           bool
	selectedStr      int
	tickCount        int
	emptyGroup       []uintptr
	dummyGroup       []uintptr
	disasmGroup      []uintptr
	otherGroup       []uintptr
	stringsGroup     []uintptr
	stringRows2      []uintptr
	edFilterS        uintptr
	stringsCountLbl  uintptr
	stringsFooterLbl uintptr
	inspStrCountLbl  uintptr
	inspStrFootLbl   uintptr
	navButtons       []uintptr
	parseMode        bool
	flagFile         string
	flagPane         string
	flagHelp         bool
	flagDecode       bool
	parsed           *thunder.PEInfo
	parsedStrings    []thunder.FoundString
	sectionRows      []uintptr
	stringRows       []uintptr
	riskRows         []uintptr
	compIconLbl      uintptr
	compNameLbl      uintptr
	compVerLbl       uintptr
	compConfLbl      uintptr
	riskTotalLbl     uintptr
	riskLabelLbl     uintptr
	riskPanelLbl     uintptr
	riskFooterLbl    uintptr
	fileTitleLbl     uintptr
	filePathLbl      uintptr
	fileSizeLbl      uintptr
	fileArchLbl      uintptr
	fileSubLbl       uintptr
	fileShaLbl       uintptr
	fileEntryLbl     uintptr
	fileBaseLbl      uintptr
	fileSecsLbl      uintptr
	fileImpsLbl      uintptr
	importsLbl       uintptr
	parseCancel      context.CancelFunc
	parseDone        <-chan thunder.InspectResult
	parseProg        <-chan int
)

func primaryText(pane string) string {
	switch pane {
	case "Inspector":
		return "⌕  Inspect"
	case "Disasm":
		return "Search AOB"
	case "Strings":
		return "Copy String"
	case "Build Runner":
		return "▶  Build"
	case "Test Deck":
		return "▶  Run Tests"
	case "Report":
		return "Export Report"
	case "Vault":
		return "Save Vault"
	case "Handoff":
		return "Make Handoff"
	case "Packs":
		return "Scan Packs"
	case "Settings":
		return "Save Settings"
	}
	return "Inspect"
}
func commaNum(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
func subtitleText(pane string) string {
	switch pane {
	case "Build Runner":
		return "Project build - Local only - No cloud"
	case "Inspector":
		return "PE Inspector  •  Static analysis  •  No execution"
	case "Test Deck":
		return "Test Deck  •  go test -json  •  local only"
	case "Disasm":
		if parseMode && parsed != nil {
			return "Loaded: " + filepath.Base(parsed.Path)
		}
		return "PE Disasm - File bytes only - No process"
	case "Strings":
		if parseMode && parsed != nil {
			return fmt.Sprintf("Strings  •  %s strings  •  Copy / Send to AOB", commaNum(parsed.StringsTotal))
		}
		return "Strings  •  Dummy rows  •  Copy / Send to AOB"
	case "Settings":
		return "Settings  •  Feature flags  •  Local only"
	case "Report":
		return "Report  •  Markdown + JSON  •  local only"
	case "Vault":
		return "Vault  •  Checkpoint / Recycle / Undo  •  local only"
	default:
		return pane + "  •  Dummy data  •  P1 UI shell"
	}
}

func setPane(pane string) {
	if guideOpen && pane != currentPane {
		closeGuide()
	}
	currentPane = pane
	setText(titleLabel, pane)
	setText(subtitleLabel, subtitleText(pane))
	setText(primaryBtn, primaryText(pane))
	if pane == "Disasm" {
		procShowWindow.Call(primaryBtn, swHide)
	} else {
		procShowWindow.Call(primaryBtn, swShow)
	}
	for i, m := range modules {
		if m == pane {
			buttonKind[navButtons[i]] = "navsel"
		} else {
			buttonKind[navButtons[i]] = "nav"
		}
		procInvalidateRect.Call(navButtons[i], 0, 1)
	}
	// Inspector/Strings dummy data ek hi binding layout me hai.
	isInspector := pane == "Inspector" || pane == "Strings"
	showGroup(emptyGroup, isInspector && !loaded)
	showGroup(dummyGroup, pane == "Inspector" && loaded)
	showGroup(stringsGroup, pane == "Strings" && loaded)
	showGroup(disasmGroup, pane == "Disasm")
	showGroup(buildGroup, pane == "Build Runner")
	showGroup(otherGroup, !isInspector && pane != "Disasm" && pane != "Build Runner" && pane != "Test Deck" && pane != "Report" && pane != "Vault")
	showGroup(vaultGroup, pane == "Vault")
	if pane == "Vault" && vaultPath != 0 && parsed != nil {
		setText(vaultPath, parsed.Path)
	}
	showGroup(testGroup, pane == "Test Deck")
	showGroup(reportGroup, pane == "Report")
	if pane == "Report" && reportTargetBox != 0 && parsed != nil {
		setText(reportTargetBox, parsed.Path)
	}
	if pane == "Test Deck" && testDirBox != 0 {
		setText(testDirBox, app.WS.ProjectDir)
	}
	showGroup(buildGroup, pane == "Build Runner")
	if !isInspector && pane != "Disasm" && pane != "Build Runner" {
		setText(otherTitle, pane)
		setText(otherBox, dummyPaneText(pane))
	}
	// Ek hi primary button per pane: empty state me "PE file kholo" primary
	// hai, dummy load ke baad header wala Inspect primary banta hai.
	if primaryBtn != 0 {
		if isInspector && !loaded {
			buttonKind[primaryBtn] = "secondary"
			procEnableWindow.Call(primaryBtn, 0)
		} else {
			buttonKind[primaryBtn] = "primary"
			procEnableWindow.Call(primaryBtn, 1)
		}
		procInvalidateRect.Call(primaryBtn, 0, 1)
	}
	if pane == "Disasm" {
		setText(readyLabel, disasmStatusText())
	} else if pane == "Build Runner" {
		setText(readyLabel, "v1.3  -  build runner")
	} else if parseMode && parsed != nil {
		setText(readyLabel, fmt.Sprintf("v1.3  ●  risk %d/100 (%s) • %d sections",
			parsed.RiskScore, strings.TrimSuffix(thunder.RiskLabel(parsed.RiskScore), " risk"), len(parsed.Sections)))
	} else {
		setText(readyLabel, "v1.3   ●  Ready")
	}
}

func dummyPaneText(pane string) string {
	switch pane {
	case "Build Runner":
		return "Project        sample-app\nCommand        go build ./...\nStatus         Dummy — abhi build nahi chala\n\nLog\n  [dummy] Build Runner shell tayyar hai.\n  [dummy] Asal build baad wale phase me aayega."
	case "Test Deck":
		return "Test                 Result      Time\nsample-app smoke     PASS        0.42s\ninspector dummy      PASS        0.08s\nreport dummy         PASS        0.11s\n\nExit code: 0   (dummy data)"
	case "Report":
		return "Report               sample-app\nRisk score           18 / 100  (Low risk)\nSections             3\nImports              4 DLLs · 87 functions\nStrings              1,284 found\n\nMarkdown + JSON baad wale phase me export hoga. (dummy)"
	case "Vault":
		return "Workspace            sample-app\nAutosave             On\nLast saved           Dummy time\nExport               .stx (dummy)\n\nData sirf isi PC par rehta hai."
	case "Handoff":
		return "HANDOFF.md           Dummy\ncontext.json         Dummy\nadr/                 Dummy\nmanifest.json        Dummy\nchecksums            Dummy"
	case "Packs":
		return "Dummy Pack           v1.0.0\napiVersion           1\nCommands             dummy.hello\nPanels               Dummy Panel\n\nPacks declarative hain, koi DLL load nahi hota."
	case "Settings":
		return "Autosave             On\nField Guide          On\nPacks                On\nUpdate Check         On\nInspector Deep       On\n\nData: Documents\\SK Thunder\nKoi cloud nahi, koi key hardcode nahi."
	}
	return pane + " dummy data"
}

func loadDummy() {
	loaded = true
	setPane(currentPane)
	setText(statusLabel, app.StatusLine())
}

func onCommand(id int) {
	switch {
	case id >= idNavBase && id < idNavBase+len(modules):
		setPane(modules[id-idNavBase])
	case id >= idSectionBase && id < idSectionBase+len(thunder.DummySections):
		if parseMode && parsed != nil && id-idSectionBase < len(parsed.Sections) {
			sec := parsed.Sections[id-idSectionBase]
			setPane("Disasm")
			setText(disasmTitle, fmt.Sprintf("%s  •  %s  @  0x%08X", filepath.Base(parsed.Path), sec.Name, sec.RawPtr))
			disasmOffset = int(sec.RawPtr)
			renderDisasm()
			return
		}
		s := thunder.DummySections[id-idSectionBase]
		setPane("Disasm")
		setText(disasmTitle, "Disasm — "+s.Name+"  @  "+s.Offset)
		setText(disasmBox, fmt.Sprintf("%s  48 8B 05 12 34 00 00    mov rax, [rip+0x3412]\n%s  48 85 C0                test rax, rax\n%s  74 0A                   je  +0x0A\n%s  E8 20 01 00 00          call 0x%X\n\nDummy data — koi parsing nahi, read-only shell hai.",
			s.Offset, s.Offset, s.Offset, s.Offset, 0x401200))
	case id >= idStringBase && id < idStringBase+len(thunder.DummyStrings):
	case id >= 520 && id < 534:
		selectedStr = id - 520
		setText(readyLabel, "v1.3   ●  String selected: "+selectedStringValue())
		selectedStr = id - idStringBase
		setText(readyLabel, "v1.3   ●  String selected: "+selectedStringValue())
	case id == idOpenPEBtn:
		if parseMode {
			startParse()
		} else {
			loadDummy()
		}
	case id == idPrimaryBtn:
		switch currentPane {
		case "Inspector":
		case "Vault":
			vaultCheckpoint()
		case "Test Deck":
			startTests()
		case "Report":
			exportReport()
			if parseMode {
				if parseDone != nil && parseCancel != nil {
					parseCancel()
					setText(readyLabel, "v1.3   ●  Parse cancel kar diya")
				} else {
					startParse()
				}
			} else {
				loadDummy()
			}
		case "Strings":
			copyToClipboard(selectedStringValue())
			setText(readyLabel, "v1.3   ●  String copy ho gayi")
		case "Build Runner":
			if buildState == "running" {
				buildKill("cancelled")
			} else {
				buildStart()
			}
		case "Disasm":
			setText(readyLabel, "v1.3   ●  AOB dummy search: "+getText(edAOB))
		default:
			setText(readyLabel, "v1.3   ●  "+primaryText(currentPane)+" (dummy)")
		}
	case id == idCopyString:
		copyToClipboard(selectedStringValue())
		setText(readyLabel, "v1.3   ●  String copy ho gayi")
	case id == idSendAOB:
		pattern := thunder.StringToAOB(selectedStringValue())
		setPane("Disasm")
		setText(edAOB, pattern)
		setText(disasmTitle, "Disasm — AOB from string")
		setText(disasmBox, "AOB pattern: "+pattern+"\nString: "+thunder.DummyStrings[selectedStr].Value+"\n\nDummy data — asal search baad wale phase me.")
	case id == idSearchAOB:
		searchAOB()
	case id == 601:
		disasmPage(-1)
	case id == 602:
		disasmPage(1)
	case id == 603:
		buildAOBFromSelection()
	case id == 605:
		copyToClipboard(explainText())
		disasmLog("NEXT", "SK AI text copy ho gaya")
	case id == 606:
		openGuideText("Disasm guide", disasmGuide())
	case id == 607, id == 608:
		jumpTo()
	case id == 632:
		browseBuildDir()
	case id == 634:
		if buildState == "running" {
			buildKill("cancelled")
		}
	case id == 635:
		setText(buildOut, "")
		buildSetState("empty")
	case id == 636:
		setText(readyLabel, "v1.3  -  log copy ho gaya")
		copyToClipboard(getText(buildOut))
	case id == 637:
		openArtifacts()
	case id == idGuideBtn:
		openGuide()
	case id == 647:
		buildOpenErrorAt()
	case id == 660:
		vaultCheckpoint()
	case id == 661:
		vaultRecycle()
	case id == 662:
		vaultUndo()
	case id == 663:
		vaultExport()
	case id == 664:
		vaultImport()
	case id == 648:
		buildShowHistory()
	case id == 650:
		mapJump()
	case id == 652:
		startTests()
	case id == 653:
		cancelTests()
	case id == 655:
		exportReport()
	case id == 656:
		openReportsFolder()
	case id >= idTestBase && id < idTestBase+testRowCount:
		if id-idTestBase < len(testResults) {
			setText(testOutBox, testResults[id-idTestBase].Output)
		}
	case id == 641:
		projectNew()
	case id == 642:
		projectOpen()
	case id == 643:
		projectSave()
	case id == 644:
		projectSaveAs()
	case id == 645:
		projectClose()
	case id == 638:
		buildSaveCfg()
	case id == 639:
		buildLoadCfg()
	case id == 640:
		buildSaveLog()
	case id == idExportBtn:
		setText(readyLabel, "v1.3   ●  Export dummy hai, asal report baad me")
	case id == idSettingsBtn:
		setPane("Settings")
	case id == idGuideClose:
		procDestroyWindow.Call(guideWin)
		guideWin = 0
	}
}

// P2: -parse flag on ho to asal file dialog + worker parsing. Off ho to
// P1 dummy hi chalta hai. Layout/colors/panes wahi hain.
type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

func openPEDialog() string {
	buf := make([]uint16, 32768)
	// UTF16FromString embedded NUL reject karta hai, is liye filter haath se
	// encode karo warna khaali slice par &filter[0] panic karke app band kar deta hai.
	filterText := "PE files (*.exe;*.dll;*.bin)\x00*.exe;*.dll;*.bin\x00All files\x00*.*\x00\x00"
	filter := make([]uint16, 0, len(filterText))
	for _, r := range filterText {
		filter = append(filter, uint16(r))
	}
	ofn := openFileName{
		lStructSize: uint32(unsafe.Sizeof(openFileName{})),
		hwndOwner:   mainWin,
		lpstrFilter: &filter[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  utf16("PE file kholo — sirf apni file, sirf parhna hai"),
		flags:       0x00001000 | 0x00000800, // OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST
	}
	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func startParse() {
	path := openPEDialog()
	if path == "" {
		return
	}
	startParsePath(path)
}

func startParsePath(path string) {
	if parseCancel != nil {
		parseCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	parseCancel = cancel
	parseProg, parseDone = thunder.InspectAsync(ctx, path)
	disasmLoadingState(filepath.Base(path))
	setText(readyLabel, "v1.3   ●  Parse ho raha hai... (Cancel: dobara Inspect)")
}

func humanSize(n int64) string {
	if n >= 1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(n)/1024/1024)
	}
	if n >= 1024 {
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%d B", n)
}

func riskColFor(score int) uintptr {
	switch thunder.RiskColor(score) {
	case "amber":
		return colAmber
	case "red":
		return colRed
	default:
		return colGreen
	}
}

func compilerIcon(c string) string {
	switch {
	case c == "Go":
		return "go"
	case strings.HasPrefix(c, "Delphi"):
		return "D"
	case strings.HasPrefix(c, "MSVC"):
		return "MS"
	case strings.HasPrefix(c, ".NET"):
		return ".N"
	case strings.HasPrefix(c, "Rust"):
		return "rs"
	case strings.HasPrefix(c, "C++"):
		return "C++"
	}
	return "?"
}

func countImports(info *thunder.PEInfo) int {
	n := 0
	for _, f := range info.Imports {
		n += len(f)
	}
	return n
}

const maxSectionRows = 6

func ensureSectionRows(n int) {
	if n > maxSectionRows {
		n = maxSectionRows
	}
	added := []uintptr{}
	for len(sectionRows) < n {
		i := len(sectionRows)
		nw := button(mainWin, "", 282, 322+i*15, 778, 14, idSectionBase+i, "row")
		procSendMessageW.Call(nw, wmSetFont, fontMono, 1)
		sectionRows = append(sectionRows, nw)
		dummyGroup = append(dummyGroup, nw)
		added = append(added, nw)
	}
	if len(added) > 0 && parseMode {
		showGroup(added, true)
	}
}

func applyParsed(info *thunder.PEInfo) {
	parsed = info
	loaded = true
	parsedStrings = info.Strings
	setText(fileTitleLbl, filepath.Base(info.Path)+"   "+map[bool]string{true: "PE32+", false: "PE32"}[info.Is64]+"   "+info.Compiler)
	setText(filePathLbl, info.Path)
	setText(fileSizeLbl, humanSize(info.Size))
	setText(fileArchLbl, map[bool]string{true: "x64", false: "x86"}[info.Is64])
	sub := "GUI"
	if info.Subsystem == 3 {
		sub = "Console"
	}
	setText(fileSubLbl, sub)
	setText(fileShaLbl, "#  SHA-256  "+info.SHA256)
	setText(fileEntryLbl, fmt.Sprintf("Entry point  0x%08X", info.EntryRVA))
	setText(fileBaseLbl, fmt.Sprintf("Image base  0x%X", info.ImageBase))
	secs := fmt.Sprintf("%d sections    %s", len(info.Sections), humanSize(info.Size))
	if len(info.Sections) > maxSectionRows {
		secs = fmt.Sprintf("%d sections  (%d shown)    %s", len(info.Sections), maxSectionRows, humanSize(info.Size))
	}
	setText(fileSecsLbl, secs)
	setText(fileImpsLbl, fmt.Sprintf("%d DLLs    %d functions", len(info.Imports), countImports(info)))
	setText(compIconLbl, compilerIcon(info.Compiler))
	setText(compNameLbl, info.Compiler)
	setText(compVerLbl, "")
	if strings.HasPrefix(info.Compiler, "Maloom") {
		setText(compConfLbl, "—")
	} else {
		setText(compConfLbl, "85%")
	}
	ensureSectionRows(len(info.Sections))
	for i, hw := range sectionRows {
		if i < len(info.Sections) {
			sec := info.Sections[i]
			setText(hw, fmt.Sprintf("%-10s %-13s %-10s %s %.2f   %s", sec.Name,
				humanSize(int64(sec.VirtualSz)), humanSize(int64(sec.RawSz)),
				thunder.EntropyBarText(sec.Entropy), sec.Entropy, thunder.SectionFlagsText(sec.Chars)))
		} else {
			setText(hw, "")
		}
	}
	applyStringRows(parsedStrings)
	setText(riskTotalLbl, fmt.Sprint(info.RiskScore))
	// Rang aur label dono ek hi RiskColor/RiskLabel se, hardcode nahi.
	if riskLabelLbl != 0 {
		labelColor[riskLabelLbl] = riskColFor(info.RiskScore)
		setText(riskLabelLbl, thunder.RiskLabel(info.RiskScore)+"  ●")
	}
	for i := 0; i < 6; i++ {
		lbl, bar, pts := riskRows[i*3], riskRows[i*3+1], riskRows[i*3+2]
		if i < len(info.RiskBreakdown) {
			r := info.RiskBreakdown[i]
			cat := r.Category
			if len([]rune(cat)) > 44 {
				cat = string([]rune(cat)[:41]) + "..."
			}
			setText(lbl, cat)
			n := r.Points / 3
			if n > 8 {
				n = 8
			}
			setText(bar, strings.Repeat("█", n)+strings.Repeat("░", 8-n))
			setText(pts, fmt.Sprint(r.Points))
		} else {
			setText(lbl, "")
			setText(bar, "")
			setText(pts, "")
		}
	}
	// Risk panel height rows ke mutabiq, khaali area nahi.
	rows := len(info.RiskBreakdown)
	if rows > 6 {
		rows = 6
	}
	panelH := 106 + rows*26 + 34
	if riskPanelLbl != 0 {
		procSetWindowPos.Call(riskPanelLbl, 0, 1092, 126, 478, uintptr(panelH), 0x0014)
	}
	if riskFooterLbl != 0 {
		procSetWindowPos.Call(riskFooterLbl, 0, 1112, uintptr(232+rows*26+8), 320, 22, 0x0014)
	}
	if len(info.Sections) > 0 {
		sec := info.Sections[0]
		setText(disasmTitle, fmt.Sprintf("%s  •  %s  @  0x%08X", filepath.Base(info.Path), sec.Name, sec.RawPtr))
		disasmOffset = int(sec.RawPtr)
		logLines = nil
		disasmLog("NEXT", fmt.Sprintf("File loaded · %d bytes", len(info.Data)))
		renderDisasm()
	}
	if flagPane != "" {
		setPane(flagPane)
	} else {
		setPane("Inspector")
	}
	if flagPane != "Disasm" {
		setText(readyLabel, fmt.Sprintf("v1.3  risk %d/100 (%s), %d sections", info.RiskScore, thunder.RiskLabel(info.RiskScore), len(info.Sections)))
	}
}

func applyStringRows(list []thunder.FoundString) {
	parsedStrings = list
	for i, hw := range stringRows {
		if i < len(list) {
			st := list[i]
			v := st.Value
			if len(v) > 58 {
				v = v[:58]
			}
			setText(hw, fmt.Sprintf("0x%08X     %-58s %-10s %d", st.Offset, v, st.Type, st.Length))
		} else {
			setText(hw, "")
		}
	}
	for i, hw := range stringRows2 {
		if i < len(list) {
			st := list[i]
			v := st.Value
			if len(v) > 66 {
				v = v[:66]
			}
			setText(hw, fmt.Sprintf("0x%08X     %-66s %-10s %d", st.Offset, v, st.Type, st.Length))
		} else {
			setText(hw, "")
		}
	}
	cnt := commaNum(len(list)) + " found"
	if parsed != nil && parsed.StringsTotal > len(list) && strings.TrimSpace(getText(edFilterS)) == "" {
		cnt = commaNum(parsed.StringsTotal) + " found"
	}
	setText(inspStrCountLbl, cnt)
	setText(stringsCountLbl, cnt)
	n := len(list)
	if n > len(stringRows2) {
		n = len(stringRows2)
	}
	foot := fmt.Sprintf("Showing %d of %s", n, commaNum(len(list)))
	setText(inspStrFootLbl, foot)
	setText(stringsFooterLbl, foot)
}

func selectedStringValue() string {
	if parseMode && parsed != nil && selectedStr < len(parsedStrings) {
		return parsedStrings[selectedStr].Value
	}
	return thunder.DummyStrings[selectedStr].Value
}

func pollParse() {
	if parseDone == nil {
		return
	}
	select {
	case pct := <-parseProg:
		setText(readyLabel, fmt.Sprintf("v1.3   ●  Parse ho raha hai %d%%", pct))
	default:
	}
	select {
	case res := <-parseDone:
		parseDone = nil
		if parseCancel != nil {
			parseCancel()
			parseCancel = nil
		}
		if res.Err != nil {
			// Error panel: app zinda rehti hai, dummy/empty state wahi.
			setText(readyLabel, "v1.3   ●  Parse error — file kharab/truncated lagti hai")
			disasmErrorState(filepath.Base(flagFile), res.Err.Error())
			msgBox(mainWin, "Inspector — parse error", "Ye file parse nahi hui, app band nahi hogi.\n\n"+res.Err.Error())
			return
		}
		applyParsed(res.Info)
	default:
	}
}

func runPalette() {
	q := strings.ToLower(strings.TrimSpace(getText(edPalette)))
	for _, m := range modules {
		if strings.Contains(strings.ToLower(m), q) && q != "" {
			setPane(m)
			return
		}
	}
	if q == "settings" {
		setPane("Settings")
		return
	}
	procSetFocus.Call(edPalette)
	setText(readyLabel, "v1.3   ●  Command palette: inspector / disasm / strings / build / report")
}

func drawButton(di *drawItem) {
	kind := buttonKind[di.hwndItem]
	brush := brushPanel
	textCol := colText
	align := uintptr(dtCenter | dtVCenter | dtSingleLine)
	switch kind {
	case "primary":
		brush = brushAcc
		textCol = rgb(4, 32, 29)
	case "navsel":
		brush = brushAccD
		align = uintptr(dtLeft | dtVCenter | dtSingleLine)
	case "nav":
		brush = brushBg
		textCol = colMuted
		align = uintptr(dtLeft | dtVCenter | dtSingleLine)
	case "row":
		brush = brushPanel
		align = uintptr(dtLeft | dtVCenter | dtSingleLine)
	case "danger":
		brush = brushRed
		textCol = rgb(40, 8, 8)
	case "map":
		brush = brushBg
	case "secondary":
		// Secondary border-only hai, bhara hua nahi — taake ek hi primary nazar aaye.
		brush = brushBg
		textCol = colMuted
	}
	procFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&di.rcItem)), brush)
	if kind == "map" {
		drawMap(di)
		return
	}
	if kind == "secondary" {
		procFrameRect.Call(di.hDC, uintptr(unsafe.Pointer(&di.rcItem)), brushPan2)
	}
	procSetTextColor.Call(di.hDC, textCol)
	procSetBkMode.Call(di.hDC, 1)
	text := getText(di.hwndItem)
	r := di.rcItem
	if kind == "nav" || kind == "navsel" || kind == "row" {
		r.left += 12
	}
	procDrawTextW.Call(di.hDC, uintptr(unsafe.Pointer(utf16(text))), uintptr(len([]rune(text))), uintptr(unsafe.Pointer(&r)), align)
}

func drawMap(di *drawItem) {
	r := di.rcItem
	procFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&r)), brushBg)
	edge := rect{left: r.left, top: r.top, right: r.left + 1, bottom: r.bottom}
	procFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&edge)), brushPan2)
	if parsed == nil {
		return
	}
	h := int(r.bottom - r.top)
	if h <= 0 {
		return
	}
	n := len(parsed.Data)
	if n <= 0 {
		return
	}
	for _, hit := range disasmHits {
		y := r.top + int32(float64(hit)/float64(n)*float64(h))
		rr := rect{left: r.left + 4, top: y, right: r.right - 3, bottom: y + 2}
		procFillRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)
	}
	top := r.top + int32(float64(disasmOffset)/float64(n)*float64(h))
	view := int32(float64(disasmPageRows*thunder.RowBytes) / float64(n) * float64(h))
	if view < 3 {
		view = 3
	}
	if top+view > r.bottom {
		top = r.bottom - view
	}
	rr := rect{left: r.left, top: top, right: r.right, bottom: top + view}
	procFrameRect.Call(di.hDC, uintptr(unsafe.Pointer(&rr)), brushAcc)
}

func mapJump() {
	if parsed == nil || mapBox == 0 {
		return
	}
	var pt struct{ x, y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procScreenToClient.Call(mapBox, uintptr(unsafe.Pointer(&pt)))
	var rc rect
	procGetClientRect.Call(mapBox, uintptr(unsafe.Pointer(&rc)))
	h := int(rc.bottom)
	if h <= 0 {
		return
	}
	off := int(float64(pt.y) / float64(h) * float64(len(parsed.Data)))
	disasmOffset = (off / thunder.RowBytes) * thunder.RowBytes
	jumpMark = disasmOffset
	disasmSel = -1
	renderDisasm()
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCommand:
		if int(wParam&0xffff) == idDisasmBox && (wParam>>16)&0xffff == 0x0702 {
			selFromSelection()
			return 0
		}
		if int(wParam&0xffff) == 646 && (wParam>>16)&0xffff == 0x0702 {
			buildOpenErrorAt()
			return 0
		}
		// Strings filter: EN_CHANGE (0x300) par parsed strings filter karo.
		if int(wParam&0xffff) == 649 && (wParam>>16)&0xffff == 0x300 {
			searchAOB()
			return 0
		}
		if int(wParam&0xffff) == idFilter && (wParam>>16)&0xffff == 0x300 {
			if int(wParam&0xffff) == 651 && (wParam>>16)&0xffff == 0x300 {
				if parseMode && parsed != nil {
					applyStringRows(thunder.FilterStrings(parsed.Strings, getText(edFilterS)))
				}
				return 0
			}
			if parseMode && parsed != nil {
				applyStringRows(thunder.FilterStrings(parsed.Strings, getText(edFilter)))
			}
			return 0
		}
		onCommand(int(wParam & 0xffff))
		return 0
	case 0x020A: // Wheel fallback: box focus na ho to bhi scroll chale.
		if currentPane == "Disasm" && parsed != nil {
			d := int(int16(wParam >> 16))
			if d > 0 {
				scrollDisasm(-3)
			} else {
				scrollDisasm(3)
			}
			return 0
		}
	case wmDrawItem:
		drawButton(*(**drawItem)(unsafe.Pointer(&lParam)))
		return 1
	case wmTimer:
		tickCount++
		pollParse()
		pollBuild()
		pollTest()
		if statusLabel != 0 && app != nil {
			setText(statusLabel, app.StatusLine())
		}
		if tickCount%40 == 0 && app.WS.Flags["autosave"] {
			_ = app.Save()
		}
		return 0
	case wmCtlColorStatic:
		if c, ok := labelColor[lParam]; ok {
			procSetTextColor.Call(wParam, c)
			procSetBkMode.Call(wParam, 1)
			return labelBrush[lParam]
		}
		procSetTextColor.Call(wParam, colText)
		procSetBkMode.Call(wParam, 1)
		return brushBg
	case wmCtlColorEdit:
		procSetTextColor.Call(wParam, colText)
		procSetBkColor.Call(wParam, colEdit)
		return brushEdit
	case wmDestroy:
		if hwnd == mainWin {
			_ = app.Save()
			procPostQuitMessage.Call(0)
		}
		if hwnd == guideWin {
			guideWin = 0
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

// ? drawer: pane header ke neeche inline panel, alag window nahi.
func closeGuide() {
	guideOpen = false
	if guideWin != 0 {
		procDestroyWindow.Call(guideWin)
		guideWin = 0
	}
}

func openGuideText(title, body string) {
	if guideWin == 0 {
		guideWin = createWindow("SKThunderGuide", "SK Thunder - "+title, wsOverlappedWindow, 180, 80, 1180, 820, 0, 0)
		if guideWin == 0 {
			return
		}
		guideBox = control(guideWin, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 16, 16, 590, 740, 0, fontMain)
		label(guideWin, "AGAR YE HO TO", 620, 16, 520, 28, fontTitle, colText, brushBg)
		stepsBox = control(guideWin, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 620, 52, 528, 704, 0, fontMain)
		setText(stepsBox, stepsText())
	}
	setText(guideWin, "SK Thunder - "+title)
	setText(guideBox, strings.ReplaceAll(body, "\n", "\r\n"))
	guideOpen = true
	procShowWindow.Call(guideWin, swShow)
	procBringToTop.Call(guideWin)
	procSendMessageW.Call(guideBox, 0x00B1, ^uintptr(0), ^uintptr(0))
}

func stepsText() string {
	return strings.Join([]string{
		"Har soorat ka apna agla qadam hai.",
		"",
		"AGAR 0 hits aaye",
		"TO: pattern chhota karo, ya agli row shamil karo.",
		"",
		"AGAR 100 se zyada hits aaye",
		"TO: pattern lamba karo, badalte bytes ?? karo.",
		"",
		"AGAR pattern samajh na aaye",
		"TO: 0x hata do, har byte ke baad space rakho.",
		"",
		"AGAR hit sirf CC ya 90 padding pe ho",
		"TO: agla asal instruction chuno, padding akele kaam nahi karti.",
		"",
		"AGAR hit kisi call ya jmp target pe ho",
		"TO: us se agla offset chuno, warna doosre version me na milega.",
		"",
		"AGAR bilkul 1 hit bache",
		"TO: Build AOB, Copy, phir patterns.json me daalo aur manifest hooks[] me naam likho.",
		"",
		"AGAR bytes text niklen (path, message)",
		"TO: achay candidate hain, magar poora text lo, aadha nahi.",
		"",
		"AGAR tool ka version badal jaye",
		"TO: wohi pattern dobara Search karo. 1 hit na mile to bundle unsupported likho.",
		"",
		"AGAR pata na chale ke kya karna hai",
		"TO: SK AI panel dekho, wahan maujooda row ka analysis likha hota hai.",
	}, "\r\n")
}

func openGuide() {
	if guideOpen {
		closeGuide()
		return
	}
	if currentPane == "Disasm" {
		openGuideText("Disasm guide", disasmGuide())
		return
	}
	openGuideText(currentPane+" guide", thunder.PaneGuide(currentPane))
}

func main() {
	for _, a := range os.Args[1:] {
		if a == "--version" || a == "-version" {
			fmt.Println("SK Thunder by Sajid Khan", version)
			return
		}
	}
	parseMode = thunder.ParseEnabled(os.Args[1:])
	for i, a := range os.Args[1:] {
		switch a {
		case "-file":
			if i+2 < len(os.Args) {
				flagFile = os.Args[i+2]
				parseMode = true
			}
		case "-pane":
			if i+2 < len(os.Args) {
				switch strings.ToLower(os.Args[i+2]) {
				case "disasm":
					flagPane = "Disasm"
				case "inspector":
					flagPane = "Inspector"
				case "strings":
					flagPane = "Strings"
				}
			}
		case "-help":
			flagHelp = true
		case "-decode":
			flagDecode = true
		}
	}
	var err error
	app, err = thunder.Open()
	if err != nil {
		msgBox(0, "SK Thunder", "Data folder nahi bana: "+err.Error())
		return
	}
	defer func() {
		if r := recover(); r != nil {
			_ = os.WriteFile(filepath.Join(app.DataDir, "logs", "crash.txt"),
				[]byte(fmt.Sprintf("SK Thunder crash: %v\nWaqt: %s\n", r, time.Now())), 0o644)
		}
	}()
	fontMain = makeFont(15, false, "Segoe UI")
	fontTitle = makeFont(24, true, "Segoe UI")
	fontSmall = makeFont(13, false, "Segoe UI")
	fontMono = makeFont(13, false, "Consolas")
	fontBig = makeFont(42, true, "Segoe UI")
	registerClass("SKThunderMain")
	loadRichEdit()
	registerClass("SKThunderGuide")
	mainWin = createWindow("SKThunderMain", "SK Thunder by Sajid Khan v1.3 - CW ProbFixer", wsOverlappedWindow, 20, 20, 1600, 960, 0, 0)
	if mainWin == 0 {
		msgBox(0, "SK Thunder", "Window nahi bani.")
		return
	}

	// Top bar (binding image): SK Thunder | Projects > sample-app > build\release, Ctrl+K
	label(mainWin, "⚡  SK Thunder", 18, 10, 170, 26, fontMain, colText, brushBg)
	label(mainWin, "|   Projects   >   sample-app   >   build\\release", 195, 10, 390, 26, fontSmall, colMuted, brushBg)
	edPalette = edit(mainWin, "", 610, 8, 430, 30, idPalette)
	label(mainWin, "Command palette...", 625, 13, 220, 20, fontSmall, colMuted, brushEdit)
	label(mainWin, "Ctrl  K", 965, 13, 60, 20, fontSmall, colMuted, brushEdit)
	button(mainWin, "New", 1050, 8, 60, 30, 641, "secondary")
	button(mainWin, "Open", 1116, 8, 60, 30, 642, "secondary")
	button(mainWin, "Save", 1182, 8, 60, 30, 643, "secondary")
	button(mainWin, "Save as", 1248, 8, 70, 30, 644, "secondary")
	button(mainWin, "Close", 1324, 8, 60, 30, 645, "secondary")

	// Sidebar grouped: Analysis / Build / Verify / Keep, Settings neeche alag.
	y := 58
	navIndex := 0
	for _, g := range thunder.SidebarGroups() {
		label(mainWin, strings.ToUpper(g.Group), 18, y, 200, 22, fontSmall, colMuted, brushBg)
		y += 26
		for _, m := range g.Modules {
			kind := "nav"
			if m == "Inspector" {
				kind = "navsel"
			}
			hw := button(mainWin, m, 12, y, 228, 38, idNavBase+navIndex, kind)
			navButtons = append(navButtons, hw)
			navIndex++
			y += 42
		}
		y += 14
	}
	button(mainWin, "⚙  Settings", 12, 742, 228, 40, idSettingsBtn, "nav")
	label(mainWin, "SK   Sajid Ali Khan Baloch", 18, 800, 228, 24, fontMain, colText, brushBg)
	label(mainWin, "      CW ProbFixer · 03000241525", 18, 826, 228, 22, fontSmall, colMuted, brushBg)

	// Center header: title, subtitle, ? drawer, Export secondary, ek primary.
	titleLabel = label(mainWin, "Inspector", 262, 54, 300, 34, fontTitle, colText, brushBg)
	subtitleLabel = label(mainWin, subtitleText("Inspector"), 262, 90, 430, 22, fontSmall, colMuted, brushBg)
	button(mainWin, "?", 1690, 58, 42, 38, idGuideBtn, "secondary")
	button(mainWin, "⇩  Export  ▾", 1740, 58, 140, 38, idExportBtn, "secondary")
	primaryBtn = button(mainWin, primaryText("Inspector"), 1438, 58, 132, 38, idPrimaryBtn, "primary")

	// Empty state: file na ho to PE file kholo panel, dummy data uske baad.
	emptyGroup = append(emptyGroup,
		panelLabel(mainWin, "", 262, 126, 818, 300, fontMain),
		label(mainWin, "PE file kholo", 542, 196, 260, 38, fontTitle, colText, brushPanel),
		label(mainWin, "PE file kholo — bina -parse dummy data,\n-parse ke sath asli parsing.", 442, 244, 470, 48, fontMain, colMuted, brushPanel),
		button(mainWin, "PE file kholo", 576, 318, 190, 44, idOpenPEBtn, "primary"),
		func() uintptr {
			riskPanelLbl = panelLabel(mainWin, "", 1092, 126, 478, 300, fontMain)
			return riskPanelLbl
		}(),
		label(mainWin, "Risk Score", 1112, 142, 200, 28, fontMain, colText, brushPanel),
		label(mainWin, "—  / 100", 1360, 150, 180, 44, fontBig, colMuted, brushPanel),
		label(mainWin, "File khulne ke baad dummy score aayega.", 1112, 220, 420, 24, fontSmall, colMuted, brushPanel),
	)

	// Dummy Inspector center (binding columns/labels wahi).
	dummyGroup = append(dummyGroup,
		panelLabel(mainWin, "", 262, 126, 818, 118, fontMain),
		label(mainWin, "PE", 282, 142, 52, 52, fontTitle, colAccent, brushPanel),
		func() uintptr {
			fileTitleLbl = panelLabel(mainWin, "sample-app.exe   PE32+   Go binary", 350, 140, 430, 26, fontMain)
			return fileTitleLbl
		}(),
		func() uintptr {
			filePathLbl = mutedLabel(mainWin, `C:\Users\SK\Projects\sample-app\build\release\sample-app.exe`, 350, 170, 520, 22)
			return filePathLbl
		}(),
		mutedLabel(mainWin, "Size", 820, 140, 70, 20), func() uintptr { fileSizeLbl = panelLabel(mainWin, "", 820, 162, 90, 22, fontMain); return fileSizeLbl }(),
		mutedLabel(mainWin, "Arch", 916, 140, 60, 20), func() uintptr { fileArchLbl = panelLabel(mainWin, "", 916, 162, 60, 22, fontMain); return fileArchLbl }(),
		mutedLabel(mainWin, "Subsystem", 982, 140, 90, 20), func() uintptr { fileSubLbl = panelLabel(mainWin, "", 982, 162, 90, 22, fontMain); return fileSubLbl }(),
		func() uintptr { fileShaLbl = mutedLabel(mainWin, "", 282, 206, 560, 22); return fileShaLbl }(),
		func() uintptr { fileEntryLbl = mutedLabel(mainWin, "", 860, 206, 190, 22); return fileEntryLbl }(),
		func() uintptr { fileBaseLbl = mutedLabel(mainWin, "", 860, 224, 200, 22); return fileBaseLbl }(),
		// Sections table: raw aur virtual size alag columns, har row entropy bar.
		panelLabel(mainWin, "", 262, 256, 818, 150, fontMain),
		panelLabel(mainWin, "Sections", 282, 266, 160, 26, fontMain),
		func() uintptr { fileSecsLbl = mutedLabel(mainWin, "", 900, 268, 160, 22); return fileSecsLbl }(),
		mutedLabel(mainWin, "NAME", 282, 298, 110, 20),
		mutedLabel(mainWin, "VIRTUAL SIZE", 430, 298, 110, 20),
		mutedLabel(mainWin, "RAW SIZE", 552, 298, 90, 20),
		mutedLabel(mainWin, "ENTROPY", 652, 298, 180, 20),
		mutedLabel(mainWin, "CHARACTERISTICS", 858, 298, 200, 20),
	)
	ensureSectionRows(len(thunder.DummySections))
	for i, s := range thunder.DummySections {
		if i >= len(sectionRows) {
			break
		}
		row := fmt.Sprintf("%-10s %-13s %-10s %s %.2f   %s", s.Name, s.VirtualSize, s.RawSize, thunder.EntropyBarText(s.Entropy), s.Entropy, s.Characteristics)
		setText(sectionRows[i], row)
	}
	dummyGroup = append(dummyGroup,
		// Imports grouped by DLL.
		panelLabel(mainWin, "", 262, 418, 818, 196, fontMain),
		panelLabel(mainWin, "Imports", 282, 428, 140, 26, fontMain),
		func() uintptr { fileImpsLbl = mutedLabel(mainWin, "", 900, 430, 160, 22); return fileImpsLbl }(),
		panelLabel(mainWin, "▾   KERNEL32.dll", 282, 462, 260, 24, fontMain),
		mutedLabel(mainWin, "32 functions", 950, 462, 110, 22),
		mutedLabel(mainWin, "CreateFileW        ReadFile           WriteFile          CloseHandle", 330, 490, 650, 22),
		mutedLabel(mainWin, "VirtualAlloc       VirtualProtect     GetProcAddress     LoadLibraryW    + 24 more", 330, 514, 700, 22),
		panelLabel(mainWin, "›   ntdll.dll", 282, 544, 240, 22, fontMain), mutedLabel(mainWin, "18 functions", 950, 544, 110, 22),
		panelLabel(mainWin, "›   USER32.dll", 282, 568, 240, 22, fontMain), mutedLabel(mainWin, "9 functions", 950, 568, 110, 22),
		panelLabel(mainWin, "›   ADVAPI32.dll", 282, 592, 240, 22, fontMain), mutedLabel(mainWin, "6 functions", 950, 592, 110, 22),
		// Strings table.
		panelLabel(mainWin, "", 262, 626, 818, 252, fontMain),
		panelLabel(mainWin, "Strings", 282, 636, 100, 26, fontMain),
		func() uintptr {
			inspStrCountLbl = mutedLabel(mainWin, "1,284 found", 370, 640, 100, 22)
			return inspStrCountLbl
		}(),
	)
	edFilter = edit(mainWin, "", 800, 634, 240, 28, idFilter)
	dummyGroup = append(dummyGroup, edFilter,
		label(mainWin, "Filter strings...", 812, 639, 160, 20, fontSmall, colMuted, brushEdit),
		mutedLabel(mainWin, "ADDRESS", 282, 670, 110, 20),
		mutedLabel(mainWin, "STRING", 410, 670, 300, 20),
		mutedLabel(mainWin, "TYPE", 850, 670, 80, 20),
		mutedLabel(mainWin, "LENGTH", 970, 670, 80, 20),
	)
	for i, s := range thunder.DummyStrings {
		row := fmt.Sprintf("%-14s %-58s %-10s %d", s.Address, s.Value, s.Type, s.Length)
		hw := button(mainWin, row, 282, 694+i*24, 778, 22, idStringBase+i, "row")
		procSendMessageW.Call(hw, wmSetFont, fontMono, 1)
		stringRows = append(stringRows, hw)
		dummyGroup = append(dummyGroup, hw)
	}
	dummyGroup = append(dummyGroup,
		func() uintptr {
			inspStrFootLbl = mutedLabel(mainWin, "Showing 6 of 1,284", 282, 842, 180, 22)
			return inspStrFootLbl
		}(),
		button(mainWin, "Copy", 760, 838, 90, 30, idCopyString, "secondary"),
		button(mainWin, "Send to AOB", 862, 838, 130, 30, idSendAOB, "secondary"),
		label(mainWin, "View all strings  ›", 1000, 842, 70, 22, fontSmall, colAccent, brushPanel),
	)

	// Right pane: Risk Score (rang score se), Compiler Signature, TLS Callbacks.
	total := thunder.RiskTotal(thunder.DummyRiskBreakdown)
	riskCol := riskColFor(total)
	dummyGroup = append(dummyGroup,
		func() uintptr {
			riskPanelLbl = panelLabel(mainWin, "", 1092, 126, 478, 300, fontMain)
			return riskPanelLbl
		}(),
		panelLabel(mainWin, "Risk Score", 1112, 140, 180, 28, fontMain),
		func() uintptr {
			riskTotalLbl = label(mainWin, fmt.Sprint(total), 1390, 132, 80, 54, fontBig, colText, brushPanel)
			return riskTotalLbl
		}(),
		mutedLabel(mainWin, "/ 100", 1472, 158, 60, 24),
		func() uintptr {
			riskLabelLbl = label(mainWin, thunder.RiskLabel(total)+"  ●", 1400, 190, 140, 24, fontMain, riskCol, brushPanel)
			return riskLabelLbl
		}(),
	)
	for i, r := range thunder.DummyRiskBreakdown {
		y := 232 + i*26
		n := r.Points / 2
		if n > 8 {
			n = 8
		}
		bar := strings.Repeat("█", n) + strings.Repeat("░", 8-n)
		rowLbl := labelNoWrap(mainWin, r.Label, 1112, y, 330, 26)
		barLbl := label(mainWin, bar, 1450, y, 75, 26, fontMono, colAccent, brushPan2)
		ptsLbl := panelLabel(mainWin, fmt.Sprint(r.Points), 1530, y, 30, 26, fontMain)
		riskRows = append(riskRows, rowLbl, barLbl, ptsLbl)
		dummyGroup = append(dummyGroup, rowLbl, barLbl, ptsLbl)
	}
	dummyGroup = append(dummyGroup,
		func() uintptr {
			riskFooterLbl = mutedLabel(mainWin, "Score is heuristic. For triage only.  ⓘ", 1112, 402, 320, 22)
			return riskFooterLbl
		}(),
		panelLabel(mainWin, "", 1092, 438, 478, 190, fontMain),
		panelLabel(mainWin, "Compiler Signature", 1112, 450, 240, 26, fontMain),
		label(mainWin, "Detected  ✓", 1430, 450, 120, 24, fontSmall, colAccent, brushPanel),
		func() uintptr {
			compIconLbl = label(mainWin, "?", 1112, 492, 52, 44, fontTitle, colAccent, brushPanel)
			return compIconLbl
		}(),
		func() uintptr {
			compNameLbl = panelLabel(mainWin, "Maloom nahi", 1180, 490, 220, 28, fontMain)
			return compNameLbl
		}(),
		func() uintptr {
			compVerLbl = mutedLabel(mainWin, "", 1180, 520, 180, 22)
			return compVerLbl
		}(),
		mutedLabel(mainWin, "Confidence", 1440, 490, 110, 20),
		func() uintptr {
			compConfLbl = panelLabel(mainWin, "—", 1460, 512, 80, 30, fontTitle)
			return compConfLbl
		}(),
		mutedLabel(mainWin, "Runtime", 1112, 562, 100, 20), panelLabel(mainWin, "runtime.main", 1112, 584, 140, 22, fontMain),
		mutedLabel(mainWin, "OS", 1280, 562, 80, 20), panelLabel(mainWin, "windows/amd64", 1280, 584, 150, 22, fontMain),
		mutedLabel(mainWin, "Build ID", 1450, 562, 100, 20), panelLabel(mainWin, "-buildid=...p7Xk9q2", 1430, 584, 130, 22, fontSmall),
		panelLabel(mainWin, "", 1092, 640, 478, 150, fontMain),
		panelLabel(mainWin, "TLS Callbacks", 1112, 652, 220, 26, fontMain),
		mutedLabel(mainWin, "1 found", 1480, 654, 70, 22),
		label(mainWin, "</>  0x0001B2C0", 1112, 692, 240, 26, fontMono, colText, brushPanel),
		mutedLabel(mainWin, "RVA  •  .rdata", 1160, 720, 160, 22),
		label(mainWin, "Present", 1460, 696, 90, 28, fontMain, colAccent, brushPanel),
		mutedLabel(mainWin, "TLS callbacks run before the entry point. Review before dynamic analysis.", 1112, 752, 440, 22),
	)

	buildDisasmPane(mainWin)
	buildBuildPane(mainWin)
	// Baqi panes: wahi layout, dummy table, ek primary header button.
	otherTitle = panelLabel(mainWin, "Build Runner", 282, 140, 400, 28, fontMain)
	otherBox = control(mainWin, "EDIT", dummyPaneText("Build Runner"), wsBorder|esMultiline|esReadOnly|wsVScroll, 282, 190, 778, 460, 0, fontMono)
	otherGroup = []uintptr{panelLabel(mainWin, "", 262, 126, 818, 560, fontMain), otherTitle, otherBox}
	buildTestPane(mainWin)
	buildVaultPane(mainWin)
	buildReportPane(mainWin)
	stringsGroup = append(stringsGroup,
		panelLabel(mainWin, "", 262, 126, 818, 720, fontMain),
		panelLabel(mainWin, "Strings", 282, 140, 100, 26, fontMain),
		func() uintptr {
			stringsCountLbl = mutedLabel(mainWin, "0 found", 370, 144, 200, 22)
			return stringsCountLbl
		}(),
	)
	edFilterS = edit(mainWin, "", 800, 138, 240, 28, 651)
	stringsGroup = append(stringsGroup,
		edFilterS,
		label(mainWin, "Filter strings...", 812, 143, 160, 20, fontSmall, colMuted, brushEdit),
		mutedLabel(mainWin, "ADDRESS", 282, 174, 110, 20),
		mutedLabel(mainWin, "STRING", 410, 174, 300, 20),
		mutedLabel(mainWin, "TYPE", 850, 174, 80, 20),
		mutedLabel(mainWin, "LENGTH", 970, 174, 80, 20),
	)
	for i := 0; i < 14; i++ {
		hw := button(mainWin, "", 282, 200+i*26, 778, 24, 520+i, "row")
		procSendMessageW.Call(hw, wmSetFont, fontMono, 1)
		stringRows2 = append(stringRows2, hw)
		stringsGroup = append(stringsGroup, hw)
	}
	stringsGroup = append(stringsGroup,
		func() uintptr {
			stringsFooterLbl = mutedLabel(mainWin, "Showing 0 of 0", 282, 588, 220, 22)
			return stringsFooterLbl
		}(),
		button(mainWin, "Copy", 760, 584, 90, 30, idCopyString, "secondary"),
		button(mainWin, "Send to AOB", 862, 584, 130, 30, idSendAOB, "secondary"),
		label(mainWin, "View all strings  ›", 1000, 588, 70, 22, fontSmall, colAccent, brushPanel),
	)

	// Status bar: autosave, checkpoint, undo depth, scope line.
	statusLabel = label(mainWin, app.StatusLine(), 18, 916, 900, 26, fontSmall, colMuted, brushBg)
	readyLabel = labelNoWrap(mainWin, "v1.3   ●  Ready", 1500, 912, 404, 22)

	guidePanel = panelLabel(mainWin, "", 1022, 126, 320, 760, fontMain)
	guideTitle = panelLabel(mainWin, "", 1042, 138, 280, 28, fontMain)
	guideBox = control(mainWin, "EDIT", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 1042, 172, 280, 690, 0, fontMain)
	for _, hw := range []uintptr{guidePanel, guideTitle, guideBox} {
		procShowWindow.Call(hw, swHide)
	}
	setPane("Inspector")
	if flagPane != "" {
		setPane(flagPane)
	}
	if flagFile != "" {
		startParsePath(flagFile)
	}
	procSetTimer.Call(mainWin, 1, 250, 0)
	procShowWindow.Call(mainWin, 3) // SW_MAXIMIZE
	procUpdateWindow.Call(mainWin)
	if flagHelp {
		guideOpen = false
		openGuide()
	}
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 {
			break
		}
		// wheel loop: subclass par bharosa nahi, seedha yahan pakadte hain.
		if m.message == 0x020A && currentPane == "Disasm" && parsed != nil {
			d := int(int16(m.wParam >> 16))
			if d > 0 {
				scrollDisasm(-3)
			} else {
				scrollDisasm(3)
			}
			continue
		}
		if m.message == 0x0100 && currentPane == "Disasm" && parsed != nil {
			switch m.wParam {
			case 0x21:
				scrollDisasm(-disasmPageRows)
				continue
			case 0x22:
				scrollDisasm(disasmPageRows)
				continue
			case 0x24:
				scrollDisasm(-1 << 24)
				continue
			case 0x23:
				scrollDisasm(1 << 24)
				continue
			}
		}
		if m.message == 0x0100 && m.wParam == 13 && currentPane == "Disasm" {
			onCommand(idSearchAOB)
		}
		if m.message == 0x0100 && m.wParam == 0x72 && currentPane == "Disasm" {
			ks, _, _ := procGetKeyState.Call(0x10)
			if int16(ks) < 0 {
				nextHit(-1)
			} else {
				nextHit(1)
			}
			continue
		}
		if m.message == 0x0100 && m.wParam == 27 && guideOpen {
			closeGuide()
		}
		if m.message == 0x0100 && m.wParam == 0x41 {
			ks, _, _ := procGetKeyState.Call(0x11)
			if int16(ks) < 0 {
				foc, _, _ := procGetFocus.Call()
				if foc != 0 {
					procSendMessageW.Call(foc, 0x00B1, 0, ^uintptr(0))
				}
				continue
			}
		}
		if m.message == 0x0100 && m.wParam == 'K' {
			ks, _, _ := procGetKeyState.Call(0x11)
			if int16(ks) < 0 {
				runPalette()
				continue
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
