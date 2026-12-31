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
	tabFontPx int
}

// Layout computes the item rectangles at the given DPI scale. The toolbar is positioned at (0, 0).
func (t *Toolbar) Layout(scale float64, uiFont, iconFont *Font) {
	t.scale = scale
	t.uiFont, t.iconFont = uiFont, iconFont
	t.iconMasks = nil
	t.Hover, t.Pressed = -1, -1
	s := scale
	pad := int(4 * s)
	h := int(28 * s)
	x := pad

	cs := int(14 * s)
	t.items = append(t.items[:0], TBItem{Kind: tbColor, Rect: Rect{x, (h - cs) / 2, x + cs, (h-cs)/2 + cs}})
	x += cs + int(8*s)

	sw := int(72 * s)
	t.items = append(t.items, TBItem{Kind: tbSlider, Rect: Rect{x, 0, x + sw, h}})
	x += sw + int(8*s)

	bs := int(24 * s)
	for _, tool := range toolOrder {
		t.items = append(t.items, TBItem{Kind: tbTool, Tool: tool, Rect: Rect{x, (h - bs) / 2, x + bs, (h-bs)/2 + bs}})
		x += bs + int(2*s)
	}
	x += int(6 * s)

	for _, b := range []struct {
		k     tbKind
		label string
	}{{tbSave, "Save"}, {tbUpload, "Upload"}} {
		tw, _ := uiFont.Measure(b.label, 0)
		bw := tw + int(16*s)
		t.items = append(t.items, TBItem{Kind: b.k, Label: b.label, Rect: Rect{x, int(3 * s), x + bw, h - int(3*s)}})
		x += bw + int(4*s)
	}

	ms := int(22 * s)
	t.items = append(t.items, TBItem{Kind: tbMenu, Rect: Rect{x, 0, x + ms, h}})
	x += ms + pad

	tabW, tabH := int(14*s), int(64*s)
	t.Rect = Rect{0, 0, x, h}
	t.Tab = Rect{x, (h - tabH) / 2, x + tabW, (h-tabH)/2 + tabH}
}

func (t *Toolbar) moveTo(x, y int) {
	w, h := t.Rect.W(), t.Rect.H()
	tw, th := t.Tab.W(), t.Tab.H()
	t.Rect = Rect{x, y, x + w, y + h}
	t.Tab = Rect{x + w, y + (h-th)/2, x + w + tw, y + (h-th)/2 + th}
}

// Place positions the toolbar below the selection (or above when there is no room),
// or at the bottom of the primary monitor when nothing is selected.
func (t *Toolbar) Place(sel Rect, hasSel bool, primary, screen Rect) {
	if t.manual {
		return
	}
	w, h := t.Rect.W(), t.Rect.H()
	gap := int(6 * t.scale)
	var x, y int
	if hasSel {
		x = (sel.X0+sel.X1)/2 - w/2
		y = sel.Y1 + gap
		if y+h > screen.Y1 {
			y = sel.Y0 - gap - h
		}
		if y < screen.Y0 {
			y = screen.Y0 + gap
		}
	} else {
		x = (primary.X0+primary.X1)/2 - w/2
		y = primary.Y1 - h - int(36*t.scale)
	}
	x = clampInt(x, screen.X0, max(screen.X1-w, screen.X0))
	y = clampInt(y, screen.Y0, max(screen.Y1-h, screen.Y0))
	t.moveTo(x, y)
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
	// drag handle ("Drag me" tab)
	c.FillRoundRect(t.Tab, 4*s, 0xFF202020)
	c.StrokeRectIn(t.Tab, 4*s, 1, 0xFF3C3C3C)
	if rm := t.labelMask("Drag me").RotatedCW(); rm.W > 0 && rm.H > 0 {
		cx, cy := t.Tab.Center()
		c.DrawMask(rm, cx-rm.W/2, cy-rm.H/2, 0xFFB8B8B8)
	}

	c.FillRoundRect(t.Rect, 4*s, 0xFF202020)
	c.StrokeRectIn(t.Rect, 4*s, 1, 0xFF3C3C3C)

	for i := range t.items {
		it := &t.items[i]
		hover := i == t.Hover || i == t.Pressed
		switch it.Kind {
		case tbColor:
			c.FillRect(it.Rect, t.Color)
			c.StrokeRectPx(it.Rect.Inflate(1), 0xFF8A8A8A)
			c.StrokeRectPx(it.Rect, 0xFF000000)
		case tbSlider:
			x0, x1, cy := t.sliderGeom(it.Rect)
			w := float64(t.Value) * s
			w = math.Max(w, 2)
			c.StrokeLine(float64(x0), float64(cy)+0.5, float64(x1), float64(cy)+0.5, w, 0xFF707070)
			thumb := uint32(0xFFC8C8C8)
			if hover {
				thumb = 0xFFFFFFFF
			}
			c.FillEllipse(float64(t.sliderX(it.Rect)), float64(cy)+0.5, 4.5*s, 4.5*s, thumb)
		case tbTool:
			active := it.Tool == t.Active
			bg := uint32(0)
			if active {
				bg = 0xFF2D89EF
			} else if hover {
				bg = 0xFF353535
			}
			if bg != 0 {
				c.FillRoundRect(it.Rect, 3*s, bg)
			}
			col := uint32(0xFFDDDDDD)
			if active {
				col = 0xFFFFFFFF
			}
			inset := float64(5 * s)
			drawToolIcon(c, it.Tool, float64(it.Rect.X0)+inset, float64(it.Rect.Y0)+inset, float64(it.Rect.W())-2*inset, col, t)
		case tbSave, tbUpload:
			bg := uint32(0xFF3A3A3A)
			if it.Kind == tbUpload {
				bg = 0xFF0078D7
				if hover {
					bg = 0xFF2A8FE8
				}
			} else if hover {
				bg = 0xFF4A4A4A
			}
			c.FillRoundRect(it.Rect, 3*s, bg)
			drawLabel(c, t.labelMask(it.Label), it.Rect, 0xFFFFFFFF)
		case tbMenu:
			cx, cy := it.Rect.Center()
			th := uint32(0xFFDDDDDD)
			if hover {
				c.FillRoundRect(it.Rect, 3*s, 0xFF353535)
				th = 0xFFFFFFFF
			}
			for k := -1; k <= 1; k++ {
				yy := float64(cy+k*int(4*s)) + 0.5
				c.StrokeLine(float64(cx)-5*s, yy, float64(cx)+5*s, yy, math.Max(1.5*s, 1), th)
			}
		}
	}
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
		c.StrokeLine(ax, ay, bx, by, lw, col)
		c.ArrowHead(bx, by, 0.7071, -0.7071, 6.5*k, 3.2*k, col)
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
