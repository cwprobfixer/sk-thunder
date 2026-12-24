package thunder

import "fmt"

// DecodeLine ek instruction ka bunyaadi decode hai, file bytes par.
func DecodeLine(data []byte, offset int) string {
	if offset < 0 || offset >= len(data) {
		return ""
	}
	b := data[offset]
	name := map[byte]string{0x90: "nop", 0xC3: "ret", 0x55: "push rbp", 0x48: "mov (rex.w)", 0xE8: "call", 0xE9: "jmp", 0x74: "je", 0x75: "jne", 0xCC: "int3", 0xFF: "call/jmp indirect"}[b]
	if name == "" {
		name = fmt.Sprintf("db 0x%02X", b)
	}
	end := offset + 8
	if end > len(data) {
		end = len(data)
	}
	raw := ""
	for _, x := range data[offset:end] {
		raw += fmt.Sprintf("%02X ", x)
	}
	return fmt.Sprintf("0x%08X  %-24s %s", offset, raw, name)
}

// Xrefs file bytes scan se jmp/call target offset par.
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

// PageCount 4096 bytes per page.
func PageCount(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + 4095) / 4096
}
