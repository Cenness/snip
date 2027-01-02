package main

import (
	"bytes"
	"flag"
	"io"
)

func writeHelp(w io.Writer) error {
	flags := flag.CommandLine
	originalOutput := flags.Output()
	var output bytes.Buffer
	flags.SetOutput(&output)
	defer flags.SetOutput(originalOutput)
	flag.Usage()
	_, err := io.Copy(w, &output)
	return err
}
