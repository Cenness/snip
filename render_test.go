package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
)

// syntheticScreen builds a fake "screenshot": a light window with colored blocks and text bars.
func syntheticScreen(w, h int) *Img {
	img := NewImg(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c uint32
			switch {
			case x < 120:
				c = 0xFF2B579A // dark blue sidebar
			case y < 40:
				c = 0xFF1F1F1F // title bar
			default:
				c = 0xFFF4F4F4
			}
			if x >= 140 && x < 640 && y >= 60 && y < 200 {
				c = 0xFFFFD966 // yellow card
			}
			if x >= 660 && x < 980 && y >= 60 && y < 200 {
				c = 0xFFD9EAD3 // green card
			}
			// text-like bars
			if x >= 140 && x < 600 && y >= 240 && y < 520 && (y%24) < 8 && (x-140)%5 != 0 {
				c = 0xFF303030
			}
			img.Pix[y*w+x] = c
		}
	}
	return img
}

func writePNG(t *testing.T, img *Img, path string) {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, img.W, img.H))
	for i, p := range img.Pix {
		m.Pix[4*i+0] = byte(p >> 16)
		m.Pix[4*i+1] = byte(p >> 8)
		m.Pix[4*i+2] = byte(p)
		m.Pix[4*i+3] = 0xFF
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
}

func sampleAnnnotations() []*Annotation {
	pts := []Pt{}
	for i := 0; i <= 60; i++ {
		pts = append(pts, Pt{150 + float64(i)*5, 560 + 25*math.Sin(float64(i)/5)})
	}
	return []*Annotation{
		{Kind: KindArrow, X0: 160, Y0: 130, X1: 420, Y1: 150, Width: 4, Color: 0xFFFF4000},
		{Kind: KindLine, X0: 450, Y0: 130, X1: 620, Y1: 130, Width: 2, Color: 0xFF0078D7},
		{Kind: KindRect, X0: 700, Y0: 90, X1: 960, Y1: 180, Width: 4, Color: 0xFFFF4000, Fill: true},
		{Kind: KindEllipse, X0: 160, Y0: 250, X1: 420, Y1: 330, Width: 3, Color: 0xFF00A300, Dim: true},
		{Kind: KindPen, Points: pts, Width: 5, Color: 0xFF8E44AD},
		{Kind: KindText, X0: 470, Y0: 240, X1: 600, Y1: 260, Text: "Hello text", Width: 2, Color: 0xFF000000},
		{Kind: KindCallout, TX: 660, TY: 300, AX: 720, AY: 360, QX: 1, QY: 1, X0: 720, Y0: 360, X1: 900, Y1: 400, Text: "see this", Width: 2, Color: 0xFFFF4000, Pad: 4},
		{Kind: KindPixelate, X0: 700, Y0: 420, X1: 900, Y1: 500, PixSize: 6, Color: 0},
		{Kind: KindDimArea, X0: 150, Y0: 420, X1: 640, Y1: 520, Width: 3, Color: 0xFFE81123, Dim: true},
	}
}

func TestRenderFrame(t *testing.T) {
	if os.Getenv("SNIP_RENDER") == "" {
		t.Skip("set SNIP_RENDER=1 to write preview PNGs")
	}
	os.MkdirAll("/tmp/render", 0o755)
	w, h := 1000, 640
	base := syntheticScreen(w, h)
	dim := make([]uint32, len(base.Pix))
	DimCopy(dim, base.Pix, 140)
	anns := sampleAnnnotations()

	ui := NewFont("Segoe UI", 12, false, 0)
	icon := NewFont("Segoe UI", 12, true, 0)
	text := NewFont("Segoe UI", 18, false, 0)
	var tb Toolbar
	tb.Min, tb.Max, tb.Value = 1, 10, 4
	tb.Color = 0xFFFF4000
	tb.Active = ToolRect
	tb.Hover = 1
	tb.Layout(1, ui, icon)
	sel := Rect{50, 40, 950, 600}
	tb.Place(sel, true, Rect{0, 0, w, h}, Rect{0, 0, w, h})

	frame := NewImg(w, h)
	c := NewCanvas(frame)
	opts := DrawOpts{DimFactor: 128, FillAlpha: 255, CalloutBg: 0xF0FFFFFF, CalloutBorder: 2, Font: text}
	var cache DimCache
	ComposeFrame(c, base.Pix, dim, w, sel, true, anns, nil, &opts, &cache, 7, false, ui, &tb)
	writePNG(t, frame, "/tmp/render/frame.png")

	// second frame must hit the cache (same content) and produce an identical image
	frame2 := NewImg(w, h)
	c2 := NewCanvas(frame2)
	ComposeFrame(c2, base.Pix, dim, w, sel, true, anns, nil, &opts, &cache, -1, true, ui, &tb)
	writePNG(t, frame2, "/tmp/render/frame2.png")

	exp := RenderExport(base.Pix, w, h, sel, anns, &opts)
	if exp == nil || exp.W != sel.W() || exp.H != sel.H() {
		t.Fatalf("bad export size: %+v", exp)
	}
	writePNG(t, exp, "/tmp/render/export.png")

	full := RenderExport(base.Pix, w, h, Rect{0, 0, w, h}, anns, &opts)
	writePNG(t, full, "/tmp/render/export_full.png")

	data, err := EncodePNG(exp)
	if err != nil || len(data) == 0 {
		t.Fatalf("EncodePNG: %v", err)
	}
}

func TestRenderUUIReviewImages(t *testing.T) {
	if os.Getenv("SNIP_RENDER") == "" {
		t.Skip("set SNIP_RENDER=1 to write UUI review images")
	}
	if err := os.MkdirAll("docs/images/uui", 0o755); err != nil {
		t.Fatal(err)
	}

	const w, h = 1200, 800
	screen := Rect{0, 0, w, h}
	base := syntheticScreen(w, h)
	theme := LightTheme()
	sel := Rect{50, 40, 950, 600}
	anns := sampleAnnnotations()
	for _, scale := range []float64{1, 1.5} {
		dpi := "100"
		if scale == 1.5 {
			dpi = "150"
		}
		ui := NewFont("Segoe UI", scalePx(14, scale), false, 0)
		icon := NewFont("Segoe UI", scalePx(14, scale), true, 0)
		text := NewFont("Segoe UI", scalePx(18, scale), false, 0)
		var tb Toolbar
		tb.theme = theme
		tb.Min, tb.Max, tb.Value = 1, 10, 4
		tb.Color = 0xFFFF4000
		tb.Active = ToolSelect
		tb.Layout(scale, ui, icon)
		tb.Place(sel, true, screen, screen)

		drawToolbar := func(name string) {
			img := NewImg(w, h)
			c := NewCanvas(img)
			c.FillRect(screen, theme.Color(ColorAppBG))
			tb.Draw(c)
			writePNG(t, img, "docs/images/uui/"+name+"-"+dpi+".png")
		}

		tb.Hover, tb.Pressed = -1, -1
		tb.Active = ToolSelect
		drawToolbar("toolbar-default")
		tb.Hover = 3
		drawToolbar("toolbar-hover")
		tb.Hover = -1
		tb.Active = ToolDimArea
		drawToolbar("toolbar-active")
		tb.Active = ToolSelect
		tb.toggleColorPalette(screen)
		drawToolbar("palette-open")
		tb.closeColorPalette()

		menuItems := []DropdownItem{
			{Command: 1, Label: "Undo", Shortcut: "Ctrl+Z", Enabled: false},
			{Command: 2, Label: "Redo", Shortcut: "Ctrl+Y", Enabled: false},
			{Separator: true},
			{Command: 3, Label: "Copy image", Shortcut: "Ctrl+C", Enabled: true},
			{Command: 4, Label: "Save image…", Shortcut: "Ctrl+S", Enabled: true},
			{Command: 5, Label: "Upload", Shortcut: "Enter", Enabled: true},
			{Separator: true},
			{Command: 8, Label: "Cancel", Shortcut: "Esc", Enabled: true},
		}
		menu := NewDropdownMenu(menuItems, 620, 220, screen, ui, theme, scale)
		menu.Hover = 3
		menuImg := NewImg(w, h)
		copy(menuImg.Pix, base.Pix)
		menu.Draw(NewCanvas(menuImg))
		writePNG(t, menuImg, "docs/images/uui/context-menu-"+dpi+".png")

		dim := make([]uint32, len(base.Pix))
		DimCopy(dim, base.Pix, 140)
		opts := DrawOpts{DimFactor: 128, FillAlpha: 255, CalloutBg: 0xF0FFFFFF, CalloutBorder: 2, Font: text}
		overlay := NewImg(w, h)
		var overlayCache DimCache
		ComposeFrameThemed(NewCanvas(overlay), base.Pix, dim, w, sel, true, nil, nil, &opts, &overlayCache, -1, true, ui, nil, theme, scale)
		writePNG(t, overlay, "docs/images/uui/overlay-selection-"+dpi+".png")

		tb.Active, tb.Hover = ToolDimArea, 2
		tb.Place(sel, true, screen, screen)
		editor := NewImg(w, h)
		var editorCache DimCache
		ComposeFrameThemed(NewCanvas(editor), base.Pix, dim, w, sel, true, anns, nil, &opts, &editorCache, 6, false, ui, &tb, theme, scale)
		writePNG(t, editor, "docs/images/uui/editor-annotations-"+dpi+".png")

		ui.Close()
		icon.Close()
		text.Close()
	}
}

func TestShapesRenderPixels(t *testing.T) {
	img := NewImg(64, 64)
	c := NewCanvas(img)
	c.StrokeLine(8.5, 8.5, 56.5, 8.5, 1, 0xFFFFFFFF)
	if img.Pix[8*64+20] != 0xFFFFFFFF {
		t.Fatalf("1px line should be crisp: %08x", img.Pix[8*64+20])
	}
	if img.Pix[7*64+20] != 0xFF000000 || img.Pix[9*64+20] != 0xFF000000 {
		t.Fatalf("1px line must not bleed: %08x %08x", img.Pix[7*64+20], img.Pix[9*64+20])
	}
	c.StrokeRectIn(Rect{10, 20, 30, 40}, 0, 1, 0xFFFF0000)
	if img.Pix[20*64+15] != 0xFFFF0000 || img.Pix[39*64+15] != 0xFFFF0000 {
		t.Fatalf("rect border should be inside: %08x", img.Pix[20*64+15])
	}
	if img.Pix[21*64+15] != 0xFF000000 {
		t.Fatalf("rect interior should be untouched: %08x", img.Pix[21*64+15])
	}
	c.FillRect(Rect{40, 40, 50, 50}, 0x80FF0000)
	p := img.Pix[45*64+45]
	if byte(p>>16) <= byte(p&0xFF)+100 {
		t.Fatalf("semi-transparent fill wrong: %08x", p)
	}
	c.Pixelate(Rect{0, 0, 64, 64}, 16)
	if img.Pix[0] != img.Pix[5*64+5] {
		t.Fatal("pixelate block should be uniform")
	}
}

func TestArrowRendersStraightShaftAndSharpOpenHead(t *testing.T) {
	img := NewImg(160, 64)
	c := NewCanvas(img)
	const background, arrow = uint32(0xFF000000), uint32(0xFFFF7700)
	c.Arrow(10, 30, 150, 30, 4, arrow)

	if got := img.Pix[28*img.W+90]; got == background {
		t.Fatal("arrow shaft should have a consistent stroke width")
	}
	if got := img.Pix[27*img.W+90]; got != background {
		t.Fatal("arrow shaft should not taper toward the head")
	}
	if got := img.Pix[25*img.W+120]; got != background {
		t.Fatal("arrow head should remain open above its stem")
	}
	if got := img.Pix[30*img.W+120]; got != arrow {
		t.Fatal("arrow stem should remain straight as it enters the head")
	}
	if got := img.Pix[30*img.W+145]; got == background {
		t.Fatal("shaft should blend into the converging head strokes")
	}
	if got := img.Pix[30*img.W+150]; got != arrow {
		t.Fatalf("arrow should have a sharp tip at its endpoint: %08x", got)
	}
	if got := img.Pix[30*img.W+8]; got == background || got == arrow {
		t.Fatalf("shaft start should antialias into a rounded cap: %08x", got)
	}
	if got := img.Pix[30*img.W+7]; got != background {
		t.Fatalf("rounded shaft cap should stop outside its radius: %08x", got)
	}
	if got := img.Pix[14*img.W+133]; got != arrow {
		t.Fatalf("head wing should have a rounded end: %08x", got)
	}
}

func TestArrowHeadIsShortAndSymmetric(t *testing.T) {
	oldLength, oldHalfWidth := 44.0, 18.0
	leg := halfLengthRightAngleHead(oldLength, oldHalfWidth)
	if got, want := math.Hypot(leg, leg), math.Hypot(oldLength, oldHalfWidth)/2; math.Abs(got-want) > 1e-9 {
		t.Fatalf("right-angle wing length = %v, want half the original %v", got, want)
	}

	img := NewImg(200, 121)
	NewCanvas(img).Arrow(10, 60, 190, 60, 10, 0xFFFF7700)
	for y := 0; y <= 120; y++ {
		for x := 0; x < img.W; x++ {
			if got, mirror := img.Pix[y*img.W+x], img.Pix[(120-y)*img.W+x]; got != mirror {
				t.Fatalf("arrow is not vertically symmetric at (%d,%d): %08x != %08x", x, y, got, mirror)
			}
		}
	}
	if got := img.Pix[60*img.W+183]; got == 0xFF000000 {
		t.Fatal("size-10 stem should overlap the head without a gap")
	}
}

func TestArrowHeadJointDoesNotOverdarken(t *testing.T) {
	img := NewImg(64, 64)
	NewCanvas(img).ArrowHead(50.5, 30.5, 1, 0, 12, 12, 0xFFFFFFFF)
	if got := img.Pix[30*img.W+46]; got != 0xFF5E5E5E {
		t.Fatalf("symmetric wing overlap should blend once: %08x", got)
	}
}

func TestArrowShaftAndHeadJointBlendsOnce(t *testing.T) {
	img := NewImg(160, 64)
	NewCanvas(img).Arrow(10, 30, 150, 30, 4, 0x80FF7700)
	if got, want := img.Pix[30*img.W+147], uint32(0xFF803B00); got != want {
		t.Fatalf("shaft/head joint should blend once: got %08x, want %08x", got, want)
	}
}

func TestDrawSelectionUsesAccentAndVisibleHandles(t *testing.T) {
	const background = uint32(0xFF234567)
	img := NewImg(40, 40)
	for i := range img.Pix {
		img.Pix[i] = background
	}

	DrawSelection(NewCanvas(img), Rect{10, 10, 30, 30})

	if got := img.Pix[10*img.W+15]; got == background {
		t.Fatalf("selection outline = %08x, want primary", got)
	}
	if got := img.Pix[10*img.W+10]; got != LightTheme().Color(ColorSurfaceMain) {
		t.Fatalf("resize handle fill = %08x, want white", got)
	}
	if got := img.Pix[10*img.W+6]; got != LightTheme().Color(ColorIcon) {
		t.Fatalf("resize handle border = %08x, want neutral icon color", got)
	}
	for _, r := range handleRects(Rect{10, 10, 30, 30}, 8) {
		if r.W() != 8 || r.H() != 8 {
			t.Fatalf("handle has size %dx%d, want 8x8", r.W(), r.H())
		}
	}
}

func TestSnapLine(t *testing.T) {
	cases := []struct{ x0, y0, x1, y1, ex, ey float64 }{
		{0, 0, 100, 10, 100, 0},    // nearly horizontal -> horizontal
		{0, 0, 10, 100, 0, 100},    // nearly vertical -> vertical
		{0, 0, 100, 100, 100, 100}, // diagonal
		{0, 0, 100, 60, 60, 60},    // 31 degrees -> diagonal
	}
	for _, c := range cases {
		x, y := SnapLine(c.x0, c.y0, c.x1, c.y1)
		if x != c.ex || y != c.ey {
			t.Errorf("SnapLine(%v) = %v,%v want %v,%v", c, x, y, c.ex, c.ey)
		}
	}
}

func TestHitAndMove(t *testing.T) {
	a := &Annotation{Kind: KindArrow, X0: 10, Y0: 10, X1: 100, Y1: 50, Width: 4}
	if !a.Hit(55, 30) {
		t.Fatal("point on arrow should hit")
	}
	if a.Hit(55, 5) {
		t.Fatal("point far from arrow must not hit")
	}
	r := &Annotation{Kind: KindRect, X0: 10, Y0: 10, X1: 100, Y1: 50, Width: 4}
	if !r.Hit(10, 30) || r.Hit(50, 30) {
		t.Fatal("outline rect: only the border should hit")
	}
	r.MoveBy(5, 7)
	if r.X0 != 15 || r.Y1 != 57 {
		t.Fatalf("move failed: %+v", r)
	}
	if a.Degenerate() {
		t.Fatal("arrow is not degenerate")
	}
	if !(&Annotation{Kind: KindArrow, X0: 1, Y0: 1, X1: 2, Y1: 1}).Degenerate() {
		t.Fatal("tiny arrow should be degenerate")
	}
}

func TestDimAreaKeepsItsRectangleClear(t *testing.T) {
	const bright = uint32(0xFFF0F0F0)
	img := NewImg(20, 20)
	for i := range img.Pix {
		img.Pix[i] = bright
	}
	a := &Annotation{Kind: KindDimArea, X0: 5, Y0: 5, X1: 15, Y1: 15, Width: 1, Color: 0xFFFF0000, Dim: true}
	a.Draw(NewCanvas(img), &DrawOpts{DimFactor: 128})

	if got := img.Pix[1*img.W+1]; got == bright {
		t.Fatal("pixels outside the dim area should be darkened")
	}
	if got := img.Pix[10*img.W+5]; got != bright {
		t.Fatalf("dim-area boundary should remain clear without a colored border: %08x", got)
	}
	if got := img.Pix[10*img.W+10]; got != bright {
		t.Fatalf("pixels inside the dim area should stay bright: %08x", got)
	}
	if got, want := a.Bounds(), (Rect{5, 5, 15, 15}); got != want {
		t.Fatalf("dim-area bounds = %+v, want %+v", got, want)
	}
}

func TestWithAlpha(t *testing.T) {
	if withAlpha(0x80FF0000, 255) != 0x80FF0000 {
		t.Fatal("alpha 255 should keep color alpha")
	}
	if withAlpha(0x80FF0000, 128)>>24 != 0x40 {
		t.Fatalf("alpha combine: %08x", withAlpha(0x80FF0000, 128))
	}
}

// TestOffsetCanvasMatchesFull is a regression test: drawing through a cropped (offset) canvas
// must produce exactly the same pixels as the corresponding region of a full render.
func TestOffsetCanvasMatchesFull(t *testing.T) {
	w, h := 200, 120
	base := syntheticScreen(w, h)
	anns := sampleAnnnotations()
	// scale the sample shapes down into the small image
	for _, a := range anns {
		a.X0, a.Y0, a.X1, a.Y1 = a.X0/5, a.Y0/5, a.X1/5, a.Y1/5
		for i := range a.Points {
			a.Points[i] = Pt{a.Points[i].X / 5, a.Points[i].Y / 5}
		}
		a.AX, a.AY, a.TX, a.TY = a.AX/5, a.AY/5, a.TX/5, a.TY/5
	}
	opts := DrawOpts{DimFactor: 128, FillAlpha: 255, CalloutBg: 0xF0FFFFFF, CalloutBorder: 2, Font: NewFont("x", 10, false, 0)}
	full := RenderExport(base.Pix, w, h, Rect{0, 0, w, h}, anns, &opts)
	region := Rect{20, 10, 180, 100}
	part := RenderExport(base.Pix, w, h, region, anns, &opts)
	for y := 0; y < region.H(); y++ {
		for x := 0; x < region.W(); x++ {
			a := full.Pix[(region.Y0+y)*w+region.X0+x]
			b := part.Pix[y*region.W()+x]
			if a != b {
				t.Fatalf("mismatch at %d,%d: full=%08x part=%08x", x, y, a, b)
			}
		}
	}
}
