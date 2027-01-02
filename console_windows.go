//go:build windows

package main

import (
	"io"
	"os"
)

const (
	attachParentProcess = ^uintptr(0)
	stdOutputHandle     = ^uintptr(10)
)

var (
	pAttachConsole = kernel32.NewProc("AttachConsole")
	pGetStdHandle  = kernel32.NewProc("GetStdHandle")
)

func withConsoleOutput(write func(io.Writer) error, noConsoleMessage string) error {
	out := windowsStdout()
	if out == nil {
		pAttachConsole.Call(attachParentProcess)
		out = windowsStdout()
	}
	if out == nil {
		var err error
		out, err = os.OpenFile("CONOUT$", os.O_WRONLY, 0)
		if err != nil {
			showMessageBox(noConsoleMessage, mbIconInformation)
			return nil
		}
		defer out.Close()
	}
	return write(out)
}

func windowsStdout() *os.File {
	handle, _, _ := pGetStdHandle.Call(stdOutputHandle)
	if handle == 0 || handle == ^uintptr(0) {
		return nil
	}
	if os.Stdout != nil && os.Stdout.Fd() == handle {
		return os.Stdout
	}
	return os.NewFile(handle, "stdout")
}
