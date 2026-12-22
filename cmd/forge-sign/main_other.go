//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "forge-sign is a Windows program.")
	os.Exit(1)
}
