package main

import "testing"

func TestToolbarPlaceKeepsDragHandleOnScreen(t *testing.T) {
	font := NewFont("Segoe UI", 12, false, 0)
	defer font.Close()

	var tb Toolbar
	tb.Min, tb.Max, tb.Value = 1, 10, 4
	tb.Layout(1, font, font)
	screen := Rect{0, 0, 1000, 640}
	tb.Place(Rect{850, 100, 990, 250}, true, screen, screen)

	if tb.Rect.X0 < screen.X0 || tb.Tab.X0 < screen.X0 || tb.Tab.X1 > screen.X1 {
		t.Fatalf("toolbar or drag handle is outside screen bounds: toolbar=%+v tab=%+v", tb.Rect, tb.Tab)
	}
	if tb.items[0].Rect.X0 < tb.Rect.X0 || tb.items[len(tb.items)-1].Rect.X1 > tb.Rect.X1 {
		t.Fatalf("toolbar controls are not positioned inside the toolbar: %+v", tb.items)
	}

	before := tb.items[0].Rect
	tb.moveTo(tb.Rect.X0+10, tb.Rect.Y0+5)
	if got, want := tb.items[0].Rect, before.Translate(10, 5); got != want {
		t.Fatalf("moving toolbar did not move controls: got %+v, want %+v", got, want)
	}
}
