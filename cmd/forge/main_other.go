//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "Release Forge's window is a Windows program; forge-candidate runs anywhere.")
	os.Exit(1)
}
