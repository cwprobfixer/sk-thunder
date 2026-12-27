package thunder

import (
	"fmt"
	"strings"
)

// P1 UI shell (v1.2): sirf hardcoded dummy data hai. Is phase me koi PE
// parsing nahi hoti; layout dono binding images jaisa rakha gaya hai taake
// baad wali parsing isi shell ke andar baithe, redesign na ho.

type DummySection struct {
	Name            string
	VirtualSize     string
	RawSize         string
	Entropy         float64
	Characteristics string
	Offset          string
}

type DummyString struct {
	Address string
	Value   string
	Type    string
	Length  int
}

type DummyRisk struct {
	Label  string
	Points int
}

var DummySections = []DummySection{
	{".text", "3.91 MB", "3.92 MB", 6.42, "CODE | EXECUTE | READ", "0x00000400"},
	{".rdata", "1.18 MB", "1.19 MB", 5.12, "INITIALIZED DATA | READ", "0x003F0400"},
	{".data", "214 KB", "216 KB", 3.87, "INITIALIZED DATA | READ | WRITE", "0x00520400"},
}

var DummyStrings = []DummyString{
	{"0x004A1F20", "runtime.main", "ASCII", 12},
	{"0x004A1F40", `C:\Users\SK\Projects\sample-app\main.go`, "ASCII", 38},
	{"0x004B03A8", "Go build ID: p7Xk9q2mN8cV4bR1sT6w", "ASCII", 32},
	{"0x004B0C10", "windows/amd64", "ASCII", 13},
	{"0x004B1E70", ".text .rdata .data", "ASCII", 18},
	{"0x004C2A88", "failed to allocate memory", "ASCII", 25},
}

// Breakdown ka jod total ke barabar rakha hai: 1+2+3+0+2+10 = 18.
var DummyRiskBreakdown = []DummyRisk{
	{"Packed / Obfuscated", 1},
	{"Suspicious Imports", 2},
	{"Entropy Anomaly", 3},
	{"TLS Callbacks", 5},
	{"Write + Execute", 2},
	{"Unsigned Binary", 10},
}

func RiskTotal(items []DummyRisk) int {
	total := 0
	for _, item := range items {
		total += item.Points
	}
	return total
}

// RiskColor score se rang deta hai: 0-30 green, 31-60 amber, 61+ red.
func RiskColor(score int) string {
	switch {
	case score <= 30:
		return "green"
	case score <= 60:
		return "amber"
	default:
		return "red"
	}
}

func RiskLabel(score int) string {
	switch RiskColor(score) {
	case "green":
		return "Low risk"
	case "amber":
		return "Medium risk"
	default:
		return "High risk"
	}
}

// EntropyBarText har section row ki bar hai, 0-8 scale par.
func EntropyBarText(entropy float64) string {
	filled := int(entropy / 8 * 18)
	if filled < 0 {
		filled = 0
	}
	if filled > 18 {
		filled = 18
	}
	return strings.Repeat("\u2588", filled) + strings.Repeat("\u2591", 18-filled)
}

// StringToAOB dummy string ko AOB pattern me badalta hai (pehle 8 bytes).
func StringToAOB(value string) string {
	b := []byte(value)
	if len(b) > 8 {
		b = b[:8]
	}
	parts := make([]string, len(b))
	for i, c := range b {
		parts[i] = fmt.Sprintf("%02X", c)
	}
	return strings.Join(parts, " ")
}

// PaneGuide har pane ke "?" drawer ka asli Urdu text hai:
// pane kya dikhata hai, kaise parhna hai, kab shak karna hai.
func PaneGuide(pane string) string {
	guides := map[string]string{
		"Inspector":    "Ye pane kya dikhata hai?\nTumhari apni PE file ki maloomat, sections, imports, strings aur risk score.\n\nKaise parhna hai?\nPehle file naam aur size, phir sections me virtual aur raw size alag alag. Entropy bar lambi ho to data zyada daba hua lagta hai. Risk total neeche wali tafseel ke jod ke barabar hota hai.\n\nKab shak karna hai?\nSection naam ajeeb ho, entropy bohat zyada ho, write+execute ek saath ho, ya file unsigned ho to ruk kar wajah dekho.",
		"Disasm":       "Shortcuts: G jump, Ctrl+F search, F3 next, Shift+F3 prev, Esc band, arrows navigate.\nDisasm kya hai? Bytes ko instruction me parhna. Byte kya hai? File ka sab se chhota hissa. Offset kya hai? File ke shuru se faasla. AOB kya hai? Bytes ka pattern dhoondna. Kyun kaam aata hai? Apni file samajhne ke liye.\n\nYe pane kya dikhata hai?\nChune hue section ke offset se bytes ki grid: offset, hex bytes aur ascii.\n\nKaise parhna hai?\nHar line ek record hai: pehle offset, darmiyan 16 hex bytes, aakhir me ascii. Inspector me section row par click karne se ye usi offset par khulta hai.\n\nKab shak karna hai?\nOffset achanak bohat door jaye ya bytes bilkul be-maani lagain to wo jagah dobara jaancho.",
		"Strings":      "Ye pane kya dikhata hai?\nFile me milne walay text, un ka address, type aur length.\n\nKaise parhna hai?\nRow chuno, Copy karo ya Send to AOB bhejo. Filter me lafz likh kar list chhoti karo.\n\nKab shak karna hai?\nPath, link ya command tumhare project se mail na khaye to wajah maloom karo.",
		"Build Runner": "Ye pane kya dikhata hai?\nProject build ka khulasa aur output.\n\nKaise parhna hai?\nEk primary button se shuru karo, neeche log me har step dekho.\n\nKab shak karna hai?\nError ki line ya file naam samajh na aaye to pehle wahi jagah kholo.",
		"Test Deck":    "Ye pane kya dikhata hai?\nApni build ke test, waqt aur result.\n\nKaise parhna hai?\nPass aur fail alag dekho, phir waqt aur exit code milao.\n\nKab shak karna hai?\nResult har baar badle ya waqt achanak barh jaye to wajah dhoondo.",
		"Report":       "Ye pane kya dikhata hai?\nJaanch, build aur test report ka khulasa.\n\nKaise parhna hai?\nPehle majmooi result, phir tafseel aur checksum dekho.\n\nKab shak karna hai?\nReport ka waqt ya file naam mojooda kaam se mail na khaye to nayi report banao.",
		"Vault":        "Ye pane kya dikhata hai?\nSave shuda kaam, autosave aur export ka haal.\n\nKaise parhna hai?\nAakhri save waqt aur file size dekh kar aage barho.\n\nKab shak karna hai?\nSave waqt purana ho to band karne se pehle khud save karo.",
		"Handoff":      "Ye pane kya dikhata hai?\nAgay ke marhalay ke liye handoff files ki list.\n\nKaise parhna hai?\nHar file ka naam aur maqsad parh kar copy tayyar karo.\n\nKab shak karna hai?\nKoi file ghayab ho ya checksum mail na khaye to handoff rok do.",
		"Packs":        "Ye pane kya dikhata hai?\nDeclarative packs ki list. Koi native library load nahi hoti.\n\nKaise parhna hai?\nNaam, version aur ijazat dekho. Kharab pack chhup jata hai, app band nahi hoti.\n\nKab shak karna hai?\nPack ka source maloom na ho to istemaal na karo.",
		"Settings":     "Ye pane kya dikhata hai?\nApp settings aur feature flags.\n\nKaise parhna hai?\nEk waqt me ek setting badlo aur neeche haal dekho.\n\nKab shak karna hai?\nKoi setting samajh na aaye to use band hi rehne do.",
	}
	if guide, ok := guides[pane]; ok {
		return guide
	}
	return guides["Inspector"]
}
