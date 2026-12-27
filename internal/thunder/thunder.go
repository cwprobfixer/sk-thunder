// Package thunder — SK Thunder by Sajid Khan v1.3 core.
//
// Scope line (sab se ahem): ye workbench sirf Sajid ki APNI binaries aur
// projects parhne, build karne, chala kar test karne aur report nikalne ke
// liye hai. Is me koi MinHook/proxy DLL/TLS injector/hook library nahi, aur
// doosre software ko patch ya inject karne ka koi function nahi. Inspector
// aur Disasm/AOB sirf file parhte hain (read-only).
package thunder

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	Version   = "1.3"
	Founder   = "Sajid Ali Khan Baloch"
	WhatsApp  = "03000241525"
	SchemaVer = 1
)

// ---------- Storm Core: state, journal, undo, checkpoint, recycle ----------

type UndoEntry struct {
	Action string    `json:"action"`
	Path   string    `json:"path"`
	Backup string    `json:"backup"`
	When   time.Time `json:"when"`
}

type Workspace struct {
	SchemaVersion int             `json:"schemaVersion"`
	TargetPath    string          `json:"targetPath"`
	ProjectDir    string          `json:"projectDir"`
	BuildCommand  string          `json:"buildCommand"`
	AOBPattern    string          `json:"aobPattern"`
	Flags         map[string]bool `json:"flags"`
	Undo          []UndoEntry     `json:"undo"`
	BuildHistory  []BuildRecord   `json:"buildHistory"`
	TestHistory   []TestRecord    `json:"testHistory"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

type BuildRecord struct {
	When    time.Time `json:"when"`
	Dir     string    `json:"dir"`
	Command string    `json:"command"`
	OK      bool      `json:"ok"`
	Errors  []string  `json:"errors"`
	Seconds float64   `json:"seconds"`
}

type TestRecord struct {
	When     time.Time `json:"when"`
	Path     string    `json:"path"`
	ExitCode int       `json:"exitCode"`
	Expected int       `json:"expected"`
	Pass     bool      `json:"pass"`
	Seconds  float64   `json:"seconds"`
	Output   string    `json:"output"`
}

type App struct {
	DataDir string
	WS      Workspace

	mu     sync.Mutex
	cancel context.CancelFunc
}

func defaultFlags() map[string]bool {
	return map[string]bool{
		"autosave": true, "packs": true, "fieldGuide": true,
		"roleSplit": true, "handoff": true, "advisor": true,
		"inspectorDeep": true, "updateCheck": true,
	}
}

// Open data folder banata hai (Documents\SK Thunder), workspace load karta
// hai, dummy pack pehli dafa likhta hai. Crash journal bhi yahin rehta hai.
func Open() (*App, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, "Documents", "SK Thunder")
	return OpenAt(dir)
}

func OpenAt(dir string) (*App, error) {
	for _, sub := range []string{"", "checkpoints", "recycle", "reports", "handoff", "packs", "logs"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	a := &App{DataDir: dir, WS: Workspace{
		SchemaVersion: SchemaVer, BuildCommand: "go build ./...",
		AOBPattern: "48 8B ?? ??", Flags: defaultFlags(),
	}}
	if b, err := os.ReadFile(filepath.Join(dir, "workspace.json")); err == nil {
		_ = json.Unmarshal(b, &a.WS)
		if a.WS.Flags == nil {
			a.WS.Flags = defaultFlags()
		}
	}
	// Dummy example pack pehli dafa (declarative, koi DLL nahi)
	dummy := filepath.Join(dir, "packs", "dummy", "pack.json")
	if _, err := os.Stat(dummy); err != nil {
		_ = os.MkdirAll(filepath.Dir(dummy), 0o755)
		_ = os.WriteFile(dummy, []byte(`{"apiVersion":1,"name":"Dummy Pack","version":"1.0.0","entry":"declarative","commands":["dummy.hello"],"panels":["Dummy Panel"],"description":"Example pack: button + panel, koi DLL/inject nahi."}`), 0o644)
	}
	a.Journal("open", "SK Thunder v"+Version+" khula")
	return a, nil
}

func (a *App) Save() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.WS.UpdatedAt = time.Now()
	b, err := json.MarshalIndent(a.WS, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.DataDir, "workspace.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.DataDir, "workspace.json"))
}

// Journal event bus ka local record hai (JSONL), har ahem kaam likha jata hai.
func (a *App) Journal(event, detail string) {
	line, _ := json.Marshal(map[string]any{
		"when": time.Now().Format(time.RFC3339), "event": event, "detail": detail,
	})
	f, err := os.OpenFile(filepath.Join(a.DataDir, "journal.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func (a *App) pushUndo(e UndoEntry) {
	a.WS.Undo = append(a.WS.Undo, e)
	if len(a.WS.Undo) > 50 { // 50-step undo cap
		a.WS.Undo = a.WS.Undo[len(a.WS.Undo)-50:]
	}
}

// Checkpoint bina snapshot waar nahi wali qasam: file ki copy + hash.
func (a *App) Checkpoint(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("pehle apni file ka path likho")
	}
	sum, err := sha256File(path)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(a.DataDir, "checkpoints",
		time.Now().Format("20060102-150405")+"-"+filepath.Base(path))
	if err := copyFile(path, dst); err != nil {
		return "", err
	}
	a.pushUndo(UndoEntry{Action: "checkpoint", Path: path, Backup: dst, When: time.Now()})
	a.Journal("checkpoint", path+" -> "+dst)
	_ = a.Save()
	return fmt.Sprintf("Checkpoint ban gaya: %s\nSHA256: %s", dst, sum), nil
}

// Recycle file delete nahi karta, recycle folder me bhejta hai (undo mumkin).
func (a *App) Recycle(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("pehle file ka path likho")
	}
	dst := filepath.Join(a.DataDir, "recycle",
		time.Now().Format("20060102-150405")+"-"+filepath.Base(path))
	if err := copyFile(path, dst); err != nil {
		return "", err
	}
	if err := os.Remove(path); err != nil {
		return "", err
	}
	a.pushUndo(UndoEntry{Action: "recycle", Path: path, Backup: dst, When: time.Now()})
	a.Journal("recycle", path+" -> "+dst)
	_ = a.Save()
	return "Recycle me bhej diya (delete nahi): " + dst, nil
}

// Undo aakhri checkpoint/recycle wapas lata hai.
func (a *App) Undo() (string, error) {
	if len(a.WS.Undo) == 0 {
		return "", fmt.Errorf("undo ke liye kuch nahi hai")
	}
	e := a.WS.Undo[len(a.WS.Undo)-1]
	if err := copyFile(e.Backup, e.Path); err != nil {
		return "", err
	}
	a.WS.Undo = a.WS.Undo[:len(a.WS.Undo)-1]
	a.Journal("undo", e.Action+" "+e.Path)
	_ = a.Save()
	return fmt.Sprintf("Undo ho gaya: %s wapas %s par", e.Action, e.Path), nil
}

// ---------- Inspector: PE parsing (sirf file parhna) ----------

type Section struct {
	Name        string  `json:"name"`
	VirtualAddr uint32  `json:"virtualAddress"`
	Chars       uint32  `json:"characteristics"`
	EntropyBar  string  `json:"entropyBar"`
	VirtualSz   uint32  `json:"virtualSize"`
	RawSz       uint32  `json:"rawSize"`
	RawPtr      uint32  `json:"rawPtr"`
	Entropy     float64 `json:"entropy"`
	Executable  bool    `json:"executable"`
	Writable    bool    `json:"writable"`
}

type PEInfo struct {
	Path            string              `json:"path"`
	Size            int64               `json:"size"`
	SHA256          string              `json:"sha256"`
	Machine         string              `json:"machine"`
	Is64            bool                `json:"is64"`
	IsDLL           bool                `json:"isDLL"`
	Timestamp       string              `json:"timestamp"`
	EntryRVA        uint32              `json:"entryRVA"`
	ImageBase       uint64              `json:"imageBase"`
	Subsystem       uint16              `json:"subsystem"`
	DLLChar         uint16              `json:"dllCharacteristics"`
	Sections        []Section           `json:"sections"`
	Imports         map[string][]string `json:"imports"`
	HasTLS          bool                `json:"hasTLS"`
	HasCLR          bool                `json:"hasCLR"`
	HasDebug        bool                `json:"hasDebug"`
	Compiler        string              `json:"compiler"`
	Characteristics uint16              `json:"characteristics"`
	SizeOfImage     uint32              `json:"sizeOfImage"`
	SizeOfHeaders   uint32              `json:"sizeOfHeaders"`
	CheckSum        uint32              `json:"checkSum"`
	NumDirs         uint32              `json:"numberOfRvaAndSizes"`
	EntrySection    string              `json:"entrySection"`
	TLSCallbacks    []string            `json:"tlsCallbacks"`
	SignatureState  string              `json:"signatureState"`
	CertSize        uint32              `json:"certificateSize"`
	OverlaySize     int64               `json:"overlaySize"`
	Packer          string              `json:"packer"`
	Suspicious      []string            `json:"suspiciousImports"`
	RiskScore       int                 `json:"riskScore"`
	RiskReasons     []string            `json:"riskReasons"`
	RiskBreakdown   []RiskItem          `json:"riskBreakdown"`
	Strings         []FoundString       `json:"strings,omitempty"`
	StringsTotal    int                 `json:"stringsTotal"`
	Data            []byte              `json:"-"`
}

type RiskItem struct {
	Category string `json:"category"`
	Points   int    `json:"points"`
	Detail   string `json:"detail"`
}

func entropy(b []byte) float64 {
	if len(b) == 0 {
		return 0
	}
	var freq [256]int
	for _, c := range b {
		freq[c]++
	}
	e := 0.0
	for _, n := range freq {
		if n == 0 {
			continue
		}
		p := float64(n) / float64(len(b))
		e -= p * math.Log2(p)
	}
	return e
}

func cstr(b []byte, off int) string {
	if off < 0 || off >= len(b) {
		return ""
	}
	end := off
	for end < len(b) && b[end] != 0 {
		end++
	}
	return string(b[off:end])
}

// Inspect apni PE file (exe/dll) ko sirf parh kar report deta hai.
func Inspect(path string) (*PEInfo, error) {
	data, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		return nil, err
	}
	return parsePEFile(strings.TrimSpace(path), data)
}

// parsePE sirf bytes parhta hai — koi process attach nahi, file badli nahi jati.
func parsePE(path string, data []byte) (*PEInfo, error) {
	if len(data) < 0x40 || data[0] != 'M' || data[1] != 'Z' {
		return nil, fmt.Errorf("ye PE file nahi lagti (MZ header nahi mila): %s", path)
	}
	peOff := int(binary.LittleEndian.Uint32(data[0x3c:]))
	if peOff+24 > len(data) || string(data[peOff:peOff+4]) != "PE\x00\x00" {
		return nil, fmt.Errorf("PE signature nahi mila: %s", path)
	}
	coff := peOff + 4
	machine := binary.LittleEndian.Uint16(data[coff:])
	nSec := int(binary.LittleEndian.Uint16(data[coff+2:]))
	ts := binary.LittleEndian.Uint32(data[coff+4:])
	optSz := int(binary.LittleEndian.Uint16(data[coff+16:]))
	charact := binary.LittleEndian.Uint16(data[coff+18:])
	opt := coff + 20
	if opt+optSz > len(data) || optSz < 96 {
		return nil, fmt.Errorf("optional header adhoora hai")
	}
	magic := binary.LittleEndian.Uint16(data[opt:])
	is64 := magic == 0x20b
	info := &PEInfo{
		Path: path, Size: int64(len(data)), Is64: is64,
		IsDLL:     charact&0x2000 != 0,
		EntryRVA:  binary.LittleEndian.Uint32(data[opt+16:]),
		Imports:   map[string][]string{},
		Timestamp: time.Unix(int64(ts), 0).UTC().Format("2006-01-02 15:04 UTC"),
	}
	info.Characteristics = charact
	if opt+96 <= len(data) {
		info.SizeOfImage = binary.LittleEndian.Uint32(data[opt+56:])
		info.SizeOfHeaders = binary.LittleEndian.Uint32(data[opt+60:])
		info.CheckSum = binary.LittleEndian.Uint32(data[opt+64:])
	}
	switch machine {
	case 0x8664:
		info.Machine = "x64 (AMD64)"
	case 0x14c:
		info.Machine = "x86 (I386)"
	case 0xaa64:
		info.Machine = "ARM64"
	default:
		info.Machine = fmt.Sprintf("0x%04X", machine)
	}
	dirBase := opt + 96
	if is64 {
		info.ImageBase = binary.LittleEndian.Uint64(data[opt+24:])
		info.Subsystem = binary.LittleEndian.Uint16(data[opt+68:])
		info.DLLChar = binary.LittleEndian.Uint16(data[opt+70:])
		dirBase = opt + 112
	} else {
		info.ImageBase = uint64(binary.LittleEndian.Uint32(data[opt+28:]))
		info.Subsystem = binary.LittleEndian.Uint16(data[opt+68:])
		info.DLLChar = binary.LittleEndian.Uint16(data[opt+70:])
	}
	if dirBase-4 >= opt && dirBase <= len(data) {
		info.NumDirs = binary.LittleEndian.Uint32(data[dirBase-4:])
	}
	dir := func(i int) (uint32, uint32) {
		off := dirBase + i*8
		if off+8 > opt+optSz {
			return 0, 0
		}
		return binary.LittleEndian.Uint32(data[off:]), binary.LittleEndian.Uint32(data[off+4:])
	}
	secOff := opt + optSz
	type secRaw struct {
		Section
		va uint32
	}
	var secs []secRaw
	hdrCursor := int(info.SizeOfHeaders)
	if hdrCursor <= 0 || hdrCursor > len(data) {
		hdrCursor = 0x400
	}
	for i := 0; i < nSec; i++ {
		off := secOff + i*40
		if off+40 > len(data) {
			break
		}
		name := strings.TrimRight(string(data[off:off+8]), "\x00")
		vsz := binary.LittleEndian.Uint32(data[off+8:])
		va := binary.LittleEndian.Uint32(data[off+12:])
		rawSz := binary.LittleEndian.Uint32(data[off+16:])
		rawPtr := binary.LittleEndian.Uint32(data[off+20:])
		chars := binary.LittleEndian.Uint32(data[off+36:])
		if rawSz == 0 || rawPtr == 0 {
			sz := int(vsz)
			if sz > len(data)-hdrCursor {
				sz = len(data) - hdrCursor
			}
			if sz < 0 {
				sz = 0
			}
			rawPtr = uint32(hdrCursor)
			rawSz = uint32(sz)
		}
		if int(rawPtr)+int(rawSz) > hdrCursor {
			hdrCursor = int(rawPtr) + int(rawSz)
		}
		s := Section{Name: name, VirtualAddr: va, Chars: chars, VirtualSz: vsz, RawSz: rawSz, RawPtr: rawPtr,
			Executable: chars&0x20000000 != 0, Writable: chars&0x80000000 != 0}
		if int(rawPtr)+int(rawSz) <= len(data) && rawSz > 0 {
			s.Entropy = entropy(data[rawPtr : rawPtr+rawSz])
		}
		s.EntropyBar = entropyBar(s.Entropy)
		secs = append(secs, secRaw{s, va})
		info.Sections = append(info.Sections, s)
	}
	rvaToOff := func(rva uint32) int {
		for _, s := range secs {
			sz := s.VirtualSz
			if s.RawSz > sz {
				sz = s.RawSz
			}
			if rva >= s.va && rva < s.va+sz {
				return int(s.RawPtr + (rva - s.va))
			}
		}
		if int(rva) < len(data) {
			return int(rva)
		}
		return -1
	}
	// Imports (sirf naam parhna)
	if impRVA, _ := dir(1); impRVA != 0 {
		off := rvaToOff(impRVA)
		for off >= 0 && off+20 <= len(data) {
			oft := binary.LittleEndian.Uint32(data[off:])
			nameRVA := binary.LittleEndian.Uint32(data[off+12:])
			ft := binary.LittleEndian.Uint32(data[off+16:])
			if oft == 0 && nameRVA == 0 && ft == 0 {
				break
			}
			dll := cstr(data, rvaToOff(nameRVA))
			thunkRVA := oft
			if thunkRVA == 0 {
				thunkRVA = ft
			}
			toff := rvaToOff(thunkRVA)
			var fns []string
			for toff >= 0 && toff+4 <= len(data) && len(fns) < 300 {
				var val uint64
				if is64 {
					if toff+8 > len(data) {
						break
					}
					val = binary.LittleEndian.Uint64(data[toff:])
					toff += 8
				} else {
					val = uint64(binary.LittleEndian.Uint32(data[toff:]))
					toff += 4
				}
				if val == 0 {
					break
				}
				ordFlag := uint64(1) << 63
				if !is64 {
					ordFlag = 1 << 31
				}
				if val&ordFlag != 0 {
					fns = append(fns, fmt.Sprintf("ord%d", val&0xffff))
				} else {
					fns = append(fns, cstr(data, rvaToOff(uint32(val))+2))
				}
			}
			if dll != "" {
				info.Imports[dll] = fns
			}
			off += 20
		}
	}
	if rva, _ := dir(9); rva != 0 {
		info.HasTLS = true
	}
	if rva, _ := dir(14); rva != 0 {
		info.HasCLR = true
	}
	if rva, _ := dir(6); rva != 0 {
		info.HasDebug = true
	}
	// TLS callbacks list (sirf address parhna, chalana nahi)
	if rva, _ := dir(9); rva != 0 {
		off := rvaToOff(rva)
		cbField := 24
		ptrSz := 8
		if !is64 {
			cbField, ptrSz = 12, 4
		}
		if off >= 0 && off+cbField+ptrSz <= len(data) {
			var cbVA uint64
			if is64 {
				cbVA = binary.LittleEndian.Uint64(data[off+cbField:])
			} else {
				cbVA = uint64(binary.LittleEndian.Uint32(data[off+cbField:]))
			}
			if cbVA >= info.ImageBase {
				coff2 := rvaToOff(uint32(cbVA - info.ImageBase))
				for i := 0; i < 64 && coff2 >= 0 && coff2+ptrSz <= len(data); i++ {
					var v uint64
					if is64 {
						v = binary.LittleEndian.Uint64(data[coff2:])
					} else {
						v = uint64(binary.LittleEndian.Uint32(data[coff2:]))
					}
					if v == 0 {
						break
					}
					info.TLSCallbacks = append(info.TLSCallbacks, fmt.Sprintf("0x%X", v))
					coff2 += ptrSz
				}
			}
		}
	}
	// Signature state: certificate table (dir 4) file offset hota hai, RVA nahi.
	if certOff, certSz := dir(4); certOff != 0 && certSz != 0 {
		info.CertSize = certSz
		info.SignatureState = fmt.Sprintf("Signed (certificate table %d bytes, offset 0x%X) — chain verify Windows par hoga", certSz, certOff)
	} else {
		info.SignatureState = "Unsigned (certificate table nahi) — SmartScreen aa sakta hai"
	}
	// Overlay: sections ke baad bacha hua data (certificate nikaal kar)
	var lastEnd int64
	for _, s := range info.Sections {
		if end := int64(s.RawPtr) + int64(s.RawSz); end > lastEnd {
			lastEnd = end
		}
		if info.EntryRVA >= s.VirtualAddr && info.EntryRVA < s.VirtualAddr+maxU32(s.VirtualSz, s.RawSz) {
			info.EntrySection = s.Name
		}
	}
	if int64(len(data)) > lastEnd {
		info.OverlaySize = int64(len(data)) - lastEnd - int64(info.CertSize)
		if info.OverlaySize < 0 {
			info.OverlaySize = 0
		}
	}
	info.Packer = detectPacker(data, info)
	info.Suspicious = suspiciousImports(info)
	info.Compiler = detectCompiler(data, info)
	info.SHA256, _ = sha256File(path)
	// Risk breakdown: apni binary ki sehat ka andaza, koi patch mashwara nahi.
	score := 0
	addRisk := func(cat string, pts int, detail string) {
		score += pts
		info.RiskBreakdown = append(info.RiskBreakdown, RiskItem{cat, pts, detail})
		info.RiskReasons = append(info.RiskReasons, detail)
	}
	for _, s := range info.Sections {
		if s.Entropy > 7.2 {
			addRisk("Entropy spike", 20, s.Name+" entropy zyada ("+fmt.Sprintf("%.2f", s.Entropy)+") — packed/compressed ho sakta hai")
		}
		if s.Executable && s.Writable {
			addRisk("Section permission", 25, s.Name+" executable+writable hai (RWX)")
		}
	}
	if info.Packer != "" {
		addRisk("Packer", 20, "Packer signature: "+info.Packer)
	}
	if len(info.Suspicious) > 0 {
		// Ek aggregate row, function ke naam label/detail dono me.
		addRisk(fmt.Sprintf("Suspicious imports (%d): %s", len(info.Suspicious), strings.Join(info.Suspicious, ", ")), 5*len(info.Suspicious),
			strings.Join(info.Suspicious, ", "))
	}
	if info.CertSize == 0 {
		addRisk("Signature", 10, "Unsigned hai — SmartScreen/AV sawal kar sakta hai")
	}
	if info.OverlaySize > 65536 {
		addRisk("Overlay", 10, fmt.Sprintf("Sections ke baad %d bytes overlay data hai", info.OverlaySize))
	}
	if len(info.TLSCallbacks) > 0 {
		addRisk("TLS callbacks", 5, fmt.Sprintf("%d TLS callback(s) entry se pehle chalte hain", len(info.TLSCallbacks)))
	}
	if info.DLLChar&0x0040 == 0 {
		addRisk("Mitigation", 10, "ASLR (DYNAMIC_BASE) off hai")
	}
	if info.DLLChar&0x0100 == 0 {
		addRisk("Mitigation", 10, "NX (NX_COMPAT) off hai")
	}
	if !info.HasDebug {
		addRisk("Symbols", 5, "Debug/PDB directory nahi — symbols nahi milenge")
	}
	// Cap 100, breakdown ka jod total ke barabar (ADR 0002).
	info.RiskBreakdown, score = CapRiskBreakdown(info.RiskBreakdown, 100)
	info.RiskScore = score
	if len(info.RiskReasons) == 0 {
		info.RiskReasons = append(info.RiskReasons, "Koi khaas risk nahi mila")
	}
	return info, nil
}

func detectCompiler(data []byte, info *PEInfo) string {
	switch {
	case info.HasCLR:
		return ".NET (CLR)"
	case bytes.Contains(data, []byte("Go buildinf:")) && bytes.Contains(data, []byte("runtime.goexit")):
		return "Go"
	case bytes.Contains(data, []byte("Embarcadero")) || bytes.Contains(data, []byte("Borland")) ||
		bytes.Contains(data, []byte("Delphi")) || bytes.Contains(data, []byte("System.pas")):
		return "Delphi / Embarcadero"
	case bytes.Contains(data, []byte("RSDS")) && bytes.Contains(data, []byte(".pdb")):
		return "MSVC (Visual Studio)"
	case bytes.Contains(data, []byte("GCC:")) || bytes.Contains(data, []byte("mingw")):
		return "GCC / MinGW"
	case bytes.Contains(data, []byte("rustc")):
		return "Rust"
	case bytes.Contains(data, []byte("qtmetad")) || bytes.Contains(data, []byte("QWidget")):
		return "C++ / Qt"
	}
	return "Maloom nahi (signature nahi mila)"
}

func (i *PEInfo) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "File: %s\nSize: %d bytes  SHA256: %s\nMachine: %s  64-bit: %v  DLL: %v\n",
		i.Path, i.Size, i.SHA256, i.Machine, i.Is64, i.IsDLL)
	fmt.Fprintf(&b, "Entry RVA: 0x%X  ImageBase: 0x%X  Subsystem: %d  Timestamp: %s\n",
		i.EntryRVA, i.ImageBase, i.Subsystem, i.Timestamp)
	fmt.Fprintf(&b, "Compiler: %s  Packer: %s  Entry section: %s\n", i.Compiler, orDash(i.Packer), orDash(i.EntrySection))
	fmt.Fprintf(&b, "SizeOfImage: 0x%X  Headers: 0x%X  CheckSum: 0x%X  Characteristics: 0x%04X  DLLChar: 0x%04X\n", i.SizeOfImage, i.SizeOfHeaders, i.CheckSum, i.Characteristics, i.DLLChar)
	fmt.Fprintf(&b, "Signature: %s\nOverlay: %d bytes  TLS: %v callbacks=%v  CLR/.NET: %v  Debug/PDB: %v\n", i.SignatureState, i.OverlaySize, i.HasTLS, i.TLSCallbacks, i.HasCLR, i.HasDebug)
	b.WriteString("Sections (entropy bar 0-8):\n")
	for _, s := range i.Sections {
		fl := "-"
		if s.Executable || s.Writable {
			fl = ""
			if s.Executable {
				fl += "E"
			}
			if s.Writable {
				fl += "W"
			}
		}
		entTxt := fmt.Sprintf("%.2f", s.Entropy)
		barTxt := s.EntropyBar
		if s.RawSz == 0 {
			entTxt = "n/a"
			barTxt = "[----------------]"
		}
		fmt.Fprintf(&b, "  %-10s VA=0x%-6X raw=%-8d entropy=%-4s %s %s\n", s.Name, s.VirtualAddr, s.RawSz, entTxt, barTxt, fl)
	}
	b.WriteString("Imports:\n")
	dlls := make([]string, 0, len(i.Imports))
	for d := range i.Imports {
		dlls = append(dlls, d)
	}
	sort.Strings(dlls)
	for _, d := range dlls {
		fns := i.Imports[d]
		shown := fns
		if len(shown) > 12 {
			shown = shown[:12]
		}
		fmt.Fprintf(&b, "  %s (%d): %s\n", d, len(fns), strings.Join(shown, ", "))
	}
	if len(i.Suspicious) > 0 {
		b.WriteString("Suspicious imports (sirf ishara, saboot nahi):\n")
		for _, si := range i.Suspicious {
			b.WriteString("  ! " + si + "\n")
		}
	}
	fmt.Fprintf(&b, "Risk score: %d/100 — breakdown:\n", i.RiskScore)
	for _, r := range i.RiskBreakdown {
		fmt.Fprintf(&b, "  [%s +%d] %s\n", r.Category, r.Points, r.Detail)
	}
	if len(i.RiskBreakdown) == 0 {
		b.WriteString("  Koi khaas risk nahi mila\n")
	}
	return b.String()
}

func Strings(path string, limit int) (string, error) {
	return StringsFiltered(path, limit, "")
}

// StringsFiltered ASCII + UTF-16 strings nikaalta hai, filter lafz ho to sirf wahi (read-only).
func StringsFiltered(path string, limit int, filter string) (string, error) {
	data, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 200
	}
	collect := limit
	if strings.TrimSpace(filter) != "" {
		collect = limit * 25 // filter baad me lagta hai, is liye zyada jama karo
		if collect > 10000 {
			collect = 10000
		}
	}
	var out []string
	start := -1
	for i := 0; i <= len(data); i++ {
		ok := i < len(data) && data[i] >= 32 && data[i] < 127
		if ok && start < 0 {
			start = i
		}
		if !ok && start >= 0 {
			if i-start >= 5 {
				out = append(out, fmt.Sprintf("0x%06X  %s", start, string(data[start:i])))
			}
			start = -1
		}
		if len(out) >= collect {
			break
		}
	}
	// UTF-16LE
	if len(out) < collect {
		var run []uint16
		runStart := 0
		for i := 0; i+1 < len(data) && len(out) < collect; i += 2 {
			c := binary.LittleEndian.Uint16(data[i:])
			if c >= 32 && c < 127 {
				if len(run) == 0 {
					runStart = i
				}
				run = append(run, c)
			} else {
				if len(run) >= 5 {
					out = append(out, fmt.Sprintf("0x%06X  [UTF16] %s", runStart, string(utf16.Decode(run))))
				}
				run = nil
			}
		}
	}
	if f := strings.ToLower(strings.TrimSpace(filter)); f != "" {
		var kept []string
		for _, line := range out {
			if strings.Contains(strings.ToLower(line), f) {
				kept = append(kept, line)
			}
		}
		out = kept
	}
	return fmt.Sprintf("%d strings (limit %d, filter %q):\n%s", len(out), limit, filter, strings.Join(out, "\n")), nil
}

// ---------- Disasm / AOB (read-only) ----------

var mnemonics = map[byte]string{
	0x55: "push rbp", 0x53: "push rbx", 0x56: "push rsi", 0x57: "push rdi",
	0x48: "REX.W prefix", 0x49: "REX.WB prefix", 0x4c: "REX.WR prefix",
	0xe8: "call rel32", 0xe9: "jmp rel32", 0xeb: "jmp rel8",
	0xc3: "ret", 0xc2: "ret imm16", 0xcc: "int3", 0x90: "nop",
	0x8b: "mov r, [mem]", 0x89: "mov [mem], r", 0x83: "alu imm8",
	0x81: "alu imm32", 0xff: "call/jmp indirect", 0x74: "je rel8",
	0x75: "jne rel8", 0x0f: "two-byte opcode", 0xb8: "mov eax, imm32",
	0x33: "xor", 0x85: "test", 0x39: "cmp", 0x3b: "cmp",
}

// HexDisasm entry point se hex + bunyaadi mnemonic view deta hai.
// Sach: ye Capstone jaisa full disassembler nahi, read-only jhalak hai.
func HexDisasm(path string, count int) (string, error) {
	info, err := Inspect(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if count <= 0 {
		count = 64
	}
	// Entry RVA ko file offset me badlo (sections se)
	off := int(info.EntryRVA)
	for _, s := range info.Sections {
		_ = s
	}
	// sections ke VA dobara parhna asaan: .text raw ptr se shuru karo agar entry na mile
	if off >= len(data) {
		off = 0
		for _, s := range info.Sections {
			if s.Executable {
				off = int(s.RawPtr)
				break
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Entry RVA 0x%X, file offset 0x%X se %d bytes (read-only):\n", info.EntryRVA, off, count)
	for i := 0; i < count && off+i < len(data); i += 16 {
		end := off + i + 16
		if end > len(data) {
			end = len(data)
		}
		chunk := data[off+i : end]
		var hexs []string
		for _, c := range chunk {
			hexs = append(hexs, fmt.Sprintf("%02X", c))
		}
		mn := mnemonics[chunk[0]]
		if mn == "" {
			mn = "?"
		}
		fmt.Fprintf(&b, "0x%06X  %-47s  %s\n", off+i, strings.Join(hexs, " "), mn)
	}
	b.WriteString("Note: full disassembly ke liye Capstone pack baad me; ye bunyaadi read-only view hai.")
	return b.String(), nil
}

// AOBSearch wildcard pattern dhoondta hai, masalan "48 8B ?? ?? 90".
func AOBSearch(path, pattern string) (string, error) {
	data, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	parts := strings.Fields(strings.TrimSpace(pattern))
	if len(parts) == 0 {
		return "", fmt.Errorf("AOB pattern likho, masalan: 48 8B ?? ??")
	}
	type pb struct {
		val  byte
		wild bool
	}
	var pat []pb
	for _, p := range parts {
		if p == "??" || p == "?" {
			pat = append(pat, pb{wild: true})
			continue
		}
		v, err := strconv.ParseUint(p, 16, 8)
		if err != nil {
			return "", fmt.Errorf("pattern ka hissa samajh nahi aaya: %q (hex ya ?? likho)", p)
		}
		pat = append(pat, pb{val: byte(v)})
	}
	var hits []string
	for i := 0; i+len(pat) <= len(data) && len(hits) < 100; i++ {
		ok := true
		for j, p := range pat {
			if !p.wild && data[i+j] != p.val {
				ok = false
				break
			}
		}
		if ok {
			hits = append(hits, fmt.Sprintf("0x%06X", i))
		}
	}
	return fmt.Sprintf("AOB %q: %d jagah mili: %s", pattern, len(hits), strings.Join(hits, ", ")), nil
}
