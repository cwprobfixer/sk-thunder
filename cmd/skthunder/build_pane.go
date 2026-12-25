//go:build windows

package main

import (
    "bufio"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strconv"
    "strings"
    "syscall"
    "time"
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
    buildState   = "empty"
    buildLog     []string
    buildLines   chan string
    buildDone    chan int
    buildStartAt time.Time
    buildTimeout int
    buildCancel  uintptr
)

func buildBuildPane(parent uintptr) {
    var g []uintptr
    p := panelLabel(parent, "", 262, 126, 1310, 760, fontMain)
    cmdLbl := panelLabel(parent, "Command", 282, 150, 80, 24, fontMain)
    buildCmd = edit(parent, "powershell -ExecutionPolicy Bypass -File .\\scripts\\build.ps1", 370, 146, 420, 30, 630)
    dirLbl := panelLabel(parent, "Dir", 946, 150, 40, 24, fontMain)
    buildDir = edit(parent, ".", 806, 146, 160, 30, 631)
	setText(buildDir, ".")
    browseBtn := button(parent, "Browse", 974, 146, 70, 30, 632, "secondary")
    toLbl := panelLabel(parent, "Timeout", 1052, 150, 70, 24, fontMain)
    buildTO = edit(parent, "300", 1122, 146, 55, 30, 633)
    buildCancel = button(parent, "Cancel", 1184, 146, 80, 30, 634, "secondary")
    buildStrip = panelLabel(parent, "", 282, 186, 1280, 26, fontMain)
    buildOut = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 218, 1280, 500, 0, fontMono)
    clearBtn := button(parent, "Clear", 282, 730, 90, 30, 635, "secondary")
    copyBtn := button(parent, "Copy log", 382, 730, 100, 30, 636, "secondary")
    artBtn := button(parent, "Artifacts", 492, 730, 100, 30, 637, "secondary")
    g = append(g, p, cmdLbl, buildCmd, dirLbl, buildDir, browseBtn, toLbl, buildTO,
        buildCancel, buildStrip, buildOut, clearBtn, copyBtn, artBtn)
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

func buildAppend(line string) {
    buildLog = append(buildLog, time.Now().Format("15:04:05")+"  "+line)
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
    procEnableWindow.Call(primaryBtn, 1)
    procEnableWindow.Call(buildCancel, 0)
    buildAppend("[warn] build " + reason)
}

func buildFinish(code int) {
    if code == 0 {
        buildSetState("pass")
        buildAppend("[done] exit code 0")
    } else {
        buildSetState("fail")
        buildAppend(fmt.Sprintf("[done] exit code %d", code))
    }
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
    buildLog = nil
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
    procEnableWindow.Call(primaryBtn, 0)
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
    dir, _ := filepath.Abs("artifacts")
    _ = os.MkdirAll(dir, 0o755)
    c := exec.Command("explorer.exe", dir)
    _ = c.Start()
}
