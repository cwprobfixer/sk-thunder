//go:build windows

package main

import (
    "os"
    "os/exec"
    "path/filepath"
)

var (
    buildGroup []uintptr
    buildCmd   uintptr
    buildDir   uintptr
    buildTO    uintptr
    buildOut   uintptr
    buildStrip uintptr
    buildState = "empty"
)

func buildBuildPane(parent uintptr) {
    var g []uintptr
    p := panelLabel(parent, "", 262, 126, 1640, 760, fontMain)
    title := panelLabel(parent, "Build Runner", 282, 150, 640, 28, fontMain)
    cmdLbl := panelLabel(parent, "Command", 282, 190, 80, 24, fontMain)
    buildCmd = edit(parent, "go build ./...", 370, 186, 340, 30, 630)
    dirLbl := panelLabel(parent, "Dir", 730, 190, 40, 24, fontMain)
    buildDir = edit(parent, ".", 774, 186, 280, 30, 631)
    browseBtn := button(parent, "Browse", 1064, 186, 80, 30, 632, "secondary")
    toLbl := panelLabel(parent, "Timeout", 1160, 190, 70, 24, fontMain)
    buildTO = edit(parent, "300", 1234, 186, 60, 30, 633)
    cancelBtn := button(parent, "Cancel", 1304, 186, 90, 30, 634, "secondary")
    buildStrip = panelLabel(parent, "", 282, 226, 1588, 26, fontMain)
    buildOut = control(parent, "EDIT", "", esMultiline|esReadOnly|wsVScroll|0x80, 282, 258, 1588, 460, 0, fontMono)
    clearBtn := button(parent, "Clear", 282, 730, 90, 30, 635, "secondary")
    copyBtn := button(parent, "Copy log", 382, 730, 100, 30, 636, "secondary")
    artBtn := button(parent, "Artifacts", 492, 730, 100, 30, 637, "secondary")
    g = append(g, p, title, cmdLbl, buildCmd, dirLbl, buildDir, browseBtn, toLbl, buildTO,
        cancelBtn, buildStrip, buildOut, clearBtn, copyBtn, artBtn)
    buildGroup = g
    buildSetState("empty")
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

func buildStart() {
    if buildState == "running" {
        return
    }
    buildSetState("running")
    setText(buildOut, "Process abhi nahi joda, P4b me aayega.")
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
