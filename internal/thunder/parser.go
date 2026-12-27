package thunder

// P2 parsing (feature flag -parse, default off): Inspector asli file parhta
// hai, sirf file parsing, koi process attach nahi. Parser pure Go hai,
// stdlib debug/pe se validation hoti hai, koi cgo/naya dep nahi. Truncated
// ya bogus PE par panic nahi hota: error wapas aata hai, app zinda rehti hai.

import (
	"bytes"
	"context"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf16"
)

// ParseFlagName naya behavior isi flag ke peeche hai, default off. Off ho to
// P1 ka dummy data hi chalta hai (AGENTS.md rule 7).
const ParseFlagName = "-parse"

// ParseEnabled args me -parse hai ya nahi.
func ParseEnabled(args []string) bool {
	for _, a := range args {
		if a == ParseFlagName || a == "--parse" {
			return true
		}
	}
	return false
}

// FoundString ek string row hai: address, value, type, length.
type FoundString struct {
	Offset int    `json:"offset"`
	Value  string `json:"value"`
	Type   string `json:"type"`
	Length int    `json:"length"`
}

// SectionFlagsText characteristics ko parhne layak flags me badalta hai.
func SectionFlagsText(chars uint32) string {
	var flags []string
	if chars&0x00000020 != 0 {
		flags = append(flags, "CODE")
	}
	if chars&0x00000040 != 0 {
		flags = append(flags, "INITIALIZED DATA")
	}
	if chars&0x00000080 != 0 {
		flags = append(flags, "UNINITIALIZED DATA")
	}
	if chars&0x20000000 != 0 {
		flags = append(flags, "EXECUTE")
	}
	if chars&0x40000000 != 0 {
		flags = append(flags, "READ")
	}
	if chars&0x80000000 != 0 {
		flags = append(flags, "WRITE")
	}
	if len(flags) == 0 {
		return fmt.Sprintf("0x%08X", chars)
	}
	return strings.Join(flags, " | ")
}

// ExtractStrings ASCII + UTF-16LE strings nikaalta hai (read-only).
func ExtractStrings(data []byte, limit int) []FoundString {
	if limit <= 0 {
		limit = 500
	}
	var out []FoundString
	start := -1
	for i := 0; i <= len(data) && len(out) < limit; i++ {
		ok := i < len(data) && data[i] >= 32 && data[i] < 127
		if ok && start < 0 {
			start = i
		}
		if !ok && start >= 0 {
			if i-start >= 5 {
				v := string(data[start:i])
				out = append(out, FoundString{start, v, "ASCII", len(v)})
			}
			start = -1
		}
	}
	for i := 0; i+1 < len(data) && len(out) < limit; {
		var run []uint16
		runStart := i
		j := i
		for j+1 < len(data) {
			c := binary.LittleEndian.Uint16(data[j:])
			if c < 32 || c >= 127 {
				break
			}
			run = append(run, c)
			j += 2
		}
		if len(run) >= 5 {
			v := string(utf16.Decode(run))
			out = append(out, FoundString{runStart, v, "UTF-16", len(v)})
			i = j + 2
		} else {
			i += 2
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Offset < out[b].Offset })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// FilterStrings filter lafz se strings chhoti karta hai (case-insensitive).
func FilterStrings(in []FoundString, filter string) []FoundString {
	f := strings.ToLower(strings.TrimSpace(filter))
	if f == "" {
		return in
	}
	var out []FoundString
	for _, s := range in {
		if strings.Contains(strings.ToLower(s.Value), f) {
			out = append(out, s)
		}
	}
	return out
}

// BytePreview offset se hex preview deta hai (Disasm P3 hai, abhi itna kaafi).
func BytePreview(data []byte, offset, n int) string {
	if offset < 0 || offset >= len(data) {
		return "offset file se bahar hai"
	}
	end := offset + n
	if end > len(data) {
		end = len(data)
	}
	var lines []string
	for i := offset; i < end; i += 16 {
		j := i + 16
		if j > end {
			j = end
		}
		var hex []string
		var ascii []byte
		for _, c := range data[i:j] {
			hex = append(hex, fmt.Sprintf("%02X", c))
			if c >= 32 && c < 127 {
				ascii = append(ascii, c)
			} else {
				ascii = append(ascii, '.')
			}
		}
		lines = append(lines, fmt.Sprintf("0x%08X  |  %-47s  |  %s", i, strings.Join(hex, " "), string(ascii)))
	}
	return strings.Join(lines, "\r\n")
}

// parsePEFile debug/pe se validate karke parsePE chalata hai. Panic recover
// hota hai taake bogus file par app zinda rahe, error panel dikhe.
func parsePEFile(path string, data []byte) (info *PEInfo, err error) {
	defer func() {
		if r := recover(); r != nil {
			info, err = nil, fmt.Errorf("PE parse nahi hua (file kharab/truncated lagti hai): %v", r)
		}
	}()
	f, perr := pe.NewFile(bytes.NewReader(data))
	if perr != nil {
		return nil, fmt.Errorf("PE parse nahi hua (file kharab/truncated lagti hai): %w", perr)
	}
	defer f.Close()
	info, err = parsePE(path, data)
	if err != nil {
		return nil, err
	}
	// debug/pe ke sections se cross-check: ginti milni chahiye.
	if len(f.Sections) != len(info.Sections) && len(f.Sections) > 0 {
		// Header truncated ho to debug/pe zyada sakht hai; apni list rakho.
		info.RiskReasons = append(info.RiskReasons,
			fmt.Sprintf("Sections header me %d, parse me %d — file truncated ho sakti hai", len(f.Sections), len(info.Sections)))
	}
	info.Strings = ExtractStrings(data, 500)
	info.StringsTotal = CountStrings(data)
	info.Data = data
	return info, nil
}

// ParseFileBytes tests aur UI worker dono ke liye ek hi rasta hai.
func ParseFileBytes(path string, data []byte) (*PEInfo, error) {
	return parsePEFile(path, data)
}

// InspectAsync bara file worker goroutine par chunk me parhta hai. Progress
// channel asal bytes se aata hai. Cancel karne par goroutine khatm ho jati
// hai, leak nahi hota (test me assert hai). UI thread block nahi hoti.
type InspectResult struct {
	Info *PEInfo
	Err  error
}

func InspectAsync(ctx context.Context, path string) (<-chan int, <-chan InspectResult) {
	progress := make(chan int, 16)
	done := make(chan InspectResult, 1)
	go func() {
		defer close(progress)
		defer close(done)
		data, err := readFileChunked(ctx, path, func(pct int) {
			select {
			case progress <- pct:
			default: // UI slow ho to progress drop, worker na ruke
			}
		})
		if err != nil {
			done <- InspectResult{Err: err}
			return
		}
		info, err := parsePEFile(path, data)
		done <- InspectResult{Info: info, Err: err}
	}()
	return progress, done
}

func readFileChunked(ctx context.Context, path string, progress func(int)) ([]byte, error) {
	f, err := os.Open(strings.TrimSpace(path))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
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
				progress(int(read * 100 / st.Size()))
			}
		}
		if rerr != nil {
			if rerr.Error() == "EOF" {
				break
			}
			break
		}
	}
	if progress != nil {
		progress(100)
	}
	return buf.Bytes(), nil
}

// CapRiskBreakdown breakdown ko cap 100 par lata hai aur jod total ke
// barabar rakhta hai: points proportionally scale hote hain, rounding ka
// farq sab se bare item me adjust hota hai. ADR 0002 dekho.
func CapRiskBreakdown(items []RiskItem, cap int) ([]RiskItem, int) {
	total := 0
	for _, it := range items {
		total += it.Points
	}
	if total <= cap {
		return items, total
	}
	out := make([]RiskItem, len(items))
	sum := 0
	biggest := 0
	for i, it := range items {
		pts := it.Points * cap / total
		out[i] = RiskItem{Category: it.Category, Points: pts, Detail: it.Detail}
		sum += pts
		if pts > out[biggest].Points {
			biggest = i
		}
	}
	out[biggest].Points += cap - sum
	return out, cap
}

// RiskBreakdownTotal breakdown ka jod hai (test sum == total assert karta hai).
func RiskBreakdownTotal(items []RiskItem) int {
	total := 0
	for _, it := range items {
		total += it.Points
	}
	return total
}

// CountStrings poora count deta hai, capped list ki length nahi.
func CountStrings(data []byte) int {
	total := 0
	start := -1
	for i := 0; i <= len(data); i++ {
		ok := i < len(data) && data[i] >= 32 && data[i] < 127
		if ok && start < 0 {
			start = i
		}
		if !ok && start >= 0 {
			if i-start >= 5 {
				total++
			}
			start = -1
		}
	}
	for i := 0; i+1 < len(data); {
		run := 0
		j := i
		for j+1 < len(data) {
			c := binary.LittleEndian.Uint16(data[j:])
			if c < 32 || c >= 127 {
				break
			}
			run++
			j += 2
		}
		if run >= 5 {
			total++
			i = j + 2
		} else {
			i += 2
		}
	}
	return total
}
