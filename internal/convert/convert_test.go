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
	for _, s := range []string{"Hi", "Hello", " ", "héllo ☺", "the quick brown fox", "\x00\xff"} {
		for _, tc := range []struct {
			name   string
			encode func(string) string
			decode func(string) (string, error)
		}{
			{"binary", TextToBinary, BinaryToText},
			{"hex", TextToHex, HexToText},
			{"octal", TextToOctal, OctalToText},
		} {
			got, err := tc.decode(tc.encode(s))
			if err != nil {
				t.Errorf("%s round trip %q returned error: %v", tc.name, s, err)
				continue
			}
			if got != s {
				t.Errorf("%s round trip %q = %q", tc.name, s, got)
			}
		}
	}
}

func TestTextToHex(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Hi", "48 69"},
		{"Hello", "48 65 6c 6c 6f"},
		{"Hello World", "48 65 6c 6c 6f 20 57 6f 72 6c 64"},
		{"\x08", "08"},
		{"", ""},
	}
	for _, c := range cases {
		if got := TextToHex(c.in); got != c.want {
			t.Errorf("TextToHex(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHexToText(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"48 69", "Hi", false},
		{"4869", "Hi", false},
		{"48\n69", "Hi", false},
		{"ff6e", "\xffn", false},
		{"FF 6E", "\xffn", false},
		{"", "", false},
		{"  \t\n\r ", "", false},
		{"48 6", "", true},
		{"48 6g", "", true},
	}
	for _, c := range cases {
		got, err := HexToText(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("HexToText(%q) = %q, want error", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("HexToText(%q) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("HexToText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHexToTextErrorMessages(t *testing.T) {
	_, err := HexToText("48 6")
	if err == nil || !strings.Contains(err.Error(), "multiple of 2") || !strings.Contains(err.Error(), "3") {
		t.Errorf("length error = %v, want message mentioning multiple of 2 and digit count 3", err)
	}
	_, err = HexToText("48 6x")
	if err == nil || !strings.Contains(err.Error(), "x") || !strings.Contains(err.Error(), "index 3") {
		t.Errorf("invalid char error = %v, want message naming 'x' at index 3", err)
	}
}

func TestTextToOctal(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Hi", "110 151"},
		{"Hello", "110 145 154 154 157"},
		{"Hello World", "110 145 154 154 157 040 127 157 162 154 144"},
		{"\x08", "010"},
		{"", ""},
	}
	for _, c := range cases {
		if got := TextToOctal(c.in); got != c.want {
			t.Errorf("TextToOctal(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestOctalToText(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"110 151", "Hi", false},
		{"110151", "Hi", false},
		{"010", "\x08", false},
		{"110\n151", "Hi", false},
		{"", "", false},
		{"  \t\n\r ", "", false},
		{"110 15", "", true},
		{"110 158", "", true},
		{"777", "", true},
	}
	for _, c := range cases {
		got, err := OctalToText(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("OctalToText(%q) = %q, want error", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("OctalToText(%q) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("OctalToText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestOctalToTextErrorMessages(t *testing.T) {
	_, err := OctalToText("110 15")
	if err == nil || !strings.Contains(err.Error(), "multiple of 3") || !strings.Contains(err.Error(), "5") {
		t.Errorf("length error = %v, want message mentioning multiple of 3 and digit count 5", err)
	}
	_, err = OctalToText("777")
	if err == nil || !strings.Contains(err.Error(), "777") || !strings.Contains(err.Error(), "index 0") {
		t.Errorf("range error = %v, want message naming 777 at index 0", err)
	}
	_, err = OctalToText("110 158")
	if err == nil || !strings.Contains(err.Error(), "8") || !strings.Contains(err.Error(), "index 5") {
		t.Errorf("invalid char error = %v, want message naming '8' at index 5", err)
	}
}
