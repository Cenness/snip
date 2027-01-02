package main

import "testing"

func TestThemeTokensAndAutoSelection(t *testing.T) {
	light, err := themeForMode("light", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := light.Color(ColorAppBG); got != 0xFFF5F6FA {
		t.Fatalf("light app background = %08x, want source neutral-10", got)
	}
	if got := light.Color(ColorPrimary50); got != 0xFF009ECC {
		t.Fatalf("light primary-50 = %08x, want Loveship sky-50", got)
	}
	if got := light.Color(ColorCritical60); got != 0xFFE22A2A {
		t.Fatalf("light critical-60 = %08x, want fire-60", got)
	}
	if got := light.Font(FontBody); got != (FontSpec{Family: "Segoe UI", Size: 14, Weight: 400}) {
		t.Fatalf("body font = %+v", got)
	}

	dark, err := themeForMode("dark", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := dark.Color(ColorAppBG); got != 0xFF1D1E26 {
		t.Fatalf("dark app background = %08x", got)
	}
	if got := dark.Color(ColorPrimary50); got != 0xFF008ACE {
		t.Fatalf("dark primary-50 = %08x", got)
	}
	if got := dark.Color(ColorCritical60); got != 0xFFE56248 {
		t.Fatalf("dark critical-60 = %08x", got)
	}

	autoLight, err := themeForMode("auto", true)
	if err != nil || autoLight.Name != light.Name {
		t.Fatalf("auto light theme = %q, err=%v", autoLight.Name, err)
	}
	autoDark, err := themeForMode("auto", false)
	if err != nil || autoDark.Name != dark.Name {
		t.Fatalf("auto dark theme = %q, err=%v", autoDark.Name, err)
	}
	if _, err := themeForMode("system", true); err == nil {
		t.Fatal("unknown theme mode should fail")
	}
}

func TestScalePx(t *testing.T) {
	for _, tc := range []struct {
		value int
		scale float64
		want  int
	}{
		{24, 1, 24},
		{24, 1.5, 36},
		{3, 1.5, 5},
		{12, 0, 12},
	} {
		if got := scalePx(tc.value, tc.scale); got != tc.want {
			t.Errorf("scalePx(%d, %v) = %d, want %d", tc.value, tc.scale, got, tc.want)
		}
	}
}
