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
	var errs []string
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
			srcSum, err := sha256File(src)
			if err != nil {
				errs = append(errs, "hash src "+e.Name()+": "+err.Error())
				continue
			}
			if err := copyFile(src, cp); err != nil {
				errs = append(errs, "copy "+e.Name()+": "+err.Error())
				continue
			}
			cpSum, err := sha256File(cp)
			if err != nil {
				errs = append(errs, "hash cp "+e.Name()+": "+err.Error())
				continue
			}
			if cpSum != srcSum {
				errs = append(errs, "sha mismatch "+e.Name())
				continue
			}
			out = append(out, Artifact{Path: cp, Size: info.Size(), SHA: cpSum})
		}
	}
	if len(out) > 0 {
		var sb strings.Builder
		for _, a := range out {
			sb.WriteString(a.SHA + "  " + filepath.Base(a.Path) + "\n")
		}
		_ = os.WriteFile(filepath.Join(dst, "sha256sums.txt"), []byte(sb.String()), 0o644)
	}
	if len(errs) > 0 {
		return out, fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return out, nil
}

func (a Artifact) String() string {
    return fmt.Sprintf("%s  %d bytes  %s", a.Path, a.Size, a.SHA)
}
