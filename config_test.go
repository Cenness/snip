package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Hotkey != "Alt+1" || cfg.LinkTemplate != "https://example.com/loc/$1" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.Theme != "auto" {
		t.Fatalf("theme default = %q, want auto", cfg.Theme)
	}
	if len(cfg.SFTP.KeyExchanges) == 0 || cfg.SFTP.KeyExchanges[0] != "mlkem768x25519-sha256" {
		t.Fatalf("PQ key exchange should be preferred: %v", cfg.SFTP.KeyExchanges)
	}
	if cfg.SFTP.HostKeyAlgorithms[0] != "ssh-mldsa44-ed25519" {
		t.Fatalf("unexpected host key preference: %v", cfg.SFTP.HostKeyAlgorithms)
	}
	if c := mustColor(cfg.Editor.Color); c != 0xFFFF4000 {
		t.Fatalf("color parse: %08x", c)
	}
}

func TestLoadConfigTheme(t *testing.T) {
	for _, mode := range []string{"auto", "light", "dark"} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		data := []byte("theme: " + mode + "\n")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, _, err := LoadConfig(path)
		if err != nil || cfg.Theme != mode {
			t.Fatalf("LoadConfig theme %q: cfg=%+v err=%v", mode, cfg, err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != string(data) {
			t.Fatalf("LoadConfig changed explicit theme config: data=%q err=%v", got, err)
		}
	}

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("theme: sepia\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "theme") {
		t.Fatalf("invalid theme should be reported, got %v", err)
	}
}

func TestLoadConfigAddsThemeToExistingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := []byte("hotkey: Ctrl+Shift+F3\neditor:\n  size: 7.5\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, created, err := LoadConfig(path)
	if err != nil || created || cfg.Theme != "auto" {
		t.Fatalf("LoadConfig: created=%v cfg=%+v err=%v", created, cfg, err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), string(original)) || !strings.Contains(string(got), "\ntheme: auto\n") {
		t.Fatalf("existing config was not preserved and updated: %q", got)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	in := "hotkey: Ctrl+Shift+F3\nlink_template: \"https://x/$2\"\neditor:\n  size: 7.5\n  color: \"#112233\"\nsftp:\n  host: h\n  user: u\n  remote_dir: /up\n"
	if err := os.WriteFile(path, []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, created, err := LoadConfig(path)
	if err != nil || created {
		t.Fatalf("LoadConfig: created=%v err=%v", created, err)
	}
	if cfg.Hotkey != "Ctrl+Shift+F3" || cfg.LinkTemplate != "https://x/$2" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
	if cfg.Editor.Size != 7.5 || cfg.Editor.Color != "#112233" || cfg.Editor.Font != "Segoe UI" || cfg.Editor.FontSize != 18 {
		t.Fatalf("editor merge wrong: %+v", cfg.Editor)
	}
	if cfg.SFTP.Port != 22 || cfg.SFTP.RemoteDir != "/up" || len(cfg.SFTP.KeyExchanges) == 0 {
		t.Fatalf("sftp merge wrong: %+v", cfg.SFTP)
	}
	if !cfg.SFTPEnabled() {
		t.Fatal("sftp should be enabled")
	}
	if cfg.BuildLink("20260101abcdefgh") != "https://x/20260101abcdefgh.png" {
		t.Fatalf("link: %s", cfg.BuildLink("20260101abcdefgh"))
	}
	if got := cfg.BuildFileLink("20260101abcdefgh", ".zip"); got != "https://x/20260101abcdefgh.zip" {
		t.Fatalf("file link: %s", got)
	}
}

func TestLoadConfigCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg, created, err := LoadConfig(path)
	if err != nil || !created || cfg == nil {
		t.Fatalf("created=%v err=%v", created, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	// the written file must parse back
	cfg2, created2, err := LoadConfig(path)
	if err != nil || created2 || cfg2.Hotkey != "Alt+1" {
		t.Fatalf("reload: %v %v %+v", created2, err, cfg2)
	}
}

func TestLoadConfigRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("sftpp:\n  host: example.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "sftpp") {
		t.Fatalf("unknown config field should be reported, got %v", err)
	}
}

func TestLoadConfigPreservesEmptyAlgorithmLists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("sftp:\n  key_exchanges: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SFTP.KeyExchanges == nil || len(cfg.SFTP.KeyExchanges) != 0 {
		t.Fatalf("explicitly empty key exchange list was replaced: %#v", cfg.SFTP.KeyExchanges)
	}
	if len(cfg.SFTP.HostKeyAlgorithms) == 0 || len(cfg.SFTP.Ciphers) == 0 {
		t.Fatal("omitted algorithm lists should retain defaults")
	}
}

func TestParseHotkey(t *testing.T) {
	cases := []struct {
		in   string
		mods uint32
		vk   uint32
		ok   bool
	}{
		{"Alt+1", ModAlt, '1', true},
		{"alt+1", ModAlt, '1', true},
		{"Ctrl+Shift+F3", ModCtrl | ModShift, 0x72, true},
		{"Win+PrintScreen", ModWin, 0x2C, true},
		{"PrintScreen", 0, 0x2C, true},
		{"Ctrl+Alt+P", ModCtrl | ModAlt, 'P', true},
		{"Shift+PageUp", ModShift, 0x21, true},
		{"F12", 0, 0x7B, true},
		{"", 0, 0, false},
		{"Alt+", 0, 0, false},
		{"Foo+1", 0, 0, false},
		{"Alt+Nope", 0, 0, false},
		{"F25", 0, 0, false},
	}
	for _, c := range cases {
		hk, err := ParseHotkey(c.in)
		if c.ok && (err != nil || hk.Mods != c.mods || hk.VK != c.vk) {
			t.Errorf("%q => %+v %v, want mods=%#x vk=%#x", c.in, hk, err, c.mods, c.vk)
		}
		if !c.ok && err == nil {
			t.Errorf("%q should fail", c.in)
		}
	}
}

func TestParseColor(t *testing.T) {
	for in, want := range map[string]uint32{"#FF4000": 0xFFFF4000, "FF4000": 0xFFFF4000, "#80FF0000": 0x80FF0000, " #010203 ": 0xFF010203} {
		got, err := ParseColor(in)
		if err != nil || got != want {
			t.Errorf("%q => %08x %v want %08x", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "#12345", "zzzzzz", "#1234567890"} {
		if _, err := ParseColor(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestGenerateFileName(t *testing.T) {
	re := regexp.MustCompile(`^\d{8}[A-Za-z0-9_-]{8}$`)
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		n := GenerateFileName(time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC))
		if !re.MatchString(n) {
			t.Fatalf("bad name %q", n)
		}
		if !strings.HasPrefix(n, "20260131") {
			t.Fatalf("date prefix wrong: %q", n)
		}
		if seen[n] {
			t.Fatalf("duplicate name %q", n)
		}
		seen[n] = true
	}
}
