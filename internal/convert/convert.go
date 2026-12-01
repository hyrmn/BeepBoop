package convert

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func TextToBinary(s string) string {
	return encodeBase(s, 2, 8)
}

func TextToHex(s string) string {
	return encodeBase(s, 16, 2)
}

func TextToOctal(s string) string {
	return encodeBase(s, 8, 3)
}

func BinaryToText(s string) (string, error) {
	return decodeBase(s, 2, 8)
}

func HexToText(s string) (string, error) {
	return decodeBase(s, 16, 2)
}

func OctalToText(s string) (string, error) {
	return decodeBase(s, 8, 3)
}

// encodeBase renders each byte of s as a zero-padded, space-separated digit
// group of the given base (2, 8, or 16), using width digits per group.
func encodeBase(s string, base, width int) string {
	var b strings.Builder
	b.Grow(len(s) * (width + 1))
	for i, c := range []byte(s) {
		if i > 0 {
			b.WriteByte(' ')
		}
		d := strconv.FormatUint(uint64(c), base)
		for pad := len(d); pad < width; pad++ {
			b.WriteByte('0')
		}
		b.WriteString(d)
	}
	return b.String()
}

// decodeBase reverses encodeBase: it strips all whitespace, validates every
// rune as a digit of the base, requires the digit count to be a multiple of
// width, and parses each group back into one byte.
func decodeBase(s string, base, width int) (string, error) {
	var stripped strings.Builder
	stripped.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' {
			stripped.WriteByte(s[i])
		}
	}
	d := stripped.String()
	if d == "" {
		return "", nil
	}
	for i := 0; i < len(d); {
		r, size := utf8.DecodeRuneInString(d[i:])
		if r == utf8.RuneError && size == 1 {
			return "", fmt.Errorf("invalid byte %#02x at index %d", d[i], i)
		}
		if !validDigit(r, base) {
			return "", fmt.Errorf("invalid character %q at index %d", r, i)
		}
		i += size
	}
	unit := "digit"
	if base == 2 {
		unit = "bit"
	}
	if len(d)%width != 0 {
		return "", fmt.Errorf("%s count %d is not a multiple of %d", unit, len(d), width)
	}
	var out strings.Builder
	out.Grow(len(d) / width)
	for i := 0; i < len(d); i += width {
		v, err := strconv.ParseUint(d[i:i+width], base, 8)
		if err != nil {
			return "", fmt.Errorf("value %q at index %d is out of byte range", d[i:i+width], i)
		}
		out.WriteByte(byte(v))
	}
	return out.String(), nil
}

func validDigit(r rune, base int) bool {
	switch base {
	case 2:
		return r == '0' || r == '1'
	case 8:
		return r >= '0' && r <= '7'
	case 16:
		return r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F'
	}
	return false
}
