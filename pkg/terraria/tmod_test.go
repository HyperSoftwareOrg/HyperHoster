package terraria

import (
	"bytes"
	"reflect"
	"testing"
)

// buildInfo synthesises a BuildProperties "Info" byte stream (leading tags, then
// modReferences, then a trailing scalar), matching .NET BinaryWriter framing.
func buildInfo(leading [][2]string, modRefs []string) []byte {
	var b bytes.Buffer
	writeStr := func(s string) {
		n := len(s)
		for n >= 0x80 {
			b.WriteByte(byte(n) | 0x80)
			n >>= 7
		}
		b.WriteByte(byte(n))
		b.WriteString(s)
	}
	for _, t := range leading {
		writeStr(t[0])
		writeStr(t[1])
	}
	if modRefs != nil {
		writeStr("modReferences")
		for _, r := range modRefs {
			writeStr(r)
		}
		writeStr("") // list terminator
	}
	writeStr("author")
	writeStr("Someone")
	writeStr("") // end of tags
	return b.Bytes()
}

func TestParseModReferences(t *testing.T) {
	info := buildInfo(nil, []string{"CalamityMod", "SubworldLibrary@1.2.3", "Luminance"})
	got := parseModReferences(info)
	want := []string{"CalamityMod", "SubworldLibrary", "Luminance"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseModReferences = %v, want %v", got, want)
	}

	if deps := parseModReferences(buildInfo([][2]string{{"author", "x"}}, nil)); deps != nil {
		t.Fatalf("expected no deps, got %v", deps)
	}
}
