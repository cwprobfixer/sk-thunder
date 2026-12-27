package thunder

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/arch/x86/x86asm"
)

const (
	RowBytes = 16
	PageSize = 4096
)

type Inst struct {
	Offset  int
	Bytes   []byte
	Mnem    string
	Ops     string
	Invalid bool
	Cont    bool
}

type Row struct {
	Offset int
	Bytes  []byte
	ASCII  string
	Hit    bool
	Insts  []Inst
}

// Clip text ko n rune pe kaat deta hai.
func Clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

func decodeOne(data []byte, off int) Inst {
	if off < 0 || off >= len(data) {
		return Inst{Offset: off, Invalid: true, Mnem: "db", Ops: "??"}
	}
	inst, err := x86asm.Decode(data[off:], 64)
	if err != nil || inst.Len == 0 {
		return Inst{Offset: off, Bytes: data[off : off+1], Mnem: "db",
			Ops: fmt.Sprintf("0x%02X", data[off]), Invalid: true}
	}
	n := inst.Len
	if off+n > len(data) {
		n = len(data) - off
	}
	text := x86asm.IntelSyntax(inst, uint64(off), nil)
	mnem, ops := text, ""
	if i := strings.IndexByte(text, ' '); i >= 0 {
		mnem, ops = text[:i], strings.TrimSpace(text[i+1:])
	}
	return Inst{Offset: off, Bytes: data[off : off+n], Mnem: mnem, Ops: ops}
}

func DecodeRows(data []byte, start, rows int) []Row {
	if start < 0 {
		start = 0
	}
	start -= start % RowBytes
	if start > len(data) {
		start = len(data)
	}
	out := make([]Row, 0, rows)
	for i := 0; i < rows; i++ {
		rowStart := start + i*RowBytes
		if rowStart >= len(data) {
			break
		}
		end := rowStart + RowBytes
		if end > len(data) {
			end = len(data)
		}
		b := data[rowStart:end]
		ascii := make([]byte, len(b))
		for j, c := range b {
			if c >= 32 && c < 127 {
				ascii[j] = c
			} else {
				ascii[j] = '.'
			}
		}
		r := Row{Offset: rowStart, Bytes: b, ASCII: string(ascii)}
		for off := rowStart; off < end; {
			in := decodeOne(data, off)
			if off+len(in.Bytes) > end {
				in.Cont = true
			}
			r.Insts = append(r.Insts, in)
			step := len(in.Bytes)
			if step == 0 {
				step = 1
			}
			off += step
		}
		out = append(out, r)
	}
	return out
}

func FormatRow(r Row) string {
	var hex strings.Builder
	for j := 0; j < RowBytes; j++ {
		if j < len(r.Bytes) {
			fmt.Fprintf(&hex, "%02X ", r.Bytes[j])
		} else {
			hex.WriteString("   ")
		}
	}
	ascii := r.ASCII
	if len(ascii) < RowBytes {
		ascii += strings.Repeat(" ", RowBytes-len(ascii))
	}
	first := ""
	var rest []string
	if len(r.Insts) > 0 {
		first = strings.TrimSpace(r.Insts[0].Mnem + " " + r.Insts[0].Ops)
		for _, in := range r.Insts[1:] {
			rest = append(rest, strings.TrimSpace(in.Mnem+" "+in.Ops))
		}
	}
	mark := "   "
	if r.Hit {
		mark = ">  "
	}
	return fmt.Sprintf("%s%4d  0x%08X  %s| %s | %-15s %s", mark, r.Offset/RowBytes+1, r.Offset, hex.String(), ascii, Clip(first, 18), Clip(strings.Join(rest, "; "), 18))
}

func Xrefs(data []byte, target int) []int {
	var out []int
	for i := 0; i < len(data); i++ {
		start := i
		op := data[i]
		var relLen int
		if op == 0xE8 || op == 0xE9 {
			relLen = 4
		} else if op == 0xEB || (op >= 0x70 && op <= 0x7F) {
			relLen = 1
		} else if op == 0x0F && i+1 < len(data) && data[i+1] >= 0x80 && data[i+1] <= 0x8F {
			i++
			relLen = 4
		} else {
			continue
		}
		p := i + 1
		if p+relLen > len(data) {
			continue
		}
		var rel int
		if relLen == 1 {
			rel = int(int8(data[p]))
		} else {
			rel = int(int32(uint32(data[p]) | uint32(data[p+1])<<8 | uint32(data[p+2])<<16 | uint32(data[p+3])<<24))
		}
		if p+relLen+rel == target {
			out = append(out, start)
		}
	}
	return out
}

// AOBHits pattern ke hits deta hai, 5000 cap.
func AOBHits(data []byte, pattern string) ([]int, error) {
	parts := strings.Fields(strings.TrimSpace(pattern))
	if len(parts) == 0 {
		return nil, fmt.Errorf("AOB pattern likho, masalan: 48 8B ?? ??")
	}
	type pb struct {
		val  byte
		wild bool
	}
	pat := make([]pb, 0, len(parts))
	for _, p := range parts {
		if p == "??" || p == "?" {
			pat = append(pat, pb{wild: true})
			continue
		}
		p = strings.TrimPrefix(strings.TrimPrefix(p, "0x"), "0X")
		v, err := strconv.ParseUint(p, 16, 8)
		if err != nil {
			return nil, fmt.Errorf("byte %d pe ghalat token: %s", len(pat)+1, p)
		}
		pat = append(pat, pb{val: byte(v)})
	}
	var hits []int
	for i := 0; i+len(pat) <= len(data); i++ {
		ok := true
		for j, p := range pat {
			if !p.wild && data[i+j] != p.val {
				ok = false
				break
			}
		}
		if ok {
			hits = append(hits, i)
			if len(hits) >= 500 {
				break
			}
		}
	}
	return hits, nil
}

func PageCount(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + PageSize - 1) / PageSize
}

func DecodeLine(data []byte, offset int) string {
	if offset < 0 || offset >= len(data) {
		return ""
	}
	in := decodeOne(data, offset)
	return strings.TrimSpace(in.Mnem + " " + in.Ops)
}

func DecodePreview(data []byte, offset, n int) string {
	rows := DecodeRows(data, offset, (n+RowBytes-1)/RowBytes)
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, FormatRow(r))
	}
	return strings.Join(lines, "\r\n")
}
