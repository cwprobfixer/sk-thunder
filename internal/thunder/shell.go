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
	{"TLS Callbacks", 0},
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
	return strings.Repeat("█", filled) + strings.Repeat("░", 18-filled)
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
		"Inspector":    "یہ خانہ کیا دکھاتا ہے؟\nیہ آپ کی اپنی PE فائل کی بنیادی معلومات، سیکشنز، امپورٹس، سٹرنگز اور رسک اسکور دکھاتا ہے۔ اس مرحلے میں ڈیٹا فرضی ہے، اصل فائل نہیں پڑھی جاتی۔\n\nکیسے پڑھنا ہے؟\nپہلے فائل کا نام اور سائز دیکھیں، پھر سیکشنز میں ورچوئل اور را سائز الگ الگ دیکھیں۔ اینٹروپی بار جتنی لمبی ہو، ڈیٹا اتنا زیادہ دبا ہوا یا بے ترتیب لگتا ہے۔ رسک کا مجموعہ نیچے دی گئی تفصیل کے جمع کے برابر ہوتا ہے۔\n\nکب شک کرنا ہے؟\nاگر سیکشن کا نام عجیب ہو، اینٹروپی بہت زیادہ ہو، لکھنے اور چلانے کی اجازت ایک ساتھ ہو، یا فائل پر دستخط نہ ہوں تو رک کر وجہ دیکھیں۔",
		"Disasm":       "یہ خانہ کیا دکھاتا ہے؟\nیہ منتخب سیکشن کے آفسیٹ سے فرضی ہدایات دکھاتا ہے تاکہ جگہ اور ترتیب سمجھ آئے۔\n\nکیسے پڑھنا ہے؟\nبائیں طرف ایڈریس، درمیان میں بائٹس اور دائیں طرف ہدایت پڑھیں۔ سیکشن پر کلک کرنے سے یہ خانہ اسی آفسیٹ پر کھلتا ہے۔\n\nکب شک کرنا ہے؟\nاگر ایڈریس اچانک بہت دور جائے یا ہدایات بے معنی لگیں تو اصل مرحلے میں وہ جگہ دوبارہ جانچیں۔",
		"Strings":      "یہ خانہ کیا دکھاتا ہے؟\nیہ فائل میں ملنے والے فرضی متن، ان کا ایڈریس، قسم اور لمبائی دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nقطار منتخب کریں، پھر کاپی کریں یا اے او بی تلاش کے لیے بھیجیں۔ فلٹر میں لفظ لکھ کر فہرست چھوٹی کریں۔\n\nکب شک کرنا ہے؟\nاگر راستے، لنک یا کمانڈ آپ کے منصوبے سے میل نہ کھائیں تو ان کی وجہ معلوم کریں۔",
		"Build Runner": "یہ خانہ کیا دکھاتا ہے؟\nیہ منصوبے کی تعمیر کا فرضی خلاصہ اور آؤٹ پٹ دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nایک بنیادی بٹن سے آغاز کریں اور نیچے لاگ میں ہر مرحلہ دیکھیں۔\n\nکب شک کرنا ہے؟\nاگر خرابی کی قطار یا فائل کا نام سمجھ نہ آئے تو پہلے وہی جگہ کھول کر دیکھیں۔",
		"Test Deck":    "یہ خانہ کیا دکھاتا ہے؟\nیہ آپ کی اپنی تعمیر کے فرضی ٹیسٹ، وقت اور نتیجہ دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nپاس اور فیل الگ الگ دیکھیں، پھر وقت اور اخراجی کوڈ ملائیں۔\n\nکب شک کرنا ہے؟\nاگر نتیجہ ہر بار بدلے یا وقت اچانک بڑھ جائے تو وجہ تلاش کریں۔",
		"Report":       "یہ خانہ کیا دکھاتا ہے؟\nیہ جانچ، تعمیر اور ٹیسٹ کی فرضی رپورٹ کا خلاصہ دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nپہلے مجموعی نتیجہ، پھر تفصیل اور چیک سم دیکھیں۔\n\nکب شک کرنا ہے؟\nاگر رپورٹ کا وقت یا فائل کا نام موجودہ کام سے میل نہ کھائے تو نئی رپورٹ بنائیں۔",
		"Vault":        "یہ خانہ کیا دکھاتا ہے؟\nیہ محفوظ شدہ کام، خودکار محفوظ اور برآمد کا فرضی حال دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nآخری محفوظ وقت اور فائل کا سائز دیکھ کر آگے بڑھیں۔\n\nکب شک کرنا ہے؟\nاگر محفوظ وقت پرانا ہو تو کام بند کرنے سے پہلے خود محفوظ کریں۔",
		"Handoff":      "یہ خانہ کیا دکھاتا ہے؟\nیہ اگلے مرحلے کے لیے فرضی حوالگی فائلوں کی فہرست دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nہر فائل کا نام اور مقصد پڑھ کر نقل تیار کریں۔\n\nکب شک کرنا ہے؟\nاگر کوئی فائل غائب ہو یا چیک سم میل نہ کھائے تو حوالگی روک دیں۔",
		"Packs":        "یہ خانہ کیا دکھاتا ہے؟\nیہ اعلانیہ پیکوں کی فرضی فہرست دکھاتا ہے۔ کوئی مقامی لائبریری لوڈ نہیں ہوتی۔\n\nکیسے پڑھنا ہے؟\nنام، ورژن اور اجازت دیکھیں۔ خراب پیک چھپ جاتا ہے، ایپ بند نہیں ہوتی۔\n\nکب شک کرنا ہے؟\nاگر پیک کا ماخذ معلوم نہ ہو تو اسے استعمال نہ کریں۔",
		"Settings":     "یہ خانہ کیا دکھاتا ہے؟\nیہ ایپ کی ترتیبات اور فیچر جھنڈے دکھاتا ہے۔\n\nکیسے پڑھنا ہے؟\nایک وقت میں ایک ترتیب بدلیں اور نیچے حال دیکھیں۔\n\nکب شک کرنا ہے؟\nاگر کوئی ترتیب سمجھ نہ آئے تو اسے بند ہی رہنے دیں۔",
	}
	if guide, ok := guides[pane]; ok {
		return guide
	}
	return guides["Inspector"]
}
