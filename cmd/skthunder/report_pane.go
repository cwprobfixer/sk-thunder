package main

import (
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

var (
    reportGroup     []uintptr
    reportTargetBox uintptr
    reportSumLbl    uintptr
    reportBox       uintptr
)

const (
    idExportReport = 655
    idOpenReports  = 656
    idReportTarget = 657
)

func buildReportPane(parent uintptr) {
    reportGroup = append(reportGroup,
        panelLabel(parent, "", 262, 126, 818, 720, fontMain),
        panelLabel(parent, "Report", 282, 138, 300, 26, fontMain),
        label(parent, "Target file (khaali chhoro to sirf history)", 282, 172, 460, 22, fontSmall, colMuted, brushPanel),
    )
    reportTargetBox = edit(parent, "", 282, 196, 520, 30, idReportTarget)
    reportGroup = append(reportGroup, reportTargetBox,
        button(parent, "⇩  Export Report", 812, 196, 130, 30, idExportReport, "primary"),
        button(parent, "Reports folder", 952, 196, 110, 30, idOpenReports, "secondary"),
    )
    reportSumLbl = mutedLabel(parent, "Abhi koi report nahi bani.", 282, 236, 778, 22)
    reportBox = control(parent, "EDIT", "", wsBorder|esMultiline|esReadOnly, 282, 264, 778, 560, 0, fontSmall)
    reportGroup = append(reportGroup, reportSumLbl, reportBox)
    setText(reportBox, "Report me Inspector, build history aur test history jati hai.\nMarkdown + JSON + zip + checksums bante hain, sab Documents\\SK Thunder\\reports me.\n\nExport dabao.")
}

func exportReport() {
    target := strings.TrimSpace(getText(reportTargetBox))
    out, err := app.Report(target)
    if err != nil {
        setText(reportSumLbl, "Export nakam: "+err.Error())
        return
    }
    lines := strings.Split(out, "\n")
    setText(reportSumLbl, strings.TrimSpace(lines[0]))
    if len(lines) > 1 {
        md := strings.TrimSpace(lines[1])
        if body, rerr := os.ReadFile(md); rerr == nil {
            setText(reportBox, strings.ReplaceAll(string(body), "\n", "\r\n"))
        }
    }
}

func openReportsFolder() {
    _ = exec.Command("explorer.exe", filepath.Join(app.DataDir, "reports")).Start()
}
