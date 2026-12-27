package main

import (
    "strings"
)

var (
    vaultGroup []uintptr
    vaultPath  uintptr
    vaultLog   uintptr
)

const (
    idVaultPath    = 658
    idVaultCheck   = 660
    idVaultRecycle = 661
    idVaultUndo    = 662
    idVaultExport  = 663
    idVaultImport  = 664
)

func buildVaultPane(parent uintptr) {
    vaultGroup = append(vaultGroup,
        panelLabel(parent, "", 262, 126, 818, 720, fontMain),
        panelLabel(parent, "Vault", 282, 138, 300, 26, fontMain),
        label(parent, "Target file  (.stx ke liye Import)", 282, 172, 400, 22, fontSmall, colMuted, brushPanel),
    )
    vaultPath = edit(parent, "", 282, 196, 520, 30, idVaultPath)
    vaultGroup = append(vaultGroup, vaultPath,
        button(parent, "Checkpoint", 812, 196, 120, 30, idVaultCheck, "primary"),
        button(parent, "Recycle", 942, 196, 110, 30, idVaultRecycle, "secondary"),
        button(parent, "Undo", 282, 236, 110, 30, idVaultUndo, "secondary"),
        button(parent, "Export .stx", 402, 236, 120, 30, idVaultExport, "secondary"),
        button(parent, "Import .stx", 532, 236, 120, 30, idVaultImport, "secondary"),
    )
    vaultGroup = append(vaultGroup,
        mutedLabel(parent, "Checkpoint = copy + SHA256. Recycle = delete nahi, recycle folder. Undo = aakhri kaam wapas.", 282, 280, 778, 22))
    vaultLog = control(parent, "RICHEDIT50W", "", wsBorder|esMultiline|esReadOnly|wsVScroll, 282, 310, 778, 500, 0, fontSmall)
    procSendMessageW.Call(vaultLog, 0x0443, 0, colEdit)
    setCharFormatAll(vaultLog, colText)
    vaultGroup = append(vaultGroup, vaultLog)
    vaultLogLine("Vault tayyar. Pehle target file chuno.")
}

func vaultLogLine(s string) {
    if vaultLog == 0 {
        return
    }
    old := getText(vaultLog)
    if old != "" {
        old += "\r\n"
    }
    setText(vaultLog, old+s)
}

func vaultTarget() string {
    p := strings.TrimSpace(getText(vaultPath))
    if p == "" && parsed != nil {
        p = parsed.Path
    }
    return p
}

func vaultCheckpoint() {
    out, err := app.Checkpoint(vaultTarget())
    if err != nil {
        vaultLogLine("[FAIL] " + err.Error())
        return
    }
    vaultLogLine("[OK] " + strings.ReplaceAll(out, "\n", " "))
}

func vaultRecycle() {
    out, err := app.Recycle(vaultTarget())
    if err != nil {
        vaultLogLine("[FAIL] " + err.Error())
        return
    }
    vaultLogLine("[OK] " + out)
}

func vaultUndo() {
    out, err := app.Undo()
    if err != nil {
        vaultLogLine("[FAIL] " + err.Error())
        return
    }
    vaultLogLine("[OK] " + out)
}

func vaultExport() {
    out, err := app.ExportSTX()
    if err != nil {
        vaultLogLine("[FAIL] " + err.Error())
        return
    }
    vaultLogLine("[OK] " + out)
}

func vaultImport() {
    out, err := app.ImportSTX(vaultTarget())
    if err != nil {
        vaultLogLine("[FAIL] " + err.Error())
        return
    }
    vaultLogLine("[OK] " + out)
}
