package main

import (
	"math"
	"sync"
)

// Img is a straight-alpha 0xAARRGGBB raster image.
type Img struct {
	Pix  []uint32
	W, H int
}

// NewImg creates a black opaque image.
func NewImg(w, h int) *Img {
	img := &Img{Pix: make([]uint32, w*h), W: w, H: h}
	for i := range img.Pix {
		img.Pix[i] = 0xFF000000
	}
	return img
}

// Rect is an axis aligned rectangle in integer pixel coordinates. X1/Y1 are exclusive.
type Rect struct{ X0, Y0, X1, Y1 int }

// RectC builds a normalized rectangle from two corners.
func RectC(x0, y0, x1, y1 int) Rect {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return Rect{x0, y0, x1, y1}
}

func (r Rect) W() int      { return r.X1 - r.X0 }
func (r Rect) H() int      { return r.Y1 - r.Y0 }
func (r Rect) Empty() bool { return r.X1 <= r.X0 || r.Y1 <= r.Y0 }

func (r Rect) Contains(x, y int) bool {
	return x >= r.X0 && y >= r.Y0 && x < r.X1 && y < r.Y1
}

func (r Rect) Inflate(d int) Rect { return Rect{r.X0 - d, r.Y0 - d, r.X1 + d, r.Y1 + d} }

func (r Rect) Translate(dx, dy int) Rect { return Rect{r.X0 + dx, r.Y0 + dy, r.X1 + dx, r.Y1 + dy} }

func (r Rect) Union(s Rect) Rect {
	return Rect{min(r.X0, s.X0), min(r.Y0, s.Y0), max(r.X1, s.X1), max(r.Y1, s.Y1)}
}

func (r Rect) Intersect(s Rect) Rect {
	out := Rect{max(r.X0, s.X0), max(r.Y0, s.Y0), min(r.X1, s.X1), min(r.Y1, s.Y1)}
	if out.Empty() {
		return Rect{}
	}
	return out
}

// Clip intersects the rectangle with the image bounds [0,w)x[0,h).
func (r Rect) Clip(w, h int) Rect { return r.Intersect(Rect{0, 0, w, h}) }

func (r Rect) Center() (int, int) { return (r.X0 + r.X1) / 2, (r.Y0 + r.Y1) / 2 }

type Pt struct{ X, Y float64 }

// Canvas renders into a pixel buffer. (ox, oy) is added to every image coordinate
// before indexing pix, which lets the same drawing code target a cropped export.
type Canvas struct {
	pix       []uint32
	w, h      int
	ox, oy    int
	keepAlpha bool
}

func NewCanvas(img *Img) *Canvas { return &Canvas{pix: img.Pix, w: img.W, h: img.H} }

// BlendPx blends color over the pixel at image coordinates (x, y). cov is 0..255.
func (c *Canvas) BlendPx(x, y int, col uint32, cov int) {
	c.blendBuf(x+c.ox, y+c.oy, col, cov)
}

// blendBuf blends at raw buffer coordinates (no offset).
func (c *Canvas) blendBuf(x, y int, col uint32, cov int) {
	if cov <= 0 {
		return
	}
	if uint(x) >= uint(c.w) || uint(y) >= uint(c.h) {
		return
	}
	if cov > 255 {
		cov = 255
	}
	i := y*c.w + x
	d := c.pix[i]
	ca := int(col >> 24)
	if ca != 255 {
		cov = cov * ca / 255
		if cov <= 0 {
			return
		}
	}
	inv := 255 - cov
	r := (int((col>>16)&255)*cov + int((d>>16)&255)*inv) / 255
	g := (int((col>>8)&255)*cov + int((d>>8)&255)*inv) / 255
	b := (int(col&255)*cov + int(d&255)*inv) / 255
	a := uint32(0xFF000000)
	if c.keepAlpha {
		a = d & 0xFF000000
	}
	c.pix[i] = a | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

func (c *Canvas) clipRect(r Rect) (x0, y0, x1, y1 int) {
	x0 = max(r.X0+c.ox, 0)
	y0 = max(r.Y0+c.oy, 0)
	x1 = min(r.X1+c.ox, c.w)
	y1 = min(r.Y1+c.oy, c.h)
	return
}

// FillRect fills a rectangle with a solid color.
func (c *Canvas) FillRect(r Rect, col uint32) {
	if col>>24 == 0 || r.Empty() {
		return
	}
	x0, y0, x1, y1 := c.clipRect(r)
	opaque := col>>24 == 255 && !c.keepAlpha
	if opaque {
		for y := y0; y < y1; y++ {
			row := c.pix[y*c.w+x0 : y*c.w+x1]
			for i := range row {
				row[i] = col
			}
		}
		return
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.blendBuf(x, y, col, 255)
		}
	}
}

func (c *Canvas) rectSDF(px, py float64, r Rect, radius float64) float64 {
	return roundedRectSDF(px, py, r, radius)
}

func roundedRectSDF(px, py float64, r Rect, radius float64) float64 {
	cx := float64(r.X0+r.X1) / 2
	cy := float64(r.Y0+r.Y1) / 2
	hx := float64(r.W())/2 - radius
	hy := float64(r.H())/2 - radius
	qx := math.Abs(px-cx) - hx
	qy := math.Abs(py-cy) - hy
	// signed distance of a rounded box (negative inside)
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - radius
}

type shadowMaskKey struct {
	w, h, radius int
	count, pad   int
	layers       [3]ShadowLayer
}

var (
	shadowMaskMu    sync.Mutex
	shadowMaskCache = map[shadowMaskKey]*TextMask{}
)

// FillRoundRectShadow draws a cached, local soft shadow behind a rounded rectangle.
func (c *Canvas) FillRoundRectShadow(r Rect, radius float64, layers []ShadowLayer, color uint32) {
	if r.Empty() || len(layers) == 0 || len(layers) > 3 || color>>24 == 0 {
		return
	}
	var key shadowMaskKey
	key.w, key.h = r.W(), r.H()
	key.radius, key.count = int(math.Round(radius)), len(layers)
	for i, layer := range layers {
		key.layers[i] = layer
		key.pad = max(key.pad, int(math.Ceil(float64(layer.Blur)*2))+absInt(layer.OffsetX), int(math.Ceil(float64(layer.Blur)*2))+absInt(layer.OffsetY))
	}
	key.pad++

	shadowMaskMu.Lock()
	mask := shadowMaskCache[key]
	if mask == nil {
		mask = makeRoundRectShadowMask(key)
		if len(shadowMaskCache) >= 64 {
			clear(shadowMaskCache)
		}
		shadowMaskCache[key] = mask
	}
	shadowMaskMu.Unlock()
	c.DrawMask(mask, r.X0-key.pad, r.Y0-key.pad, color)
}

func makeRoundRectShadowMask(key shadowMaskKey) *TextMask {
	w, h := key.w+2*key.pad, key.h+2*key.pad
	mask := &TextMask{W: w, H: h, Cov: make([]uint8, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			remaining := 1.0
			for i := 0; i < key.count; i++ {
				layer := key.layers[i]
				if layer.Blur <= 0 || layer.Alpha == 0 {
					continue
				}
				r := Rect{
					key.pad + layer.OffsetX, key.pad + layer.OffsetY,
					key.pad + layer.OffsetX + key.w, key.pad + layer.OffsetY + key.h,
				}
				d := roundedRectSDF(float64(x)+0.5, float64(y)+0.5, r, float64(key.radius))
				if d < 0 || d >= float64(layer.Blur)*2 {
					continue
				}
				t := 1 - d/(float64(layer.Blur)*2)
				falloff := t * t * (3 - 2*t)
				remaining *= 1 - float64(layer.Alpha)/255*falloff
			}
			mask.Cov[y*w+x] = uint8(math.Round((1 - remaining) * 255))
		}
	}
	return mask
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// FillRoundRect fills a rectangle with rounded corners using anti-aliasing.
func (c *Canvas) FillRoundRect(r Rect, radius float64, col uint32) {
	if r.Empty() || radius < 0 || col>>24 == 0 {
		return
	}
	x0, y0, x1, y1 := c.clipRect(r.Inflate(1))
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			d := c.rectSDF(float64(x-c.ox)+0.5, py, r, radius)
			if d >= 0.5 {
				continue
			}
			cov := 0.5 - d
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

// StrokeRectIn draws an anti-aliased rectangle border of the given width just inside r.
func (c *Canvas) StrokeRectIn(r Rect, radius, width float64, col uint32) {
	if r.Empty() || col>>24 == 0 {
		return
	}
	x0, y0, x1, y1 := c.clipRect(r.Inflate(1))
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			d := c.rectSDF(float64(x-c.ox)+0.5, py, r, radius)
			if d >= 0.5 || d <= -width-0.5 {
				continue
			}
			cov := math.Min(d+width, -d) + 0.5
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

// StrokeRectPx draws a crisp 1px outline on the pixels inside r.
func (c *Canvas) StrokeRectPx(r Rect, col uint32) {
	if r.Empty() {
		return
	}
	c.FillRect(Rect{r.X0, r.Y0, r.X1, r.Y0 + 1}, col)
	c.FillRect(Rect{r.X0, r.Y1 - 1, r.X1, r.Y1}, col)
	c.FillRect(Rect{r.X0, r.Y0, r.X0 + 1, r.Y1}, col)
	c.FillRect(Rect{r.X1 - 1, r.Y0, r.X1, r.Y1}, col)
}

// DashedRect draws a 1px dashed outline on the pixels inside r.
func (c *Canvas) DashedRect(r Rect, col uint32, dash, phase int) {
	if r.Empty() || dash <= 0 {
		return
	}
	put := func(x, y, i int) {
		if ((i+phase)/dash)%2 == 0 {
			c.BlendPx(x, y, col, 255)
		}
	}
	for x := r.X0; x < r.X1; x++ {
		put(x, r.Y0, x)
		put(x, r.Y1-1, x)
	}
	for y := r.Y0; y < r.Y1; y++ {
		put(r.X0, y, y)
		put(r.X1-1, y, y)
	}
}

// StrokeLine draws an anti-aliased line with round caps.
func (c *Canvas) StrokeLine(ax, ay, bx, by, width float64, col uint32) {
	c.strokeLineCaps(ax, ay, bx, by, width, col, true, true)
}

func (c *Canvas) strokeLineCaps(ax, ay, bx, by, width float64, col uint32, roundA, roundB bool) {
	if col>>24 == 0 {
		return
	}
	if width < 1 {
		width = 1
	}
	r := width / 2
	x0, y0, x1, y1 := c.clipRect(Rect{
		int(math.Floor(math.Min(ax, bx)-r)) - 1, int(math.Floor(math.Min(ay, by)-r)) - 1,
		int(math.Ceil(math.Max(ax, bx)+r)) + 1, int(math.Ceil(math.Max(ay, by)+r)) + 1,
	})
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x-c.ox) + 0.5
			var d float64
			if l2 <= 0 {
				if roundA || roundB {
					d = math.Hypot(px-ax, py-ay)
				} else {
					continue
				}
			} else {
				t := ((px-ax)*dx + (py-ay)*dy) / l2
				if t < 0 {
					if !roundA {
						continue
					}
					t = 0
				} else if t > 1 {
					if !roundB {
						continue
					}
					t = 1
				}
				d = math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
			}
			cov := r + 0.5 - d
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

// ArrowHead draws two strokes that meet at a sharp tip.
func (c *Canvas) ArrowHead(tx, ty, ux, uy, length, halfWidth float64, col uint32) {
	strokeWidth := math.Max(1, halfWidth*0.45)
	c.strokeArrowHead(tx, ty, ux, uy, length, halfWidth, strokeWidth, col)
}

func (c *Canvas) strokeArrowHead(tx, ty, ux, uy, length, halfWidth, width float64, col uint32) {
	if col>>24 == 0 {
		return
	}
	if width < 1 {
		width = 1
	}
	nx, ny := -uy, ux
	wingX, wingY := tx-ux*length, ty-uy*length
	ax, ay := wingX+nx*halfWidth, wingY+ny*halfWidth
	bx, by := wingX-nx*halfWidth, wingY-ny*halfWidth
	r := width / 2
	x0, y0, x1, y1 := c.clipRect(Rect{
		int(math.Floor(math.Min(math.Min(ax, bx), tx)-r)) - 1,
		int(math.Floor(math.Min(math.Min(ay, by), ty)-r)) - 1,
		int(math.Ceil(math.Max(math.Max(ax, bx), tx)+r)) + 1,
		int(math.Ceil(math.Max(math.Max(ay, by), ty)+r)) + 1,
	})
	distanceToArm := func(px, py, sx, sy float64) float64 {
		dx, dy := tx-sx, ty-sy
		l2 := dx*dx + dy*dy
		if l2 == 0 {
			return math.Hypot(px-sx, py-sy)
		}
		t := ((px-sx)*dx + (py-sy)*dy) / l2
		if t < 0 {
			t = 0
		} else if t > 1 {
			return math.Inf(1)
		}
		return math.Hypot(px-(sx+t*dx), py-(sy+t*dy))
	}
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x-c.ox) + 0.5
			d := math.Min(distanceToArm(px, py, ax, ay), distanceToArm(px, py, bx, by))
			cov := r + 0.5 - d
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

func halfLengthRightAngleHead(length, halfWidth float64) float64 {
	return math.Hypot(length, halfWidth) / (2 * math.Sqrt2)
}

func arrowStemBlendDepth(stemWidth, headWidth float64) float64 {
	return (stemWidth + headWidth) / (2 * math.Sqrt2)
}

func (c *Canvas) strokeArrow(ax, ay, bx, by, shaftWidth, headWidth float64, col uint32) {
	if col>>24 == 0 {
		return
	}
	shaftWidth = math.Max(1, shaftWidth)
	headWidth = math.Max(1, headWidth)
	dx, dy := bx-ax, by-ay
	l := math.Hypot(dx, dy)
	if l == 0 {
		c.StrokeLine(ax, ay, bx, by, shaftWidth, col)
		return
	}
	ux, uy := dx/l, dy/l
	nx, ny := -uy, ux
	nominalLength := math.Max(18, 11*shaftWidth)
	nominalHalfWidth := math.Max(9, 4.5*shaftWidth)
	hl := math.Min(nominalLength, l)
	hw := nominalHalfWidth * hl / nominalLength
	hl = halfLengthRightAngleHead(hl, hw)
	hw = hl
	wingX, wingY := bx-ux*hl, by-uy*hl
	ax1, ay1 := wingX+nx*hw, wingY+ny*hw
	bx1, by1 := wingX-nx*hw, wingY-ny*hw
	r := math.Max(shaftWidth, headWidth) / 2
	x0, y0, x1, y1 := c.clipRect(Rect{
		int(math.Floor(math.Min(math.Min(ax, math.Min(ax1, bx1)), bx)-r)) - 1,
		int(math.Floor(math.Min(math.Min(ay, math.Min(ay1, by1)), by)-r)) - 1,
		int(math.Ceil(math.Max(math.Max(ax, math.Max(ax1, bx1)), bx)+r)) + 1,
		int(math.Ceil(math.Max(math.Max(ay, math.Max(ay1, by1)), by)+r)) + 1,
	})
	distanceToSegment := func(px, py, sx, sy, ex, ey float64, roundStart, roundEnd bool) float64 {
		dx, dy := ex-sx, ey-sy
		l2 := dx*dx + dy*dy
		if l2 == 0 {
			if roundStart || roundEnd {
				return math.Hypot(px-sx, py-sy)
			}
			return math.Inf(1)
		}
		t := ((px-sx)*dx + (py-sy)*dy) / l2
		if t < 0 {
			if !roundStart {
				return math.Inf(1)
			}
			t = 0
		} else if t > 1 {
			if !roundEnd {
				return math.Inf(1)
			}
			t = 1
		}
		return math.Hypot(px-(sx+t*dx), py-(sy+t*dy))
	}
	shaftRadius, headRadius := shaftWidth/2, headWidth/2
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x-c.ox) + 0.5
			shaftDistance := distanceToSegment(px, py, ax, ay, bx, by, true, false)
			headDistance := math.Min(
				distanceToSegment(px, py, ax1, ay1, bx, by, true, true),
				distanceToSegment(px, py, bx1, by1, bx, by, true, true),
			)
			coverage := math.Max(shaftRadius+0.5-shaftDistance, headRadius+0.5-headDistance)
			if coverage <= 0 {
				continue
			}
			if coverage > 1 {
				coverage = 1
			}
			c.blendBuf(x, y, col, int(coverage*255))
		}
	}
}

// Arrow draws a line from a to b with an arrow head at b. Endpoints are snapped to pixel centers.
func (c *Canvas) Arrow(ax, ay, bx, by, width float64, col uint32) {
	ax, ay, bx, by = ax+0.5, ay+0.5, bx+0.5, by+0.5
	dx, dy := bx-ax, by-ay
	l := math.Hypot(dx, dy)
	if l < 1 {
		c.StrokeLine(ax, ay, bx, by, width, col)
		return
	}
	armWidth := math.Max(1, width)
	c.strokeArrow(ax, ay, bx, by, width, armWidth, col)
}

// SnapLine constrains the end point so the line angle is a multiple of 45 degrees.
func SnapLine(x0, y0, x1, y1 float64) (float64, float64) {
	dx, dy := x1-x0, y1-y0
	ax, ay := math.Abs(dx), math.Abs(dy)
	sx, sy := float64(sign(dx)), float64(sign(dy))
	if ax >= ay {
		if ay < ax*0.4142 { // below 22.5 degrees
			return x0 + dx, y0
		}
		m := math.Min(ax, ay)
		return x0 + sx*m, y0 + sy*m
	}
	if ax < ay*0.4142 {
		return x0, y0 + dy
	}
	m := math.Min(ax, ay)
	return x0 + sx*m, y0 + sy*m
}

func sign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func pointInPoly(px, py float64, pts []Pt) bool {
	in := false
	n := len(pts)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a, b := pts[i], pts[j]
		if (a.Y > py) != (b.Y > py) && px < (b.X-a.X)*(py-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// FillPolygon fills a polygon with 4x4 supersampled anti-aliasing.
func (c *Canvas) FillPolygon(pts []Pt, col uint32) {
	if len(pts) < 3 || col>>24 == 0 {
		return
	}
	x0, y0, x1, y1 := c.clipRect(Rect{
		int(math.Floor(minPt(pts))) - 1, int(math.Floor(minPtY(pts))) - 1,
		int(math.Ceil(maxPt(pts))) + 1, int(math.Ceil(maxPtY(pts))) + 1,
	})
	const n = 4
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cnt := 0
			for sy := 0; sy < n; sy++ {
				py := float64(y-c.oy) + (float64(sy)+0.5)/n
				for sx := 0; sx < n; sx++ {
					px := float64(x-c.ox) + (float64(sx)+0.5)/n
					if pointInPoly(px, py, pts) {
						cnt++
					}
				}
			}
			if cnt > 0 {
				c.blendBuf(x, y, col, cnt*255/(n*n))
			}
		}
	}
}

func minPt(p []Pt) float64 {
	m := p[0].X
	for _, v := range p {
		m = math.Min(m, v.X)
	}
	return m
}
func maxPt(p []Pt) float64 {
	m := p[0].X
	for _, v := range p {
		m = math.Max(m, v.X)
	}
	return m
}
func minPtY(p []Pt) float64 {
	m := p[0].Y
	for _, v := range p {
		m = math.Min(m, v.Y)
	}
	return m
}
func maxPtY(p []Pt) float64 {
	m := p[0].Y
	for _, v := range p {
		m = math.Max(m, v.Y)
	}
	return m
}

// ellipseDist approximates the signed distance from a point to an ellipse boundary (negative inside).
func ellipseDist(px, py, cx, cy, rx, ry float64) float64 {
	if rx <= 0 || ry <= 0 {
		return 1
	}
	nx, ny := (px-cx)/rx, (py-cy)/ry
	f := math.Hypot(nx, ny)
	if f == 0 {
		return -math.Min(rx, ry)
	}
	g := math.Hypot(nx/(rx*f), ny/(ry*f))
	return (f - 1) / g
}

// StrokeEllipse draws an anti-aliased ellipse border just inside the bounds (cx±rx, cy±ry).
func (c *Canvas) StrokeEllipse(cx, cy, rx, ry, width float64, col uint32) {
	if col>>24 == 0 || rx <= 0 || ry <= 0 {
		return
	}
	if width < 1 {
		width = 1
	}
	irx, iry := rx-width/2, ry-width/2
	x0, y0, x1, y1 := c.clipRect(Rect{int(cx-rx) - 1, int(cy-ry) - 1, int(cx+rx) + 2, int(cy+ry) + 2})
	half := width / 2
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x-c.ox) + 0.5
			if irx <= 0 || iry <= 0 {
				cov := 0.5 - ellipseDist(px, py, cx, cy, rx, ry)
				if cov > 0 {
					c.blendBuf(x, y, col, int(math.Min(cov, 1)*255))
				}
				continue
			}
			d := ellipseDist(px, py, cx, cy, irx, iry)
			cov := half + 0.5 - math.Abs(d)
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

// FillEllipse fills an anti-aliased ellipse.
func (c *Canvas) FillEllipse(cx, cy, rx, ry float64, col uint32) {
	if col>>24 == 0 || rx <= 0 || ry <= 0 {
		return
	}
	x0, y0, x1, y1 := c.clipRect(Rect{int(cx-rx) - 1, int(cy-ry) - 1, int(cx+rx) + 2, int(cy+ry) + 2})
	for y := y0; y < y1; y++ {
		py := float64(y-c.oy) + 0.5
		for x := x0; x < x1; x++ {
			cov := 0.5 - ellipseDist(float64(x-c.ox)+0.5, py, cx, cy, rx, ry)
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blendBuf(x, y, col, int(cov*255))
		}
	}
}

// Pixelate averages blocks of size×size pixels inside r.
func (c *Canvas) Pixelate(r Rect, size int) {
	if size < 1 {
		size = 1
	}
	x0, y0, x1, y1 := c.clipRect(r)
	for by := y0; by < y1; by += size {
		for bx := x0; bx < x1; bx += size {
			ex, ey := min(bx+size, x1), min(by+size, y1)
			var sr, sg, sb, n int
			for y := by; y < ey; y++ {
				row := c.pix[y*c.w : y*c.w+c.w]
				for x := bx; x < ex; x++ {
					p := row[x]
					sr += int((p >> 16) & 255)
					sg += int((p >> 8) & 255)
					sb += int(p & 255)
					n++
				}
			}
			if n == 0 {
				continue
			}
			avg := uint32(0xFF000000 | uint32(sr/n)<<16 | uint32(sg/n)<<8 | uint32(sb/n))
			for y := by; y < ey; y++ {
				row := c.pix[y*c.w : y*c.w+c.w]
				for x := bx; x < ex; x++ {
					row[x] = avg
				}
			}
		}
	}
}

func dimPixel(p uint32, f int) uint32 {
	r := (int((p>>16)&255) * f) >> 8
	g := (int((p>>8)&255) * f) >> 8
	b := (int(p&255) * f) >> 8
	return 0xFF000000 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

// DimCopy writes a dimmed copy of src into dst. f is the brightness factor (0..256).
func DimCopy(dst, src []uint32, f int) {
	for i, p := range src {
		dst[i] = dimPixel(p, f)
	}
}

// DimInPlace dims every pixel of the canvas except the hole (image coordinates).
func (c *Canvas) DimInPlace(hole Rect, f int) {
	hx0, hy0, hx1, hy1 := c.clipRect(hole)
	for y := 0; y < c.h; y++ {
		row := c.pix[y*c.w : y*c.w+c.w]
		if y < hy0 || y >= hy1 {
			for x := range row {
				row[x] = dimPixel(row[x], f)
			}
			continue
		}
		for x := 0; x < hx0; x++ {
			row[x] = dimPixel(row[x], f)
		}
		for x := hx1; x < c.w; x++ {
			row[x] = dimPixel(row[x], f)
		}
	}
}

// CopyDimmedExcept replaces every pixel outside hole with the dimmed copy in src (screen path, offset 0).
func (c *Canvas) CopyDimmedExcept(src []uint32, hole Rect) {
	hx0, hy0, hx1, hy1 := c.clipRect(hole)
	for y := 0; y < c.h; y++ {
		dst := c.pix[y*c.w : y*c.w+c.w]
		s := src[y*c.w : y*c.w+c.w]
		if y < hy0 || y >= hy1 {
			copy(dst, s)
			continue
		}
		copy(dst[:hx0], s[:hx0])
		copy(dst[hx1:], s[hx1:])
	}
}

// DrawMask blends a text coverage mask in the given color at (x, y).
func (c *Canvas) DrawMask(m *TextMask, x, y int, col uint32) {
	if m == nil || col>>24 == 0 {
		return
	}
	for j := 0; j < m.H; j++ {
		row := m.Cov[j*m.W : j*m.W+m.W]
		for i, v := range row {
			if v != 0 {
				c.BlendPx(x+i, y+j, col, int(v))
			}
		}
	}
}
