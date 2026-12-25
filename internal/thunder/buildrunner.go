package thunder

import (
    "fmt"
    "os"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"
    "time"
)

type BuildError struct {
    File string
    Line int
    Col  int
    Msg  string
}

var errBuildRe = regexp.MustCompile(`^((?:[A-Za-z]:)?[^:\r\n]{1,400}\.(?:go|ps1|cmd|bat|c|cc|cpp|h|hpp|asm|rs|cs|py)):(\d+)(?::(\d+))?:\s*(.+)$`)

func ParseErrorLine(s string) (BuildError, bool) {
    s = strings.TrimSpace(s)
    if s == "" || strings.HasPrefix(s, "#") {
        return BuildError{}, false
    }
    if len(s) > 500 {
        s = s[:500]
    }
    m := errBuildRe.FindStringSubmatch(s)
    if m == nil {
        return BuildError{}, false
    }
    ln, err := strconv.Atoi(m[2])
    if err != nil {
        return BuildError{}, false
    }
    col := 0
    if m[3] != "" {
        col, _ = strconv.Atoi(m[3])
    }
    return BuildError{File: m[1], Line: ln, Col: col, Msg: strings.TrimSpace(m[4])}, true
}

type Artifact struct {
    Path string
    Size int64
    SHA  string
}

func CopyArtifacts(srcDirs []string, dst string, since time.Time) ([]Artifact, error) {
    if err := os.MkdirAll(dst, 0o755); err != nil {
        return nil, err
    }
    var out []Artifact
    for _, d := range srcDirs {
        entries, err := os.ReadDir(d)
        if err != nil {
            continue
        }
        for _, e := range entries {
            if e.IsDir() {
                continue
            }
            info, err := e.Info()
            if err != nil || info.ModTime().Before(since) {
                continue
            }
            src := filepath.Join(d, e.Name())
            cp := filepath.Join(dst, e.Name())
            if err := copyFile(src, cp); err != nil {
                continue
            }
            sum, _ := sha256File(cp)
            out = append(out, Artifact{Path: cp, Size: info.Size(), SHA: sum})
        }
    }
    return out, nil
}

func (a Artifact) String() string {
    return fmt.Sprintf("%s  %d bytes  %s", a.Path, a.Size, a.SHA)
}
