//go:build !windows

package main

import (
	"fmt"
	"os"
)

// version build time par -ldflags "-X main.version=<sha>" se stamp hota hai.
var version = "dev"

func main() {
	for _, a := range os.Args[1:] {
		if a == "--version" || a == "-version" {
			fmt.Println("SK Thunder by Sajid Khan", version)
			return
		}
	}
	fmt.Println("SK Thunder by Sajid Khan v1.0 Windows app hai. Core tests: go test ./...")
}
