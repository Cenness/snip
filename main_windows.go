//go:build windows

package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
)

func main() {
	cfgFlag := flag.String("config", "", "path to the YAML configuration file (default: config.yaml next to the executable)")
	printConfig := flag.Bool("print-config", false, "print the default configuration file and exit")
	uploadFile := flag.String("upload-file", "", "upload the specified file using the configured SFTP destination")
	showVersion := flag.Bool("version", false, "print the application version and exit")
	showHelp := flag.Bool("help", false, "display this help and exit")
	showShortHelp := flag.Bool("h", false, "display this help and exit")
	flag.Parse()
	if *showHelp || *showShortHelp {
		if err := withConsoleOutput(writeHelp, "Run snip.exe --help from a terminal to list the available options."); err != nil {
			showMessageBox("write help: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		return
	}
	if *showVersion {
		if err := withConsoleOutput(writeVersion, versionText()); err != nil {
			showMessageBox("write version: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		return
	}
	if *printConfig {
		writeConfig := func(w io.Writer) error {
			_, err := io.WriteString(w, defaultConfigYAML)
			return err
		}
		if err := withConsoleOutput(writeConfig, "Run snip.exe --print-config from a terminal to print the default configuration."); err != nil {
			showMessageBox("write config: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		return
	}

	exe, err := os.Executable()
	if err != nil {
		exe = "."
	}
	exeDir := filepath.Dir(exe)
	cfgPath := *cfgFlag
	if cfgPath == "" {
		cfgPath = filepath.Join(exeDir, "config.yaml")
	}
	initLog(filepath.Join(exeDir, "snip.log"))

	cfg, created, err := LoadConfig(cfgPath)
	if err != nil {
		logf("config: %v", err)
	}
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if *uploadFile != "" {
		if err != nil {
			showMessageBox("Configuration error: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		if err := runShellFileUpload(cfg, *uploadFile); err != nil {
			showMessageBox("Upload failed: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		return
	}
	if err := updateShellUploadVerb(exe, cfgPath, cfg); err != nil {
		logf("shell upload menu: %v", err)
	}
	os.Exit(runWindows(cfg, cfgPath, created && err == nil, err))
}
