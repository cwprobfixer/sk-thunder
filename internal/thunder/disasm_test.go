package thunder

import "testing"

func TestDisasm(t *testing.T) {
	if DecodeLine([]byte{0x90}, 0) == "" || DecodeLine([]byte{0xC3}, 0) == "" {
		t.Fatal("decode")
	}
	data := []byte{0xE8, 0x00, 0x00, 0x00, 0x00, 0x90}
	if len(Xrefs(data, 5)) != 1 {
		t.Fatal("xref")
	}
	if PageCount(4096) != 1 || PageCount(4097) != 2 {
		t.Fatal("page")
	}
}
