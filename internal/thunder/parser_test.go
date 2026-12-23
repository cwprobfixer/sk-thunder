package thunder

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseFixture(t *testing.T) {
	path := filepath.Join("testdata", "minimal-pe.bin")
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() >= 100*1024 {
		t.Fatalf("fixture 100 KB se chhota hona chahiye, hai %d", st.Size())
	}
	info, err := Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Is64 || info.Machine == "" || info.EntryRVA != 0x1000 {
		t.Fatalf("headers ghalat: %+v", info)
	}
	if len(info.Sections) != 1 || info.Sections[0].Name != ".text" {
		t.Fatalf("sections ghalat: %+v", info.Sections)
	}
	s := info.Sections[0]
	if s.RawSz == 0 || s.VirtualSz == 0 || SectionFlagsText(s.Chars) == "" {
		t.Fatalf("section raw/virtual/flags adhoore: %+v", s)
	}
	if !strings.Contains(SectionFlagsText(s.Chars), "EXECUTE") {
		t.Fatalf("flags me EXECUTE hona chahiye: %s", SectionFlagsText(s.Chars))
	}
	fns := info.Imports["KERNEL32.dll"]
	if len(fns) != 1 || fns[0] != "ExitProcess" {
		t.Fatalf("imports grouped ghalat: %+v", info.Imports)
	}
	if len(info.TLSCallbacks) != 1 {
		t.Fatalf("TLS callbacks: %v", info.TLSCallbacks)
	}
	if info.Compiler == "" {
		t.Fatal("compiler signature khaali")
	}
	found := FilterStrings(info.Strings, "thunder")
	if len(found) == 0 {
		t.Fatalf("strings filter fail: %+v", info.Strings)
	}
	if RiskBreakdownTotal(info.RiskBreakdown) != info.RiskScore {
		t.Fatalf("risk sum %d != total %d", RiskBreakdownTotal(info.RiskBreakdown), info.RiskScore)
	}
	if BytePreview(info.Data, int(s.RawPtr), 16) == "" {
		t.Fatal("byte preview khaali")
	}
}

func TestRiskCapSumEqualsTotal(t *testing.T) {
	items := []RiskItem{
		{"Entropy spike", 20, "a"}, {"Section permission", 25, "b"},
		{"Packer", 20, "c"}, {"Suspicious import", 5, "d"},
		{"Suspicious import", 5, "e"}, {"Signature", 10, "f"},
		{"Overlay", 10, "g"}, {"TLS callbacks", 5, "h"},
		{"Mitigation", 10, "i"}, {"Mitigation", 10, "j"},
		{"Symbols", 5, "k"}, {"Entropy spike", 20, "l"},
	}
	out, total := CapRiskBreakdown(items, 100)
	if total != 100 {
		t.Fatalf("cap total 100 hona chahiye, mila %d", total)
	}
	if RiskBreakdownTotal(out) != total {
		t.Fatalf("cap par sum %d != total %d", RiskBreakdownTotal(out), total)
	}
	small, smallTotal := CapRiskBreakdown(items[:2], 100)
	if smallTotal != 45 || RiskBreakdownTotal(small) != 45 {
		t.Fatalf("cap se neeche sum badalna nahi chahiye: %d", smallTotal)
	}
}

func TestBogusPENoPanic(t *testing.T) {
	for _, data := range [][]byte{
		[]byte("ye PE nahi hai"),
		[]byte("MZ"),
		append([]byte("MZ"), make([]byte, 200)...),
	} {
		if _, err := ParseFileBytes("bogus.bin", data); err == nil {
			t.Fatal("bogus PE par error aana chahiye, panic nahi")
		}
	}
	// Truncated asal fixture bhi panic na kare.
	data, _ := os.ReadFile(filepath.Join("testdata", "minimal-pe.bin"))
	if _, err := ParseFileBytes("truncated.bin", data[:300]); err == nil {
		t.Fatal("truncated PE par error aana chahiye")
	}
}

func TestInspectAsyncCancelNoLeak(t *testing.T) {
	// Bara file banao taake cancel beech me lage.
	dir := t.TempDir()
	big := filepath.Join(dir, "big.bin")
	f, _ := os.Create(big)
	chunk := make([]byte, 1024*1024)
	for i := 0; i < 64; i++ {
		_, _ = f.Write(chunk)
	}
	_ = f.Close()

	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	progress, done := InspectAsync(ctx, big)
	cancel()
	select {
	case res := <-done:
		if res.Err == nil {
			t.Fatal("cancel par error aana chahiye")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel ke baad worker ruka nahi")
	}
	for range progress { // channel band hona chahiye
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if runtime.NumGoroutine() > before {
		t.Fatalf("goroutine leak: pehle %d, baad %d", before, runtime.NumGoroutine())
	}
}

func TestInspectAsyncProgress(t *testing.T) {
	ctx := context.Background()
	progress, done := InspectAsync(ctx, filepath.Join("testdata", "minimal-pe.bin"))
	last := -1
	for pct := range progress {
		last = pct
	}
	res := <-done
	if res.Err != nil || res.Info == nil {
		t.Fatalf("async parse fail: %+v", res)
	}
	if last != 100 {
		t.Fatalf("progress 100 par khatm hona chahiye, mila %d", last)
	}
}

func TestParseFlagDefaultOff(t *testing.T) {
	if ParseEnabled(nil) || ParseEnabled([]string{"--version"}) {
		t.Fatal("-parse default off hona chahiye")
	}
	if !ParseEnabled([]string{"-parse"}) {
		t.Fatal("-parse on hona chahiye")
	}
}
