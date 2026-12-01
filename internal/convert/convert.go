package convert

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func TextToBinary(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 9)
	for i, c := range []byte(s) {
		if i > 0 {
			b.WriteByte(' ')
		}
		for shift := 7; shift >= 0; shift-- {
			if c&(1<<shift) != 0 {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

func BinaryToText(s string) (string, error) {
	var bits strings.Builder
	bits.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' {
			bits.WriteByte(s[i])
		}
	}
	b := bits.String()
	if b == "" {
		return "", nil
	}
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRuneInString(b[i:])
		if r == utf8.RuneError && size == 1 {
			return "", fmt.Errorf("invalid byte %#02x at index %d", b[i], i)
		}
		if r != '0' && r != '1' {
			return "", fmt.Errorf("invalid character %q at index %d", r, i)
		}
		i += size
	}
	if len(b)%8 != 0 {
		return "", fmt.Errorf("bit count %d is not a multiple of 8", len(b))
	}
	var out strings.Builder
	out.Grow(len(b) / 8)
	for i := 0; i < len(b); i += 8 {
		var v byte
		for _, c := range b[i : i+8] {
			v <<= 1
			if c == '1' {
				v |= 1
			}
		}
		out.WriteByte(v)
	}
	return out.String(), nil
}
