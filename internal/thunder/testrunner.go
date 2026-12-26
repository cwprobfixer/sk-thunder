package thunder

import (
    "bufio"
    "encoding/json"
    "fmt"
    "io"
    "sort"
    "strings"
    "time"
)

// TestResult ek test ka natija hai, `go test -json` se nikala gaya.
type TestResult struct {
    Package string  `json:"package"`
    Test    string  `json:"test"`
    Status  string  `json:"status"`
    Seconds float64 `json:"seconds"`
    Output  string  `json:"output"`
}

type testEvent struct {
    Action  string  `json:"Action"`
    Package string  `json:"Package"`
    Test    string  `json:"Test"`
    Elapsed float64 `json:"Elapsed"`
    Output  string  `json:"Output"`
}

// ParseTestJSON `go test -json` ka output parh kar per-test natije deta hai.
// Jo test sirf "run" hua magar pass/fail nahi aaya wo "incomplete" rehta hai.
func ParseTestJSON(r io.Reader) ([]TestResult, error) {
    idx := map[string]*TestResult{}
    sc := bufio.NewScanner(r)
    sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
    for sc.Scan() {
        line := strings.TrimSpace(sc.Text())
        if line == "" || line[0] != '{' {
            continue
        }
        var ev testEvent
        if err := json.Unmarshal([]byte(line), &ev); err != nil {
            continue
        }
        if ev.Test == "" {
            continue
        }
        key := ev.Package + "\x00" + ev.Test
        res := idx[key]
        if res == nil {
            res = &TestResult{Package: ev.Package, Test: ev.Test, Status: "incomplete"}
            idx[key] = res
        }
        switch ev.Action {
        case "output":
            if res.Output == "" {
                res.Output = ev.Output
            }
        case "pass":
            res.Status = "pass"
            res.Seconds = ev.Elapsed
        case "fail":
            res.Status = "fail"
            res.Seconds = ev.Elapsed
        case "skip":
            res.Status = "skip"
            res.Seconds = ev.Elapsed
        }
    }
    if err := sc.Err(); err != nil {
        return nil, err
    }
    out := make([]TestResult, 0, len(idx))
    for _, r := range idx {
        out = append(out, *r)
    }
    sort.Slice(out, func(i, j int) bool {
        if out[i].Package != out[j].Package {
            return out[i].Package < out[j].Package
        }
        return out[i].Test < out[j].Test
    })
    return out, nil
}

// CountTests pass/fail/skip ginta hai (summary ke liye).
func CountTests(list []TestResult) (pass, fail, skip int) {
    for _, r := range list {
        switch r.Status {
        case "pass":
            pass++
        case "fail":
            fail++
        case "skip":
            skip++
        }
    }
    return
}

// RunGoTests project dir me `go test -json ./...` chalata hai aur natije deta hai.
func (a *App) RunGoTests(dir string, log func(string)) ([]TestResult, string, error) {
    dir = strings.TrimSpace(dir)
    if dir == "" {
        dir = a.WS.ProjectDir
    }
    out, code, secs, err := a.runCommand(dir, "go test -json ./...", 10*time.Minute, nil)
    results, perr := ParseTestJSON(strings.NewReader(out))
    if perr != nil {
        return nil, "", perr
    }
    pass, fail, skip := CountTests(results)
    ok := err == nil && code == 0 && fail == 0
    a.WS.TestHistory = append(a.WS.TestHistory, TestRecord{
        When: time.Now(), Path: dir, ExitCode: code, Expected: 0,
        Pass: ok, Seconds: secs, Output: fmt.Sprintf("%d pass, %d fail, %d skip", pass, fail, skip),
    })
    a.Journal("gotest", fmt.Sprintf("%s pass=%d fail=%d skip=%d", dir, pass, fail, skip))
    _ = a.Save()
    summary := fmt.Sprintf("%d pass · %d fail · %d skip · %.1fs · exit %d", pass, fail, skip, secs, code)
    if log != nil {
        log(summary)
    }
    if err != nil {
        return results, summary, err
    }
    return results, summary, nil
}
