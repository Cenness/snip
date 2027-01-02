package main

import (
	"bytes"
	"testing"
)

func TestWriteVersion(t *testing.T) {
	oldVersion := version
	version = "v1.2.3"
	t.Cleanup(func() { version = oldVersion })

	var output bytes.Buffer
	if err := writeVersion(&output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "snip v1.2.3\n"; got != want {
		t.Fatalf("writeVersion() = %q, want %q", got, want)
	}
}
