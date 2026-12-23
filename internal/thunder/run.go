package thunder

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ---------- Build Runner + Test Deck ----------

func splitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	for _, r := range s {
		switch {
		case r == '"':
			inQ = !inQ
		case r == ' ' && !inQ:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

var errLineRe = regexp.MustCompile(`(?i)([A-Za-z]:\\[^\s:]+|[\w./\\-]+\.(?:go|c|cpp|h|hpp|cs|py|rs))[:\(](\d+)`)

// ParseBuildErrors output se file:line wale error nikaalta hai (jump-to-line).
func ParseBuildErrors(output string) []string {
	var errs []string
	seen := map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		low := strings.ToLower(line)
		if strings.Contains(low, "error") || errLineRe.MatchString(line) {
			if m := errLineRe.FindStringSubmatch(line); m != nil {
				key := m[1] + ":" + m[2]
				if !seen[key] {
					seen[key] = true
					errs = append(errs, key+"  "+strings.TrimSpace(line))
				}
			}
		}
		if len(errs) >= 30 {
			break
		}
	}
	return errs
}

// CancelCurrent chal raha build/test rokta hai.
func (a *App) CancelCurrent() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
		return "Cancel bhej diya hai."
	}
	return "Koi kaam chal nahi raha."
}

func (a *App) runCommand(dir, command string, timeout time.Duration, log func(string)) (string, int, float64, error) {
	parts := splitCommand(command)
	if len(parts) == 0 {
		return "", -1, 0, fmt.Errorf("command likho, masalan: go build ./...")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	a.mu.Lock()
	a.cancel = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.cancel = nil
		a.mu.Unlock()
	}()
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	if dir != "" {
		cmd.Dir = dir
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", -1, 0, err
	}
	cmd.Stderr = cmd.Stdout
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return "", -1, 0, fmt.Errorf("command shuru nahi hua (%s): %w — tool install hai?", parts[0], err)
	}
	var out strings.Builder
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		out.WriteString(line + "\n")
		if log != nil {
			log(line)
		}
	}
	err = cmd.Wait()
	secs := time.Since(start).Seconds()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
		}
		if ctx.Err() == context.DeadlineExceeded {
			return out.String(), code, secs, fmt.Errorf("timeout ho gaya (%s), kaam roka gaya", timeout)
		}
		if ctx.Err() == context.Canceled {
			return out.String(), code, secs, fmt.Errorf("cancel kar diya gaya")
		}
	}
	return out.String(), code, secs, nil
}

// Build apne project par command chalata hai, live output + error parse.
func (a *App) Build(dir, command string, log func(string)) (string, error) {
	dir = strings.TrimSpace(dir)
	command = strings.TrimSpace(command)
	if command == "" {
		command = a.WS.BuildCommand
	}
	out, code, secs, err := a.runCommand(dir, command, 10*time.Minute, log)
	errs := ParseBuildErrors(out)
	ok := err == nil && code == 0
	a.WS.BuildHistory = append(a.WS.BuildHistory, BuildRecord{
		When: time.Now(), Dir: dir, Command: command, OK: ok, Errors: errs, Seconds: secs,
	})
	a.Journal("build", fmt.Sprintf("%s ok=%v code=%d %.1fs", command, ok, code, secs))
	_ = a.Save()
	var b strings.Builder
	fmt.Fprintf(&b, "Build %s (exit %d, %.1f second): %s\n", map[bool]string{true: "KAMYAB", false: "NAKAM"}[ok], code, secs, command)
	if len(errs) > 0 {
		b.WriteString("Errors (file:line):\n")
		for _, e := range errs {
			b.WriteString("  " + e + "\n")
		}
	}
	if err != nil {
		return b.String(), err
	}
	if !ok {
		return b.String(), fmt.Errorf("build nakam, oopar error line dekho")
	}
	return b.String(), nil
}

// RunTest apni build chala kar exit code/timing/pass-fail deta hai.
func (a *App) RunTest(path, args string, expected int, log func(string)) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("pehle apni exe ka path likho")
	}
	cmdLine := path
	if strings.TrimSpace(args) != "" {
		cmdLine += " " + args
	}
	out, code, secs, err := a.runCommand(filepath.Dir(path), cmdLine, 2*time.Minute, log)
	pass := err == nil && code == expected
	a.WS.TestHistory = append(a.WS.TestHistory, TestRecord{
		When: time.Now(), Path: path, ExitCode: code, Expected: expected,
		Pass: pass, Seconds: secs, Output: out,
	})
	a.Journal("test", fmt.Sprintf("%s exit=%d expected=%d pass=%v", path, code, expected, pass))
	_ = a.Save()
	res := fmt.Sprintf("Test %s: exit %d (expected %d), %.2f second\nOutput:\n%s",
		map[bool]string{true: "PASS", false: "FAIL"}[pass], code, expected, secs, out)
	if err != nil {
		return res, err
	}
	return res, nil
}

// SnapshotHashes folder ki file hashes leta hai (before/after diff ke liye).
func SnapshotHashes(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if strings.HasPrefix(rel, ".git") {
			return nil
		}
		sum, err := sha256File(p)
		if err == nil {
			out[rel] = sum
		}
		return nil
	})
	return out, err
}

func DiffHashes(before, after map[string]string) string {
	var added, removed, changed []string
	for k, v := range after {
		if old, ok := before[k]; !ok {
			added = append(added, k)
		} else if old != v {
			changed = append(changed, k)
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)
	return fmt.Sprintf("Diff: nayi %d %v | hati %d %v | badli %d %v",
		len(added), added, len(removed), removed, len(changed), changed)
}

// ---------- Vault: export/import .stx ----------

// ExportSTX workspace ko .stx (zip + manifest + schema) me band karta hai.
func (a *App) ExportSTX() (string, error) {
	_ = a.Save()
	dst := filepath.Join(a.DataDir, "reports",
		"sk-thunder-"+time.Now().Format("20060102-150405")+".stx")
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	manifest, _ := json.MarshalIndent(map[string]any{
		"app": "SK Thunder", "version": Version, "schemaVersion": SchemaVer,
		"founder": Founder, "exportedAt": time.Now().Format(time.RFC3339),
	}, "", "  ")
	w, _ := zw.Create("manifest.json")
	_, _ = w.Write(manifest)
	for _, name := range []string{"workspace.json", "journal.jsonl"} {
		b, err := os.ReadFile(filepath.Join(a.DataDir, name))
		if err != nil {
			continue
		}
		w, _ := zw.Create(name)
		_, _ = w.Write(b)
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	a.Journal("export", dst)
	return "Vault export ho gaya: " + dst, nil
}

// ImportSTX .stx doosri machine se laata hai (schema check ke saath).
func (a *App) ImportSTX(path string) (string, error) {
	r, err := zip.OpenReader(strings.TrimSpace(path))
	if err != nil {
		return "", fmt.Errorf(".stx khula nahi: %w", err)
	}
	defer r.Close()
	var manifestOK, wsOK bool
	for _, f := range r.File {
		if f.Name != "manifest.json" && f.Name != "workspace.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		if f.Name == "manifest.json" {
			var m map[string]any
			if json.Unmarshal(b, &m) == nil {
				if sv, ok := m["schemaVersion"].(float64); ok && int(sv) <= SchemaVer {
					manifestOK = true
				}
			}
		} else {
			var ws Workspace
			if json.Unmarshal(b, &ws) == nil {
				// Purana workspace checkpoint karke naya lagao (undo mumkin)
				_, _ = a.Checkpoint(filepath.Join(a.DataDir, "workspace.json"))
				a.WS = ws
				if a.WS.Flags == nil {
					a.WS.Flags = defaultFlags()
				}
				wsOK = true
			}
		}
	}
	if !manifestOK || !wsOK {
		return "", fmt.Errorf(".stx theek nahi (manifest/workspace/schema masla)")
	}
	_ = a.Save()
	a.Journal("import", path)
	return "Vault import ho gaya, workspace wapas aa gaya. Purana checkpoint me mehfooz hai.", nil
}

// ---------- Field Guide + Role Split ----------

func FieldGuide() string {
	return `FIELD GUIDE — SK Thunder (Roman Urdu)
1. Inspector: apni exe/dll ka path likho, Inspect dabao. PE headers, sections, entropy, imports, compiler aur risk score milega. Sirf parhta hai, badalta kuch nahi.
2. Disasm/AOB: entry point ki hex jhalak aur pattern search (48 8B ?? ??). Read-only hai.
3. Build Runner: project folder + command (go build ./... ya msbuild) likho, Build dabao. Error file:line ke saath aayega.
4. Test Deck: apni exe chalao, exit code aur waqt milega, PASS/FAIL saaf likha hoga.
5. Checkpoint/Undo: koi tabdeeli se pehle checkpoint banao, ghalti ho to Undo.
6. Vault: Save, Export .stx, doosri machine par Import .stx.
7. Packs: packs folder me pack.json wale pack khud mil jate hain. Dummy pack misaal hai.
8. Report/Handoff: markdown+JSON report aur handoff pack ek click me.

GLOSSARY (Urdu):
- PE file: Windows ki exe/dll file ka format.
- Section: exe ke andar ka hissa (.text code, .data data).
- Entropy: data kitna bikhra hua hai; zyada ho to packed/compressed ho sakta hai.
- Import: exe jin DLL functions ko bulata hai.
- AOB: bytes ka pattern, ?? matlab koi bhi byte.
- Checkpoint: file ki mehfooz copy, wapas laane ke liye.
- Exit code: program khatm hone par diya gaya number, 0 matlab theek.
- SHA256: file ki ungli ka nishan, badle to hash badal jata hai.`
}

func RoleBrief(task string) string {
	if strings.TrimSpace(task) == "" {
		task = "Apni app ka naya version banana"
	}
	return fmt.Sprintf(`ROLE SPLIT — %s
[AUTO] Studio khud karega: inspect, build, test, report, checkpoint, handoff.
[YOU]  Sirf tumhara kaam: target/project chunna, command likhna, result parh kar faisla.
[AI]   AI ke liye copy-ready brief:
"SK Thunder report parho. Masla: %s. Apni hi binary/project hai, koi patch/inject nahi chahiye. Build/test error ki wajah aur exact file:line fix batao, code chhota aur saaf rakho."
Filter: 'Sirf mera kaam' = sirf [YOU] wale step.`, task, task)
}

// ---------- Handoff Pack ----------

func (a *App) Handoff() (string, error) {
	dir := filepath.Join(a.DataDir, "handoff")
	_ = os.MkdirAll(filepath.Join(dir, "adr"), 0o755)
	ctx, _ := json.MarshalIndent(map[string]any{
		"app": "SK Thunder", "version": Version, "founder": Founder,
		"whatsapp": WhatsApp, "target": a.WS.TargetPath, "project": a.WS.ProjectDir,
		"buildCommand": a.WS.BuildCommand, "builds": len(a.WS.BuildHistory),
		"tests": len(a.WS.TestHistory), "updatedAt": time.Now().Format(time.RFC3339),
	}, "", "  ")
	files := map[string]string{
		"HANDOFF.md": "# SK Thunder Handoff\n\nFounder: " + Founder + " · WhatsApp " + WhatsApp +
			"\n\nTarget: " + a.WS.TargetPath + "\nProject: " + a.WS.ProjectDir +
			"\nBuild: " + a.WS.BuildCommand + "\n\nScope: apni hi binaries/projects. Koi hook/patch/inject nahi.\n",
		"context.json":      string(ctx),
		"adr/0001-scope.md": "# ADR 0001\n\nSK Thunder sirf apni binaries parhta, build/test/report karta hai. Hook/patch/inject scope se bahar hai.\n",
	}
	var sums []string
	for name, body := range files {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			return "", err
		}
		sum, _ := sha256File(p)
		sums = append(sums, name+"  "+sum)
	}
	sort.Strings(sums)
	manifest, _ := json.MarshalIndent(map[string]any{
		"app": "SK Thunder", "version": Version, "files": sums,
	}, "", "  ")
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0o644)
	a.Journal("handoff", dir)
	return "Handoff pack tayyar: " + dir + "\n" + strings.Join(sums, "\n"), nil
}

// ---------- Pack Loader (declarative, koi DLL/inject nahi) ----------

type Pack struct {
	APIVersion  int      `json:"apiVersion"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Entry       string   `json:"entry"`
	Commands    []string `json:"commands"`
	Panels      []string `json:"panels"`
	Description string   `json:"description"`
	Dir         string   `json:"-"`
	OK          bool     `json:"-"`
	Problem     string   `json:"-"`
}

// ScanPacks packs/ scan karta hai. Kharab pack chhup jata hai, app crash nahi.
func (a *App) ScanPacks() ([]Pack, string) {
	var packs []Pack
	roots := []string{filepath.Join(a.DataDir, "packs")}
	if exe, err := os.Executable(); err == nil {
		roots = append(roots, filepath.Join(filepath.Dir(exe), "packs"))
	}
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			pj := filepath.Join(root, e.Name(), "pack.json")
			b, err := os.ReadFile(pj)
			if err != nil {
				continue
			}
			var p Pack
			p.Dir = filepath.Join(root, e.Name())
			if err := json.Unmarshal(b, &p); err != nil {
				p.Name, p.Problem = e.Name(), "pack.json kharab: "+err.Error()
			} else if p.APIVersion != 1 {
				p.Problem = fmt.Sprintf("apiVersion %d support nahi (sirf 1)", p.APIVersion)
			} else if p.Name == "" {
				p.Problem = "pack ka naam nahi"
			} else {
				p.OK = true
			}
			packs = append(packs, p)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d pack mile:\n", len(packs))
	for _, p := range packs {
		if p.OK {
			fmt.Fprintf(&b, "  ✔ %s v%s — commands %v, panels %v\n    %s\n", p.Name, p.Version, p.Commands, p.Panels, p.Description)
		} else {
			fmt.Fprintf(&b, "  ✘ %s — %s (feature chhupa diya, app chal raha hai)\n", p.Name, p.Problem)
		}
	}
	b.WriteString("Pack contract: packs/<naam>/pack.json, apiVersion 1, commands + panels. Declarative pack hai, koi DLL load/inject nahi hota.")
	return packs, b.String()
}

func (a *App) DummyPackAction() string {
	packs, _ := a.ScanPacks()
	for _, p := range packs {
		if p.OK && strings.Contains(strings.ToLower(p.Name), "dummy") {
			a.Journal("pack", "dummy.hello")
			return "Dummy Pack panel: Assalam o alaikum Sajid! Ye example pack ka button hai — pack bina core badle UI me button + panel add karta hai."
		}
	}
	return "Dummy pack nahi mila. Scan Packs dabao, packs/dummy/pack.json check karo."
}

// ---------- Advisor + Self-Diag + Report ----------

func Advisor() string {
	tools := []struct{ name, cmd string }{
		{"Go", "go"}, {"MSBuild (Visual Studio)", "msbuild"}, {"CMake", "cmake"},
		{"Python", "python"}, {"Git", "git"}, {"FFmpeg", "ffmpeg"},
	}
	var b strings.Builder
	b.WriteString("ADVISOR — toolchain check (sirf parhta hai, kuch install nahi karta):\n")
	for _, t := range tools {
		path, err := exec.LookPath(t.cmd)
		if err != nil {
			fmt.Fprintf(&b, "  ✘ %s nahi mila — zaroorat ho to official site se lagao\n", t.name)
			continue
		}
		ver := ""
		out, err := exec.Command(t.cmd, "--version").CombinedOutput()
		if err == nil && len(out) > 0 {
			ver = strings.Split(strings.TrimSpace(string(out)), "\n")[0]
		}
		fmt.Fprintf(&b, "  ✔ %s: %s %s\n", t.name, path, ver)
	}
	fmt.Fprintf(&b, "OS: %s/%s, CPU cores: %d\n", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	b.WriteString("Upgrade mashwara: jo tool ✘ hai sirf wahi lagao, baaki chalne do. src/custom updater kabhi nahi chhoota.")
	return b.String()
}

func (a *App) SelfDiag() (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "SELF-DIAG — SK Thunder v%s\nData folder: %s\nGo runtime: %s %s/%s, cores %d\n",
		Version, a.DataDir, runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	fmt.Fprintf(&b, "Builds: %d, Tests: %d, Undo steps: %d\n", len(a.WS.BuildHistory), len(a.WS.TestHistory), len(a.WS.Undo))
	if jb, err := os.ReadFile(filepath.Join(a.DataDir, "journal.jsonl")); err == nil {
		lines := strings.Split(strings.TrimSpace(string(jb)), "\n")
		if len(lines) > 8 {
			lines = lines[len(lines)-8:]
		}
		b.WriteString("Aakhri journal:\n" + strings.Join(lines, "\n") + "\n")
	}
	dst := filepath.Join(a.DataDir, "reports", "selfdiag-"+time.Now().Format("20060102-150405")+".txt")
	if err := os.WriteFile(dst, []byte(b.String()), 0o644); err != nil {
		return b.String(), err
	}
	a.Journal("selfdiag", dst)
	return b.String() + "Crash/diagnostics report export: " + dst, nil
}

// Report markdown + JSON + checksums + zip banata hai.
func (a *App) Report(target string) (string, error) {
	var info *PEInfo
	var inspErr error
	if strings.TrimSpace(target) != "" {
		info, inspErr = Inspect(target)
	}
	stamp := time.Now().Format("20060102-150405")
	base := filepath.Join(a.DataDir, "reports", "thunder-report-"+stamp)
	var md strings.Builder
	md.WriteString("# SK Thunder Report\n\nFounder: " + Founder + " · CW ProbFixer · WhatsApp " + WhatsApp + "\n\n")
	if info != nil {
		md.WriteString("## Inspector\n\n```\n" + info.String() + "```\n\n")
	} else if inspErr != nil {
		md.WriteString("## Inspector\n\nTarget parha nahi gaya: " + inspErr.Error() + "\n\n")
	}
	md.WriteString(fmt.Sprintf("## Build/Test\n\nBuilds: %d, Tests: %d\n\n", len(a.WS.BuildHistory), len(a.WS.TestHistory)))
	for _, br := range a.WS.BuildHistory {
		md.WriteString(fmt.Sprintf("- Build %s ok=%v %.1fs `%s`\n", br.When.Format("2006-01-02 15:04"), br.OK, br.Seconds, br.Command))
	}
	for _, tr := range a.WS.TestHistory {
		md.WriteString(fmt.Sprintf("- Test %s pass=%v exit=%d %.2fs %s\n", tr.When.Format("2006-01-02 15:04"), tr.Pass, tr.ExitCode, tr.Seconds, tr.Path))
	}
	md.WriteString("\nScope: apni hi binaries/projects. Koi hook/patch/inject nahi.\n")
	if err := os.WriteFile(base+".md", []byte(md.String()), 0o644); err != nil {
		return "", err
	}
	jb, _ := json.MarshalIndent(map[string]any{
		"app": "SK Thunder", "version": Version, "founder": Founder,
		"inspector": info, "builds": a.WS.BuildHistory, "tests": a.WS.TestHistory,
	}, "", "  ")
	if err := os.WriteFile(base+".json", jb, 0o644); err != nil {
		return "", err
	}
	zipPath := base + ".zip"
	zf, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(zf)
	for _, p := range []string{base + ".md", base + ".json"} {
		body, _ := os.ReadFile(p)
		w, _ := zw.Create(filepath.Base(p))
		_, _ = w.Write(body)
	}
	sumMD, _ := sha256File(base + ".md")
	sumJSON, _ := sha256File(base + ".json")
	w, _ := zw.Create("checksums.txt")
	fmt.Fprintf(w, "%s  %s\n%s  %s\n", sumMD, filepath.Base(base+".md"), sumJSON, filepath.Base(base+".json"))
	_ = zw.Close()
	_ = zf.Close()
	a.Journal("report", zipPath)
	return fmt.Sprintf("Report tayyar:\n%s\n%s\n%s\nSHA256 md: %s", base+".md", base+".json", zipPath, sumMD), nil
}
