package thunder

import (
    "os"
    "path/filepath"
    "testing"
    "time"
)

func TestParseErrorLine(t *testing.T) {
    cases := []struct {
        in   string
        ok   bool
        file string
        line int
    }{
        {"demo/broken/broken.go:4:6: declared and not used: x", true, "demo/broken/broken.go", 4},
        {`C:\work\a\b.go:12: undefined: foo`, true, `C:\work\a\b.go`, 12},
        {"a.go:7:3: msg: with colon", true, "a.go", 7},
        {"# skthunder/demo/broken", false, "", 0},
        {"plain text", false, "", 0},
        {"", false, "", 0},
    }
    for _, c := range cases {
        be, ok := ParseErrorLine(c.in)
        if ok != c.ok {
            t.Fatalf("%q: ok=%v, chahiye %v", c.in, ok, c.ok)
        }
        if ok && (be.File != c.file || be.Line != c.line) {
            t.Fatalf("%q: %+v", c.in, be)
        }
    }
}

func TestParseErrorLineLong(t *testing.T) {
    long := "x.go:1:2: " + string(make([]byte, 900))
    if _, ok := ParseErrorLine(long); !ok {
        t.Fatal("lambi line parse nahi hui")
    }
}

func TestCopyArtifacts(t *testing.T) {
    src := t.TempDir()
    dst := t.TempDir()
    if err := os.WriteFile(filepath.Join(src, "a.exe"), []byte("hi"), 0o644); err != nil {
        t.Fatal(err)
    }
    arts, err := CopyArtifacts([]string{src}, dst, time.Now().Add(-time.Hour))
    if err != nil {
        t.Fatal(err)
    }
    if len(arts) != 1 {
        t.Fatalf("artifacts %d, chahiye 1", len(arts))
    }
    if arts[0].SHA == "" {
        t.Fatal("sha khali hai")
    }
}
