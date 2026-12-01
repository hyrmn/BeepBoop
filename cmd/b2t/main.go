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
	hex := flag.Bool("hex", false, "decode from hexadecimal (two digits per byte)")
	oct := flag.Bool("oct", false, "decode from octal (three digits per byte)")
	flag.Parse()
	var input string
	if flag.NArg() > 0 {
		input = strings.Join(flag.Args(), " ")
	} else {
		read, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "b2t:", err)
			os.Exit(1)
		}
		input = strings.TrimRight(string(read), "\r\n")
	}
	var result string
	var err error
	switch {
	case *hex && *oct:
		fmt.Fprintln(os.Stderr, "b2t: -hex and -oct are mutually exclusive")
		os.Exit(1)
	case *hex:
		result, err = convert.HexToText(input)
	case *oct:
		result, err = convert.OctalToText(input)
	default:
		result, err = convert.BinaryToText(input)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "b2t:", err)
		os.Exit(1)
	}
	fmt.Println(result)
}
