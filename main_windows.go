//go:build windows

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	cfgFlag := flag.String("config", "", "path to the YAML configuration file (default: config.yaml next to the executable)")
	printConfig := flag.Bool("print-config", false, "print the default configuration file and exit")
	flag.Parse()
	if *printConfig {
		if _, err := os.Stdout.WriteString(defaultConfigYAML); err != nil {
			fmt.Fprintf(os.Stderr, "write config: %v\n", err)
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
	os.Exit(runWindows(cfg, cfgPath, created && err == nil, err))
}
