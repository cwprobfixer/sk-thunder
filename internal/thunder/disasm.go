package thunder

import (
	"fmt"
	"strings"

	"golang.org/x/arch/x86/x86asm"
)

// DecodeLine asli x86 decode hai, file bytes par, koi process nahi.
func DecodeLine(data []byte, offset int) string {
	if offset < 0 || offset >= len(data) {
		return ""
	}
	inst, err := x86asm.Decode(data[offset:], 64)
	if err != nil || inst.Len == 0 {
		return fmt.Sprintf("0x%08X  %02X                       db 0x%02X", offset, data[offset], data[offset])
	}
	raw, ascii := "", ""
	for _, x := range data[offset : offset+inst.Len] {
		raw += fmt.Sprintf("%02X ", x)
		if x >= 32 && x < 127 {
			ascii += string(x)
		} else {
			ascii += "."
		}
	}
	return fmt.Sprintf("0x%08X | %-24s | %-16s | %s", offset, strings.TrimSpace(raw), ascii, x86asm.IntelSyntax(inst, uint64(offset), nil))
}

func Xrefs(data []byte, target int) []int {
	var out []int
	for i := 0; i+5 <= len(data); i++ {
		if data[i] == 0xE8 || data[i] == 0xE9 {
			rel := int(int32(uint32(data[i+1]) | uint32(data[i+2])<<8 | uint32(data[i+3])<<16 | uint32(data[i+4])<<24))
			if i+5+rel == target {
				out = append(out, i)
			}
		}
	}
	return out
}

func PageCount(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + 4095) / 4096
}

// DecodePreview instruction length se chalta hai.
func DecodePreview(data []byte, offset, n int) string {
	var lines []string
	end := offset + n
	if end > len(data) {
		end = len(data)
	}
	for off := offset; off < end; {
		lines = append(lines, DecodeLine(data, off))
		inst, err := x86asm.Decode(data[off:], 64)
		if err != nil || inst.Len == 0 {
			off++
		} else {
			off += inst.Len
		}
	}
	return strings.Join(lines, "\r\n")
}
