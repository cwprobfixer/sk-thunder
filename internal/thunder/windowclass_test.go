package thunder

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Har createWindow("SK...") class registerClass me lazmi ho,
// warna button click par khamoshi se window nahi khulti.
func TestWindowClassesRegistered(t *testing.T) {
	b, err := os.ReadFile("../../cmd/skthunder/main_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	created := regexp.MustCompile(`createWindow\("([A-Za-z0-9_]+)"`).FindAllStringSubmatch(src, -1)
	if len(created) == 0 {
		t.Fatal("koi createWindow class nahi mili")
	}
	for _, m := range created {
		if !strings.Contains(src, `registerClass("`+m[1]+`")`) {
			t.Fatalf("window class %s register nahi hai", m[1])
		}
	}
	// Scope guard: hook/patch/inject wala code kabhi wapas na aaye.
	for _, banned := range []string{"MinHook", "proxy DLL", "TLS injector", "WriteProcessMemory", "CreateRemoteThread", "VirtualAllocEx"} {
		if strings.Contains(src, banned) {
			t.Fatalf("scope se bahar cheez UI me hai: %s", banned)
		}
	}
}
