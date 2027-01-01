package main

import "math"

// Tool enumerates editor tools. The order is also the toolbar order.
type Tool int

const (
	ToolSelect Tool = iota
	ToolArrow
	ToolLine
	ToolRect
	ToolEllipse
	ToolPen
	ToolText
	ToolCallout
	ToolPixelate
	ToolCrop
)

var toolOrder = []Tool{ToolSelect, ToolArrow, ToolLine, ToolRect, ToolEllipse, ToolPen, ToolText, ToolCallout, ToolPixelate, ToolCrop}

var colorPalette = [...]uint32{
	0xFFF10B19, 0xFF2368B8, 0xFFFF6500, 0xFF111111, 0xFFF5F5F5,
	0xFFE500C5, 0xFF4FE000, 0xFFFFDD00, 0xFF929292,
}

var toolNames = map[Tool]string{
	ToolSelect: "Select", ToolArrow: "Arrow", ToolLine: "Line", ToolRect: "Rectangle", ToolEllipse: "Ellipse",
	ToolPen: "Pen", ToolText: "Text", ToolCallout: "Text with arrow", ToolPixelate: "Pixelate", ToolCrop: "Crop",
}

type tbKind int

const (
	tbColor tbKind = iota
	tbSlider
	tbTool
	tbSave
	tbUpload
	tbMenu
)

type TBItem struct {
	Kind  tbKind
	Tool  Tool
	Rect  Rect
	Label string
}

// Toolbar models the floating annotation toolbar (reference: ShareX).
type Toolbar struct {
	Rect, Tab Rect
	scale     float64
	items     []TBItem
	Min, Max  int
	Value     int
	Color     uint32
	Active    Tool
	Hover     int // index of the hovered item or -1
	Pressed   int // index of the pressed item or -1
	manual    bool
	uiFont    *Font
	iconFont  *Font
	iconMasks map[string]*TextMask
	dividers  []int

	paletteOpen  bool
	paletteRect  Rect
	paletteHover int
	screen       Rect
}

// Layout computes the item rectangles at the given DPI scale. The toolbar is positioned at (0, 0).
func (t *Toolbar) Layout(scale float64, uiFont, iconFont *Font) {
	t.scale = scale
	t.uiFont, t.iconFont = uiFont, iconFont
	t.iconMasks = nil
	t.Hover, t.Pressed, t.paletteHover = -1, -1, -1
	t.paletteOpen = false
	t.paletteRect = Rect{}
	s := scale
	pad := int(7 * s)
	h := int(40 * s)
	x := pad

	cs := int(18 * s)
	t.items = append(t.items[:0], TBItem{Kind: tbColor, Rect: Rect{x, (h - cs) / 2, x + cs, (h-cs)/2 + cs}})
	x += cs + int(10*s)

	sw := int(88 * s)
	t.items = append(t.items, TBItem{Kind: tbSlider, Rect: Rect{x, 0, x + sw, h}})
	x += sw + int(12*s)
	t.dividers = append(t.dividers[:0], x-int(6*s))

	bs := int(30 * s)
	for _, tool := range toolOrder {
		t.items = append(t.items, TBItem{Kind: tbTool, Tool: tool, Rect: Rect{x, (h - bs) / 2, x + bs, (h-bs)/2 + bs}})
		x += bs + int(3*s)
	}
	x += int(10 * s)
	t.dividers = append(t.dividers, x-int(5*s))

	for _, b := range []struct {
		k     tbKind
		label string
	}{{tbSave, "Save"}, {tbUpload, "Upload"}} {
		tw, _ := uiFont.Measure(b.label, 0)
		bw := tw + int(20*s)
		t.items = append(t.items, TBItem{Kind: b.k, Label: b.label, Rect: Rect{x, int(5 * s), x + bw, h - int(5*s)}})
		x += bw + int(6*s)
	}

	ms := int(28 * s)
	t.items = append(t.items, TBItem{Kind: tbMenu, Rect: Rect{x, 0, x + ms, h}})
	x += ms + pad

	tabW, tabH := int(18*s), int(34*s)
	t.Rect = Rect{0, 0, x, h}
	overlap := int(2 * s)
	t.Tab = Rect{x - overlap, (h - tabH) / 2, x + tabW - overlap, (h-tabH)/2 + tabH}
}

func (t *Toolbar) moveTo(x, y int) {
	w, h := t.Rect.W(), t.Rect.H()
	tw, th := t.Tab.W(), t.Tab.H()
	dx, dy := x-t.Rect.X0, y-t.Rect.Y0
	overlap := int(2 * t.scale)
	for i := range t.items {
		t.items[i].Rect = t.items[i].Rect.Translate(dx, dy)
	}
	for i := range t.dividers {
		t.dividers[i] += dx
	}
	t.Rect = Rect{x, y, x + w, y + h}
	t.Tab = Rect{x + w - overlap, y + (h-th)/2, x + w + tw - overlap, y + (h-th)/2 + th}
	t.layoutColorPalette()
}

func (t *Toolbar) fullWidth() int {
	return t.Rect.W() + t.Tab.W() - int(2*t.scale)
}

// Place positions the toolbar below the selection (or above when there is no room),
// or at the bottom of the primary monitor when nothing is selected.
func (t *Toolbar) Place(sel Rect, hasSel bool, primary, screen Rect) {
	t.screen = screen
	if t.manual {
		return
	}
	h := t.Rect.H()
	fullW := t.fullWidth()
	gap := int(6 * t.scale)
	var x, y int
	if hasSel {
		x = (sel.X0+sel.X1)/2 - fullW/2
		y = sel.Y1 + gap
		if y+h > screen.Y1 {
			y = sel.Y0 - gap - h
		}
		if y < screen.Y0 {
			y = screen.Y0 + gap
		}
	} else {
		x = (primary.X0+primary.X1)/2 - fullW/2
		y = primary.Y1 - h - int(36*t.scale)
	}
	x = clampInt(x, screen.X0, max(screen.X1-fullW, screen.X0))
	y = clampInt(y, screen.Y0, max(screen.Y1-h, screen.Y0))
	t.moveTo(x, y)
}

func (t *Toolbar) toggleColorPalette(screen Rect) {
	if t.paletteOpen {
		t.closeColorPalette()
		return
	}
	t.screen = screen
	t.paletteOpen = true
	t.paletteHover = -1
	t.layoutColorPalette()
}

func (t *Toolbar) closeColorPalette() {
	t.paletteOpen = false
	t.paletteHover = -1
	t.paletteRect = Rect{}
}

func (t *Toolbar) layoutColorPalette() {
	if !t.paletteOpen {
		return
	}
	cellW, cellH := max(1, int(41*t.scale)), max(1, int(25*t.scale))
	gap, pad := max(1, int(5*t.scale)), max(2, int(6*t.scale))
	w := 2*pad + 5*cellW + 4*gap
	h := 2*pad + 2*cellH + gap
	colorRect := t.items[0].Rect
	x := clampInt(colorRect.X0, t.screen.X0, max(t.screen.X1-w, t.screen.X0))
	y := t.Rect.Y1 + gap
	if y+h > t.screen.Y1 {
		y = t.Rect.Y0 - gap - h
	}
	y = clampInt(y, t.screen.Y0, max(t.screen.Y1-h, t.screen.Y0))
	t.paletteRect = Rect{x, y, x + w, y + h}
}

func (t *Toolbar) colorPaletteCell(index int) Rect {
	if index < 0 || index >= 10 || t.paletteRect.Empty() {
		return Rect{}
	}
	cellW, cellH := max(1, int(41*t.scale)), max(1, int(25*t.scale))
	gap, pad := max(1, int(5*t.scale)), max(2, int(6*t.scale))
	return Rect{
		t.paletteRect.X0 + pad + index%5*(cellW+gap),
		t.paletteRect.Y0 + pad + index/5*(cellH+gap),
		t.paletteRect.X0 + pad + index%5*(cellW+gap) + cellW,
		t.paletteRect.Y0 + pad + index/5*(cellH+gap) + cellH,
	}
}

func (t *Toolbar) colorPaletteItemAt(x, y int) int {
	if !t.paletteOpen || !t.paletteRect.Contains(x, y) {
		return -1
	}
	for i := 0; i < 10; i++ {
		if t.colorPaletteCell(i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func clampInt(v, lo, hi int) int { return max(lo, min(hi, v)) }

// ItemAt returns the index of the item at the point, or -1.
func (t *Toolbar) ItemAt(x, y int) int {
	for i := range t.items {
		if t.items[i].Rect.Contains(x, y) {
			return i
		}
	}
	return -1
}

func (t *Toolbar) sliderGeom(r Rect) (x0, x1, cy int) {
	pad := int(5*t.scale) + 4
	return r.X0 + pad, r.X1 - pad, r.Y0 + r.H()/2
}

// SliderValue maps an x coordinate to a size value.
func (t *Toolbar) SliderValue(r Rect, x int) int {
	x0, x1, _ := t.sliderGeom(r)
	if x1 <= x0 {
		return t.Min
	}
	v := t.Min + (x-x0)*(t.Max-t.Min)/(x1-x0)
	return clampInt(v, t.Min, t.Max)
}

func (t *Toolbar) sliderX(r Rect) int {
	x0, x1, _ := t.sliderGeom(r)
	if t.Max <= t.Min {
		return x0
	}
	return x0 + (t.Value-t.Min)*(x1-x0)/(t.Max-t.Min)
}

func (t *Toolbar) labelMask(s string) *TextMask {
	if t.iconMasks == nil {
		t.iconMasks = map[string]*TextMask{}
	}
	m, ok := t.iconMasks[s]
	if !ok {
		m = t.uiFont.Mask(s, 0)
		t.iconMasks[s] = m
	}
	return m
}

// Draw renders the toolbar.
func (t *Toolbar) Draw(c *Canvas) {
	s := t.scale
	surface := uint32(0xF21B1E26)
	border := uint32(0xFF424956)
	c.FillRoundRect(t.Rect.Inflate(1).Translate(0, int(3*s)), 9*s, 0x38000000)
	c.FillRoundRect(t.Tab.Inflate(1).Translate(0, int(3*s)), 7*s, 0x38000000)
	c.FillRoundRect(t.Rect, 9*s, surface)
	c.StrokeRectIn(t.Rect, 9*s, 1, border)
	c.FillRoundRect(t.Tab, 7*s, surface)
	c.StrokeRectIn(t.Tab, 7*s, 1, border)

	for _, x := range t.dividers {
		c.StrokeLine(float64(x)+0.5, float64(t.Rect.Y0)+10*s, float64(x)+0.5, float64(t.Rect.Y1)-10*s, 1, 0xFF3A404B)
	}

	cx, cy := t.Tab.Center()
	for row := -1; row <= 1; row++ {
		for col := 0; col < 2; col++ {
			c.FillEllipse(float64(cx)+float64(col-1)*4*s+2*s, float64(cy)+float64(row)*4*s, 1.1*s, 1.1*s, 0xFF8F98A8)
		}
	}

	for i := range t.items {
		it := &t.items[i]
		hover := i == t.Hover || i == t.Pressed
		switch it.Kind {
		case tbColor:
			cx, cy := it.Rect.Center()
			r := float64(min(it.Rect.W(), it.Rect.H()))/2 - 2*s
			c.FillEllipse(float64(cx), float64(cy), r, r, t.Color)
			c.StrokeEllipse(float64(cx), float64(cy), r, r, 1.2*s, 0xFFBCC4D0)
		case tbSlider:
			x0, x1, cy := t.sliderGeom(it.Rect)
			tx := t.sliderX(it.Rect)
			c.StrokeLine(float64(x0), float64(cy)+0.5, float64(x1), float64(cy)+0.5, 2*s, 0xFF454C58)
			c.StrokeLine(float64(x0), float64(cy)+0.5, float64(tx), float64(cy)+0.5, 2*s, 0xFF5AA2F2)
			thumb := uint32(0xFFE6EAF0)
			if hover {
				thumb = 0xFFFFFFFF
			}
			c.FillEllipse(float64(tx), float64(cy)+0.5, 5*s, 5*s, thumb)
			c.StrokeEllipse(float64(tx), float64(cy)+0.5, 5*s, 5*s, 1*s, 0xFF448FE0)
		case tbTool:
			active := it.Tool == t.Active
			bg := uint32(0)
			if active {
				bg = 0xFF244D78
			} else if hover {
				bg = 0xFF303641
			}
			if bg != 0 {
				c.FillRoundRect(it.Rect, 6*s, bg)
				if active {
					c.StrokeRectIn(it.Rect, 6*s, 1, 0xFF438EE0)
				}
			}
			col := uint32(0xFFB8C0CE)
			if active {
				col = 0xFFFFFFFF
			}
			inset := float64(6 * s)
			drawToolIcon(c, it.Tool, float64(it.Rect.X0)+inset, float64(it.Rect.Y0)+inset, float64(it.Rect.W())-2*inset, col, t)
		case tbSave, tbUpload:
			bg := uint32(0xFF303641)
			if it.Kind == tbUpload {
				bg = 0xFF1769B0
				if hover {
					bg = 0xFF287FC8
				}
			} else if hover {
				bg = 0xFF414957
			}
			c.FillRoundRect(it.Rect, 6*s, bg)
			drawLabel(c, t.labelMask(it.Label), it.Rect, 0xFFFFFFFF)
		case tbMenu:
			cx, cy := it.Rect.Center()
			th := uint32(0xFFB8C0CE)
			if hover {
				c.FillRoundRect(it.Rect, 6*s, 0xFF303641)
				th = 0xFFFFFFFF
			}
			for k := -1; k <= 1; k++ {
				yy := float64(cy+k*int(5*s)) + 0.5
				c.StrokeLine(float64(cx)-5*s, yy, float64(cx)+5*s, yy, math.Max(1.6*s, 1), th)
			}
		}
	}
	if t.paletteOpen {
		t.drawColorPalette(c)
	}
}

func (t *Toolbar) drawColorPalette(c *Canvas) {
	r := t.paletteRect
	s := t.scale
	p := max(1, int(3*s))
	c.FillRoundRect(r.Inflate(2).Translate(0, int(2*s)), 6*s, 0x50000000)
	c.FillRoundRect(r, 5*s, 0xFF22262E)
	c.StrokeRectIn(r, 5*s, 1, 0xFF090B0F)
	for i := 0; i < 10; i++ {
		cell := t.colorPaletteCell(i)
		tile := Rect{cell.X0 + p, cell.Y0 + p, cell.X1 - p, cell.Y1 - p}
		bg := uint32(0xFF080A0D)
		border := uint32(0xFF4B515B)
		if i == t.paletteHover {
			bg = 0xFF353B46
			border = 0xFF8CA6C8
		}
		c.FillRoundRect(tile, 3*s, bg)
		c.StrokeRectIn(tile, 3*s, 1, border)
		insetX, insetY := max(2, int(7*s)), max(2, int(4*s))
		swatch := Rect{tile.X0 + insetX, tile.Y0 + insetY, tile.X1 - insetX, tile.Y1 - insetY}
		if i < len(colorPalette) {
			c.FillRoundRect(swatch, 2*s, colorPalette[i])
			if colorPalette[i] == t.Color {
				c.StrokeRectIn(swatch, 2*s, 1, 0xFFFFFFFF)
			}
		} else {
			x, y := swatch.Center()
			drawPaletteColorWheel(c, float64(x), float64(y), float64(min(swatch.W(), swatch.H()))/2-0.5*s, s)
		}
	}
}

func drawPaletteColorWheel(c *Canvas, cx, cy, radius, scale float64) {
	colors := [...]uint32{
		0xFFFF3030, 0xFFFF8A20, 0xFFFFE52E, 0xFF6CE23A,
		0xFF24D9A0, 0xFF26C9EA, 0xFF3478F6, 0xFF6548E8,
		0xFFB03CE2, 0xFFEA42B4, 0xFFF64A78, 0xFFFF3030,
	}
	for i, col := range colors {
		start := (float64(i)*30 - 90) * math.Pi / 180
		pts := []Pt{{X: cx, Y: cy}}
		for step := 0; step <= 4; step++ {
			a := start + float64(step)*math.Pi/24
			pts = append(pts, Pt{cx + math.Cos(a)*radius, cy + math.Sin(a)*radius})
		}
		c.FillPolygon(pts, col)
	}
	c.StrokeEllipse(cx, cy, radius, radius, math.Max(0.8*scale, 1), 0xFFD8DCE3)
}

func drawLabel(c *Canvas, m *TextMask, r Rect, col uint32) {
	if m == nil || m.W == 0 || m.H == 0 {
		return
	}
	cx, cy := r.Center()
	c.DrawMask(m, cx-m.W/2, cy-m.H/2, col)
}

// drawToolIcon draws the tool glyph into the square (x, y, size) using a 16x16 design grid.
func drawToolIcon(c *Canvas, tool Tool, x, y, size float64, col uint32, t *Toolbar) {
	k := size / 16
	lw := math.Max(1.4*k, 1)
	ln := func(ax, ay, bx, by, w float64) {
		c.StrokeLine(x+ax*k, y+ay*k, x+bx*k, y+by*k, w, col)
	}
	switch tool {
	case ToolSelect:
		raw := []Pt{{4, 2}, {4, 13}, {6.8, 10.4}, {8.6, 14.6}, {10.8, 13.7}, {9, 9.6}, {12.6, 9.2}}
		pts := make([]Pt, len(raw))
		for i, p := range raw {
			pts[i] = Pt{x + p.X*k + 0.5, y + p.Y*k + 0.5}
		}
		c.FillPolygon(pts, col)
	case ToolArrow:
		ax, ay, bx, by := x+3.5*k+0.5, y+12.5*k+0.5, x+12.5*k+0.5, y+3.5*k+0.5
		dx, dy := bx-ax, by-ay
		dl := math.Hypot(dx, dy)
		ux, uy := dx/dl, dy/dl
		headLength := halfLengthRightAngleHead(6.5*k, 3.2*k)
		headHalfWidth := headLength
		headStrokeWidth := math.Max(1, headHalfWidth*0.45)
		blendDepth := arrowStemBlendDepth(lw, headStrokeWidth)
		shaftX, shaftY := bx-ux*blendDepth, by-uy*blendDepth
		c.StrokeLine(ax, ay, shaftX, shaftY, lw, col)
		c.ArrowHead(bx, by, ux, uy, headLength, headHalfWidth, col)
	case ToolLine:
		ln(3.5, 12.5, 12.5, 3.5, lw)
	case ToolRect:
		c.StrokeRectIn(Rect{int(x + 2.5*k), int(y + 3.5*k), int(x + 13.5*k + 0.5), int(y + 12.5*k + 0.5)}, 0, lw, col)
	case ToolEllipse:
		c.StrokeEllipse(x+8*k, y+8*k, 5.5*k, 4.5*k, lw, col)
	case ToolPen:
		raw := []Pt{{3, 13}, {10.5, 5.5}, {13, 8}, {5.5, 15.5}, {2.5, 16}, {2, 15.5}}
		pts := make([]Pt, len(raw))
		for i, p := range raw {
			pts[i] = Pt{x + p.X*k, y + p.Y*k}
		}
		c.FillPolygon(pts, col)
		ln(11.5, 3.5, 14.5, 6.5, lw)
	case ToolText, ToolCallout:
		m := t.iconFont.Mask("Aa", 0)
		if tool == ToolText {
			drawLabel(c, m, Rect{int(x), int(y), int(x + size + 0.5), int(y + size + 0.5)}, col)
		} else {
			// text on the top left, a small arrow to the bottom right corner
			if m != nil && m.W > 0 {
				c.DrawMask(m, int(x+1*k), int(y+2*k), col)
				bx, by := x+14*k+0.5, y+14.5*k+0.5
				c.StrokeLine(float64(int(x+7*k)), float64(int(y+10*k)), bx, by, lw, col)
				c.ArrowHead(bx, by, 0.7071, 0.7071, 4.5*k, 2.4*k, col)
			}
		}
	case ToolPixelate:
		q := 3.2 * k
		gap := 1.0 * k
		for j := 0; j < 3; j++ {
			for i := 0; i < 3; i++ {
				if (i+j)%2 == 0 {
					px := x + 3*k + float64(i)*(q+gap)
					py := y + 3.5*k + float64(j)*(q+gap)
					c.FillRect(Rect{int(px), int(py), int(px + q + 0.5), int(py + q + 0.5)}, col)
				}
			}
		}
	case ToolCrop:
		ln(5.5, 1.5, 5.5, 10.5, lw)
		ln(5.5, 10.5, 14.5, 10.5, lw)
		ln(1.5, 5.5, 10.5, 5.5, lw)
		ln(10.5, 5.5, 10.5, 14.5, lw)
	}
}

// RotatedCW returns the mask rotated 90 degrees clockwise.
func (m *TextMask) RotatedCW() *TextMask {
	if m == nil || m.W == 0 || m.H == 0 {
		return m
	}
	out := &TextMask{W: m.H, H: m.W, Cov: make([]uint8, m.W*m.H)}
	for y := 0; y < out.H; y++ {
		for x := 0; x < out.W; x++ {
			out.Cov[y*out.W+x] = m.Cov[(m.H-1-x)*m.W+y]
		}
	}
	return out
}
