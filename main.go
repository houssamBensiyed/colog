package main

import (
	"os"
	"strings"
)

func main() {

	redact := false
	decodeIP := false

	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "--redact") {
			redact = true
		} else if strings.HasPrefix(arg, "--decode-ip") {
			decodeIP = true
		}
	}
}
