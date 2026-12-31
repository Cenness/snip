//go:build windows

package main

import (
	"net"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const openExisting = 3
const genericReadWrite = 0xC0000000

// dialAgent connects to an ssh-agent: $SSH_AUTH_SOCK when set, otherwise the
// named pipe of the Windows OpenSSH agent service.
func dialAgent() (net.Conn, error) {
	if v := os.Getenv("SSH_AUTH_SOCK"); v != "" {
		return net.Dial("unix", v)
	}
	return dialNamedPipe(`\\.\pipe\openssh-ssh-agent`)
}

type pipeConn struct{ h uintptr }

type pipeAddr struct{}

func (pipeAddr) Network() string { return "pipe" }
func (pipeAddr) String() string  { return "openssh-ssh-agent" }

func dialNamedPipe(name string) (net.Conn, error) {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	for i := 0; i < 3; i++ {
		r, _, cerr := pCreateFileW.Call(uintptr(unsafe.Pointer(p)), genericReadWrite, 0, 0, openExisting, 0, 0)
		if r != ^uintptr(0) { // != INVALID_HANDLE_VALUE
			return &pipeConn{h: r}, nil
		}
		if i == 2 {
			return nil, cerr
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, syscall.EINVAL
}

func (c *pipeConn) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	var n uint32
	r, _, err := pReadFile.Call(c.h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n)), 0)
	if r == 0 {
		return 0, err
	}
	return int(n), nil
}

func (c *pipeConn) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	var n uint32
	r, _, err := pWriteFile.Call(c.h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n)), 0)
	if r == 0 {
		return 0, err
	}
	return int(n), nil
}

func (c *pipeConn) Close() error                       { pCloseHandle.Call(c.h); return nil }
func (c *pipeConn) LocalAddr() net.Addr                { return pipeAddr{} }
func (c *pipeConn) RemoteAddr() net.Addr               { return pipeAddr{} }
func (c *pipeConn) SetDeadline(t time.Time) error      { return nil }
func (c *pipeConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *pipeConn) SetWriteDeadline(t time.Time) error { return nil }
