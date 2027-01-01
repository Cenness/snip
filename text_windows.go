//go:build windows

package main

import (
	"sync"
	"unsafe"
)

// Font is a GDI font used for measuring and rasterizing text masks.
type Font struct {
	handle hfont
	lineH  int
}

// TextMask is an 8-bit text coverage mask.
type TextMask struct {
	W, H int
	Cov  []uint8
}

var (
	gdiMu        sync.Mutex
	maskDC       hdc
	maskBmp      hbitmap
	maskOldObj   hgdiobj
	maskPtr      unsafe.Pointer
	maskW, maskH int
)

func ensureMaskDC() {
	if maskDC != 0 {
		return
	}
	maskDC = createCompatibleDC(0)
	setBkMode(maskDC, 1 /*TRANSPARENT*/)
	setTextColor(maskDC, 0x00FFFFFF)
}

func ensureMaskDIB(w, h int) {
	if maskBmp != 0 && maskW >= w && maskH >= h {
		return
	}
	if maskBmp != 0 {
		selectObject(maskDC, maskOldObj)
		deleteObject(hgdiobj(maskBmp))
		maskBmp = 0
	}
	ensureMaskDC()
	w, h = max(w, maskW), max(h, maskH)
	bmp, ptr, err := createDIB(w, h, maskDC)
	if err != nil || ptr == nil {
		return
	}
	maskBmp, maskPtr, maskW, maskH = bmp, ptr, w, h
	maskOldObj = selectObject(maskDC, hgdiobj(bmp))
}

// NewFont creates a font with the given pixel height (escapement in 1/10 degrees).
func NewFont(face string, px int, bold bool, escapement int32) *Font {
	weight := int32(400)
	if bold {
		weight = 600
	}
	if px < 8 {
		px = 8
	}
	f := &Font{handle: createFontW(-int32(px), escapement, weight, face)}
	_, f.lineH = f.Measure("Wg", 0)
	return f
}

func (f *Font) Close() {
	if f != nil && f.handle != 0 {
		deleteObject(hgdiobj(f.handle))
		f.handle = 0
	}
}

func textFlags(wrap bool, calc bool) uint32 {
	flags := uint32(dtNoPrefix)
	if wrap {
		flags |= dtWordBreak
	}
	if calc {
		flags |= dtCalcRect
	}
	return flags
}

// Measure returns the size of the rendered text. maxWidth > 0 enables word wrapping.
func (f *Font) Measure(text string, maxWidth int) (int, int) {
	gdiMu.Lock()
	defer gdiMu.Unlock()
	ensureMaskDIB(4, 4)
	if maskDC == 0 || f.handle == 0 {
		return maxWidth, 16
	}
	old := selectObject(maskDC, hgdiobj(f.handle))
	defer selectObject(maskDC, old)
	rc := rect{Right: int32(maxWidth)}
	drawTextW(maskDC, text, &rc, textFlags(maxWidth > 0, true))
	return int(rc.Right), int(rc.Bottom)
}

func (f *Font) LineHeight() int {
	if f.lineH <= 0 {
		_, f.lineH = f.Measure("Wg", 0)
	}
	if f.lineH <= 0 {
		f.lineH = 16
	}
	return f.lineH
}

// Mask rasterizes the text into a coverage mask (white text on black, luminance = coverage).
func (f *Font) Mask(text string, maxWidth int) *TextMask {
	gdiMu.Lock()
	defer gdiMu.Unlock()
	ensureMaskDIB(4, 4)
	if maskDC == 0 || f.handle == 0 || text == "" {
		return &TextMask{}
	}
	old := selectObject(maskDC, hgdiobj(f.handle))
	defer selectObject(maskDC, old)
	rc := rect{Right: int32(maxWidth)}
	drawTextW(maskDC, text, &rc, textFlags(maxWidth > 0, true))
	w, h := int(rc.Right), int(rc.Bottom)
	if maxWidth > 0 {
		w = maxWidth
	}
	if w <= 0 || h <= 0 {
		return &TextMask{}
	}
	ensureMaskDIB(w, h)
	if maskBmp == 0 {
		return &TextMask{}
	}
	bits := unsafe.Slice((*uint32)(maskPtr), maskW*maskH)
	for y := 0; y < h; y++ {
		row := bits[y*maskW : y*maskW+w]
		for i := range row {
			row[i] = 0
		}
	}
	rc = rect{Right: int32(w), Bottom: int32(h)}
	drawTextW(maskDC, text, &rc, textFlags(maxWidth > 0, false))
	gdiFlush()
	cov := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		row := bits[y*maskW : y*maskW+w]
		for x, p := range row {
			v := (p&255 + (p>>8)&255 + (p>>16)&255) / 3
			cov[y*w+x] = uint8(v)
		}
	}
	return &TextMask{W: w, H: h, Cov: cov}
}
