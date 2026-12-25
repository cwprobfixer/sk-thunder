package thunder

import (
    "path/filepath"
    "testing"
    "time"
)

func TestHistoryAddRecent(t *testing.T) {
    p := filepath.Join(t.TempDir(), "h.db")
    h, err := OpenHistory(p)
    if err != nil {
        t.Fatal(err)
    }
    defer h.Close()
    now := time.Now()
    if _, err := h.Add(RunRecord{Command: "go build", Dir: ".", ExitCode: 1, State: "fail", StartedAt: now, EndedAt: now}); err != nil {
        t.Fatal(err)
    }
    got, err := h.Recent(5)
    if err != nil {
        t.Fatal(err)
    }
    if len(got) != 1 {
        t.Fatalf("len=%d", len(got))
    }
    if got[0].Command != "go build" || got[0].State != "fail" || got[0].ExitCode != 1 {
        t.Fatalf("bad record: %+v", got[0])
    }
}

func TestHistoryLimit(t *testing.T) {
    p := filepath.Join(t.TempDir(), "h.db")
    h, err := OpenHistory(p)
    if err != nil {
        t.Fatal(err)
    }
    defer h.Close()
    now := time.Now()
    for i := 0; i < 5; i++ {
        if _, err := h.Add(RunRecord{Command: "x", State: "pass", StartedAt: now, EndedAt: now}); err != nil {
            t.Fatal(err)
        }
    }
    got, err := h.Recent(3)
    if err != nil {
        t.Fatal(err)
    }
    if len(got) != 3 {
        t.Fatalf("len=%d", len(got))
    }
}
