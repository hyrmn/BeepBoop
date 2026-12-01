package convert

import (
	"strings"
	"testing"
)

func TestTextToBinary(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Hi", "01001000 01101001"},
		{"Hello", "01001000 01100101 01101100 01101100 01101111"},
		{"Hello World", "01001000 01100101 01101100 01101100 01101111 00100000 01010111 01101111 01110010 01101100 01100100"},
		{"", ""},
	}
	for _, c := range cases {
		if got := TextToBinary(c.in); got != c.want {
			t.Errorf("TextToBinary(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBinaryToText(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"01001000 01100101 01101100 01101100 01101111", "Hello", false},
		{"0100100001100101011011000110110001101111", "Hello", false},
		{"01001000  01101001", "Hi", false},
		{"01001000\n01101001", "Hi", false},
		{"01001000\t01101001\r\n", "Hi", false},
		{"00100000", " ", false},
		{"", "", false},
		{"   \t\n\r ", "", false},
		{"0100100", "", true},
		{"0100100x", "", true},
	}
	for _, c := range cases {
		got, err := BinaryToText(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("BinaryToText(%q) = %q, want error", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("BinaryToText(%q) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("BinaryToText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBinaryToTextErrorMessages(t *testing.T) {
	_, err := BinaryToText("0100100")
	if err == nil || !strings.Contains(err.Error(), "multiple of 8") || !strings.Contains(err.Error(), "7") {
		t.Errorf("length error = %v, want message mentioning multiple of 8 and bit count 7", err)
	}
	_, err = BinaryToText("0100100x")
	if err == nil || !strings.Contains(err.Error(), "x") || !strings.Contains(err.Error(), "7") {
		t.Errorf("invalid char error = %v, want message naming 'x' and index 7", err)
	}
	_, err = BinaryToText("é")
	if err == nil || !strings.Contains(err.Error(), "é") || !strings.Contains(err.Error(), "index 0") {
		t.Errorf("invalid char error = %v, want message naming 'é' at index 0", err)
	}
	_, err = BinaryToText("\xff")
	if err == nil || !strings.Contains(err.Error(), "0xff") || !strings.Contains(err.Error(), "index 0") {
		t.Errorf("invalid UTF-8 error = %v, want message naming byte 0xff at index 0", err)
	}
}

func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"Hi", "Hello", " ", "héllo ☺", "the quick brown fox"} {
		got, err := BinaryToText(TextToBinary(s))
		if err != nil {
			t.Errorf("round trip %q returned error: %v", s, err)
			continue
		}
		if got != s {
			t.Errorf("round trip %q = %q", s, got)
		}
	}
}
