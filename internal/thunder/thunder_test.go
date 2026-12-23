package thunder

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Apni demo binary bana kar inspect/test loop chalata hai (demo target).
func buildDemo(t *testing.T, dir string) string {
	t.Helper()
	src := filepath.Join(dir, "demo.go")
	if err := os.WriteFile(src, []byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"SK Thunder Demo OK\")}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "demo.exe")
	app, err := OpenAt(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	goBin := filepath.Join(os.Getenv("HOME"), "workspace", "toolchain", "go", "bin", "go")
	if _, err := os.Stat(goBin); err != nil {
		goBin = "go"
	}
	res, err := app.Build(dir, goBin+" build -o demo.exe demo.go", nil)
	_ = res
	if err != nil {
		// Cross-compile fallback: GOOS env ke baghair Linux binary bhi PE nahi hogi,
		// is liye test sirf tab aage badhta hai jab build ho jaye.
		t.Skipf("demo build nahi hua: %v", err)
	}
	return out
}

func TestInspectOwnDemo(t *testing.T) {
	dir := t.TempDir()
	// Windows PE chahiye: GOOS=windows ke saath build karo
	src := filepath.Join(dir, "demo.go")
	_ = os.WriteFile(src, []byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"SK Thunder Demo OK\")}\n"), 0o644)
	goBin := filepath.Join(os.Getenv("HOME"), "workspace", "toolchain", "go", "bin", "go")
	if _, err := os.Stat(goBin); err != nil {
		goBin = "go"
	}
	app, _ := OpenAt(filepath.Join(dir, "data"))
	t.Setenv("GOOS", "windows")
	t.Setenv("GOARCH", "amd64")
	if _, err := app.Build(dir, goBin+" build -o demo.exe demo.go", nil); err != nil {
		t.Skipf("windows demo build nahi hua: %v", err)
	}
	exe := filepath.Join(dir, "demo.exe")
	info, err := Inspect(exe)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Is64 || info.Machine == "" || len(info.Sections) == 0 {
		t.Fatalf("PE info adhoora: %+v", info)
	}
	if info.Compiler != "Go" {
		t.Fatalf("compiler Go hona chahiye, mila %q", info.Compiler)
	}
	if s, err := Strings(exe, 50); err != nil || !strings.Contains(s, "strings") {
		t.Fatalf("strings fail: %v %s", err, s)
	}
	if d, err := HexDisasm(exe, 32); err != nil || !strings.Contains(d, "read-only") {
		t.Fatalf("disasm fail: %v", err)
	}
	if a, err := AOBSearch(exe, "4D 5A ?? ??"); err != nil || !strings.Contains(a, "0x000000") {
		t.Fatalf("AOB MZ nahi mila: %v %s", err, a)
	}
	if _, err := AOBSearch(exe, "ZZ"); err == nil {
		t.Fatal("ghalat AOB par error aana chahiye")
	}
	_ = runtime.GOOS
}

func TestStormCheckpointUndoRecycle(t *testing.T) {
	dir := t.TempDir()
	app, err := OpenAt(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dir, "apni.txt")
	_ = os.WriteFile(f, []byte("pehla"), 0o644)
	if _, err := app.Checkpoint(f); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(f, []byte("badla hua"), 0o644)
	if _, err := app.Undo(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if string(b) != "pehla" {
		t.Fatalf("undo wapas nahi laya: %s", b)
	}
	if _, err := app.Recycle(f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); err == nil {
		t.Fatal("recycle ke baad file wahan nahi honi chahiye")
	}
	if _, err := app.Undo(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); err != nil {
		t.Fatal("recycle undo se file wapas aani chahiye")
	}
}

func TestBuildTestVaultPackReport(t *testing.T) {
	dir := t.TempDir()
	app, err := OpenAt(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	// Build + error parse
	if _, err := app.Build(dir, "go version", nil); err != nil {
		// go PATH me na ho to toolchain wala
		goBin := filepath.Join(os.Getenv("HOME"), "workspace", "toolchain", "go", "bin", "go")
		if _, err2 := app.Build(dir, goBin+" version", nil); err2 != nil {
			t.Fatalf("build runner fail: %v / %v", err, err2)
		}
	}
	errs := ParseBuildErrors("main.go:12:3: error: kuch ghalat\nC:\\proj\\app.cpp(45): error C2065")
	if len(errs) < 2 {
		t.Fatalf("error parse kam: %v", errs)
	}
	// Test deck: apni script/exe ki jagah go version ko test command ki tarah
	// (RunTest path mangta hai, is liye demo source par nahi, /bin/true jaisi cheez)
	trueBin := "/bin/true"
	if _, err := os.Stat(trueBin); err == nil {
		res, err := app.RunTest(trueBin, "", 0, nil)
		if err != nil || !strings.Contains(res, "PASS") {
			t.Fatalf("test deck PASS hona chahiye: %v %s", err, res)
		}
	}
	// Vault export/import
	app.WS.TargetPath = "C:\\apni\\app.exe"
	_ = app.Save()
	stx, err := app.ExportSTX()
	if err != nil {
		t.Fatal(err)
	}
	stxPath := strings.TrimPrefix(stx, "Vault export ho gaya: ")
	app.WS.TargetPath = "badla"
	if _, err := app.ImportSTX(stxPath); err != nil {
		t.Fatal(err)
	}
	if app.WS.TargetPath != "C:\\apni\\app.exe" {
		t.Fatalf("import se workspace wapas nahi aaya: %q", app.WS.TargetPath)
	}
	// Packs: dummy ok, kharab pack crash nahi
	bad := filepath.Join(app.DataDir, "packs", "kharab")
	_ = os.MkdirAll(bad, 0o755)
	_ = os.WriteFile(filepath.Join(bad, "pack.json"), []byte("{kharab"), 0o644)
	packs, summary := app.ScanPacks()
	okCount := 0
	for _, p := range packs {
		if p.OK {
			okCount++
		}
	}
	if okCount < 1 || !strings.Contains(summary, "Dummy") {
		t.Fatalf("dummy pack ok hona chahiye: %s", summary)
	}
	if !strings.Contains(app.DummyPackAction(), "Dummy Pack panel") {
		t.Fatal("dummy pack action fail")
	}
	// Handoff + report + diag + guide/role
	if h, err := app.Handoff(); err != nil || !strings.Contains(h, "Handoff pack") {
		t.Fatalf("handoff fail: %v", err)
	}
	if r, err := app.Report(""); err != nil || !strings.Contains(r, "Report tayyar") {
		t.Fatalf("report fail: %v", err)
	}
	if d, err := app.SelfDiag(); err != nil || !strings.Contains(d, "SELF-DIAG") {
		t.Fatalf("selfdiag fail: %v", err)
	}
	if !strings.Contains(FieldGuide(), "GLOSSARY") || !strings.Contains(RoleBrief("test"), "[YOU]") {
		t.Fatal("field guide / role split adhoora")
	}
	if !strings.Contains(Advisor(), "ADVISOR") {
		t.Fatal("advisor adhoora")
	}
	// Diff
	before, _ := SnapshotHashes(dir)
	_ = os.WriteFile(filepath.Join(dir, "nayi.txt"), []byte("x"), 0o644)
	after, _ := SnapshotHashes(dir)
	if !strings.Contains(DiffHashes(before, after), "nayi") {
		t.Fatal("diff nayi file nahi dikha raha")
	}
}
