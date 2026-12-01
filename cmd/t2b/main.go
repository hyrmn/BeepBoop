package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/hyrmn/BeepBoop/internal/convert"
)

func main() {
	var input string
	if len(os.Args) > 1 {
		input = strings.Join(os.Args[1:], " ")
	} else {
		read, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "t2b:", err)
			os.Exit(1)
		}
		input = strings.TrimRight(string(read), "\r\n")
	}
	fmt.Println(convert.TextToBinary(input))
}
