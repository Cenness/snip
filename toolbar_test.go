package main

import "testing"

func TestToolbarPlaceKeepsPanelAndControlsOnScreen(t *testing.T) {
	font := NewFont("Segoe UI", 12, false, 0)
	defer font.Close()

	var tb Toolbar
	tb.Min, tb.Max, tb.Value = 1, 10, 4
	tb.Layout(1, font, font)
	screen := Rect{0, 0, 1000, 640}
	tb.Place(Rect{850, 100, 990, 250}, true, screen, screen)

	if tb.Rect.X0 < screen.X0 || tb.Rect.X1 > screen.X1 {
		t.Fatalf("toolbar is outside screen bounds: toolbar=%+v", tb.Rect)
	}
	if tb.items[0].Rect.X0 < tb.Rect.X0 || tb.items[len(tb.items)-1].Rect.X1 > tb.Rect.X1 {
		t.Fatalf("toolbar controls are not positioned inside the toolbar: %+v", tb.items)
	}
	if got, want := tb.Rect.X1-tb.items[len(tb.items)-1].Rect.X1, scalePx(6, 1); got != want {
		t.Fatalf("toolbar trailing padding = %d, want %d", got, want)
	}

	before := tb.items[0].Rect
	tb.moveTo(tb.Rect.X0+10, tb.Rect.Y0+5)
	if got, want := tb.items[0].Rect, before.Translate(10, 5); got != want {
		t.Fatalf("moving toolbar did not move controls: got %+v, want %+v", got, want)
	}
}

func TestToolbarSliderSupportsFractionalValues(t *testing.T) {
	font := NewFont("Segoe UI", 12, false, 0)
	defer font.Close()
	var tb Toolbar
	tb.Min, tb.Max, tb.Value = 1, 10, 4
	tb.Layout(1, font, font)
	r := tb.items[1].Rect
	x0, x1, _ := tb.sliderGeom(r)

	if got := tb.SliderValue(r, x0); got != 1 {
		t.Fatalf("slider minimum = %g, want 1", got)
	}
	if got := tb.SliderValue(r, x0+(x1-x0)/2); got != 5.5 {
		t.Fatalf("slider midpoint = %g, want 5.5", got)
	}
	if got := tb.SliderValue(r, x1); got != 10 {
		t.Fatalf("slider maximum = %g, want 10", got)
	}
}

func TestToolbarColorPaletteLayoutAndItems(t *testing.T) {
	font := NewFont("Segoe UI", 12, false, 0)
	defer font.Close()
	var tb Toolbar
	tb.Layout(1, font, font)
	screen := Rect{0, 0, 1000, 640}
	tb.Place(Rect{}, false, screen, screen)
	tb.toggleColorPalette(screen)

	if !tb.paletteOpen || tb.paletteRect.Empty() {
		t.Fatal("color button should open a non-empty palette")
	}

	if got := tb.colorPaletteItemAt(tb.paletteRect.X0, tb.paletteRect.Y0); got != -1 {
		t.Fatalf("palette padding should not select a color: %d", got)
	}
	for i := 0; i < 10; i++ {
		cell := tb.colorPaletteCell(i)
		x, y := cell.Center()
		if got := tb.colorPaletteItemAt(x, y); got != i {
			t.Fatalf("palette cell %d maps to item %d", i, got)
		}
	}
	img := NewImg(screen.W(), screen.H())
	tb.Draw(NewCanvas(img))
	swatchX, swatchY := tb.colorPaletteCell(0).Center()
	if got := img.Pix[swatchY*img.W+swatchX]; got != colorPalette[0] {
		t.Fatalf("first default swatch rendered as %08x, want %08x", got, colorPalette[0])
	}
	if got := colorPalette[0]; got != 0xFFF10B19 {
		t.Fatalf("unexpected default red swatch: %08x", got)
	}

	tb.moveTo(tb.Rect.X0+25, tb.Rect.Y0+10)
	x, y := tb.colorPaletteCell(9).Center()
	if got := tb.colorPaletteItemAt(x, y); got != 9 {
		t.Fatalf("native picker item after moving toolbar = %d, want 9", got)
	}
	tb.closeColorPalette()
	if got := tb.colorPaletteItemAt(tb.paletteRect.X0, tb.paletteRect.Y0); got != -1 {
		t.Fatalf("closed palette should not receive clicks: %d", got)
	}
	tb.toggleColorPalette(screen)
	tb.toggleColorPalette(screen)
	if tb.paletteOpen || !tb.paletteRect.Empty() {
		t.Fatal("toggling the palette closed should clear its hit area")
	}
}

func TestToolbarUsesUUISizesAtMixedDPI(t *testing.T) {
	font := NewFont("Segoe UI", 14, false, 0)
	defer font.Close()
	for _, scale := range []float64{1, 1.5} {
		var tb Toolbar
		tb.theme = LightTheme()
		tb.Min, tb.Max, tb.Value = 1, 10, 4
		tb.Layout(scale, font, font)
		if got, want := tb.Rect.H(), scalePx(48, scale); got != want {
			t.Errorf("toolbar height at %g DPI = %d, want %d", scale, got, want)
		}
		tool := tb.items[2].Rect
		if got, want := tool.W(), scalePx(36, scale); got != want {
			t.Errorf("IconButton width at %g DPI = %d, want %d", scale, got, want)
		}
		tb.Place(Rect{}, false, Rect{0, 0, 1600, 1000}, Rect{0, 0, 1600, 1000})
		tb.toggleColorPalette(Rect{0, 0, 1600, 1000})
		cell := tb.colorPaletteCell(0)
		if got, want := cell.W(), scalePx(24, scale); got != want {
			t.Errorf("palette swatch width at %g DPI = %d, want %d", scale, got, want)
		}
		next := tb.colorPaletteCell(1)
		if got, want := next.X0-cell.X1, scalePx(6, scale); got != want {
			t.Errorf("palette gap at %g DPI = %d, want %d", scale, got, want)
		}
	}
}
