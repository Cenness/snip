//go:build !windows

package main

import (
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Font is a minimal portable stand-in for the GDI font (used for tests on non-Windows hosts).
type Font struct {
	face  font.Face
	lineH int
}

type TextMask struct {
	W, H int
	Cov  []uint8
}

func NewFont(face string, px int, bold bool, escapement int32) *Font {
	f := &Font{face: basicfont.Face7x13, lineH: 13}
	return f
}

func (f *Font) Close() {}

func (f *Font) LineHeight() int { return f.lineH }

func wrap(text string, maxWidth int) []string {
	var lines []string
	for _, para := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if maxWidth <= 0 {
			lines = append(lines, para)
			continue
		}
		cur := ""
		for _, r := range para {
			if cur != "" && len([]rune(cur))+1 > maxWidth/7 {
				lines = append(lines, cur)
				cur = string(r)
				continue
			}
			cur += string(r)
		}
		lines = append(lines, cur)
	}
	return lines
}

func (f *Font) Measure(text string, maxWidth int) (int, int) {
	lines := wrap(text, maxWidth)
	w := 0
	for _, l := range lines {
		adv := font.MeasureString(f.face, l).Ceil()
		w = max(w, adv)
	}
	if maxWidth > 0 {
		w = maxWidth
	}
	return w, len(lines) * f.lineH
}

func (f *Font) Mask(text string, maxWidth int) *TextMask {
	w, h := f.Measure(text, maxWidth)
	if w <= 0 || h <= 0 || text == "" {
		return &TextMask{}
	}
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	d := font.Drawer{Dst: m, Src: image.NewUniform(color.Opaque), Face: f.face}
	for i, l := range wrap(text, maxWidth) {
		d.Dot = fixed.P(0, (i+1)*f.lineH-2)
		d.DrawString(l)
	}
	cov := make([]uint8, w*h)
	copy(cov, m.Pix)
	return &TextMask{W: w, H: h, Cov: cov}
}
