//go:build !windows

package main

import (
	"fmt"
	"os"
)

// snip is a Windows application; this stub only allows building/testing the portable parts elsewhere.
func main() {
	fmt.Fprintln(os.Stderr, "snip: this build only supports Windows")
	os.Exit(1)
}
