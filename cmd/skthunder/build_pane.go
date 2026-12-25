//go:build windows

package main

import (
	"encoding/json"
	"syscall"
	"unsafe"
    "bufio"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strconv"
    "strings"
    "time"
	"skthunder/internal/thunder"
)

const (
    buildLineCap = 5000
    createNewGroup = 0x00000200
	createNoWindow = 0x08000000
)

var (
    buildGroup   []uintptr
	buildProc    *exec.Cmd
    buildCmd     uintptr
    buildDir     uintptr
    buildTO      uintptr
    buildOut     uintptr
    buildStrip   uintptr
	buildTimerLbl uintptr
	buildErrChip uintptr
	buildErrs    map[int]thunder.BuildError
	lastArtifacts string
    buildState   = "empty"
    buildLog     []string
    buildLines   chan string
    buildDone    chan int
    buildStartAt time.Time
    buildTimeout int
    buildCancel  uintptr
	history       *thunder.History
	buildStartedCmd string
	buildStartedDir string
)

func buildBuildPane(parent uintptr) {
    var g []uintptr
    p := panelLabel(parent, "", 262, 126, 1000, 760, fontMain)
    cmdLbl := panelLabel(parent, "Command", 282, 150, 80, 24, fontMain)
    buildCmd = edit(parent, "powershell -ExecutionPolicy Bypass -File .\\scripts\\build.ps1", 370, 146, 300, 30, 630)
    dirLbl := panelLabel(parent, "Dir", 946, 150, 40, 24, fontMain)
    buildDir = edit(parent, ".", 712, 146, 110, 30, 631)
	setText(buildDir, ".")
    browseBtn := button(parent, "Browse", 830, 146, 60, 30, 632, "secondary")
    toLbl := panelLabel(parent, "Timeout", 898, 150, 70, 24, fontMain)
    buildTO = edit(parent, "300", 968, 146, 45, 30, 633)
    buildCancel = button(parent, "Cancel", 1020, 146, 70, 30, 634, "secondary")
    buildStrip = panelLabel(parent, "", 282, 186, 980, 26, fontMain)
	buildTimerLbl = mutedLabel(parent, "", 900, 188, 340, 22)
	buildErrChip = mutedLabel(parent, "", 1096, 150, 100, 22)
	openErrBtn := button(parent, "Open", 1200, 146, 60, 30, 647, "secondary")
    buildOut = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 218, 980, 500, 646, fontMono)
	buildOutOldProc, _, _ = procSetWindowLongPtrW.Call(buildOut, ^uintptr(3), buildOutProcCallback)
    clearBtn := button(parent, "Clear", 282, 730, 90, 30, 635, "secondary")
    copyBtn := button(parent, "Copy log", 382, 730, 100, 30, 636, "secondary")
    artBtn := button(parent, "Artifacts", 492, 730, 100, 30, 637, "secondary")
	saveCfgBtn := button(parent, "Save config", 592, 730, 100, 30, 638, "secondary")
	loadCfgBtn := button(parent, "Load config", 702, 730, 100, 30, 639, "secondary")
	saveLogBtn := button(parent, "Save log", 812, 730, 90, 30, 640, "secondary")
	histBtn := button(parent, "History", 912, 730, 90, 30, 648, "secondary")
    g = append(g, p, cmdLbl, buildCmd, dirLbl, buildDir, browseBtn, toLbl, buildTO,
        buildCancel, buildErrChip, openErrBtn, buildTimerLbl, buildStrip, buildOut, clearBtn, copyBtn, artBtn, saveCfgBtn, loadCfgBtn, saveLogBtn, histBtn)
    buildGroup = g
    buildSetState("empty")
    procEnableWindow.Call(buildCancel, 0)
}

func buildSetState(s string) {
    buildState = s
    texts := map[string]string{
        "empty":     "Koi build nahi chala. Command likho aur Build dabao.",
        "running":   "Build chal rahi hai...",
        "pass":      "Pass. Agla qadam: Artifacts dekho ya Test Deck chalao.",
        "fail":      "Fail. Error line pe click karo, file khul jayegi.",
        "cancelled": "Cancel ho gaya. Dobara Build dabao.",
        "timeout":   "Timeout. Timeout barhao ya command chhoti karo.",
    }
    if buildStrip != 0 {
        setText(buildStrip, texts[s])
    }
}

func cleanErrFile(s string) string {
	s = strings.TrimSpace(s)
	for {
		changed := false
		for _, pre := range []string{"> [!]", "[err]", "[warn]", "[info]", "[run]", "[done]"} {
			if strings.HasPrefix(s, pre) {
				s = strings.TrimSpace(strings.TrimPrefix(s, pre))
				changed = true
			}
		}
		if len(s) > 9 && s[2] == 0x3A && s[5] == 0x3A {
			s = strings.TrimSpace(s[8:])
			changed = true
		}
		if !changed {
			break
		}
	}
	return s
}

func buildAppend(line string) {
	prefix := ""
	if be, ok := thunder.ParseErrorLine(cleanErrFile(line)); ok {
		if buildErrs == nil {
			buildErrs = map[int]thunder.BuildError{}
		}
		buildErrs[len(buildLog)] = be
		prefix = "> [!] "
		setText(buildErrChip, fmt.Sprintf("%d errors", len(buildErrs)))
	}
    buildLog = append(buildLog, time.Now().Format("15:04:05")+"  "+prefix+line)
    if len(buildLog) > buildLineCap {
        buildLog = buildLog[len(buildLog)-buildLineCap:]
    }
    setText(buildOut, strings.Join(buildLog, "\r\n"))
}

func buildKill(reason string) {
    if buildProc != nil && buildProc.Process != nil {
        _ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(buildProc.Process.Pid)).Run()
    }
    buildSetState(reason)
	buttonKind[primaryBtn] = "primary"
	setText(primaryBtn, primaryText("Build Runner"))
	setText(buildTimerLbl, "")
    procEnableWindow.Call(primaryBtn, 1)
    procEnableWindow.Call(buildCancel, 0)
    buildAppend("[warn] build " + reason)
	buildRecord(reason, -1, 0)
}

func ensureHistory() bool {
	if history != nil {
		return true
	}
	_ = os.MkdirAll("logs", 0o755)
	h, err := thunder.OpenHistory(filepath.Join("logs", "history.db"))
	if err != nil {
		return false
	}
	history = h
	return true
}

func buildRecord(state string, code int, arts int) {
	if !ensureHistory() {
		return
	}
	_, _ = history.Add(thunder.RunRecord{Command: buildStartedCmd, Dir: buildStartedDir, ExitCode: code, State: state, StartedAt: buildStartAt, EndedAt: time.Now(), Artifacts: arts})
}

func buildShowHistory() {
	if !ensureHistory() {
		buildAppend("[warn] history khul nahi rahi")
		return
	}
	recs, err := history.Recent(20)
	if err != nil {
		buildAppend("[warn] history: " + err.Error())
		return
	}
	if len(recs) == 0 {
		buildAppend("[hist] koi purana run nahi")
		return
	}
	buildAppend(fmt.Sprintf("[hist] aakhri %d run:", len(recs)))
	for _, r := range recs {
		buildAppend(fmt.Sprintf("[hist] #%d %s  %s  exit %d  art %d  %s", r.ID, r.StartedAt.Format("2006-01-02 15:04"), r.State, r.ExitCode, r.Artifacts, r.Command))
	}
}

func buildFinish(code int) {
    if code == 0 {
        buildSetState("pass")
	dir := filepath.Join("artifacts", time.Now().Format("20060102-150405"))
	arts, aerr := thunder.CopyArtifacts([]string{"dist", "out"}, dir, buildStartAt)
	if aerr != nil {
		buildAppend("[warn] artifacts: " + aerr.Error())
	}
	if len(arts) > 0 {
		for _, a := range arts {
			buildAppend("[art] " + a.String())
		}
		buildAppend(fmt.Sprintf("[art] %d file copy + sha256 verify -> %s", len(arts), dir))
		lastArtifacts = dir
	} else if aerr == nil {
		buildAppend("[art] koi naya artifact nahi mila")
	}
	buttonKind[primaryBtn] = "primary"
	setText(primaryBtn, primaryText("Build Runner"))
	setText(buildTimerLbl, "")
        buildAppend("[done] exit code 0")
	buildRecord("pass", 0, len(arts))
    } else {
        buildSetState("fail")
        buildAppend(fmt.Sprintf("[done] exit code %d", code))
		buildRecord("fail", code, 0)
    }
	buttonKind[primaryBtn] = "primary"
	setText(primaryBtn, primaryText("Build Runner"))
	setText(buildTimerLbl, "")
    procEnableWindow.Call(primaryBtn, 1)
    procEnableWindow.Call(buildCancel, 0)
}

func buildStart() {
    if buildState == "running" {
        return
    }
    cmdline := strings.TrimSpace(getText(buildCmd))
    if cmdline == "" {
        buildSetState("empty")
        buildAppend("Command khali hai.")
        return
    }
    dir := strings.TrimSpace(getText(buildDir))
    if dir == "" {
        dir = "."
    }
    to, err := strconv.Atoi(strings.TrimSpace(getText(buildTO)))
    if err != nil || to <= 0 {
        to = 300
    }
    buildTimeout = to
	buildStartedCmd = cmdline
	buildStartedDir = dir
    buildLog = nil
	buildErrs = nil
	setText(buildErrChip, "")
    setText(buildOut, "")

	c := exec.Command("cmd", "/c", cmdline)
    c.Dir = dir
    c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewGroup | createNoWindow}
    outPipe, err := c.StdoutPipe()
    if err != nil {
        buildAppend("[err] stdout pipe: " + err.Error())
        buildSetState("fail")
        return
    }
    errPipe, err := c.StderrPipe()
    if err != nil {
        buildAppend("[err] stderr pipe: " + err.Error())
        buildSetState("fail")
        return
    }
    if err := c.Start(); err != nil {
        buildAppend("[err] start: " + err.Error())
        buildSetState("fail")
        return
    }
    buildProc = c
    buildLines = make(chan string, 512)
    buildDone = make(chan int, 1)
    buildStartAt = time.Now()
    buildSetState("running")
	buttonKind[primaryBtn] = "danger"
	setText(primaryBtn, "STOP")
	procInvalidateRect.Call(primaryBtn, 0, 1)
	_ = 0
    procEnableWindow.Call(buildCancel, 1)
    buildAppend("[run] " + cmdline + "   (dir " + dir + ", timeout " + strconv.Itoa(to) + "s)")

    go func() {
        sc := bufio.NewScanner(outPipe)
        sc.Buffer(make([]byte, 64*1024), 1024*1024)
        for sc.Scan() {
            buildLines <- "[out] " + sc.Text()
        }
    }()
    go func() {
        sc := bufio.NewScanner(errPipe)
        sc.Buffer(make([]byte, 64*1024), 1024*1024)
        for sc.Scan() {
            buildLines <- "[err] " + sc.Text()
        }
    }()
    go func() {
        code := 0
        if err := c.Wait(); err != nil {
            if ee, ok := err.(*exec.ExitError); ok {
                code = ee.ExitCode()
            } else {
                code = -1
            }
        }
        buildDone <- code
    }()
}

func pollBuild() {
    if buildState != "running" {
        return
    }
drain:
    for {
        select {
        case l := <-buildLines:
            buildAppend(l)
        default:
            break drain
        }
    }
    select {
    case code := <-buildDone:
        buildFinish(code)
        return
    default:
    }
	if buildTimerLbl != 0 {
		el := int(time.Since(buildStartAt).Seconds())
		rem := buildTimeout - el
		if rem < 0 {
			rem = 0
		}
		setText(buildTimerLbl, fmt.Sprintf("chal raha %ds - baqi %ds", el, rem))
	}
    if buildTimeout > 0 && time.Since(buildStartAt) > time.Duration(buildTimeout)*time.Second {
        buildKill("timeout")
    }
}

func browseBuildDir() {
    if p := openPEDialog(); p != "" {
        setText(buildDir, filepath.Dir(p))
    }
}

func openArtifacts() {
	dir := lastArtifacts
	if dir == "" {
		dir = "artifacts"
	}
	abs, _ := filepath.Abs(dir)
	_ = os.MkdirAll(abs, 0o755)
	c := exec.Command("explorer.exe", abs)
	_ = c.Start()
}

func buildOpenErrorAt() {
	line, _, _ := procSendMessageW.Call(buildOut, 0x00C9, ^uintptr(0), 0)
	n := int(int32(line))
	be, ok := buildErrs[n]
	if !ok {
		if len(buildErrs) == 0 {
			setText(readyLabel, "v1.3  -  koi error line nahi")
			return
		}
		best := -1
		for k := range buildErrs {
			if best < 0 || k < best {
				best = k
			}
		}
		n = best
		be, ok = buildErrs[n]
	}
	if !ok {
		setText(readyLabel, "v1.3  -  error line map fail")
		return
	}
	abs := be.File
	if !filepath.IsAbs(abs) {
		if d := strings.TrimSpace(getText(buildDir)); d != "" {
			abs = filepath.Join(d, be.File)
		}
	}
	if a, err := filepath.Abs(abs); err == nil {
		abs = a
	}
	setText(readyLabel, fmt.Sprintf("v1.3  -  line %d: %s", n, be.File))
	c := exec.Command("notepad.exe", abs)
	if err := c.Start(); err != nil {
		setText(readyLabel, "v1.3  -  notepad fail: "+err.Error())
		return
	}
	setText(readyLabel, fmt.Sprintf("v1.3  -  khola %s:%d", be.File, be.Line))
}


func saveDialog(title, defExt string) string {
	buf := make([]uint16, 1024)
	ofn := openFileName{
		lStructSize: uint32(unsafe.Sizeof(openFileName{})),
		hwndOwner:   mainWin,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  utf16(title),
		lpstrDefExt: utf16(defExt),
		flags:       0x00000002 | 0x00000800,
	}
	r, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func buildSaveCfg() {
	p := saveDialog("Build config save karo", "json")
	if p == "" {
		return
	}
	cfg := map[string]string{"command": getText(buildCmd), "dir": getText(buildDir), "timeout": getText(buildTO)}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		buildAppend("[err] " + err.Error())
		return
	}
	buildAppend("[info] config save: " + p)
}

func buildLoadCfg() {
	p := openPEDialog()
	if p == "" {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		buildAppend("[err] " + err.Error())
		return
	}
	var cfg map[string]string
	if err := json.Unmarshal(b, &cfg); err != nil {
		buildAppend("[err] config kharab: " + err.Error())
		return
	}
	if v, ok := cfg["command"]; ok {
		setText(buildCmd, v)
	}
	if v, ok := cfg["dir"]; ok {
		setText(buildDir, v)
	}
	if v, ok := cfg["timeout"]; ok {
		setText(buildTO, v)
	}
	buildAppend("[info] config load: " + p)
}

func buildSaveLog() {
	p := saveDialog("Build log save karo", "log")
	if p == "" {
		return
	}
	if err := os.WriteFile(p, []byte(strings.Join(buildLog, "\r\n")), 0o644); err != nil {
		buildAppend("[err] " + err.Error())
		return
	}
	buildAppend("[info] log save: " + p)
}

var projectPath string

func projectNew() {
	projectPath = ""
	setText(buildCmd, "powershell -ExecutionPolicy Bypass -File .\\scripts\\build.ps1")
	setText(buildDir, ".")
	setText(buildTO, "300")
	setText(mainWin, "SK Thunder by Sajid Khan v1.3 - CW ProbFixer")
	buildLog = nil
	setText(buildOut, "")
	buildSetState("empty")
	setText(readyLabel, "v1.3  -  naya project")
	buildAppend("[info] naya project")
}

func projectOpen() {
	p := openPEDialog()
	if p == "" {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		buildAppend("[err] " + err.Error())
		return
	}
	var cfg map[string]string
	if err := json.Unmarshal(b, &cfg); err != nil {
		buildAppend("[err] project kharab: " + err.Error())
		return
	}
	if v, ok := cfg["command"]; ok {
		setText(buildCmd, v)
	}
	if v, ok := cfg["dir"]; ok {
		setText(buildDir, v)
	}
	if v, ok := cfg["timeout"]; ok {
		setText(buildTO, v)
	}
	projectPath = p
	setText(mainWin, "SK Thunder - "+filepath.Base(p))
	buildAppend("[info] project khula: " + p)
	setText(readyLabel, "v1.3  -  project khula")
}

func projectSaveAs() {
	p := saveDialog("Project save karo", "json")
	if p == "" {
		return
	}
	projectPath = p
	projectSave()
}

func projectSave() {
	if projectPath == "" {
		projectSaveAs()
		return
	}
	b, _ := json.MarshalIndent(projectData(), "", "  ")
	if err := os.WriteFile(projectPath, b, 0o644); err != nil {
		buildAppend("[err] " + err.Error())
		return
	}
	setText(mainWin, "SK Thunder - "+filepath.Base(projectPath))
	buildAppend("[info] project save: " + projectPath)
	setText(readyLabel, "v1.3  -  project save")
}

func projectData() map[string]string {
	return map[string]string{"command": getText(buildCmd), "dir": getText(buildDir), "timeout": getText(buildTO)}
}

func projectClose() {
	projectNew()
	setText(readyLabel, "v1.3  -  project band")
	buildAppend("[info] project band")
}
