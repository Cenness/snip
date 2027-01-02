package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the YAML configuration (config.yaml next to the executable).
type Config struct {
	Hotkey        string    `yaml:"hotkey"`
	Notifications bool      `yaml:"notifications"`
	SaveDir       string    `yaml:"save_dir"`
	LinkTemplate  string    `yaml:"link_template"`
	Theme         string    `yaml:"theme"`
	Editor        EditorCfg `yaml:"editor"`
	SFTP          SFTPCfg   `yaml:"sftp"`
}

type EditorCfg struct {
	Color         string  `yaml:"color"`
	Size          float64 `yaml:"size"`
	Font          string  `yaml:"font"`
	FontSize      int     `yaml:"font_size"`
	SelectionDim  float64 `yaml:"selection_dim"`
	Dim           float64 `yaml:"dim"`
	FillOpacity   float64 `yaml:"fill_opacity"`
	PixelateSize  int     `yaml:"pixelate_size"`
	CalloutBg     string  `yaml:"callout_background"`
	CalloutBorder int     `yaml:"callout_border"`
}

type SFTPCfg struct {
	Host              string   `yaml:"host"`
	Port              int      `yaml:"port"`
	User              string   `yaml:"user"`
	PrivateKey        string   `yaml:"private_key"`
	KeyPassphrase     string   `yaml:"key_passphrase"`
	KnownHosts        string   `yaml:"known_hosts"`
	AcceptNewHostKey  bool     `yaml:"accept_new_host_key"`
	RemoteDir         string   `yaml:"remote_dir"`
	KeyExchanges      []string `yaml:"key_exchanges"`
	HostKeyAlgorithms []string `yaml:"host_key_algorithms"`
	Ciphers           []string `yaml:"ciphers"`
}

// defaultConfigYAML is written on first start and also parsed to obtain the defaults.
const defaultConfigYAML = `# snip configuration (YAML). Changes are applied on the next capture / restart.

# Global hotkey that starts a region capture, e.g. "Alt+1", "Ctrl+Shift+F3", "PrintScreen".
# Modifiers: Alt, Ctrl, Shift, Win. Keys: 0-9, A-Z, F1-F24, PrintScreen, Insert, Home, End, PageUp, PageDown.
# Use an empty string to disable the hotkey (tray menu still allows capturing).
hotkey: Alt+1

# Tray balloon notifications (link copied, errors).
notifications: true

# Default folder of the Save dialog. Empty = Windows Pictures folder.
save_dir: ""

# Link put on the clipboard after an upload.
#   $1 = file name without extension, $2 = file name with extension.
# Screenshot uploads use a generated name; Explorer uploads use the selected file name.
link_template: "https://example.com/loc/$1"

# UI theme: auto follows the Windows app theme; light or dark forces a theme.
theme: auto

editor:
  color: "#FF4000"               # default annotation color (#RRGGBB or #AARRGGBB)
  size: 4                        # default line width (1-10, fractional values supported)
  font: "Segoe UI"
  font_size: 18                  # text size in px at 100% scaling
  selection_dim: 0.45            # darkness outside the selection (0-1)
  dim: 0.5                       # darkness of "Alt = dim surrounding" (0-1)
  fill_opacity: 1.0              # opacity of "Ctrl = fill with border color" (0-1)
  pixelate_size: 6               # pixelate block size in px at 100% scaling
  callout_background: "#F0FFFFFF" # background of "text with arrow" boxes (#AARRGGBB)
  callout_border: 2              # border/arrow width of "text with arrow" boxes (px)

sftp:
  host: ""                       # e.g. "example.com" (empty = upload disabled)
  port: 22
  user: ""
  # Private key file (OpenSSH format, ed25519 recommended). Empty = use
  # %USERPROFILE%\.ssh\id_ed25519 when it exists, otherwise the ssh-agent (Windows OpenSSH agent).
  private_key: ""
  key_passphrase: ""             # only for encrypted key files
  known_hosts: ""                # empty = %USERPROFILE%\.ssh\known_hosts
  accept_new_host_key: false     # true = trust a host that is not in known_hosts yet
  remote_dir: "/var/www/uploads"
  # SSH algorithms, most preferred first. The defaults prefer post-quantum hybrid key exchange
  # (mlkem768x25519-sha256, OpenSSH 9.9+) and post-quantum / ed25519 host keys.
  # Remove classic algorithms from these lists to refuse non post-quantum connections.
  key_exchanges:
    - mlkem768x25519-sha256
    - curve25519-sha256
    - curve25519-sha256@libssh.org
    - ecdh-sha2-nistp256
    - ecdh-sha2-nistp384
    - ecdh-sha2-nistp521
  host_key_algorithms:
    - ssh-mldsa44-ed25519
    - ssh-mldsa-65
    - ssh-mldsa-87
    - ssh-mldsa-44
    - ssh-ed25519
    - sk-ssh-ed25519@openssh.com
    - rsa-sha2-512
    - rsa-sha2-256
    - ecdsa-sha2-nistp256
    - ecdsa-sha2-nistp384
    - ecdsa-sha2-nistp521
  ciphers:
    - chacha20-poly1305@openssh.com
    - aes256-gcm@openssh.com
    - aes128-gcm@openssh.com
    - aes256-ctr
    - aes192-ctr
    - aes128-ctr
`

// DefaultConfig returns the built-in defaults.
func DefaultConfig() *Config {
	cfg := &Config{}
	if err := yaml.Unmarshal([]byte(defaultConfigYAML), cfg); err != nil {
		panic("snip: invalid default config: " + err.Error())
	}
	return cfg
}

// LoadConfig reads path, falling back to defaults for missing keys. Missing files are created.
func LoadConfig(path string) (cfg *Config, created bool, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, false, err
		}
		if werr := os.WriteFile(path, []byte(defaultConfigYAML), 0o644); werr != nil {
			return nil, false, fmt.Errorf("write %s: %w", path, werr)
		}
		return DefaultConfig(), true, nil
	}
	cfg = DefaultConfig()
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err != nil {
		return DefaultConfig(), false, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := cfg.normalize(); err != nil {
		return nil, false, fmt.Errorf("parse %s: %w", path, err)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, false, fmt.Errorf("parse %s: %w", path, err)
	}
	if !hasConfigKey(&document, "theme") {
		if err := appendDefaultTheme(path, data); err != nil {
			return cfg, false, fmt.Errorf("update %s to expose the theme setting: %w", path, err)
		}
	}
	return cfg, false, nil
}

func hasConfigKey(document *yaml.Node, key string) bool {
	if document.Kind != yaml.DocumentNode || len(document.Content) == 0 {
		return false
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			return true
		}
	}
	return false
}

func appendDefaultTheme(path string, data []byte) error {
	const setting = "# UI theme: auto follows the Windows app theme; light or dark forces a theme.\ntheme: auto\n"
	prefix := "\n"
	if len(data) == 0 || data[len(data)-1] == '\n' {
		prefix = ""
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	if _, err := f.Write([]byte(prefix + "\n" + setting)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func (c *Config) normalize() error {
	c.Hotkey = strings.TrimSpace(c.Hotkey)
	c.Theme = strings.ToLower(strings.TrimSpace(c.Theme))
	if c.Theme == "" {
		c.Theme = "auto"
	}
	if c.Theme != "auto" && c.Theme != "light" && c.Theme != "dark" {
		return fmt.Errorf("theme %q is invalid (use auto, light, or dark)", c.Theme)
	}
	if c.LinkTemplate == "" {
		c.LinkTemplate = "https://example.com/loc/$1"
	}
	c.Editor.Color = strings.TrimSpace(c.Editor.Color)
	c.Editor.CalloutBg = strings.TrimSpace(c.Editor.CalloutBg)
	if c.Editor.Size < 1 {
		c.Editor.Size = 1
	}
	if c.Editor.Size > 10 {
		c.Editor.Size = 10
	}
	if c.Editor.FontSize < 8 {
		c.Editor.FontSize = 18
	}
	if c.Editor.PixelateSize < 1 {
		c.Editor.PixelateSize = 6
	}
	if c.Editor.SelectionDim <= 0 || c.Editor.SelectionDim >= 1 {
		c.Editor.SelectionDim = 0.45
	}
	if c.Editor.Dim <= 0 || c.Editor.Dim >= 1 {
		c.Editor.Dim = 0.5
	}
	if c.Editor.FillOpacity < 0 || c.Editor.FillOpacity > 1 {
		c.Editor.FillOpacity = 1
	}
	if c.Editor.CalloutBorder < 1 {
		c.Editor.CalloutBorder = 2
	}
	if c.SFTP.Port <= 0 {
		c.SFTP.Port = 22
	}
	return nil
}

// SFTPEnabled reports whether uploads are configured.
func (c *Config) SFTPEnabled() bool {
	return c.SFTP.Host != "" && c.SFTP.User != "" && c.SFTP.RemoteDir != ""
}

// Hotkey is a parsed global hotkey.
type Hotkey struct {
	Mods uint32
	VK   uint32
}

// Hotkey modifiers (RegisterHotKey).
const (
	ModAlt   = 0x0001
	ModCtrl  = 0x0002
	ModShift = 0x0004
	ModWin   = 0x0008
)

// ParseHotkey parses strings like "Alt+1", "Ctrl+Shift+F3" or "PrintScreen".
func ParseHotkey(s string) (Hotkey, error) {
	var hk Hotkey
	s = strings.TrimSpace(s)
	if s == "" {
		return hk, fmt.Errorf("empty hotkey")
	}
	parts := strings.Split(s, "+")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		switch strings.ToLower(p) {
		case "alt":
			hk.Mods |= ModAlt
			continue
		case "ctrl", "control":
			hk.Mods |= ModCtrl
			continue
		case "shift":
			hk.Mods |= ModShift
			continue
		case "win":
			hk.Mods |= ModWin
			continue
		}
		if i != len(parts)-1 {
			return hk, fmt.Errorf("unknown modifier %q in %q", p, s)
		}
		vk, err := parseVK(p)
		if err != nil {
			return hk, fmt.Errorf("%q: %w", s, err)
		}
		hk.VK = uint32(vk)
		return hk, nil
	}
	return hk, fmt.Errorf("hotkey %q has no key", s)
}

func parseVK(s string) (int, error) {
	u := strings.ToUpper(strings.TrimSpace(s))
	if len(u) == 1 {
		c := u[0]
		if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') {
			return int(c), nil
		}
	}
	if strings.HasPrefix(u, "F") {
		if n, err := strconv.Atoi(u[1:]); err == nil && n >= 1 && n <= 24 {
			return 0x70 + n - 1, nil
		}
	}
	switch u {
	case "PRINTSCREEN", "PRTSCN", "PRTSC", "PRINT":
		return 0x2C, nil
	case "INSERT":
		return 0x2D, nil
	case "DELETE", "DEL":
		return 0x2E, nil
	case "HOME":
		return 0x24, nil
	case "END":
		return 0x23, nil
	case "PAGEUP", "PGUP":
		return 0x21, nil
	case "PAGEDOWN", "PGDN":
		return 0x22, nil
	case "SPACE":
		return 0x20, nil
	case "TAB":
		return 0x09, nil
	}
	return 0, fmt.Errorf("unknown key %q", s)
}

// ParseColor parses #RRGGBB, RRGGBB or #AARRGGBB into 0xAARRGGBB (alpha defaults to 255).
func ParseColor(s string) (uint32, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid color %q", s)
	}
	switch len(s) {
	case 6:
		return 0xFF000000 | uint32(n), nil
	case 8:
		return uint32(n), nil
	}
	return 0, fmt.Errorf("invalid color %q (use #RRGGBB or #AARRGGBB)", s)
}

func mustColor(s string) uint32 {
	c, err := ParseColor(s)
	if err != nil {
		return 0xFFFF0000
	}
	return c
}

func (c *Config) editorColor() uint32       { return mustColor(c.Editor.Color) }
func (c *Config) calloutBackground() uint32 { return mustColor(c.Editor.CalloutBg) }
