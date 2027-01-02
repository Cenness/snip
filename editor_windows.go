//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const editorClassName = "SnipEditorWindow"

type CaptureAction int

const (
	ActionNone CaptureAction = iota
	ActionCopy
	ActionUpload
	ActionSave
)

// CaptureResult is what the editor hands back to the application when it closes.
type CaptureResult struct {
	Action CaptureAction
	Image  *Img
	Path   string
}

type dragMode int

const (
	dragNone dragMode = iota
	dragSelect
	dragMoveSel
	dragResize
	dragDraw
	dragText
	dragCrop
	dragMoveAnn
	dragToolbar
	dragSlider
)

var (
	editors      = map[hwnd]*editor{}
	activeEditor *editor
	editorProc   = syscall.NewCallback(editorWndProc)
	editProc     = syscall.NewCallback(editSubclassProc)
	editorClass  = mustUTF16Ptr(editorClassName)
)

type editor struct {
	app     *App
	cfg     *Config
	hwnd    hwnd
	img     *Img
	dim     []uint32
	vx, vy  int
	primary Rect
	scale   float64

	frameDC  hdc
	frameBmp hbitmap
	frameOld hgdiobj
	framePix []uint32

	textFont     *Font
	uiFont       *Font
	iconFont     *Font
	calloutBrush hbrush
	editBrush    hbrush

	sel          Rect
	hasSel       bool
	toolbarReady bool
	tool         Tool
	color        uint32
	size         int

	anns   []*Annotation
	undo   [][]*Annotation
	redo   [][]*Annotation
	cur    *Annotation
	penPts []Pt

	dragMode                   dragMode
	startX, startY, curX, curY int
	handleIdx                  int
	resizeBase                 Rect
	offX, offY                 int
	dragAnn                    int
	dragMoved                  bool
	mouseX, mouseY             int

	selAnn      int
	editAnn     int
	editHwnd    hwnd
	editOld     uintptr
	editPending bool

	tb       Toolbar
	menu     DropdownMenu
	menuOpen bool
	dimCache DimCache

	dirty         bool
	renderPending bool
	lastRender    uint64
	result        *CaptureResult
}

// --- window procedure ---

func editorWndProc(h hwnd, m uint32, wp, lp uintptr) (result uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("editor panic: %v", r)
			if m == wmCreate {
				if e := editors[h]; e != nil {
					e.releaseResources()
					e.app = nil
				}
				result = ^uintptr(0)
			}
		}
	}()
	e := editors[h]
	if e == nil {
		if m == wmCreate {
			var cs createStruct
			copyFromAddress(unsafe.Pointer(&cs), lp, unsafe.Sizeof(cs))
			e = (*editor)(cs.Params)
			e.hwnd = h
			editors[h] = e
			activeEditor = e
			if err := e.onCreate(); err != nil {
				logf("editor init failed: %v", err)
				e.releaseResources()
				e.app = nil
				return ^uintptr(0)
			}
			return 0
		}
		return defWindowProc(h, m, wp, lp)
	}
	return e.handle(m, wp, lp)
}

func mouseCoords(lp uintptr) (int, int) {
	return int(int16(lp & 0xFFFF)), int(int16(lp >> 16))
}

func (e *editor) handle(m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		e.onPaint()
		return 0
	case wmDpiChanged:
		return 0 // keep covering the whole virtual screen
	case wmClose:
		e.cancel()
		return 0
	case wmDestroy:
		e.onDestroy()
		return 0
	case wmKeyDown, wmSysKeyDown:
		e.onKey(uint32(wp))
		return 0
	case wmMouseMove:
		x, y := mouseCoords(lp)
		e.mouseX, e.mouseY = x, y
		e.onMouseMove(x, y)
		return 0
	case wmLButtonDown:
		x, y := mouseCoords(lp)
		setCaptureMouse(e.hwnd)
		e.onDown(x, y)
		return 0
	case wmLButtonUp:
		x, y := mouseCoords(lp)
		releaseCaptureMouse()
		e.onUp(x, y)
		return 0
	case wmLButtonDblClk:
		x, y := mouseCoords(lp)
		e.onDoubleClick(x, y)
		return 0
	case wmRButtonUp:
		x, y := mouseCoords(lp)
		e.onRightClick(x, y)
		return 0
	case wmMouseWheel:
		e.onWheel(int16(wp >> 16))
		return 0
	case wmSetCursor:
		if lp&0xFFFF == htClient {
			setCursor(e.currentCursor())
			return 1
		}
	case wmCtlColorEdit:
		return e.onCtlColor(hdc(wp), hwnd(lp))
	case wmCommand:
		if lp != 0 && hwnd(lp) == e.editHwnd && (wp>>16)&0xFFFF == enChange {
			if !e.editPending {
				e.editPending = true
				postMessage(e.hwnd, wmAppEditChange, 0, 0)
			}
		}
		return 0
	case wmAppEditChange:
		e.editPending = false
		e.applyEditChange()
		return 0
	case wmTimer:
		if wp == 1 {
			killTimer(e.hwnd, 1)
			e.renderPending = false
			e.renderNow()
		}
		return 0
	}
	return defWindowProc(e.hwnd, m, wp, lp)
}

// --- lifecycle ---

func (e *editor) onCreate() error {
	dpi := dpiForWindow(e.hwnd)
	e.scale = float64(dpi) / 96
	if e.scale <= 0 {
		e.scale = 1
	}
	if e.app.theme.Name == "" {
		e.app.theme = LightTheme()
	}
	if client, ok := getClientRect(e.hwnd); ok {
		logf("editor capture=%dx%d client=%dx%d dpi=%d", e.img.W, e.img.H, client.W(), client.H(), dpi)
	}
	e.frameDC = createCompatibleDC(0)
	bmp, ptr, err := createDIB(e.img.W, e.img.H, e.frameDC)
	if err != nil {
		return fmt.Errorf("frame buffer: %w", err)
	}
	e.frameBmp = bmp
	e.frameOld = selectObject(e.frameDC, hgdiobj(bmp))
	e.framePix = unsafe.Slice((*uint32)(ptr), e.img.W*e.img.H)

	ed := e.cfg.Editor
	e.textFont = NewFont(ed.Font, int(math.Round(float64(ed.FontSize)*e.scale)), false, 0)
	bodyFont := e.app.theme.Font(FontBody)
	e.uiFont = NewFont(bodyFont.Family, scalePx(bodyFont.Size, e.scale), bodyFont.Weight >= 600, 0)
	e.iconFont = NewFont(bodyFont.Family, scalePx(bodyFont.Size, e.scale), true, 0)
	e.calloutBrush = createSolidBrush(rgbRef(e.cfg.calloutBackground()))
	e.editBrush = createSolidBrush(rgbRef(e.app.theme.Color(ColorSurfaceMain)))
	e.rebuildDim()

	e.color = e.cfg.editorColor()
	e.size = e.cfg.Editor.Size
	e.selAnn, e.editAnn = -1, -1
	e.tb.Min, e.tb.Max, e.tb.Value = 1, 10, e.size
	e.tb.Color = e.color
	e.tb.Active = ToolSelect
	e.tb.theme = e.app.theme
	e.tb.Layout(e.scale, e.uiFont, e.iconFont)
	e.tb.Place(e.sel, false, e.primary, e.screenRect())
	e.dirty = true
	return nil
}

func (e *editor) rebuildDim() {
	e.dim = make([]uint32, len(e.img.Pix))
	DimCopy(e.dim, e.img.Pix, e.selectionDimFactor())
	e.dimCache = DimCache{}
}

func (e *editor) onDestroy() {
	e.commitEdit()
	res := e.result
	app := e.app
	e.releaseResources()
	e.app = nil
	if res != nil && app != nil {
		app.onCaptureDone(res)
	}
}

func (e *editor) releaseResources() {
	delete(editors, e.hwnd)
	if activeEditor == e {
		activeEditor = nil
	}
	if e.frameDC != 0 {
		if e.frameOld != 0 {
			selectObject(e.frameDC, e.frameOld)
		}
		if e.frameBmp != 0 {
			deleteObject(hgdiobj(e.frameBmp))
		}
		deleteDC(e.frameDC)
		e.frameDC = 0
		e.frameBmp = 0
		e.frameOld = 0
	}
	e.textFont.Close()
	e.uiFont.Close()
	e.iconFont.Close()
	if e.calloutBrush != 0 {
		deleteObject(hgdiobj(e.calloutBrush))
		e.calloutBrush = 0
	}
	if e.editBrush != 0 {
		deleteObject(hgdiobj(e.editBrush))
		e.editBrush = 0
	}
}

func (e *editor) cancel() { e.close(nil) }

func (e *editor) close(res *CaptureResult) {
	if res != nil && (res.Action == ActionCopy || res.Action == ActionUpload) {
		res.Image = e.renderExport()
	}
	e.result = res
	destroyWindow(e.hwnd)
}

// --- geometry helpers ---

func (e *editor) screenRect() Rect { return Rect{0, 0, e.img.W, e.img.H} }
func (e *editor) dragRect() Rect   { return RectC(e.startX, e.startY, e.curX, e.curY) }
func (e *editor) handleSize() int  { return max(8, scalePx(8, e.scale)) }
func (e *editor) penWidth() int    { return max(1, int(math.Round(float64(e.size)*e.scale))) }
func (e *editor) padPx() float64   { return math.Max(3, math.Round(4*e.scale)) }
func (e *editor) pixSize() int {
	return max(2, int(math.Round(float64(e.cfg.Editor.PixelateSize)*e.scale)))
}
func (e *editor) selectionDimFactor() int {
	return int(math.Round((1 - e.cfg.Editor.SelectionDim) * 256))
}
func (e *editor) dimFactor() int { return int(math.Round((1 - e.cfg.Editor.Dim) * 256)) }

func (e *editor) drawOpts() DrawOpts {
	return DrawOpts{
		DimFactor:     e.dimFactor(),
		FillAlpha:     int(math.Round(e.cfg.Editor.FillOpacity * 255)),
		CalloutBg:     e.cfg.calloutBackground(),
		CalloutBorder: math.Max(1, math.Round(float64(e.cfg.Editor.CalloutBorder)*e.scale)),
		Font:          e.textFont,
	}
}

type keyMods struct{ shift, ctrl, alt bool }

func readMods() keyMods {
	return keyMods{keyDown(vkShift), keyDown(vkControl), keyDown(vkMenu)}
}

func (e *editor) markChanged() {
	e.dimCache.Dirty = true
	e.dirty = true
}

// --- rendering ---

func (e *editor) render() {
	w, h := e.img.W, e.img.H
	c := &Canvas{pix: e.framePix, w: w, h: h}
	opts := e.drawOpts()
	var tb *Toolbar
	if e.toolbarReady {
		tb = &e.tb
	}
	ComposeFrameThemed(c, e.img.Pix, e.dim, w, e.sel, e.hasSel, e.anns, e.cur, &opts, &e.dimCache, e.selAnn,
		e.dragMode == dragSelect || e.dragMode == dragResize, e.uiFont, tb, e.app.theme, e.scale)
	// tool previews
	switch e.dragMode {
	case dragText:
		if r := e.dragRect(); !r.Empty() {
			c.DashedRect(r, e.app.theme.Color(ColorSelectionDashLight), 4, 0)
		}
	case dragCrop:
		if r := e.dragRect(); !r.Empty() {
			c.DimInPlace(r, e.dimFactor())
			c.DashedRect(r, e.app.theme.Color(ColorSelectionDashLight), 4, 0)
		}
	}
	// the previews above are drawn after the toolbar: redraw the toolbar so it stays on top
	if e.toolbarReady && (e.dragMode == dragText || e.dragMode == dragCrop) {
		e.tb.Draw(c)
	}
	if e.editAnn >= 0 && e.editAnn < len(e.anns) {
		box := e.anns[e.editAnn].TextBox()
		radius := float64(scalePx(e.app.theme.ControlRadius, e.scale))
		c.FillRoundRectShadow(box, radius, scaledShadowLayers(e.app.theme.ShadowLevel1[:], e.scale), e.app.theme.Color(ColorShadow))
		c.FillRoundRect(box, radius, e.app.theme.Color(ColorSurfaceMain))
		c.StrokeRectIn(box, radius, math.Max(e.scale, 1), e.app.theme.Color(ColorControlBorderFocus))
	}
	if e.menuOpen {
		e.menu.Draw(c)
	}
	e.dirty = false
	e.lastRender = getTickCount64()
}

func (e *editor) present(dc hdc) {
	bitBlt(dc, 0, 0, e.img.W, e.img.H, e.frameDC, 0, 0, srccopy)
}

func (e *editor) renderNow() {
	if e.frameDC == 0 {
		return
	}
	e.render()
	dc := getDC(e.hwnd)
	e.present(dc)
	releaseDC(e.hwnd, dc)
}

// requestRender renders now, or coalesces to a short timer when called faster than ~120 fps.
func (e *editor) requestRender() {
	elapsed := getTickCount64() - e.lastRender
	if elapsed >= 8 {
		e.renderNow()
		return
	}
	if !e.renderPending {
		e.renderPending = true
		setTimer(e.hwnd, 1, uint32(8-elapsed))
	}
}

func (e *editor) onPaint() {
	var ps paintStruct
	dc := beginPaint(e.hwnd, &ps)
	if e.dirty {
		e.render()
	}
	e.present(dc)
	endPaint(e.hwnd, &ps)
}

// renderExport renders the final image: the selection (or the whole image) with all annotations.
func (e *editor) renderExport() *Img {
	r := e.screenRect()
	if e.hasSel {
		r = e.sel
	}
	opts := e.drawOpts()
	return RenderExport(e.img.Pix, e.img.W, e.img.H, r, e.anns, &opts)
}

// --- mouse ---

func (e *editor) annAt(x, y int) int {
	for i := len(e.anns) - 1; i >= 0; i-- {
		if e.anns[i].Hit(x, y) {
			return i
		}
	}
	return -1
}

func (e *editor) onDown(x, y int) {
	if e.menuOpen {
		if e.menu.Rect.Contains(x, y) {
			if idx := e.menu.ItemAt(x, y); idx >= 0 && e.menu.Items[idx].Enabled {
				e.chooseMenuItem(idx)
			}
			return
		}
		e.menuOpen = false
		e.renderNow()
	}
	e.commitEdit()
	setFocus(e.hwnd)
	e.curX, e.curY = x, y
	e.startX, e.startY = x, y
	if e.toolbarReady && e.tb.paletteOpen {
		if paletteItem := e.tb.colorPaletteItemAt(x, y); paletteItem >= 0 {
			e.tb.closeColorPalette()
			if paletteItem == len(colorPalette) {
				e.pickColor()
			} else {
				e.color = colorPalette[paletteItem]
				e.tb.Color = e.color
				e.markChanged()
			}
			e.renderNow()
			return
		}
		if e.tb.paletteRect.Contains(x, y) {
			e.tb.closeColorPalette()
			e.renderNow()
			return
		}
		if idx := e.tb.ItemAt(x, y); idx >= 0 && e.tb.items[idx].Kind == tbColor {
			e.tb.closeColorPalette()
			e.renderNow()
			return
		}
		e.tb.closeColorPalette()
	}

	if e.toolbarReady && e.tb.Tab.Contains(x, y) {
		e.dragMode = dragToolbar
		e.offX, e.offY = e.tb.Rect.X0, e.tb.Rect.Y0
		e.markChanged()
		return
	}
	if e.toolbarReady {
		if idx := e.tb.ItemAt(x, y); idx >= 0 {
			e.onItemClick(idx, x, y)
			return
		}
	}
	if e.hasSel && !e.sel.Empty() {
		if h := HandleAt(e.sel, e.handleSize(), x, y); h >= 0 {
			e.dragMode = dragResize
			e.handleIdx = h
			e.resizeBase = e.sel
			e.markChanged()
			return
		}
	}
	switch e.tool {
	case ToolSelect:
		if i := e.annAt(x, y); i >= 0 {
			e.selAnn = i
			e.dragMode = dragMoveAnn
			e.dragAnn = i
			e.dragMoved = false
			e.markChanged()
			return
		}
		e.selAnn = -1
		if e.hasSel && e.sel.Contains(x, y) {
			// inside the selection: move it (a double click confirms)
			e.dragMode = dragMoveSel
			e.offX, e.offY = x-e.sel.X0, y-e.sel.Y0
		} else {
			// outside: start a new selection
			e.dragMode = dragSelect
			e.sel = Rect{x, y, x, y}
			e.hasSel = true
		}
	case ToolText, ToolCallout:
		e.dragMode = dragText
	case ToolCrop:
		e.dragMode = dragCrop
	default:
		e.dragMode = dragDraw
		e.penPts = []Pt{{float64(x), float64(y)}}
		e.cur = e.buildShape(readMods())
		e.selAnn = -1
	}
	e.markChanged()
}

func (e *editor) onMouseMove(x, y int) {
	x, y = clampInt(x, 0, e.img.W-1), clampInt(y, 0, e.img.H-1)
	dx, dy := x-e.curX, y-e.curY
	e.curX, e.curY = x, y
	switch e.dragMode {
	case dragNone:
		if e.menuOpen {
			hover := e.menu.ItemAt(x, y)
			if hover >= 0 && !e.menu.Items[hover].Enabled {
				hover = -1
			}
			if hover != e.menu.Hover {
				e.menu.Hover = hover
				e.requestRender()
			}
			return
		}
		hover := -1
		if e.toolbarReady && !e.tb.Tab.Contains(x, y) {
			hover = e.tb.ItemAt(x, y)
		}
		paletteHover := -1
		if e.toolbarReady {
			paletteHover = e.tb.colorPaletteItemAt(x, y)
		}
		if hover != e.tb.Hover || paletteHover != e.tb.paletteHover {
			e.tb.Hover = hover
			e.tb.paletteHover = paletteHover
			e.dirty = true
			e.requestRender()
		}
		return
	case dragSelect:
		e.sel = e.dragRect()
	case dragMoveSel:
		e.sel = e.sel.Translate(x-e.offX-e.sel.X0, y-e.offY-e.sel.Y0).Clip(e.img.W, e.img.H)
	case dragResize:
		e.resizeSelection(x, y)
	case dragDraw:
		if e.tool == ToolPen {
			last := e.penPts[len(e.penPts)-1]
			if math.Hypot(float64(x)-last.X, float64(y)-last.Y) >= 1 {
				e.penPts = append(e.penPts, Pt{float64(x), float64(y)})
			}
		}
		e.cur = e.buildShape(readMods())
	case dragText, dragCrop:
	case dragMoveAnn:
		a := e.anns[e.dragAnn]
		if !e.dragMoved && (x != e.startX || y != e.startY) {
			e.pushUndo()
			e.anns[e.dragAnn] = cloneAnn(a)
			a = e.anns[e.dragAnn]
			e.dragMoved = true
		}
		if e.dragMoved {
			a.MoveBy(float64(dx), float64(dy))
			e.markChanged()
		}
	case dragToolbar:
		e.tb.manual = true
		e.tb.moveTo(e.offX+(x-e.startX), e.offY+(y-e.startY))
		e.clampToolbar()
	case dragSlider:
		if idx := e.tb.ItemAt(e.startX, e.startY); idx >= 0 && e.tb.items[idx].Kind == tbSlider {
			v := e.tb.SliderValue(e.tb.items[idx].Rect, x)
			if v != e.size {
				e.size = v
				e.tb.Value = v
			}
		}
	}
	e.requestRender()
}

func resizeRect(r Rect, handle, x, y int) Rect {
	x0, y0, x1, y1 := r.X0, r.Y0, r.X1, r.Y1
	switch handle {
	case 0:
		x0, y0 = x, y
	case 1:
		y0 = y
	case 2:
		x1, y0 = x, y
	case 3:
		x1 = x
	case 4:
		x1, y1 = x, y
	case 5:
		y1 = y
	case 6:
		x0, y1 = x, y
	case 7:
		x0 = x
	}
	return Rect{x0, y0, x1, y1}
}

func (e *editor) resizeSelection(x, y int) {
	r := resizeRect(e.resizeBase, e.handleIdx, x, y)
	e.sel = RectC(r.X0, r.Y0, r.X1, r.Y1).Clip(e.img.W, e.img.H)
	e.hasSel = !e.sel.Empty()
	if !e.hasSel {
		e.sel = Rect{}
	}
}

func (e *editor) clampToolbar() {
	w, h := e.img.W, e.img.H
	tw, th := e.tb.fullWidth(), e.tb.Rect.H()
	x := clampInt(e.tb.Rect.X0, 0, max(w-tw, 0))
	y := clampInt(e.tb.Rect.Y0, 0, max(h-th, 0))
	e.tb.moveTo(x, y)
}

func (e *editor) onUp(x, y int) {
	switch e.dragMode {
	case dragSelect:
		e.sel = e.dragRect().Clip(e.img.W, e.img.H)
		if e.sel.W() < 2 || e.sel.H() < 2 {
			e.hasSel = false
			e.sel = Rect{}
		} else {
			e.toolbarReady = true
		}
		e.tb.manual = false
		e.tb.Place(e.sel, e.hasSel, e.primary, e.screenRect())
	case dragResize:
		x, y = clampInt(x, 0, e.img.W-1), clampInt(y, 0, e.img.H-1)
		e.resizeSelection(x, y)
	case dragDraw:
		e.curX, e.curY = x, y
		a := e.buildShape(readMods())
		if !a.Degenerate() {
			e.pushUndo()
			e.anns = append(e.anns, a)
		}
		e.cur = nil
		e.penPts = nil
	case dragText:
		e.curX, e.curY = x, y
		e.finishTextDrag()
	case dragCrop:
		r := e.dragRect().Clip(e.img.W, e.img.H)
		if r.W() >= 2 && r.H() >= 2 {
			e.crop(r)
		}
	}
	e.dragMode = dragNone
	e.tb.Pressed = -1
	e.markChanged()
	e.renderNow()
}

func (e *editor) onDoubleClick(x, y int) {
	if e.menuOpen {
		return
	}
	if e.toolbarReady && (e.tb.Tab.Contains(x, y) || e.tb.ItemAt(x, y) >= 0 || e.tb.paletteRect.Contains(x, y)) {
		return
	}
	if e.tool == ToolSelect {
		if i := e.annAt(x, y); i >= 0 {
			k := e.anns[i].Kind
			if k == KindText || k == KindCallout {
				e.selAnn = i
				e.beginEdit(i, false)
				return
			}
		}
	}
	if e.hasSel && e.sel.Contains(x, y) {
		e.confirm()
	}
}

func (e *editor) onRightClick(x, y int) {
	if e.tb.paletteOpen {
		e.tb.closeColorPalette()
		e.renderNow()
	}
	e.commitEdit()
	e.popupMenu(x, y)
}

func (e *editor) onWheel(delta int16) {
	v := e.size
	if delta > 0 {
		v++
	} else {
		v--
	}
	v = clampInt(v, e.tb.Min, e.tb.Max)
	if v != e.size {
		e.size = v
		e.tb.Value = v
		e.markChanged()
		e.renderNow()
	}
}

func (e *editor) onItemClick(idx, x, y int) {
	switch e.tb.items[idx].Kind {
	case tbColor:
		e.tb.toggleColorPalette(e.screenRect())
	case tbSlider:
		e.dragMode = dragSlider
		e.size = e.tb.SliderValue(e.tb.items[idx].Rect, x)
		e.tb.Value = e.size
		e.tb.Pressed = idx
		e.markChanged()
	case tbTool:
		e.tool = e.tb.items[idx].Tool
		e.tb.Active = e.tool
		e.selAnn = -1
		e.markChanged()
	case tbSave:
		e.save()
	case tbUpload:
		e.upload()
	case tbMenu:
		e.popupMenu(x, y)
		return
	}
	e.renderNow()
}

func (e *editor) chooseMenuItem(idx int) {
	if idx < 0 || idx >= len(e.menu.Items) {
		return
	}
	item := e.menu.Items[idx]
	if !item.Enabled || item.Separator {
		return
	}
	e.menuOpen = false
	e.markChanged()
	e.renderNow()
	e.runMenuCommand(item.Command)
}

func (e *editor) runMenuCommand(command int) {
	switch command {
	case 1:
		e.undoLast()
	case 2:
		e.redoLast()
	case 3:
		e.copyImage()
	case 4:
		e.save()
	case 5:
		e.upload()
	case 6:
		e.deleteAnn(e.selAnn)
	case 7:
		e.hasSel = false
		e.sel = Rect{}
		e.tb.manual = false
		e.tb.Place(e.sel, false, e.primary, e.screenRect())
		e.markChanged()
		e.renderNow()
	case 8:
		e.cancel()
	}
}

// --- shapes ---

func toolKind(t Tool) AnnKind {
	switch t {
	case ToolArrow:
		return KindArrow
	case ToolLine:
		return KindLine
	case ToolRect:
		return KindRect
	case ToolEllipse:
		return KindEllipse
	}
	return KindPen
}

func (e *editor) buildShape(m keyMods) *Annotation {
	x0, y0 := float64(e.startX), float64(e.startY)
	x1, y1 := float64(e.curX), float64(e.curY)
	a := &Annotation{X0: x0, Y0: y0, X1: x1, Y1: y1, Width: e.penWidth(), Color: e.color, Kind: toolKind(e.tool)}
	switch e.tool {
	case ToolArrow, ToolLine:
		if m.shift {
			x1, y1 = SnapLine(x0, y0, x1, y1)
		}
		a.X1, a.Y1 = x1, y1
	case ToolRect, ToolEllipse:
		a.Fill, a.Dim = m.ctrl, m.alt
		if m.shift {
			dx, dy := x1-x0, y1-y0
			mx := math.Max(math.Abs(dx), math.Abs(dy))
			x1, y1 = x0+float64(sign(dx))*mx, y0+float64(sign(dy))*mx
		}
		a.X1, a.Y1 = x1, y1
	case ToolPen:
		a.Dim = m.alt
		a.Points = e.penPts
		if m.shift && len(e.penPts) > 0 {
			a.Points = []Pt{e.penPts[0], {x1, y1}}
		}
	case ToolPixelate:
		a.Kind = KindPixelate
		a.PixSize = e.pixSize()
		a.Dim = m.alt
		if m.shift {
			dx, dy := x1-x0, y1-y0
			mx := math.Max(math.Abs(dx), math.Abs(dy))
			x1, y1 = x0+float64(sign(dx))*mx, y0+float64(sign(dy))*mx
		}
		a.X1, a.Y1 = x1, y1
	}
	return a
}

// --- undo ---

func cloneAnn(a *Annotation) *Annotation {
	b := *a
	b.Points = append([]Pt(nil), a.Points...)
	b.mask = nil
	return &b
}

func (e *editor) snapshot() []*Annotation {
	out := make([]*Annotation, len(e.anns))
	copy(out, e.anns)
	return out
}

func (e *editor) pushUndo() {
	e.undo = append(e.undo, e.snapshot())
	if len(e.undo) > 100 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
}

func (e *editor) undoLast() {
	e.cancelAnnotationDrag()
	if len(e.undo) == 0 {
		return
	}
	e.redo = append(e.redo, e.snapshot())
	e.anns = e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.selAnn = -1
	e.markChanged()
	e.renderNow()
}

func (e *editor) redoLast() {
	e.cancelAnnotationDrag()
	if len(e.redo) == 0 {
		return
	}
	e.undo = append(e.undo, e.snapshot())
	e.anns = e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.selAnn = -1
	e.markChanged()
	e.renderNow()
}

func (e *editor) deleteAnn(i int) {
	if i < 0 || i >= len(e.anns) {
		return
	}
	e.cancelAnnotationDrag()
	e.pushUndo()
	e.anns = append(e.anns[:i], e.anns[i+1:]...)
	e.selAnn = -1
	e.markChanged()
	e.renderNow()
}

func (e *editor) cancelAnnotationDrag() {
	if e.dragMode == dragMoveAnn {
		e.dragMode = dragNone
		e.dragAnn = -1
		e.dragMoved = false
	}
}

// --- text tools ---

func (e *editor) finishTextDrag() {
	a := &Annotation{Width: e.penWidth(), Color: e.color, Pad: e.padPx()}
	r := e.dragRect()
	small := r.W() < 8 && r.H() < 8
	if e.tool == ToolText {
		a.Kind = KindText
		if small {
			a.X0, a.Y0 = float64(e.startX), float64(e.startY)
		} else {
			a.Wrap = true
			a.X0, a.Y0, a.X1 = float64(r.X0), float64(r.Y0), float64(r.X1)
		}
	} else {
		a.Kind = KindCallout
		a.TX, a.TY = float64(e.startX), float64(e.startY)
		if small {
			a.AX, a.AY = a.TX+24*e.scale, a.TY+24*e.scale
			a.QX, a.QY = 1, 1
		} else {
			a.AX, a.AY = float64(e.curX), float64(e.curY)
			a.QX, a.QY = sign(float64(e.curX-e.startX)), sign(float64(e.curY-e.startY))
			if a.QX == 0 {
				a.QX = 1
			}
			if a.QY == 0 {
				a.QY = 1
			}
			if r.W() >= 8 {
				a.Wrap = true
				a.X0, a.X1 = float64(r.X0), float64(r.X1)
			}
		}
	}
	e.pushUndo()
	e.anns = append(e.anns, a)
	e.beginEdit(len(e.anns)-1, true)
}

// layoutTextAnn measures the text and positions the text box / callout box.
func (e *editor) layoutTextAnn(a *Annotation) {
	f := e.textFont
	w := a.WrapWidth()
	if a.Kind == KindCallout && a.Wrap {
		w -= int(2 * math.Round(a.Pad))
	}
	text := a.Text
	if text == "" {
		text = " "
	}
	tw, th := f.Measure(text, w)
	if th < f.LineHeight() {
		th = f.LineHeight()
	}
	if w > 0 {
		tw = w
	}
	tw = max(tw, 4)
	if a.Kind == KindText {
		a.X1 = a.X0 + float64(tw)
		a.Y1 = a.Y0 + float64(th)
		return
	}
	bw, bh := float64(tw)+2*a.Pad, float64(th)+2*a.Pad
	if a.QX > 0 {
		a.X0, a.X1 = a.AX, a.AX+bw
	} else {
		a.X0, a.X1 = a.AX-bw, a.AX
	}
	if a.QY > 0 {
		a.Y0, a.Y1 = a.AY, a.AY+bh
	} else {
		a.Y0, a.Y1 = a.AY-bh, a.AY
	}
}

// beginEdit starts editing annotation i in a child EDIT control.
func (e *editor) editControlRect(box Rect) Rect {
	inset := max(1, scalePx(1, e.scale))
	if box.W() <= 2*inset || box.H() <= 2*inset {
		return box
	}
	return Rect{box.X0 + inset, box.Y0 + inset, box.X1 - inset, box.Y1 - inset}
}

func (e *editor) beginEdit(i int, isNew bool) {
	if i < 0 || i >= len(e.anns) {
		return
	}
	if !isNew {
		e.pushUndo()
		e.anns[i] = cloneAnn(e.anns[i])
	}
	a := e.anns[i]
	e.editAnn = i
	e.selAnn = -1
	e.layoutTextAnn(a)
	e.markChanged()
	e.renderNow() // paint the box before the edit control covers it

	box := a.TextBox()
	control := e.editControlRect(box)
	cls := mustUTF16Ptr("EDIT")
	h, err := createWindowEx(0, cls, nil, wsChild|wsVisible|esMultiline|esAutoVScroll,
		control.X0, control.Y0, max(control.W(), 1), max(control.H(), 1), e.hwnd, 0, e.app.inst, nil)
	if err != nil {
		logf("edit control: %v", err)
		e.editAnn = -1
		return
	}
	e.editHwnd = h
	e.editOld = setWindowLongPtr(h, gwlpWndProc, editProc)
	sendMessage(h, wmSetFont, uintptr(e.textFont.handle), 1)
	sendMessage(h, emLimitText, 1<<20, 0)
	if a.Text != "" {
		setWindowText(h, a.Text)
	}
	setFocus(h)
}

func editSubclassProc(h hwnd, m uint32, wp, lp uintptr) uintptr {
	e := activeEditor
	if e != nil && h == e.editHwnd && e.editHwnd != 0 {
		switch m {
		case wmKeyDown:
			if wp == vkReturn && !keyDown(vkShift) {
				e.commitEdit()
				return 0
			}
			if wp == vkEscape {
				e.commitEdit()
				return 0
			}
		}
	}
	if e != nil && e.editOld != 0 {
		return callWindowProc(e.editOld, h, m, wp, lp)
	}
	return defWindowProc(h, m, wp, lp)
}

func (e *editor) onCtlColor(dc hdc, child hwnd) uintptr {
	if child == e.editHwnd && e.editHwnd != 0 && e.editAnn >= 0 && e.editAnn < len(e.anns) {
		a := e.anns[e.editAnn]
		setTextColor(dc, rgbRef(a.Color))
		if a.Kind == KindCallout {
			setBkMode(dc, 2 /*OPAQUE*/)
			setBkColor(dc, rgbRef(e.cfg.calloutBackground()))
			return uintptr(e.calloutBrush)
		}
		setBkMode(dc, 2 /*OPAQUE*/)
		setBkColor(dc, rgbRef(e.app.theme.Color(ColorSurfaceMain)))
		return uintptr(e.editBrush)
	}
	return defWindowProc(e.hwnd, wmCtlColorEdit, uintptr(dc), uintptr(child))
}

// applyEditChange updates the annotation from the edit control and resizes the control.
func (e *editor) applyEditChange() {
	if e.editHwnd == 0 || e.editAnn < 0 || e.editAnn >= len(e.anns) {
		return
	}
	a := e.anns[e.editAnn]
	old := a.TextBox()
	a.Text = getWindowText(e.editHwnd)
	a.mask = nil
	e.layoutTextAnn(a)
	box := a.TextBox()
	if box != old {
		control := e.editControlRect(box)
		setWindowPos(e.editHwnd, control.X0, control.Y0, max(control.W(), 1), max(control.H(), 1), swpNoZOrder|swpNoActivate)
		u := old.Union(box).Inflate(int(e.padPx()) + 6)
		e.markChanged()
		invalidateRect(e.hwnd, &rect{int32(u.X0), int32(u.Y0), int32(u.X1), int32(u.Y1)}, false)
		updateWindow(e.hwnd)
	}
	invalidateRect(e.editHwnd, nil, false)
	updateWindow(e.editHwnd)
}

// commitEdit finishes text editing.
func (e *editor) commitEdit() {
	if e.editHwnd == 0 {
		return
	}
	h := e.editHwnd
	text := NormalizeText(getWindowText(h))
	i := e.editAnn
	e.editHwnd = 0
	e.editAnn = -1
	destroyWindow(h)
	setFocus(e.hwnd)
	if i >= 0 && i < len(e.anns) {
		a := e.anns[i]
		if text == "" {
			e.anns = append(e.anns[:i], e.anns[i+1:]...)
			e.selAnn = -1
		} else {
			a.Text = text
			a.mask = nil
			e.layoutTextAnn(a)
			e.selAnn = i
		}
	}
	e.markChanged()
	e.renderNow()
}

// --- crop ---

func (e *editor) crop(r Rect) {
	nimg := NewImg(r.W(), r.H())
	for y := 0; y < r.H(); y++ {
		copy(nimg.Pix[y*r.W():], e.img.Pix[(r.Y0+y)*e.img.W+r.X0:(r.Y0+y)*e.img.W+r.X1])
	}
	bmp, ptr, err := createDIB(nimg.W, nimg.H, e.frameDC)
	if err != nil {
		logf("crop buffer: %v", err)
		return
	}
	if selectObject(e.frameDC, hgdiobj(bmp)) == 0 {
		deleteObject(hgdiobj(bmp))
		logf("crop buffer: SelectObject failed")
		return
	}
	deleteObject(hgdiobj(e.frameBmp))
	e.frameBmp = bmp
	e.framePix = unsafe.Slice((*uint32)(ptr), nimg.W*nimg.H)
	e.img = nimg
	for _, a := range e.anns {
		a.MoveBy(float64(-r.X0), float64(-r.Y0))
	}
	e.undo, e.redo = nil, nil
	e.selAnn = -1
	e.hasSel = false
	e.sel = Rect{}
	e.rebuildDim()

	setWindowPos(e.hwnd, e.vx, e.vy, nimg.W, nimg.H, swpNoZOrder|swpNoActivate)
	e.tb.manual = false
	sr := e.screenRect()
	e.tb.Place(e.sel, false, sr, sr)
	e.markChanged()
}

// --- actions ---

func (e *editor) confirm() {
	if e.app.cfg.SFTPEnabled() {
		e.upload()
	} else {
		e.copyImage()
	}
}

func (e *editor) copyImage() {
	e.commitEdit()
	e.close(&CaptureResult{Action: ActionCopy})
}

func (e *editor) upload() {
	e.commitEdit()
	if !e.app.cfg.SFTPEnabled() {
		e.app.balloon("SFTP is not configured. Edit "+e.app.cfgPath+" (sftp section).", true)
		return
	}
	e.close(&CaptureResult{Action: ActionUpload})
}

func (e *editor) save() {
	e.commitEdit()
	path := e.saveDialog()
	if path == "" {
		return
	}
	img := e.renderExport()
	var data []byte
	var err error
	if img == nil || img.W <= 0 || img.H <= 0 {
		err = fmt.Errorf("image is empty")
	} else {
		data, err = EncodePNG(img)
	}
	if err == nil {
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		e.app.balloon("Save failed: "+err.Error(), true)
		return
	}
	e.close(&CaptureResult{Action: ActionSave, Path: path})
}

func (e *editor) saveDialog() string {
	buf := make([]uint16, 32768)
	copy(buf, utf16FromString(GenerateFileName(time.Now())+".png"))
	filter := utf16Encode([]rune("PNG (*.png)\x00*.png\x00"))
	dir := e.cfg.SaveDir
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, "Pictures")
		}
	}
	dirPtr, _ := syscall.UTF16PtrFromString(dir)
	ext := mustUTF16Ptr("png")
	ofn := openFileName{
		StructSize:  uint32(unsafe.Sizeof(openFileName{})),
		Owner:       e.hwnd,
		Filter:      &filter[0],
		FilterIndex: 1,
		File:        &buf[0],
		MaxFile:     uint32(len(buf)),
		InitialDir:  dirPtr,
		Flags:       ofnPathMustExist | ofnOverwritePrompt | ofnNoChangeDir | ofnHideReadOnly,
		DefaultExt:  ext,
	}
	if !getSaveFileName(&ofn) {
		return ""
	}
	return utf16ToString(buf)
}

func (e *editor) pickColor() {
	var customs [16]uint32
	cc := chooseColorDlg{
		Size:   uint32(unsafe.Sizeof(chooseColorDlg{})),
		Owner:  e.hwnd,
		Result: rgbRef(e.color),
		Colors: &customs,
		Flags:  ccRGBInit | ccFullOpen,
	}
	if chooseColor(&cc) {
		e.color = argbFromRef(cc.Result)
		e.tb.Color = e.color
		e.markChanged()
	}
}

func (e *editor) popupMenu(x, y int) {
	items := []DropdownItem{
		{Command: 1, Label: "Undo", Shortcut: "Ctrl+Z", Enabled: len(e.undo) > 0},
		{Command: 2, Label: "Redo", Shortcut: "Ctrl+Y", Enabled: len(e.redo) > 0},
		{Separator: true},
		{Command: 3, Label: "Copy image", Shortcut: "Ctrl+C", Enabled: true},
		{Command: 4, Label: "Save image…", Shortcut: "Ctrl+S", Enabled: true},
	}
	if e.app.cfg.SFTPEnabled() {
		items = append(items, DropdownItem{Command: 5, Label: "Upload", Shortcut: "Enter", Enabled: true})
	}
	if e.selAnn >= 0 {
		items = append(items, DropdownItem{Separator: true}, DropdownItem{Command: 6, Label: "Delete annotation", Shortcut: "Del", Enabled: true})
	}
	if e.hasSel {
		items = append(items, DropdownItem{Separator: true}, DropdownItem{Command: 7, Label: "Remove selection", Enabled: true})
	}
	items = append(items, DropdownItem{Separator: true}, DropdownItem{Command: 8, Label: "Cancel", Shortcut: "Esc", Enabled: true})
	e.menu = NewDropdownMenu(items, x, y, e.screenRect(), e.uiFont, e.app.theme, e.scale)
	e.menuOpen = true
	e.markChanged()
	e.renderNow()
}

// --- keyboard ---

func (e *editor) onKey(vk uint32) {
	if e.editHwnd != 0 {
		return // the edit control has focus and handles its own keys
	}
	ctrl := keyDown(vkControl)
	if e.menuOpen {
		switch vk {
		case vkEscape:
			e.menuOpen = false
			e.renderNow()
			return
		case vkUp:
			e.menu.MoveHover(-1)
			e.renderNow()
			return
		case vkDown:
			e.menu.MoveHover(1)
			e.renderNow()
			return
		case vkReturn, vkSpace:
			e.chooseMenuItem(e.menu.Hover)
			return
		}
		if ctrl {
			closed := false
			switch vk {
			case 'Z', 'Y', 'C', 'S':
				e.menuOpen = false
				closed = true
			}
			if closed {
				e.renderNow()
			}
		}
	}
	switch vk {
	case vkEscape:
		if e.tb.paletteOpen {
			e.tb.closeColorPalette()
			e.renderNow()
			return
		}
		e.cancel()
	case vkReturn, vkSpace:
		e.confirm()
	case 'Z':
		if ctrl {
			if keyDown(vkShift) {
				e.redoLast()
			} else {
				e.undoLast()
			}
		}
	case 'Y':
		if ctrl {
			e.redoLast()
		}
	case 'C':
		if ctrl {
			e.copyImage()
		}
	case 'S':
		if ctrl {
			e.save()
		}
	case vkDelete, vkBack:
		if e.selAnn >= 0 {
			e.deleteAnn(e.selAnn)
		}
	}
}

// --- cursor ---

func (e *editor) currentCursor() hcursor {
	x, y := e.mouseX, e.mouseY
	arrow := loadCursor(32512)
	if (e.menuOpen && e.menu.Rect.Contains(x, y)) ||
		(e.toolbarReady && (e.tb.Tab.Contains(x, y) || e.tb.ItemAt(x, y) >= 0 || e.tb.paletteRect.Contains(x, y))) {
		return arrow
	}
	if e.dragMode == dragMoveSel || e.dragMode == dragToolbar {
		return loadCursor(32646) // SIZEALL
	}
	h := -1
	if e.dragMode == dragResize {
		h = e.handleIdx
	} else if e.hasSel {
		h = HandleAt(e.sel, e.handleSize(), x, y)
	}
	if h >= 0 {
		switch h {
		case 0, 4:
			return loadCursor(32642) // SIZENWSE
		case 2, 6:
			return loadCursor(32643) // SIZENESW
		case 1, 5:
			return loadCursor(32645) // SIZENS
		default:
			return loadCursor(32644) // SIZEWE
		}
	}
	if e.tool == ToolSelect {
		return arrow
	}
	return loadCursor(32515) // CROSS
}

func rgbRef(argb uint32) uint32 {
	return ((argb & 0xFF) << 16) | (argb & 0xFF00) | ((argb >> 16) & 0xFF)
}

func argbFromRef(ref uint32) uint32 {
	return uint32(255)<<24 | ((ref & 0xFF) << 16) | (ref & 0xFF00) | ((ref >> 16) & 0xFF)
}
