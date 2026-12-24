package thunder

import (
	"fmt"
	"strings"

	"golang.org/x/arch/x86/x86asm"
)

const (
	RowBytes = 16
	PageSize = 4096
)

// Inst ek instruction hai. Cont = row boundary cross karti hai.
type Inst struct {
	Offset  int
	Bytes   []byte
	Text    string
	Invalid bool
	Cont    bool
}

// Row ek fixed 16-byte line hai.
type Row struct {
	Offset int
	Bytes  []byte
	ASCII  string
	Insts  []Inst
}

func decodeOne(data []byte, off int) Inst {
	if off < 0 || off >= len(data) {
		return Inst{Offset: off, Invalid: true}
	}
	inst, err := x86asm.Decode(data[off:], 64)
	if err != nil || inst.Len == 0 {
		return Inst{Offset: off, Bytes: data[off : off+1], Text: fmt.Sprintf("db 0x%02X", data[off]), Invalid: true}
	}
	n := inst.Len
	if off+n > len(data) {
		n = len(data) - off
	}
	return Inst{Offset: off, Bytes: data[off : off+n], Text: x86asm.IntelSyntax(inst, uint64(off), nil)}
}

// DecodeRows fixed 16-byte rows deta hai. start row boundary pe snap hota hai.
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

// FormatRow ek row ko fixed-width text line me deta hai.
func FormatRow(r Row) string {
	var hex strings.Builder
	for j := 0; j < RowBytes; j++ {
		if j < len(r.Bytes) {
			fmt.Fprintf(&hex, "%02X ", r.Bytes[j])
		} else {
			hex.WriteString("   ")
		}
	}
	var inst strings.Builder
	for _, in := range r.Insts {
		inst.WriteString(in.Text)
		inst.WriteString("; ")
	}
	return fmt.Sprintf("0x%08X | %s| %-16s | %s", r.Offset, hex.String(), r.ASCII, strings.TrimSuffix(inst.String(), "; "))
}

// Xrefs call, jmp aur jcc dono dekhta hai.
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

func PageCount(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + PageSize - 1) / PageSize
}

// DecodeLine ek offset pe ek line, purane callers ke liye.
func DecodeLine(data []byte, offset int) string {
	if offset < 0 || offset >= len(data) {
		return ""
	}
	return decodeOne(data, offset).Text
}

// DecodePreview row-based preview, purane callers ke liye.
func DecodePreview(data []byte, offset, n int) string {
	rows := DecodeRows(data, offset, (n+RowBytes-1)/RowBytes)
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, FormatRow(r))
	}
	return strings.Join(lines, "\r\n")
}