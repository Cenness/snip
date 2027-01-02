package main

import "testing"

func TestDropdownMenuLayoutNavigationAndRender(t *testing.T) {
	font := NewFont("Segoe UI", 14, false, 0)
	defer font.Close()
	theme := LightTheme()
	items := []DropdownItem{
		{Command: 1, Label: "Undo", Shortcut: "Ctrl+Z", Enabled: false},
		{Separator: true},
		{Command: 3, Label: "Copy image", Shortcut: "Ctrl+C", Enabled: true},
		{Command: 4, Label: "Save image", Shortcut: "Ctrl+S", Enabled: true},
	}
	menu := NewDropdownMenu(items, 10, 10, Rect{0, 0, 500, 400}, font, theme, 1)
	if got, want := menu.Items[2].Rect.H(), 36; got != want {
		t.Fatalf("menu row height = %d, want %d", got, want)
	}
	if got := menu.MoveHover(1); got != 2 {
		t.Fatalf("first keyboard hover = %d, want enabled row 2", got)
	}
	r := menu.Items[2].Rect
	if got := menu.ItemAt(r.X0+1, r.Y0+1); got != 2 {
		t.Fatalf("menu hit test = %d, want row 2", got)
	}
	if got := menu.MoveHover(1); got != 3 {
		t.Fatalf("next keyboard hover = %d, want row 3", got)
	}

	img := NewImg(500, 400)
	for i := range img.Pix {
		img.Pix[i] = 0xFFFFFFFF
	}
	menu.Draw(NewCanvas(img))
	x, y := menu.Items[3].Rect.X0+4, menu.Items[3].Rect.Y0+menu.Items[3].Rect.H()/2
	if got, want := img.Pix[y*img.W+x], theme.Color(ColorNeutral10); got != want {
		t.Fatalf("hover fill = %08x, want %08x", got, want)
	}

	menu150 := NewDropdownMenu(items, 0, 0, Rect{0, 0, 1000, 800}, font, theme, 1.5)
	if got, want := menu150.Items[2].Rect.H(), 54; got != want {
		t.Fatalf("150%% menu row height = %d, want %d", got, want)
	}
}
