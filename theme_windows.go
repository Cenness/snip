//go:build windows

package main

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

func resolveConfiguredTheme(mode string) (Theme, error) {
	switch mode {
	case "light":
		return LightTheme(), nil
	case "dark":
		return DarkTheme(), nil
	case "auto":
	default:
		return Theme{}, fmt.Errorf("invalid theme %q (use auto, light, or dark)", mode)
	}

	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return LightTheme(), fmt.Errorf("read Windows app theme: %w", err)
	}
	defer key.Close()
	value, valueType, err := key.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return LightTheme(), fmt.Errorf("read AppsUseLightTheme: %w", err)
	}
	if valueType != registry.DWORD {
		return LightTheme(), fmt.Errorf("AppsUseLightTheme has registry type %d, want DWORD", valueType)
	}
	return themeForMode(mode, value != 0)
}
