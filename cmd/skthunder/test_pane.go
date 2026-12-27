package main

import (
    "fmt"
    "path/filepath"
    "strings"

    "skthunder/internal/thunder"
)

var (
    testGroup   []uintptr
    testRows    []uintptr
    testDirBox  uintptr
    testSumLbl  uintptr
    testOutBox  uintptr
    testResults []thunder.TestResult
    testDone    chan testOutcome
    testRunning bool
)

type testOutcome struct {
    results []thunder.TestResult
    summary string
    err     error
}

const (
    idRunTests    = 652
    idCancelTests = 653
    idTestDir     = 654
    idTestBase    = 540
    testRowCount  = 20
)

func buildTestPane(parent uintptr) {
    testGroup = append(testGroup,
        panelLabel(parent, "", 262, 126, 818, 720, fontMain),
        panelLabel(parent, "Test Deck", 282, 138, 300, 26, fontMain),
        label(parent, "Project folder", 282, 172, 140, 22, fontSmall, colMuted, brushPanel),
    )
    testDirBox = edit(parent, "", 282, 196, 560, 30, idTestDir)
    testGroup = append(testGroup, testDirBox,
        button(parent, "▶  Run Tests", 852, 196, 120, 30, idRunTests, "primary"),
        button(parent, "Cancel", 982, 196, 90, 30, idCancelTests, "secondary"),
    )
    testSumLbl = mutedLabel(parent, "Abhi koi test nahi chala.", 282, 236, 760, 22)
    testGroup = append(testGroup, testSumLbl,
        mutedLabel(parent, "RESULT", 282, 262, 80, 20),
        mutedLabel(parent, "TEST", 380, 262, 480, 20),
        mutedLabel(parent, "TIME", 900, 262, 80, 20),
    )
    for i := 0; i < testRowCount; i++ {
        hw := button(parent, "", 282, 286+i*22, 778, 20, idTestBase+i, "row")
        procSendMessageW.Call(hw, wmSetFont, fontMono, 1)
        testRows = append(testRows, hw)
        testGroup = append(testGroup, hw)
    }
    testOutBox = control(parent, "EDIT", "", wsBorder|esMultiline|esReadOnly, 282, 736, 778, 90, 0, fontSmall)
    testGroup = append(testGroup, testOutBox)
    applyTestRows(nil, "")
}

func applyTestRows(list []thunder.TestResult, summary string) {
    testResults = list
    if summary != "" {
        setText(testSumLbl, summary)
    }
    for i, hw := range testRows {
        if i < len(list) {
            r := list[i]
            mark := "SKIP"
            switch r.Status {
            case "pass":
                mark = "PASS"
            case "fail":
                mark = "FAIL"
            case "incomplete":
                mark = "...."
            }
            name := filepath.Base(r.Package) + "/" + r.Test
            if len(name) > 62 {
                name = name[:62]
            }
            setText(hw, fmt.Sprintf("%-6s %-62s %5.2fs", mark, name, r.Seconds))
        } else {
            setText(hw, "")
        }
    }
}

func startTests() {
    if testRunning {
        return
    }
    dir := strings.TrimSpace(getText(testDirBox))
    if dir == "" {
        dir = app.WS.ProjectDir
    }
    if dir == "" {
        dir = "."
    }
    app.WS.ProjectDir = dir
    ch := make(chan testOutcome, 1)
    testDone = ch
    testRunning = true
    setText(testSumLbl, "Chal raha hai... rokne ke liye Cancel dabao.")
    applyTestRows(nil, "")
    setText(testOutBox, "")
    go func() {
        res, sum, err := app.RunGoTests(dir, nil)
        ch <- testOutcome{res, sum, err}
    }()
}

func cancelTests() {
    setText(testSumLbl, app.CancelCurrent())
}

func pollTest() {
    if testDone == nil {
        return
    }
    select {
    case o := <-testDone:
        testDone = nil
        testRunning = false
        applyTestRows(o.results, o.summary); if len(o.results) > testRowCount { setText(testSumLbl, o.summary+"  +"+fmt.Sprint(len(o.results)-testRowCount)+" more") }
        if o.err != nil {
            setText(testSumLbl, o.summary+"  -  "+o.err.Error())
        }
    default:
    }
}
