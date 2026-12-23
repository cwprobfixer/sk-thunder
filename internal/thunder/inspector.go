package thunder

// P1 Inspector gehraai (v1.1): sab file parsing, koi process attach nahi.
// Bara file worker thread par chunk me parha jata hai, progress asal bytes se
// aata hai (fake nahi), Cancel context se rukta hai, UI freeze nahi hoti.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func maxU32(a, b uint32) uint32 {
	if a > b {
		return a
	}
	return b
}
func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// entropyBar 0-8 entropy ko 16 khano wali bar me dikhata hai.
func entropyBar(e float64) string {
	filled := int(e / 8 * 16)
	if filled > 16 {
		filled = 16
	}
	if filled < 0 {
		filled = 0
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", 16-filled) + "]"
}

var packerSigns = []struct{ name, sign string }{
	{"UPX", "UPX!"}, {"UPX", "UPX0"}, {"MPRESS", ".MPRESS"}, {"ASPack", ".aspack"},
	{"PECompact", "PECompact"}, {"Themida/WinLicense", "Themida"}, {"VMProtect", ".vmp"},
	{"Enigma", ".enigma"}, {"Petite", ".petite"}, {"FSG", "FSG!"},
}

func detectPacker(data []byte, info *PEInfo) string {
	for _, s := range info.Sections {
		for _, p := range packerSigns {
			if strings.Contains(s.Name, strings.TrimPrefix(p.sign, ".")) && len(p.sign) <= 8 {
				return p.name + " (section " + s.Name + ")"
			}
		}
	}
	for _, p := range packerSigns {
		if bytes.Contains(data, []byte(p.sign)) {
			return p.name
		}
	}
	return ""
}

// suspiciousImports sirf ishara hai ke apni binary me ye function kyun hai,
// ye saboot nahi ke kuch ghalat hai. Koi patch/hook mashwara nahi diya jata.
var suspiciousWhy = map[string]string{
	"VirtualProtect": "memory permission badalta hai", "VirtualAlloc": "memory allocate karta hai",
	"LoadLibraryA": "DLL runtime par load karta hai", "LoadLibraryW": "DLL runtime par load karta hai",
	"GetProcAddress": "function address runtime par leta hai", "WinExec": "doosra program chalata hai",
	"ShellExecuteA": "doosra program/file kholta hai", "ShellExecuteW": "doosra program/file kholta hai",
	"CreateProcessA": "naya process banata hai", "CreateProcessW": "naya process banata hai",
	"URLDownloadToFileA": "internet se file lata hai", "URLDownloadToFileW": "internet se file lata hai",
	"IsDebuggerPresent": "debugger check karta hai", "CryptDecrypt": "data decrypt karta hai",
	"BCryptDecrypt": "data decrypt karta hai", "RegSetValueExA": "registry likhta hai",
	"RegSetValueExW": "registry likhta hai", "SetWindowsHookExA": "Windows hook lagata hai",
	"SetWindowsHookExW": "Windows hook lagata hai",
}

func suspiciousImports(info *PEInfo) []string {
	var out []string
	dlls := make([]string, 0, len(info.Imports))
	for d := range info.Imports {
		dlls = append(dlls, d)
	}
	sort.Strings(dlls)
	for _, d := range dlls {
		for _, fn := range info.Imports[d] {
			if why, ok := suspiciousWhy[fn]; ok {
				out = append(out, d+"!"+fn+" — "+why)
			}
		}
	}
	return out
}

// InspectWithProgress bara file chunk me parhta hai. progress(pct, msg) asal
// parhe gaye bytes se banta hai. CancelCurrent() se ruk jata hai.
func (a *App) InspectWithProgress(path string, progress func(int, string)) (*PEInfo, error) {
	path = strings.TrimSpace(path)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancel = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.cancel = nil
		a.mu.Unlock()
	}()
	var buf bytes.Buffer
	chunk := make([]byte, 256*1024)
	var read int64
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("inspect cancel kar diya gaya (%d/%d bytes parhe thay)", read, st.Size())
		default:
		}
		n, rerr := f.Read(chunk)
		if n > 0 {
			buf.Write(chunk[:n])
			read += int64(n)
			if progress != nil && st.Size() > 0 {
				progress(int(read*100/st.Size()), fmt.Sprintf("Parh raha hai %d/%d bytes", read, st.Size()))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return nil, rerr
		}
	}
	if progress != nil {
		progress(100, "Parse kar raha hai (headers/sections/imports/risk)")
	}
	info, err := parsePE(path, buf.Bytes())
	if err == nil {
		a.Journal("inspect", path)
	}
	return info, err
}

// InspectorGuide "?" drawer ka Roman Urdu text hai.
func InspectorGuide() string {
	return `INSPECTOR GUIDE — ye pane kya karta hai?
Ye tumhari apni exe/dll ko sirf PARHTA hai, badalta kuch nahi, chalata bhi nahi.

Kaise parhna hai:
1. Demo Target ya apni exe ka path likho, Inspect PE (primary button) dabao.
2. Sections table: .text = code, .data/.rdata = data, .rsrc = icon/images.
   Entropy bar zyada bhari (7 se oopar) ho to file packed/compressed ho sakti hai.
3. Imports DLL ke hisab se group hain — ye wo functions hain jo tumhari app
   Windows se mangti hai. Suspicious import sirf ishara hai, saboot nahi:
   apni app me wajah maloom ho to theek hai.
4. TLS callbacks entry se pehle chalne wale function hain. Apni app me aam
   tor par nahi hote; hon to wajah check karo.
5. Signature: Signed matlab certificate hai, Unsigned par SmartScreen aa
   sakta hai. Packer naam aaye to asal code chhupa hua hai.
6. Risk score breakdown ke saath aata hai — har number ki wajah likhi hai.
   Score zyada matlab file kharab nahi, matlab ye cheezein dekh lo.

Kya dekhna chahiye: compiler tumhara wala hai? Sections ke naam ajeeb to
nahi? Overlay bara to nahi? ASLR/NX on hain? Ye sab apni build ki sehat hai.`
}

// SidebarGroups layout hard-lock hai: grouped sidebar, flat list nahi.
func SidebarGroups() []struct {
	Group   string
	Modules []string
} {
	return []struct {
		Group   string
		Modules []string
	}{
		{"Analysis", []string{"Inspector", "Disasm / AOB", "Field Guide"}},
		{"Build", []string{"Build Runner", "Advisor", "Packs"}},
		{"Verify", []string{"Test Deck", "Storm Core", "Report"}},
		{"Keep", []string{"Vault", "Handoff", "Role Split"}},
	}
}

// StatusLine status bar ka text: autosave, checkpoint/undo depth, scope line.
func (a *App) StatusLine() string {
	auto := "off"
	if a.WS.Flags["autosave"] {
		auto = "har 10s"
	}
	return fmt.Sprintf("Autosave: %s · Undo depth: %d/50 · Builds: %d · Tests: %d · Scope: sirf apni binaries — koi hook/patch/inject nahi",
		auto, len(a.WS.Undo), len(a.WS.BuildHistory), len(a.WS.TestHistory))
}

// ---------- Safe auto-update check (checksum + manifest, confirm lazmi) ----------

type UpdateManifest struct {
	App     string `json:"app"`
	Version string `json:"version"`
	Setup   string `json:"setup"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

// CheckUpdateManifest manifest parh kar setup file ka checksum milata hai.
// Install KABHI khud nahi karta — pehle Sajid confirm karega, phir Setup chalega.
// src/custom aur packs ko updater kabhi nahi chhoota.
func CheckUpdateManifest(manifestPath string) (string, error) {
	b, err := os.ReadFile(strings.TrimSpace(manifestPath))
	if err != nil {
		return "", fmt.Errorf("update manifest nahi mila: %w", err)
	}
	var m UpdateManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return "", fmt.Errorf("update manifest kharab hai: %w", err)
	}
	if m.Version == "" || m.Setup == "" || m.SHA256 == "" {
		return "", fmt.Errorf("manifest adhoora hai (version/setup/sha256 lazmi)")
	}
	setupPath := m.Setup
	if !filepath.IsAbs(setupPath) {
		setupPath = filepath.Join(filepath.Dir(manifestPath), m.Setup)
	}
	sum, err := sha256File(setupPath)
	if err != nil {
		return "", fmt.Errorf("setup file nahi mili (%s): %w", setupPath, err)
	}
	if !strings.EqualFold(sum, m.SHA256) {
		return "", fmt.Errorf("CHECKSUM MISMATCH — update roka gaya. Manifest: %s, file: %s. Ye file mat chalao.", m.SHA256, sum)
	}
	if m.Version == Version {
		return fmt.Sprintf("Tum pehle se v%s par ho. Checksum theek hai, update ki zaroorat nahi.", Version), nil
	}
	return fmt.Sprintf("Update tayyar hai: v%s -> v%s\nSetup: %s\nSHA256 verify ho gaya ✔\nNotes: %s\n\nInstall khud nahi hoga. Confirm karo to Setup chalao, src/custom aur packs mehfooz rahenge.",
		Version, m.Version, setupPath, m.Notes), nil
}

// WriteUpdateManifestExample data folder me misaal manifest banata hai.
func (a *App) WriteUpdateManifestExample() (string, error) {
	dst := filepath.Join(a.DataDir, "update-manifest.json")
	m := UpdateManifest{App: "SK Thunder", Version: Version, Setup: "SK-Thunder-v" + Version + "-Setup.exe",
		SHA256: "yahan-setup-ka-sha256-likho", Notes: "Naya version aaye to version/setup/sha256 badal do"}
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		return "", err
	}
	return "Update manifest misaal ban gayi: " + dst + "\nNaye Setup ka asal SHA256 likh kar Update Check dabao. Checksum mile baghair install nahi hoga.", nil
}
