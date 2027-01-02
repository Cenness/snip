package main

import (
	"fmt"
	"io"
)

var version = "dev"

func versionText() string {
	return fmt.Sprintf("snip %s", version)
}

func writeVersion(w io.Writer) error {
	_, err := fmt.Fprintln(w, versionText())
	return err
}
