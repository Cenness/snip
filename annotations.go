package main

import (
	"math"
	"strings"
)

// AnnKind enumerates annotation types.
type AnnKind uint8

const (
	KindArrow AnnKind = iota
	KindLine
	KindRect
	KindEllipse
	KindPen
	KindText
	KindCallout
	KindPixelate
	KindDimArea
)

// Annotation is one drawing object in image coordinates (physical pixels).
type Annotation struct {
	Kind    AnnKind
	X0, Y0  float64 // line/arrow endpoints, shape corner, text box top-left
	X1, Y1  float64 // shape corner, text box bottom-right (wrap width for wrapped text)
	Points  []Pt    // pen
	Text    string
	Width   float64 // stroke width in px
	Color   uint32
	Fill    bool    // rectangle/ellipse filled (Ctrl)
	Dim     bool    // dim surrounding
	Wrap    bool    // text wraps to the box width
	PixSize int     // pixelate block size
	Pad     float64 // callout box padding in px

	// Callout: the arrow points at (TX, TY); the text box is anchored at corner (AX, AY)
	// and extends by QX/QY (±1) away from the target.
	AX, AY float64
	QX, QY int
	TX, TY float64

	maskText string
	maskW    int
	mask     *TextMask
}

// DrawOpts carries per-frame rendering options.
type DrawOpts struct {
	Dimmed        []uint32 // precomputed dimmed copy of the frame (screen path); nil = dim in place
	DimFactor     int      // brightness factor 0..256 used with DimInPlace
	FillAlpha     int      // 0..255
	CalloutBg     uint32
	CalloutBorder float64
	Font          *Font
}

func rectF(x0, y0, x1, y1 float64) Rect {
	return RectC(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1)))
}

// ShapeRect returns the integer rectangle spanned by X0..X1 / Y0..Y1.
func (a *Annotation) ShapeRect() Rect { return rectF(a.X0, a.Y0, a.X1, a.Y1) }

// BoxRect returns the callout box (including padding).
func (a *Annotation) BoxRect() Rect {
	return rectF(a.X0, a.Y0, a.X1, a.Y1)
}

// TextBox returns the area where the text itself is drawn (and where the edit control sits).
func (a *Annotation) TextBox() Rect {
	r := a.BoxRect()
	if a.Kind == KindCallout {
		return r.Inflate(-int(math.Round(a.Pad)))
	}
	return r
}

// WrapWidth returns the wrap width for text, or 0 for unwrapped text.
func (a *Annotation) WrapWidth() int {
	if !a.Wrap {
		return 0
	}
	return int(a.X1 - a.X0)
}

// textMask returns the (cached) rendered text. For callouts the wrap width excludes the box padding.
func (a *Annotation) textMask(f *Font) *TextMask {
	w := a.WrapWidth()
	if a.Kind == KindCallout && a.Wrap {
		w -= int(2 * math.Round(a.Pad))
	}
	if a.mask != nil && a.maskText == a.Text && a.maskW == w {
		return a.mask
	}
	text := a.Text
	if text == "" {
		text = " "
	}
	a.mask = f.Mask(text, w)
	a.maskText = a.Text
	a.maskW = w
	return a.mask
}

// Bounds returns the hit-test / outline rectangle.
func (a *Annotation) Bounds() Rect {
	infl := int(math.Ceil(a.Width)) + 6
	switch a.Kind {
	case KindDimArea:
		return a.ShapeRect()
	case KindPen:
		if len(a.Points) == 0 {
			return Rect{}
		}
		x0, y0, x1, y1 := a.Points[0].X, a.Points[0].Y, a.Points[0].X, a.Points[0].Y
		for _, p := range a.Points {
			x0, y0, x1, y1 = math.Min(x0, p.X), math.Min(y0, p.Y), math.Max(x1, p.X), math.Max(y1, p.Y)
		}
		return rectF(x0, y0, x1+1, y1+1).Inflate(infl)
	case KindText:
		return a.BoxRect()
	case KindCallout:
		return a.BoxRect().Union(rectF(a.TX, a.TY, a.TX+1, a.TY+1)).Inflate(4)
	case KindPixelate:
		return a.ShapeRect().Inflate(2)
	}
	return a.ShapeRect().Inflate(infl)
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	if l2 <= 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / l2
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// Hit reports whether the point (image coordinates) selects this annotation.
func (a *Annotation) Hit(x, y int) bool {
	if !a.Bounds().Contains(x, y) {
		return false
	}
	px, py := float64(x)+0.5, float64(y)+0.5
	tol := math.Max(float64(a.Width)/2+4, 6)
	switch a.Kind {
	case KindArrow, KindLine:
		return distToSegment(px, py, a.X0, a.Y0, a.X1, a.Y1) <= tol
	case KindPen:
		if len(a.Points) == 1 {
			return math.Hypot(px-a.Points[0].X, py-a.Points[0].Y) <= tol
		}
		for i := 1; i < len(a.Points); i++ {
			p, q := a.Points[i-1], a.Points[i]
			if distToSegment(px, py, p.X, p.Y, q.X, q.Y) <= tol {
				return true
			}
		}
		return false
	case KindRect, KindEllipse, KindDimArea:
		if a.Fill || a.Dim {
			return true
		}
		r := a.ShapeRect()
		inner := r.Inflate(-int(math.Ceil(a.Width)))
		if inner.Empty() || !inner.Contains(x, y) {
			return r.Contains(x, y)
		}
		return false
	}
	return true
}

// MoveBy shifts the annotation by (dx, dy).
func (a *Annotation) MoveBy(dx, dy float64) {
	a.X0 += dx
	a.Y0 += dy
	a.X1 += dx
	a.Y1 += dy
	a.AX += dx
	a.AY += dy
	a.TX += dx
	a.TY += dy
	for i := range a.Points {
		a.Points[i].X += dx
		a.Points[i].Y += dy
	}
}

// Degenerate reports whether the shape is too small to be kept.
func (a *Annotation) Degenerate() bool {
	switch a.Kind {
	case KindArrow, KindLine:
		return math.Hypot(a.X1-a.X0, a.Y1-a.Y0) < 3
	case KindRect, KindEllipse, KindPixelate, KindDimArea:
		r := a.ShapeRect()
		return r.W() < 2 || r.H() < 2
	case KindPen:
		return len(a.Points) < 2
	}
	return false
}

// Draw renders the annotation onto the canvas.
func (a *Annotation) Draw(c *Canvas, o *DrawOpts) {
	if a.Dim {
		hole := a.Bounds()
		if o.Dimmed != nil {
			c.CopyDimmedExcept(o.Dimmed, hole)
		} else {
			c.DimInPlace(hole, o.DimFactor)
		}
	}
	w := a.Width
	if w < 1 {
		w = 1
	}
	switch a.Kind {
	case KindDimArea:
		c.StrokeRectIn(a.ShapeRect(), 0, w, a.Color)
	case KindArrow:
		c.Arrow(a.X0, a.Y0, a.X1, a.Y1, w, a.Color)
	case KindLine:
		c.StrokeLine(a.X0+0.5, a.Y0+0.5, a.X1+0.5, a.Y1+0.5, w, a.Color)
	case KindRect:
		r := a.ShapeRect()
		if a.Fill {
			c.FillRoundRect(r, 0, withAlpha(a.Color, o.FillAlpha))
		}
		c.StrokeRectIn(r, 0, w, a.Color)
	case KindEllipse:
		r := a.ShapeRect()
		cx, cy := float64(r.X0+r.X1)/2, float64(r.Y0+r.Y1)/2
		rx, ry := float64(r.W())/2, float64(r.H())/2
		if a.Fill {
			c.FillEllipse(cx, cy, rx, ry, withAlpha(a.Color, o.FillAlpha))
		}
		c.StrokeEllipse(cx, cy, rx, ry, w, a.Color)
	case KindPen:
		switch len(a.Points) {
		case 0:
		case 1:
			c.FillEllipse(a.Points[0].X+0.5, a.Points[0].Y+0.5, w/2, w/2, a.Color)
		default:
			for i := 1; i < len(a.Points); i++ {
				p, q := a.Points[i-1], a.Points[i]
				c.StrokeLine(p.X+0.5, p.Y+0.5, q.X+0.5, q.Y+0.5, w, a.Color)
			}
		}
	case KindText:
		box := a.TextBox()
		c.DrawMask(a.textMask(o.Font), box.X0, box.Y0, a.Color)
	case KindCallout:
		box := a.BoxRect()
		bw := o.CalloutBorder
		if bw < 1 {
			bw = 1
		}
		c.FillRoundRect(box, 3, o.CalloutBg)
		c.StrokeRectIn(box, 3, bw, a.Color)
		c.Arrow(a.AX, a.AY, a.TX, a.TY, bw, a.Color)
		tb := a.TextBox()
		c.DrawMask(a.textMask(o.Font), tb.X0, tb.Y0, a.Color)
	case KindPixelate:
		c.Pixelate(a.ShapeRect(), a.PixSize)
	}
}

func withAlpha(col uint32, alpha int) uint32 {
	if alpha >= 255 {
		return col // keep the color's own alpha
	}
	if alpha <= 0 {
		return 0
	}
	a := uint32(alpha) * ((col >> 24) & 255) / 255
	return col&0x00FFFFFF | a<<24
}

// NormalizeText trims trailing line breaks that the editor control may add.
func NormalizeText(s string) string {
	return strings.TrimRight(s, "\r\n")
}
