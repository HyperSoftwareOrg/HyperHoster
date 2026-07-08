package terraria

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"io"
	"os"
	"strings"
)

// TmodDependencies extracts the internal mod names a .tmod declares as hard
// dependencies (its "modReferences") — the authoritative list tModLoader itself
// uses, read straight from the file, no API key needed.
//
// A .tmod is: "TMOD" magic, a version string, a 20-byte hash, a 256-byte
// signature, a 4-byte length, then an (uncompressed) body — mod name, mod
// version, a file count, a file table {name, size, storedSize}, and each file's
// bytes (DEFLATE-compressed only when that saved space). The build metadata lives
// in the "Info" file; within it, modReferences is a tag followed by a list of
// strings terminated by an empty string. Any parse problem yields no
// dependencies rather than an error.
func TmodDependencies(tmodPath string) []string {
	info := readTmodInfo(tmodPath)
	if len(info) == 0 {
		return nil
	}
	return parseModReferences(info)
}

// readTmodInfo returns the decompressed bytes of the "Info" file inside a .tmod.
func readTmodInfo(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	r := bytes.NewReader(data)

	magic := make([]byte, 4)
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != "TMOD" {
		return nil
	}
	if _, err := readCSharpString(r); err != nil { // tModLoader version
		return nil
	}
	if _, err := r.Seek(20+256+4, io.SeekCurrent); err != nil { // hash+sig+len
		return nil
	}
	if _, err := readCSharpString(r); err != nil { // mod name
		return nil
	}
	if _, err := readCSharpString(r); err != nil { // mod version
		return nil
	}
	count, err := readInt32(r)
	if err != nil || count < 0 || count > 1_000_000 {
		return nil
	}

	type entry struct {
		name       string
		size, cLen int32
	}
	entries := make([]entry, 0, count)
	for i := int32(0); i < count; i++ {
		name, err := readCSharpString(r)
		if err != nil {
			return nil
		}
		size, err1 := readInt32(r)
		cLen, err2 := readInt32(r)
		if err1 != nil || err2 != nil {
			return nil
		}
		entries = append(entries, entry{name, size, cLen})
	}

	off, _ := r.Seek(0, io.SeekCurrent) // blobs begin here
	for _, e := range entries {
		if e.name == "Info" {
			end := off + int64(e.cLen)
			if e.cLen < 0 || end > int64(len(data)) {
				return nil
			}
			blob := data[off:end]
			if e.cLen < e.size { // compressed
				fr := flate.NewReader(bytes.NewReader(blob))
				dec, _ := io.ReadAll(fr)
				fr.Close()
				return dec
			}
			return blob
		}
		off += int64(e.cLen)
	}
	return nil
}

// parseModReferences walks the Info tag stream. The reference-list tags
// (dllReferences, modReferences, weakReferences, sortAfter/Before) are written
// first, so we consume any leading list tags and return modReferences, stopping
// at the first non-reference tag.
func parseModReferences(info []byte) []string {
	r := bytes.NewReader(info)
	for {
		tag, err := readCSharpString(r)
		if err != nil || tag == "" {
			return nil
		}
		switch tag {
		case "modReferences":
			var deps []string
			for {
				s, err := readCSharpString(r)
				if err != nil || s == "" {
					return deps
				}
				name := s
				if at := strings.IndexByte(s, '@'); at >= 0 {
					name = s[:at]
				}
				if name != "" {
					deps = append(deps, name)
				}
			}
		case "dllReferences", "weakReferences", "sortAfter", "sortBefore":
			for { // consume the list
				s, err := readCSharpString(r)
				if err != nil || s == "" {
					break
				}
			}
		default:
			return nil // reached a scalar/flag tag; no modReferences present
		}
	}
}

// readCSharpString reads a .NET BinaryWriter string (7-bit-encoded length + UTF8).
func readCSharpString(r io.Reader) (string, error) {
	n, err := read7Bit(r)
	if err != nil {
		return "", err
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func read7Bit(r io.Reader) (int, error) {
	var result, shift int
	b := make([]byte, 1)
	for shift < 35 {
		if _, err := io.ReadFull(r, b); err != nil {
			return 0, err
		}
		result |= int(b[0]&0x7F) << shift
		if b[0]&0x80 == 0 {
			return result, nil
		}
		shift += 7
	}
	return result, nil
}

func readInt32(r io.Reader) (int32, error) {
	var v int32
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}
