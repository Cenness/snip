package main

import (
	"fmt"
	"math"
)

// handleRects returns the 8 resize handles: 0 TL, 1 T, 2 TR, 3 R, 4 BR, 5 B, 6 BL, 7 L.
func handleRects(sel Rect, hs int) [8]Rect {
	var out [8]Rect
	pts := [8][2]int{
		{sel.X0, sel.Y0}, {(sel.X0 + sel.X1) / 2, sel.Y0}, {sel.X1, sel.Y0}, {sel.X1, (sel.Y0 + sel.Y1) / 2},
		{sel.X1, sel.Y1}, {(sel.X0 + sel.X1) / 2, sel.Y1}, {sel.X0, sel.Y1}, {sel.X0, (sel.Y0 + sel.Y1) / 2},
	}
	for i, p := range pts {
		out[i] = Rect{p[0] - hs/2, p[1] - hs/2, p[0] - hs/2 + hs, p[1] - hs/2 + hs}
	}
	return out
}

// HandleAt returns the handle index under the point (with some slack) or -1.
func HandleAt(sel Rect, hs, x, y int) int {
	if sel.Empty() {
		return -1
	}
	rs := handleRects(sel, hs)
	for i := range rs {
		if rs[i].Inflate(hs/2+1).Contains(x, y) {
			return i
		}
	}
	return -1
}

// DrawSelection draws the selection border.
func DrawSelection(c *Canvas, sel Rect) {
	DrawSelectionThemed(c, sel, LightTheme(), 1)
}

func DrawSizeLabel(c *Canvas, f *Font, r Rect, screen Rect) {
	DrawSizeLabelThemed(c, f, r, screen, LightTheme(), 1)
}

func DrawSelectionThemed(c *Canvas, sel Rect, theme Theme, scale float64) {
	if sel.Empty() {
		return
	}
	c.StrokeRectIn(sel, 0, math.Max(scale, 1), theme.Color(ColorPrimary50))
	handles := handleRects(sel, max(1, scalePx(8, scale)))
	shadow := scaledShadowLayers(theme.ShadowLevel1[:], scale)
	for _, handle := range handles {
		c.FillRoundRectShadow(handle, 0, shadow, theme.Color(ColorShadow))
	}
	for _, handle := range handles {
		c.FillRect(handle, theme.Color(ColorSurfaceMain))
		c.StrokeRectIn(handle, 0, math.Max(scale, 1), theme.Color(ColorIcon))
	}
}

// DrawSizeLabelThemed draws a UUI-style size tooltip below the bottom-right corner of r.
func DrawSizeLabelThemed(c *Canvas, f *Font, r Rect, screen Rect, theme Theme, scale float64) {
	m := f.Mask(fmt.Sprintf("%d × %d", r.W(), r.H()), 0)
	if m == nil || m.W == 0 || m.H == 0 {
		return
	}
	padX, padY := scalePx(12, scale), scalePx(6, scale)
	gap := scalePx(6, scale)
	box := Rect{0, 0, m.W + 2*padX, m.H + 2*padY}
	box = box.Translate(r.X1-box.W(), r.Y1+gap)
	if box.X1 > screen.X1 {
		box = box.Translate(screen.X1-box.X1, 0)
	}
	if box.Y1 > screen.Y1 {
		box = box.Translate(0, r.Y0-box.H()-gap-box.Y0)
	}
	if box.X0 < screen.X0 {
		box = box.Translate(screen.X0-box.X0, 0)
	}
	if box.Y0 < screen.Y0 {
		box = box.Translate(0, screen.Y0-box.Y0)
	}
	c.FillRoundRectShadow(box, float64(scalePx(theme.ControlRadius, scale)), scaledShadowLayers(theme.ShadowLevel2[:], scale), theme.Color(ColorShadow))
	c.FillRoundRect(box, float64(scalePx(theme.ControlRadius, scale)), theme.Color(ColorNeutral80))
	c.DrawMask(m, box.X0+padX, box.Y0+padY, theme.Color(ColorNeutral0))
}

// DimCache caches the dimmed copy of the frame content below the first "dim" annotation.
type DimCache struct {
	Pix   []uint32
	Dirty bool
}

// ComposeFrame renders the editor frame: screenshot with dimmed surroundings of the
// selection, annotations, selection overlay and toolbar. It is the single code path used
// for the live view, so tests exercise exactly what the application draws.
func ComposeFrame(c *Canvas, base, dim []uint32, w int, sel Rect, hasSel bool, anns []*Annotation,
	cur *Annotation, opts *DrawOpts, cache *DimCache, selAnn int, showSize bool, uiFont *Font, tb *Toolbar) {
	ComposeFrameThemed(c, base, dim, w, sel, hasSel, anns, cur, opts, cache, selAnn, showSize, uiFont, tb, LightTheme(), 1)
}

func ComposeFrameThemed(c *Canvas, base, dim []uint32, w int, sel Rect, hasSel bool, anns []*Annotation,
	cur *Annotation, opts *DrawOpts, cache *DimCache, selAnn int, showSize bool, uiFont *Font, tb *Toolbar, theme Theme, scale float64) {
	renderBaseRows(c.pix, base, dim, w, sel, hasSel && !sel.Empty())
	cacheOK := true
	draw := func(a *Annotation) {
		if a.Dim {
			opts.Dimmed = dimmedFor(c, cache, opts.DimFactor, &cacheOK)
		} else {
			opts.Dimmed = nil
		}
		a.Draw(c, opts)
	}
	for _, a := range anns {
		draw(a)
	}
	if cur != nil {
		draw(cur)
	}
	if hasSel && !sel.Empty() {
		DrawSelectionThemed(c, sel, theme, scale)
		if showSize {
			DrawSizeLabelThemed(c, uiFont, sel, Rect{0, 0, w, len(c.pix) / w}, theme, scale)
		}
	}
	if selAnn >= 0 && selAnn < len(anns) {
		b := anns[selAnn].Bounds().Inflate(2)
		c.DashedRect(b, theme.Color(ColorSelectionDashDark), 4, 0)
		c.DashedRect(b, theme.Color(ColorSelectionDashLight), 4, 2)
	}
	if tb != nil {
		tb.Draw(c)
	}
}

// renderBaseRows copies the screenshot, dimming everything outside the selection.
func renderBaseRows(dst, base, dim []uint32, w int, sel Rect, dimmed bool) {
	if !dimmed {
		copy(dst, base)
		return
	}
	h := len(dst) / w
	x0, x1 := clampInt(sel.X0, 0, w), clampInt(sel.X1, 0, w)
	for y := 0; y < h; y++ {
		dstRow := dst[y*w:][:w]
		if y < sel.Y0 || y >= sel.Y1 {
			copy(dstRow, dim[y*w:][:w])
			continue
		}
		copy(dstRow[:x0], dim[y*w:][:x0])
		copy(dstRow[x0:x1], base[y*w+x0:y*w+x1])
		copy(dstRow[x1:], dim[y*w+x1:y*w+w])
	}
}

// dimmedFor returns a dimmed copy of the current frame (cached while nothing below changes).
func dimmedFor(c *Canvas, cache *DimCache, factor int, cacheOK *bool) []uint32 {
	if *cacheOK && cache != nil && !cache.Dirty && len(cache.Pix) == len(c.pix) {
		*cacheOK = false
		return cache.Pix
	}
	d := make([]uint32, len(c.pix))
	DimCopy(d, c.pix, factor)
	if *cacheOK && cache != nil {
		cache.Pix = d
		cache.Dirty = false
	}
	*cacheOK = false
	return d
}

// RenderExport renders the final image for the region (or the whole image when region is empty)
// including all annotations, without any editor chrome.
func RenderExport(base []uint32, w, h int, region Rect, anns []*Annotation, opts *DrawOpts) *Img {
	r := region.Clip(w, h)
	if r.Empty() {
		return nil
	}
	out := NewImg(r.W(), r.H())
	for y := 0; y < r.H(); y++ {
		copy(out.Pix[y*r.W():], base[(r.Y0+y)*w+r.X0:(r.Y0+y)*w+r.X1])
	}
	c := &Canvas{pix: out.Pix, w: out.W, h: out.H, ox: -r.X0, oy: -r.Y0}
	opts.Dimmed = nil
	for _, a := range anns {
		a.Draw(c, opts)
	}
	return out
}
