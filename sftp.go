package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Uploader uploads files over SFTP.
type Uploader struct {
	cfg     SFTPCfg
	timeout time.Duration
}

func NewUploader(cfg SFTPCfg) *Uploader { return &Uploader{cfg: cfg, timeout: 20 * time.Second} }

func (u *Uploader) Configured() bool {
	return u.cfg.Host != "" && u.cfg.User != "" && u.cfg.RemoteDir != ""
}

func (u *Uploader) address() string {
	return net.JoinHostPort(u.cfg.Host, strconv.Itoa(u.cfg.Port))
}

// BuildLink substitutes the file name into the configured link template.
func (c *Config) BuildLink(name string) string {
	return c.BuildFileLink(name, ".png")
}

// BuildFileLink substitutes a file name and its extension into the configured link template.
func (c *Config) BuildFileLink(name, extension string) string {
	s := strings.ReplaceAll(c.LinkTemplate, "$2", name+extension)
	return strings.ReplaceAll(s, "$1", name)
}

func fileLinkParts(fileName string) (name, extension string) {
	extension = filepath.Ext(fileName)
	if extension == fileName {
		extension = ""
	}
	return strings.TrimSuffix(fileName, extension), extension
}

// authMethods loads the configured private key and/or the ssh-agent.
func (u *Uploader) authMethods(timeout time.Duration) (methods []ssh.AuthMethod, closeAgent func(), err error) {
	closeAgent = func() {}
	keyPath := u.cfg.PrivateKey
	if keyPath == "" {
		// default to the usual ed25519 key location when it exists
		if home, err := os.UserHomeDir(); err == nil {
			if d, _ := os.ReadFile(filepath.Join(home, ".ssh", "id_ed25519")); len(d) > 0 {
				keyPath = filepath.Join(home, ".ssh", "id_ed25519")
			}
		}
	}
	if keyPath != "" {
		data, rerr := os.ReadFile(keyPath)
		if rerr != nil {
			return nil, nil, fmt.Errorf("read private key: %w", rerr)
		}
		var signer ssh.Signer
		if u.cfg.KeyPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(data, []byte(u.cfg.KeyPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(data)
		}
		if err != nil {
			var missing *ssh.PassphraseMissingError
			if errors.As(err, &missing) {
				return nil, nil, fmt.Errorf("private key %s is encrypted: set sftp.key_passphrase", keyPath)
			}
			return nil, nil, fmt.Errorf("parse private key %s: %w", keyPath, err)
		}
		methods = append(methods, ssh.PublicKeys(signer))
	}
	if conn, aerr := dialAgent(); aerr == nil {
		if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
			conn.Close()
			if len(methods) == 0 {
				return nil, nil, fmt.Errorf("set ssh-agent deadline: %w", err)
			}
		} else {
			ag := agent.NewClient(conn)
			methods = append(methods, ssh.PublicKeysCallback(func() ([]ssh.Signer, error) {
				signers, serr := ag.Signers()
				if serr != nil {
					return nil, serr
				}
				// prefer ed25519 keys
				sortSigners(signers)
				return signers, nil
			}))
			prev := closeAgent
			closeAgent = func() { prev(); conn.Close() }
		}
	} else if len(methods) == 0 {
		return nil, nil, errors.New("no authentication available: set sftp.private_key or start an ssh-agent")
	}
	return methods, closeAgent, nil
}

func sortSigners(s []ssh.Signer) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && signerScore(s[j]) > signerScore(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func signerScore(s ssh.Signer) int {
	switch s.PublicKey().Type() {
	case ssh.KeyAlgoED25519:
		return 3
	case ssh.KeyAlgoSKED25519:
		return 2
	case ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256:
		return 1
	}
	return 0
}

// hostKeyCallback verifies host keys against known_hosts.
func (u *Uploader) hostKeyCallback() (ssh.HostKeyCallback, error) {
	khPath := u.cfg.KnownHosts
	if khPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		khPath = filepath.Join(home, ".ssh", "known_hosts")
	}
	cb, err := knownhosts.New(khPath)
	if err != nil {
		if !os.IsNotExist(err) || !u.cfg.AcceptNewHostKey {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("%s not found: connect to the host once with ssh or set sftp.accept_new_host_key: true", khPath)
			}
			return nil, fmt.Errorf("known_hosts %s: %w", khPath, err)
		}
		if err := os.MkdirAll(filepath.Dir(khPath), 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(khPath, nil, 0o600); err != nil {
			return nil, err
		}
		if cb, err = knownhosts.New(khPath); err != nil {
			return nil, err
		}
	}
	acceptNew := u.cfg.AcceptNewHostKey
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		err := cb(hostname, remote, key)
		var keyErr *knownhosts.KeyError
		if errors.As(err, &keyErr) && len(keyErr.Want) == 0 && acceptNew {
			return appendKnownHost(khPath, hostname, key)
		}
		return err
	}, nil
}

func appendKnownHost(khPath, hostname string, key ssh.PublicKey) error {
	f, err := os.OpenFile(khPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key)
	if _, err := f.WriteString(line + "\n"); err != nil {
		return err
	}
	return nil
}

// Upload writes data to remote_dir/name.png and returns the remote path.
func (u *Uploader) Upload(data []byte, name string) (string, error) {
	return u.UploadFile(data, name+".png")
}

// UploadFile writes data to remote_dir/fileName and returns the remote path.
func (u *Uploader) UploadFile(data []byte, fileName string) (string, error) {
	return u.uploadFileFrom(bytes.NewReader(data), fileName)
}

type uploadDeadlineWriter struct {
	dst             io.Writer
	refreshDeadline func() error
}

func (w uploadDeadlineWriter) Write(p []byte) (int, error) {
	if err := w.refreshDeadline(); err != nil {
		return 0, err
	}
	return w.dst.Write(p)
}

func (u *Uploader) uploadFileFrom(src io.Reader, fileName string) (string, error) {
	if fileName == "" || fileName == "." || fileName == ".." || strings.ContainsAny(fileName, `/\\`) {
		return "", fmt.Errorf("invalid remote file name %q", fileName)
	}
	if src == nil {
		return "", errors.New("upload source is nil")
	}
	if !u.Configured() {
		return "", errors.New("sftp is not configured (sftp.host, sftp.user, sftp.remote_dir)")
	}
	if len(u.cfg.KeyExchanges) == 0 || len(u.cfg.HostKeyAlgorithms) == 0 || len(u.cfg.Ciphers) == 0 {
		return "", errors.New("sftp SSH algorithm lists must not be empty")
	}
	timeout := u.timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	auth, closeAgent, err := u.authMethods(timeout)
	if err != nil {
		return "", err
	}
	agentClosed := false
	closeAgentOnce := func() {
		if !agentClosed {
			closeAgent()
			agentClosed = true
		}
	}
	defer closeAgentOnce()
	hkcb, err := u.hostKeyCallback()
	if err != nil {
		return "", err
	}
	cfg := &ssh.ClientConfig{
		User:              u.cfg.User,
		Auth:              auth,
		HostKeyCallback:   hkcb,
		HostKeyAlgorithms: u.cfg.HostKeyAlgorithms,
		Timeout:           timeout,
	}
	cfg.KeyExchanges = u.cfg.KeyExchanges
	cfg.Ciphers = u.cfg.Ciphers
	addr := u.address()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return "", fmt.Errorf("connect %s: %w", addr, err)
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		conn.Close()
		return "", fmt.Errorf("set deadline for %s: %w", addr, err)
	}
	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		conn.Close()
		return "", fmt.Errorf("connect %s: %w", addr, err)
	}
	cl := ssh.NewClient(sshConn, chans, reqs)
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		cl.Close()
		return "", fmt.Errorf("set upload deadline for %s: %w", addr, err)
	}
	closeAgentOnce()

	sc, err := sftp.NewClient(cl)
	if err != nil {
		cl.Close()
		return "", fmt.Errorf("sftp subsystem on %s: %w", addr, err)
	}
	// Close the SSH transport first so the SFTP client's reader always terminates,
	// even when a server is slow to close its channel.
	defer func() {
		cl.Close()
		sc.Close()
	}()

	refreshDeadline := func() error {
		return conn.SetDeadline(time.Now().Add(timeout))
	}
	remote := strings.TrimRight(u.cfg.RemoteDir, "/") + "/" + fileName
	temp := remote + ".tmp"
	if err := refreshDeadline(); err != nil {
		return "", fmt.Errorf("set create deadline for %s: %w", temp, err)
	}
	f, err := sc.Create(temp)
	if err != nil {
		return "", fmt.Errorf("create %s: %w (does remote_dir exist and is it writable?)", temp, err)
	}
	complete := false
	defer func() {
		if !complete {
			_ = refreshDeadline()
			_ = sc.Remove(temp)
		}
	}()
	if _, err := io.Copy(uploadDeadlineWriter{dst: f, refreshDeadline: refreshDeadline}, src); err != nil {
		_ = refreshDeadline()
		_ = f.Close()
		return "", fmt.Errorf("stream %s: %w", temp, err)
	}
	if err := refreshDeadline(); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("set close deadline for %s: %w", temp, err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("close %s: %w", temp, err)
	}
	if err := refreshDeadline(); err != nil {
		return "", fmt.Errorf("set chmod deadline for %s: %w", temp, err)
	}
	if err := sc.Chmod(temp, 0o644); err != nil {
		return "", fmt.Errorf("chmod %s: %w", temp, err)
	}
	if err := refreshDeadline(); err != nil {
		return "", fmt.Errorf("set rename deadline for %s: %w", temp, err)
	}
	if err := sc.Rename(temp, remote); err != nil {
		return "", fmt.Errorf("rename %s to %s: %w", temp, remote, err)
	}
	complete = true
	return remote, nil
}
