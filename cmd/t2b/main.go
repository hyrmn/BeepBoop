package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/hyrmn/BeepBoop/internal/convert"
)

func main() {
	hex := flag.Bool("hex", false, "encode as hexadecimal (two digits per byte)")
	oct := flag.Bool("oct", false, "encode as octal (three digits per byte)")
	flag.Parse()
	var input string
	if flag.NArg() > 0 {
		input = strings.Join(flag.Args(), " ")
	} else {
		read, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "t2b:", err)
			os.Exit(1)
		}
		input = strings.TrimRight(string(read), "\r\n")
	}
	switch {
	case *hex && *oct:
		fmt.Fprintln(os.Stderr, "t2b: -hex and -oct are mutually exclusive")
		os.Exit(1)
	case *hex:
		fmt.Println(convert.TextToHex(input))
	case *oct:
		fmt.Println(convert.TextToOctal(input))
	default:
		fmt.Println(convert.TextToBinary(input))
	}
}
