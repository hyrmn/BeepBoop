package convert

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var fuzzModes = []struct {
	name   string
	base   int
	width  int
	encode func(string) string
	decode func(string) (string, error)
}{
	{"binary", 2, 8, TextToBinary, BinaryToText},
	{"hex", 16, 2, TextToHex, HexToText},
	{"octal", 8, 3, TextToOctal, OctalToText},
}

// modelDecode is an independent reimplementation of decodeBase used as a
// fuzzing oracle: it must accept exactly the same inputs and return exactly
// the same output. It strips only ASCII whitespace, requires the remaining
// runes to be digits of the base, requires the byte count to be a multiple
// of the group width, and rejects groups above 255.
func modelDecode(s string, base, width int) (string, bool) {
	var stripped strings.Builder
	stripped.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
		default:
			stripped.WriteByte(s[i])
		}
	}
	d := stripped.String()
	if !utf8.ValidString(d) {
		return "", false
	}
	digits := "01"
	switch base {
	case 8:
		digits = "01234567"
	case 16:
		digits = "0123456789abcdefABCDEF"
	}
	for _, r := range d {
		if !strings.ContainsRune(digits, r) {
			return "", false
		}
	}
	if len(d)%width != 0 {
		return "", false
	}
	var out []byte
	for i := 0; i < len(d); i += width {
		v, err := strconv.ParseUint(d[i:i+width], base, 16)
		if err != nil || v > 255 {
			return "", false
		}
		out = append(out, byte(v))
	}
	return string(out), true
}

func FuzzDecodeMatchesModel(f *testing.F) {
	f.Add("01001000 01101001")
	f.Add("0100100001100101")
	f.Add("48 69")
	f.Add("4869")
	f.Add("FF 6e")
	f.Add("110 151")
	f.Add("110151")
	f.Add("777")
	f.Add("0100100")
	f.Add("48 6g")
	f.Add("  \t\n\r ")
	f.Add("é")
	f.Add("☺")
	f.Add("\xff")
	f.Add("\t48\n69\r")
	f.Fuzz(func(t *testing.T, s string) {
		for _, m := range fuzzModes {
			got, err := m.decode(s)
			want, ok := modelDecode(s, m.base, m.width)
			switch {
			case ok && err != nil:
				t.Errorf("%s decode(%q) returned unexpected error: %v", m.name, s, err)
			case ok && got != want:
				t.Errorf("%s decode(%q) = %q, want %q", m.name, s, got, want)
			case !ok && err == nil:
				t.Errorf("%s decode(%q) = %q, want error", m.name, s, got)
			}
		}
	})
}

func FuzzEncodeRoundTrip(f *testing.F) {
	f.Add("Hi")
	f.Add("Hello World")
	f.Add("héllo ☺")
	f.Add("\x00\x01\xff\x80")
	f.Add("  leading and trailing  ")
	f.Fuzz(func(t *testing.T, s string) {
		for _, m := range fuzzModes {
			enc := m.encode(s)
			for _, g := range strings.Fields(enc) {
				if len(g) != m.width {
					t.Fatalf("%s encode(%q) produced group %q of width %d, want %d", m.name, s, g, len(g), m.width)
				}
			}
			got, err := m.decode(enc)
			if err != nil {
				t.Fatalf("%s round trip %q: decode(%q) error: %v", m.name, s, enc, err)
			}
			if got != s {
				t.Fatalf("%s round trip %q = %q", m.name, s, got)
			}
		}
	})
}
