package main

import "math"

type DropdownItem struct {
	Command   int
	Label     string
	Shortcut  string
	Enabled   bool
	Separator bool
	Rect      Rect

	labelMask    *TextMask
	shortcutMask *TextMask
}

type DropdownMenu struct {
	Rect  Rect
	Items []DropdownItem
	Hover int
	scale float64
	theme Theme
	font  *Font
}

func NewDropdownMenu(items []DropdownItem, x, y int, screen Rect, font *Font, theme Theme, scale float64) DropdownMenu {
	menu := DropdownMenu{Items: items, Hover: -1, scale: scale, theme: theme, font: font}
	padX, padY := scalePx(18, scale), scalePx(6, scale)
	gap := scalePx(24, scale)
	rowH, separatorH := scalePx(36, scale), scalePx(8, scale)
	labelW, shortcutW, contentH := 0, 0, 0
	for i := range menu.Items {
		item := &menu.Items[i]
		if item.Separator {
			contentH += separatorH
			continue
		}
		w, _ := font.Measure(item.Label, 0)
		labelW = max(labelW, w)
		item.labelMask = font.Mask(item.Label, 0)
		if item.Shortcut != "" {
			w, _ = font.Measure(item.Shortcut, 0)
			shortcutW = max(shortcutW, w)
			item.shortcutMask = font.Mask(item.Shortcut, 0)
		}
		contentH += rowH
	}
	width := max(scalePx(180, scale), 2*padX+labelW+shortcutW+gap)
	height := contentH + 2*padY
	x = clampInt(x, screen.X0, max(screen.X1-width, screen.X0))
	if y+height > screen.Y1 {
		y -= height
	}
	y = clampInt(y, screen.Y0, max(screen.Y1-height, screen.Y0))
	menu.Rect = Rect{x, y, x + width, y + height}

	top := y + padY
	for i := range menu.Items {
		item := &menu.Items[i]
		if item.Separator {
			item.Rect = Rect{menu.Rect.X0 + padX, top, menu.Rect.X1 - padX, top + separatorH}
			top += separatorH
			continue
		}
		item.Rect = Rect{menu.Rect.X0 + scalePx(6, scale), top, menu.Rect.X1 - scalePx(6, scale), top + rowH}
		top += rowH
	}
	return menu
}

func (m *DropdownMenu) ItemAt(x, y int) int {
	if m == nil || !m.Rect.Contains(x, y) {
		return -1
	}
	for i := range m.Items {
		if !m.Items[i].Separator && m.Items[i].Rect.Contains(x, y) {
			return i
		}
	}
	return -1
}

func (m *DropdownMenu) MoveHover(delta int) int {
	if m == nil || len(m.Items) == 0 || delta == 0 {
		return -1
	}
	start := m.Hover
	if start < 0 {
		if delta > 0 {
			start = -1
		} else {
			start = 0
		}
	}
	for i := 0; i < len(m.Items); i++ {
		start = (start + delta + len(m.Items)) % len(m.Items)
		if !m.Items[start].Separator && m.Items[start].Enabled {
			m.Hover = start
			return start
		}
	}
	m.Hover = -1
	return -1
}

func (m *DropdownMenu) Draw(c *Canvas) {
	if m == nil || m.Rect.Empty() {
		return
	}
	s := m.scale
	radius := float64(scalePx(m.theme.ControlRadius, s))
	c.FillRoundRectShadow(m.Rect, radius, scaledShadowLayers(m.theme.ShadowLevel2[:], s), m.theme.Color(ColorShadow))
	c.FillRoundRect(m.Rect, radius, m.theme.Color(ColorSurfaceMain))
	c.StrokeRectIn(m.Rect, radius, math.Max(s, 1), m.theme.Color(ColorControlBorder))
	for i := range m.Items {
		item := &m.Items[i]
		if item.Separator {
			y := item.Rect.Y0 + item.Rect.H()/2
			c.StrokeLine(float64(item.Rect.X0), float64(y)+0.5, float64(item.Rect.X1), float64(y)+0.5,
				math.Max(s, 1), m.theme.Color(ColorNeutral20))
			continue
		}
		if i == m.Hover && item.Enabled {
			c.FillRoundRect(item.Rect, float64(scalePx(m.theme.ControlRadius, s)), m.theme.Color(ColorNeutral10))
		}
		textColor := m.theme.Color(ColorTextPrimary)
		if !item.Enabled {
			textColor = m.theme.Color(ColorTextTertiary)
		}
		if item.labelMask != nil {
			c.DrawMask(item.labelMask, item.Rect.X0+scalePx(12, s), item.Rect.Y0+(item.Rect.H()-item.labelMask.H)/2, textColor)
		}
		if item.shortcutMask != nil {
			c.DrawMask(item.shortcutMask, item.Rect.X1-scalePx(12, s)-item.shortcutMask.W,
				item.Rect.Y0+(item.Rect.H()-item.shortcutMask.H)/2, m.theme.Color(ColorTextTertiary))
		}
	}
}
