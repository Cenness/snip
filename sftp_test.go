package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// startTestSSH runs an in-process SSH server with an SFTP subsystem rooted at dir.
// It accepts only the given client public key and records the negotiated algorithms.
func startTestSSH(t *testing.T, dir string, clientKey ssh.PublicKey, stallSFTP bool, writeDelay time.Duration) (addr string, negotiated func() ssh.NegotiatedAlgorithms) {
	t.Helper()
	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if clientKey == nil || bytes.Equal(key.Marshal(), clientKey.Marshal()) {
				return &ssh.Permissions{}, nil
			}
			return nil, os.ErrPermission
		},
	}
	cfg.AddHostKey(hostSigner)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	var last ssh.NegotiatedAlgorithms
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				sconn, chans, reqs, err := ssh.NewServerConn(conn, cfg)
				if err != nil {
					return
				}
				if ac, ok := sconn.Conn.(ssh.AlgorithmsConnMetadata); ok {
					mu.Lock()
					last = ac.Algorithms()
					mu.Unlock()
				}
				go ssh.DiscardRequests(reqs)
				for newChan := range chans {
					if newChan.ChannelType() != "session" {
						newChan.Reject(ssh.UnknownChannelType, "unsupported")
						continue
					}
					ch, creqs, err := newChan.Accept()
					if err != nil {
						continue
					}
					go func() {
						for req := range creqs {
							if req.Type == "subsystem" && string(req.Payload[4:]) == "sftp" {
								req.Reply(true, nil)
								if stallSFTP {
									_, _ = io.Copy(io.Discard, ch)
									return
								}
								var sftpChannel io.ReadWriteCloser = ch
								if writeDelay > 0 {
									sftpChannel = delayedSFTPChannel{Channel: ch, delay: writeDelay}
								}
								srv, err := sftp.NewServer(sftpChannel, sftp.WithServerWorkingDirectory(dir))
								if err == nil {
									go func() {
										srv.Serve()
										ch.Close() // like sshd: the subsystem exit closes the channel
									}()
								}
								return
							}
							req.Reply(false, nil)
						}
					}()
				}
			}()
		}
	}()
	return ln.Addr().String(), func() ssh.NegotiatedAlgorithms { mu.Lock(); defer mu.Unlock(); return last }
}

type delayedSFTPChannel struct {
	ssh.Channel
	delay time.Duration
}

func (c delayedSFTPChannel) Write(p []byte) (int, error) {
	time.Sleep(c.delay)
	return c.Channel.Write(p)
}

func testClientKey(t *testing.T) (keyPath string, pub ssh.PublicKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "snip test")
	if err != nil {
		t.Fatal(err)
	}
	keyPath = filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	pub, err = ssh.NewPublicKey(priv.Public())
	if err != nil {
		t.Fatal(err)
	}
	return keyPath, pub
}

func TestFileLinkParts(t *testing.T) {
	tests := []struct {
		fileName, name, extension string
	}{
		{"photo.png", "photo", ".png"},
		{"quarterly.report.final.pdf", "quarterly.report.final", ".pdf"},
		{"README", "README", ""},
		{".env", ".env", ""},
	}
	for _, tt := range tests {
		t.Run(tt.fileName, func(t *testing.T) {
			name, extension := fileLinkParts(tt.fileName)
			if name != tt.name || extension != tt.extension {
				t.Fatalf("fileLinkParts(%q) = (%q, %q), want (%q, %q)", tt.fileName, name, extension, tt.name, tt.extension)
			}
		})
	}
}

func TestUploadEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	keyPath, pub := testClientKey(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "uploads"), 0o755); err != nil {
		t.Fatal(err)
	}
	addr, negotiated := startTestSSH(t, dir, pub, false, 15*time.Millisecond)
	host, port, _ := net.SplitHostPort(addr)
	portNum := 0
	for _, c := range port {
		portNum = portNum*10 + int(c-'0')
	}
	d := DefaultConfig().SFTP
	cfg := d
	cfg.Host, cfg.Port, cfg.User = host, portNum, "tester"
	cfg.PrivateKey = keyPath
	cfg.RemoteDir = "uploads" // the test server maps relative paths under its working directory
	cfg.KnownHosts = filepath.Join(t.TempDir(), "known_hosts")
	cfg.AcceptNewHostKey = true

	up := NewUploader(cfg)
	data := []byte("\x89PNG fake image data for testing")
	remote, err := up.Upload(data, "20260101AbCdEfG_")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if remote != "uploads/20260101AbCdEfG_.png" {
		t.Fatalf("remote path: %q", remote)
	}
	got, err := os.ReadFile(filepath.Join(dir, "uploads", "20260101AbCdEfG_.png"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("uploaded file mismatch: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "uploads", "20260101AbCdEfG_.png.tmp")); !os.IsNotExist(err) {
		t.Fatalf("temporary upload file should be renamed away, stat error: %v", err)
	}
	archiveName := "20260101AbCdEfG_.zip"
	archivePath, err := up.UploadFile(data, archiveName)
	if err != nil || archivePath != "uploads/"+archiveName {
		t.Fatalf("upload arbitrary file: path=%q err=%v", archivePath, err)
	}
	archive, err := os.ReadFile(filepath.Join(dir, "uploads", archiveName))
	if err != nil || !bytes.Equal(archive, data) {
		t.Fatalf("uploaded arbitrary file mismatch: %v", err)
	}

	streamData := bytes.Repeat([]byte("streamed SFTP content\n"), 1<<15)
	streamPath := filepath.Join(t.TempDir(), "large.bin")
	if err := os.WriteFile(streamPath, streamData, 0o600); err != nil {
		t.Fatal(err)
	}
	streamFile, err := os.Open(streamPath)
	if err != nil {
		t.Fatal(err)
	}
	streamUploader := NewUploader(cfg)
	streamUploader.timeout = 200 * time.Millisecond
	streamStarted := time.Now()
	streamRemote, err := streamUploader.uploadFileFrom(streamFile, "large.bin")
	streamDuration := time.Since(streamStarted)
	if closeErr := streamFile.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || streamRemote != "uploads/large.bin" {
		t.Fatalf("stream upload: path=%q err=%v", streamRemote, err)
	}
	if streamDuration <= streamUploader.timeout {
		t.Fatalf("streaming timeout test completed in %v, want longer than %v", streamDuration, streamUploader.timeout)
	}
	streamed, err := os.ReadFile(filepath.Join(dir, streamRemote))
	if err != nil || !bytes.Equal(streamed, streamData) {
		t.Fatalf("streamed file mismatch: %v", err)
	}

	if na := negotiated(); na.KeyExchange != "mlkem768x25519-sha256" || na.HostKey != ssh.KeyAlgoED25519 {
		t.Fatalf("expected post-quantum hybrid KEX and ed25519 host key, got %+v", na)
	}

	// second upload: host key is now in known_hosts, so it is verified (no TOFU)
	if _, err := up.Upload(data, "second"); err != nil {
		t.Fatalf("second upload: %v", err)
	}
	kh, _ := os.ReadFile(cfg.KnownHosts)
	if !strings.Contains(string(kh), " ssh-ed25519 ") {
		t.Fatalf("known_hosts not written: %q", kh)
	}

	// unknown host without TOFU must fail
	cfg2 := cfg
	cfg2.AcceptNewHostKey = false
	cfg2.KnownHosts = filepath.Join(t.TempDir(), "known_hosts")
	if _, err := NewUploader(cfg2).Upload(data, "x"); err == nil || !strings.Contains(err.Error(), "known_hosts") {
		t.Fatalf("expected known_hosts error, got %v", err)
	}

	// a mismatching host key must be refused
	cfg3 := cfg
	cfg3.KnownHosts = filepath.Join(t.TempDir(), "known_hosts")
	_, other := testClientKey(t)
	os.WriteFile(cfg3.KnownHosts, []byte(knownhostsLine(host, portNum, other)), 0o600)
	if _, err := NewUploader(cfg3).Upload(data, "x"); err == nil {
		t.Fatal("host key mismatch accepted")
	}

	// PQ-only key exchange list
	cfg4 := cfg
	cfg4.KeyExchanges = []string{"mlkem768x25519-sha256"}
	if _, err := NewUploader(cfg4).Upload(data, "pqonly"); err != nil {
		t.Fatalf("pq-only upload: %v", err)
	}
}

func TestUploadTimesOutOnStalledSFTP(t *testing.T) {
	keyPath, pub := testClientKey(t)
	addr, negotiated := startTestSSH(t, t.TempDir(), pub, true, 0)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	portNum, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig().SFTP
	cfg.Host, cfg.Port, cfg.User = host, portNum, "tester"
	cfg.PrivateKey = keyPath
	cfg.KnownHosts = filepath.Join(t.TempDir(), "known_hosts")
	cfg.AcceptNewHostKey = true
	up := NewUploader(cfg)
	up.timeout = 250 * time.Millisecond

	start := time.Now()
	if _, err := up.Upload([]byte("data"), "stalled"); err == nil {
		t.Fatal("stalled SFTP unexpectedly succeeded")
	}
	elapsed := time.Since(start)
	if elapsed < 200*time.Millisecond || elapsed > 2*time.Second {
		t.Fatalf("stalled SFTP returned outside its deadline window: %v", elapsed)
	}
	if got := negotiated(); got.KeyExchange == "" {
		t.Fatal("test server did not complete the SSH handshake before stalling SFTP")
	}
}

func TestUploadRejectsEmptyAlgorithmLists(t *testing.T) {
	base := DefaultConfig().SFTP
	base.Host, base.User, base.RemoteDir = "example.com", "tester", "/uploads"
	tests := []struct {
		name string
		edit func(*SFTPCfg)
	}{
		{"key exchanges", func(c *SFTPCfg) { c.KeyExchanges = []string{} }},
		{"host keys", func(c *SFTPCfg) { c.HostKeyAlgorithms = []string{} }},
		{"ciphers", func(c *SFTPCfg) { c.Ciphers = []string{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base
			tt.edit(&cfg)
			if _, err := NewUploader(cfg).Upload(nil, "empty-algorithms"); err == nil || !strings.Contains(err.Error(), "algorithm lists") {
				t.Fatalf("empty algorithm list should fail closed, got %v", err)
			}
		})
	}
}

func knownhostsLine(host string, port int, key ssh.PublicKey) string {
	addr := host
	if port != 22 {
		addr = "[" + host + "]:" + strconv.Itoa(port)
	}
	return addr + " " + key.Type() + " " + base64.StdEncoding.EncodeToString(key.Marshal()) + "\n"
}
