//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"sync"
	"time"

	"golang.org/x/sys/windows"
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

type pipeConn struct {
	h             windows.Handle
	mu            sync.Mutex
	ioMu          sync.Mutex
	readMu        sync.Mutex
	writeMu       sync.Mutex
	ops           sync.WaitGroup
	readDeadline  time.Time
	writeDeadline time.Time
	closed        bool
}

type pipeAddr struct{}

func (pipeAddr) Network() string { return "pipe" }
func (pipeAddr) String() string  { return "openssh-ssh-agent" }

func dialNamedPipe(name string) (net.Conn, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for i := 0; i < 3; i++ {
		h, err := windows.CreateFile(p, genericReadWrite, 0, nil, openExisting, windows.FILE_FLAG_OVERLAPPED, 0)
		if err == nil {
			return &pipeConn{h: h}, nil
		}
		lastErr = err
		if i == 2 {
			return nil, lastErr
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, lastErr
}

func (c *pipeConn) Read(b []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	return c.readWrite(b, true)
}

func (c *pipeConn) Write(b []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	total := 0
	for total < len(b) {
		n, err := c.readWrite(b[total:], false)
		total += n
		if err != nil {
			return total, err
		}
		if n == 0 {
			return total, io.ErrNoProgress
		}
	}
	return total, nil
}

func (c *pipeConn) readWrite(b []byte, read bool) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	h, unlockStart, err := c.beginIO(read)
	if err != nil {
		return 0, err
	}
	defer c.ops.Done()
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		unlockStart()
		return 0, err
	}
	defer windows.CloseHandle(event)
	overlapped := windows.Overlapped{HEvent: event}
	var n uint32
	if read {
		err = windows.ReadFile(h, b, &n, &overlapped)
	} else {
		err = windows.WriteFile(h, b, &n, &overlapped)
	}
	unlockStart()
	if err == nil || !errors.Is(err, windows.ERROR_IO_PENDING) {
		runtime.KeepAlive(b)
		return int(n), err
	}
	n, err = c.waitForIO(h, event, &overlapped, read)
	runtime.KeepAlive(b)
	return int(n), err
}

func (c *pipeConn) beginIO(read bool) (windows.Handle, func(), error) {
	c.ioMu.Lock()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		c.ioMu.Unlock()
		return 0, nil, net.ErrClosed
	}
	deadline := c.writeDeadline
	if read {
		deadline = c.readDeadline
	}
	if !deadline.IsZero() && !time.Now().Before(deadline) {
		c.mu.Unlock()
		c.ioMu.Unlock()
		return 0, nil, os.ErrDeadlineExceeded
	}
	c.ops.Add(1)
	h := c.h
	c.mu.Unlock()
	return h, c.ioMu.Unlock, nil
}

func (c *pipeConn) waitForIO(h windows.Handle, event windows.Handle, overlapped *windows.Overlapped, read bool) (uint32, error) {
	const pollInterval = 10 * time.Millisecond
	const waitTimeout = 0x00000102
	for {
		c.mu.Lock()
		closed := c.closed
		deadline := c.writeDeadline
		if read {
			deadline = c.readDeadline
		}
		c.mu.Unlock()
		if closed {
			c.cancelIO(h, overlapped)
			return 0, net.ErrClosed
		}
		wait := pollInterval
		if !deadline.IsZero() {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				c.cancelIO(h, overlapped)
				return 0, os.ErrDeadlineExceeded
			}
			if remaining < wait {
				wait = remaining
			}
		}
		waitMS := uint32((wait + time.Millisecond - 1) / time.Millisecond)
		status, err := windows.WaitForSingleObject(event, waitMS)
		if err != nil {
			c.cancelIO(h, overlapped)
			return 0, err
		}
		if status == windows.WAIT_OBJECT_0 {
			var n uint32
			err := windows.GetOverlappedResult(h, overlapped, &n, false)
			return n, err
		}
		if status != waitTimeout {
			c.cancelIO(h, overlapped)
			return 0, fmt.Errorf("unexpected named-pipe wait status %#x", status)
		}
	}
}

func (c *pipeConn) cancelIO(h windows.Handle, overlapped *windows.Overlapped) {
	_ = windows.CancelIoEx(h, overlapped)
	var n uint32
	_ = windows.GetOverlappedResult(h, overlapped, &n, true)
}

func (c *pipeConn) Close() error {
	c.ioMu.Lock()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		c.ioMu.Unlock()
		return nil
	}
	c.closed = true
	h := c.h
	c.mu.Unlock()
	_ = windows.CancelIoEx(h, nil)
	c.ioMu.Unlock()
	c.ops.Wait()
	return windows.CloseHandle(h)
}

func (c *pipeConn) LocalAddr() net.Addr  { return pipeAddr{} }
func (c *pipeConn) RemoteAddr() net.Addr { return pipeAddr{} }

func (c *pipeConn) SetDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	c.readDeadline, c.writeDeadline = t, t
	return nil
}

func (c *pipeConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	c.readDeadline = t
	return nil
}

func (c *pipeConn) SetWriteDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	c.writeDeadline = t
	return nil
}
