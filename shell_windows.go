//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"
)

const shellUploadVerbKey = `Software\Classes\*\shell\snip-upload`

func updateShellUploadVerb(executable, configPath string, cfg *Config) error {
	if !cfg.SFTPEnabled() {
		return removeShellUploadVerb()
	}
	verb, _, err := registry.CreateKey(registry.CURRENT_USER, shellUploadVerbKey, registry.SET_VALUE|registry.CREATE_SUB_KEY)
	if err != nil {
		return fmt.Errorf("create shell menu key: %w", err)
	}
	defer verb.Close()
	if err := verb.SetStringValue("", "Upload to "+cfg.SFTP.Host); err != nil {
		return fmt.Errorf("set shell menu label: %w", err)
	}
	command, _, err := registry.CreateKey(verb, "command", registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create shell menu command: %w", err)
	}
	defer command.Close()
	line := `"` + executable + `" --config "` + configPath + `" --upload-file "%1"`
	if err := command.SetStringValue("", line); err != nil {
		return fmt.Errorf("set shell menu command: %w", err)
	}
	notifyShellAssociationsChanged()
	return nil
}

func removeShellUploadVerb() error {
	removed := false
	for _, key := range []string{shellUploadVerbKey + `\command`, shellUploadVerbKey} {
		if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil {
			if errors.Is(err, registry.ErrNotExist) {
				continue
			}
			return fmt.Errorf("remove shell menu key %s: %w", key, err)
		}
		removed = true
	}
	if removed {
		notifyShellAssociationsChanged()
	}
	return nil
}

func runShellFileUpload(cfg *Config, path string) error {
	if !cfg.SFTPEnabled() {
		return errors.New("SFTP is not configured")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("read selected file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("selected path is not a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read selected file: %w", err)
	}
	name := GenerateFileName(time.Now())
	ext := filepath.Ext(path)
	fileName := name + ext
	remote, err := NewUploader(cfg.SFTP).UploadFile(data, fileName)
	if err != nil {
		return err
	}
	link := cfg.BuildFileLink(name, ext)
	if err := setClipboardText(0, link); err != nil {
		return fmt.Errorf("uploaded %s but clipboard failed: %w", remote, err)
	}
	showMessageBox("Uploaded "+remote+"\nLink copied to clipboard:\n"+link, mbIconInformation)
	return nil
}
