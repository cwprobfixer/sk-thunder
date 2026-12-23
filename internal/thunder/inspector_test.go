package thunder

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectorDeepOwnDemo(t *testing.T) {
	dir := t.TempDir()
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
	var lastPct int
	info, err := app.InspectWithProgress(exe, func(pct int, msg string) { lastPct = pct })
	if err != nil {
		t.Fatal(err)
	}
	if lastPct != 100 {
		t.Fatalf("progress 100 hona chahiye, mila %d", lastPct)
	}
	if info.EntrySection == "" || info.SizeOfImage == 0 || info.SignatureState == "" {
		t.Fatalf("deep fields adhoore: %+v", info)
	}
	for _, s := range info.Sections {
		if !strings.Contains(s.EntropyBar, "[") {
			t.Fatalf("entropy bar nahi: %+v", s)
		}
	}
	if len(info.RiskBreakdown) == 0 || info.RiskScore <= 0 {
		t.Fatalf("risk breakdown khaali: %+v", info.RiskBreakdown)
	}
	txt := info.String()
	for _, want := range []string{"Sections (entropy bar", "Risk score:", "breakdown", "Signature:", "Imports:"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("inspector text me %q nahi:\n%s", want, txt)
		}
	}
	// Strings filter
	all, _ := StringsFiltered(exe, 50, "Thunder")
	if !strings.Contains(strings.ToLower(all), "thunder") {
		t.Fatalf("strings filter fail: %s", all)
	}
	none, _ := StringsFiltered(exe, 50, "zzz-ye-nahi-hona-chahiye-zzz")
	if !strings.HasPrefix(none, "0 strings") {
		t.Fatalf("filter khaali hona chahiye: %s", none)
	}
	if !strings.Contains(InspectorGuide(), "Risk score breakdown") {
		t.Fatal("guide adhoora")
	}
	groups := SidebarGroups()
	if len(groups) != 4 || groups[0].Group != "Analysis" || groups[3].Group != "Keep" {
		t.Fatalf("sidebar groups ghalat: %+v", groups)
	}
	if !strings.Contains(app.StatusLine(), "Undo Depth") || !strings.Contains(app.StatusLine(), "Scope:") {
		t.Fatal("status line adhoori")
	}
}

func TestUpdateManifestChecksum(t *testing.T) {
	dir := t.TempDir()
	setup := filepath.Join(dir, "SK-Thunder-v9.9-Setup.exe")
	_ = os.WriteFile(setup, []byte("fake setup bytes"), 0o644)
	sum := sha256.Sum256([]byte("fake setup bytes"))
	m := UpdateManifest{App: "SK Thunder", Version: "9.9", Setup: filepath.Base(setup),
		SHA256: hex.EncodeToString(sum[:]), Notes: "test"}
	b, _ := json.Marshal(m)
	mp := filepath.Join(dir, "update-manifest.json")
	_ = os.WriteFile(mp, b, 0o644)
	out, err := CheckUpdateManifest(mp)
	if err != nil || !strings.Contains(out, "SHA256 verify") || !strings.Contains(out, "Confirm") {
		t.Fatalf("update check fail: %v %s", err, out)
	}
	m.SHA256 = strings.Repeat("0", 64)
	b, _ = json.Marshal(m)
	_ = os.WriteFile(mp, b, 0o644)
	if _, err := CheckUpdateManifest(mp); err == nil || !strings.Contains(err.Error(), "CHECKSUM MISMATCH") {
		t.Fatalf("ghalat checksum rukna chahiye: %v", err)
	}
}
