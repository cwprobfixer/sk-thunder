package thunder

import (
	"strings"
	"testing"
)

func TestP1ShellDummyData(t *testing.T) {
	if RiskTotal(DummyRiskBreakdown) != 23 {
		t.Fatalf("breakdown jod total ke barabar nahi: %d", RiskTotal(DummyRiskBreakdown))
	}
	for score, want := range map[int]string{0: "green", 30: "green", 31: "amber", 50: "amber", 60: "amber", 61: "red", 100: "red"} {
		if RiskColor(score) != want {
			t.Fatalf("score %d rang %s hona chahiye, mila %s", score, want, RiskColor(score))
		}
	}
	for score, want := range map[int]string{0: "Low risk", 30: "Low risk", 31: "Medium risk", 50: "Medium risk", 60: "Medium risk", 61: "High risk", 100: "High risk"} {
		if RiskLabel(score) != want {
			t.Fatalf("score %d label %s hona chahiye, mila %s", score, want, RiskLabel(score))
		}
	}
	if len(DummySections) != 3 {
		t.Fatal("dummy sections 3 hone chahiye")
	}
	for _, s := range DummySections {
		if s.RawSize == "" || s.VirtualSize == "" || s.RawSize == s.VirtualSize {
			t.Fatalf("raw/virtual alag columns nahi: %+v", s)
		}
		if EntropyBarText(s.Entropy) == "" || s.Offset == "" {
			t.Fatalf("entropy bar/offset nahi: %+v", s)
		}
	}
	if StringToAOB("runtime.main") != "72 75 6E 74 69 6D 65 2E" {
		t.Fatalf("AOB pattern ghalat: %s", StringToAOB("runtime.main"))
	}
	groups := SidebarGroups()
	want := []string{"Analysis", "Build", "Verify", "Keep"}
	if len(groups) != len(want) {
		t.Fatalf("sidebar groups: %+v", groups)
	}
	for i, g := range groups {
		if g.Group != want[i] {
			t.Fatalf("group %d %s hona chahiye, mila %s", i, want[i], g.Group)
		}
	}
	for _, pane := range []string{"Inspector", "Disasm", "Strings", "Build Runner", "Test Deck", "Report", "Vault", "Handoff", "Packs", "Settings"} {
		guide := PaneGuide(pane)
		for _, part := range []string{"Ye khana kya dikhata hai?", "Kaise parhna hai?", "Kab shak karna hai?"} {
			if !strings.Contains(guide, part) {
				t.Fatalf("%s guide me %q nahi", pane, part)
			}
		}
	}
	app, _ := OpenAt(t.TempDir())
	status := app.StatusLine()
	for _, part := range []string{"Autosave On", "Checkpoint", "Undo Depth", "Scope: Own projects only"} {
		if !strings.Contains(status, part) {
			t.Fatalf("status bar me %q nahi: %s", part, status)
		}
	}
}
