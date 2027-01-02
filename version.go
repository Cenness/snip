package main

import (
	"fmt"
	"io"
)

var version = "dev"

func writeVersion(w io.Writer) error {
	_, err := fmt.Fprintf(w, "snip %s\n", version)
	return err
}
