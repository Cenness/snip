//go:build windows

package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func sleep(d time.Duration) { time.Sleep(d) }

type (
	hwnd      uintptr
	hdc       uintptr
	hinstance uintptr
	hicon     uintptr
	hcursor   uintptr
	hbrush    uintptr
	hfont     uintptr
	hgdiobj   uintptr
	hbitmap   uintptr
	hmenu     uintptr
)

type rect struct{ Left, Top, Right, Bottom int32 }
type point struct{ X, Y int32 }

type msg struct {
	Hwnd    hwnd
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   hinstance
	Icon       hicon
	Cursor     hcursor
	Background hbrush
	MenuName   *uint16
	ClassName  *uint16
	IconSm     hicon
}

type paintStruct struct {
	Hdc       hdc
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type bitmapInfoHeader struct {
	Size            uint32
	Width, Height   int32
	Planes, Bits    uint16
	Compression     uint32
	ImageSize       uint32
	XPels, YPels    int32
	ColorsUsed      uint32
	ColorsImportant uint32
}

type bitmapInfo struct {
	Hdr    bitmapInfoHeader
	Colors [1]uint32
}

type monitorInfoEx struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
	Device  [32]uint16
}

type createStruct struct {
	Params   unsafe.Pointer
	Instance hinstance
	Menu     hmenu
	Parent   hwnd
	Cy, Cx   int32
	Y, X     int32
	Style    int32
	Name     *uint16
	Class    *uint16
	ExStyle  uint32
}

type notifyIconData struct {
	Size        uint32
	Hwnd        hwnd
	ID          uint32
	Flags       uint32
	Callback    uint32
	Icon        hicon
	Tip         [128]uint16
	State       uint32
	StateMask   uint32
	Info        [256]uint16
	Timeout     uint32 // union with Version
	InfoTitle   [64]uint16
	InfoFlags   uint32
	Guid        [4]uint32
	BalloonIcon hicon
}

type openFileName struct {
	StructSize      uint32
	Owner           hwnd
	Instance        hinstance
	Filter          *uint16
	CustomFilter    *uint16
	MaxCustomFilter uint32
	FilterIndex     uint32
	File            *uint16
	MaxFile         uint32
	FileTitle       *uint16
	MaxFileTitle    uint32
	InitialDir      *uint16
	Title           *uint16
	Flags           uint32
	FileOffset      uint16
	FileExtension   uint16
	DefaultExt      *uint16
	CustData        uintptr
	Hook            uintptr
	TemplateName    *uint16
	Reserved        uintptr
	Reserved2       uint32
	FlagsEx         uint32
}

type chooseColorDlg struct {
	Size     uint32
	Owner    hwnd
	Instance hinstance
	Result   uint32
	Colors   *[16]uint32
	Flags    uint32
	CustData uintptr
	Hook     uintptr
	Template *uint16
}

type iconInfo struct {
	Icon     int32
	XHotspot uint32
	YHotspot uint32
	Mask     hbitmap
	Color    hbitmap
}

// Window messages
const (
	wmCreate        = 0x0001
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSetCursor     = 0x0020
	wmKeyDown       = 0x0100
	wmSysKeyDown    = 0x0104
	wmCommand       = 0x0111
	wmCtlColorEdit  = 0x0133
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmMouseWheel    = 0x020A
	wmTimer         = 0x0113
	wmHotkey        = 0x0312
	wmDpiChanged    = 0x02E0
	wmSetFont       = 0x0090
	emLimitText     = 0x00C5
	wmNull          = 0x0000

	wmAppTray           = 0x8001
	wmAppRender         = 0x8002
	wmAppEditChange     = 0x8003
	ninBalloonUserClick = 0x0405
)

// Virtual keys
const (
	vkBack    = 0x08
	vkTab     = 0x09
	vkReturn  = 0x0D
	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkEscape  = 0x1B
	vkSpace   = 0x20
	vkPrior   = 0x21
	vkNext    = 0x22
	vkEnd     = 0x23
	vkHome    = 0x24
	vkLeft    = 0x25
	vkUp      = 0x26
	vkRight   = 0x27
	vkDown    = 0x28
	vkPrint   = 0x2C
	vkInsert  = 0x2D
	vkDelete  = 0x2E
)

// Window styles / misc
const (
	wsPopup             = 0x80000000
	wsChild             = 0x40000000
	wsVisible           = 0x10000000
	wsClipChildren      = 0x02000000
	wsOverlapped        = 0x00000000
	wsExTopmost         = 0x00000008
	wsExToolWindow      = 0x00000080
	esMultiline         = 0x0004
	esAutoVScroll       = 0x0040
	enChange            = 0x0300
	gwlpWndProc         = -4
	modNoRepeat         = 0x4000
	swpNoZOrder         = 0x0004
	swpNoActivate       = 0x0010
	swpShowWindow       = 0x0040
	swHide              = 0
	swShow              = 5
	swShownormal        = 1
	cfDib               = 8
	cfUnicodeText       = 13
	gmemMoveable        = 0x0002
	dtWordBreak         = 0x0010
	dtNoClip            = 0x0100
	dtCalcRect          = 0x0400
	dtNoPrefix          = 0x0800
	dtEditControl       = 0x2000
	srccopy             = 0x00CC0020
	captureBlt          = 0x40000000
	tpmRightButton      = 0x0002
	tpmNonotify         = 0x0080
	tpmReturnCmd        = 0x0100
	mfSeparator         = 0x0800
	nimAdd              = 0x0000
	nimModify           = 0x0001
	nimDelete           = 0x0002
	nifMessage          = 0x0001
	nifIcon             = 0x0002
	nifTip              = 0x0004
	nifInfo             = 0x0010
	niifInfo            = 0x0001
	niifError           = 0x0003
	monitorInfoFPrimary = 1
	ofnPathMustExist    = 0x00000800
	ofnOverwritePrompt  = 0x00000002
	ofnNoChangeDir      = 0x00000008
	ofnHideReadOnly     = 0x00000004
	ccRGBInit           = 0x00000001
	ccFullOpen          = 0x00000002
	htClient            = 1
	mbOK                = 0x00000000
	mbIconError         = 0x00000010
	mbIconInformation   = 0x00000040
	mbTopmost           = 0x00040000
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pSetFocus                      = user32.NewProc("SetFocus")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pSetCursor                     = user32.NewProc("SetCursor")
	pRegisterHotKey                = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey              = user32.NewProc("UnregisterHotKey")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pGetTickCount64                = kernel32.NewProc("GetTickCount64")
	pGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	pRtlMoveMemory                 = kernel32.NewProc("RtlMoveMemory")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pSetWindowTextW                = user32.NewProc("SetWindowTextW")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW               = user32.NewProc("CallWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pGetKeyState                   = user32.NewProc("GetKeyState")
	pSetCapture                    = user32.NewProc("SetCapture")
	pReleaseCapture                = user32.NewProc("ReleaseCapture")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetThreadDpiAwarenessContext  = user32.NewProc("SetThreadDpiAwarenessContext")
	pEnumDisplayMonitors           = user32.NewProc("EnumDisplayMonitors")
	pGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	pTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	pCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	pAppendMenuW                   = user32.NewProc("AppendMenuW")
	pDestroyMenu                   = user32.NewProc("DestroyMenu")
	pOpenClipboard                 = user32.NewProc("OpenClipboard")
	pEmptyClipboard                = user32.NewProc("EmptyClipboard")
	pSetClipboardData              = user32.NewProc("SetClipboardData")
	pCloseClipboard                = user32.NewProc("CloseClipboard")
	pRegisterClipboardFormatW      = user32.NewProc("RegisterClipboardFormatW")
	pCreateIconIndirect            = user32.NewProc("CreateIconIndirect")
	pDestroyIcon                   = user32.NewProc("DestroyIcon")
	pKeybdEvent                    = user32.NewProc("keybd_event")
	pRegisterWindowMessageW        = user32.NewProc("RegisterWindowMessageW")
	pGlobalAlloc                   = kernel32.NewProc("GlobalAlloc")
	pGlobalLock                    = kernel32.NewProc("GlobalLock")
	pGlobalUnlock                  = kernel32.NewProc("GlobalUnlock")
	pGlobalFree                    = kernel32.NewProc("GlobalFree")

	pBitBlt             = gdi32.NewProc("BitBlt")
	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pGdiFlush           = gdi32.NewProc("GdiFlush")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pGetStockObject     = gdi32.NewProc("GetStockObject")
	pCreateDCW          = gdi32.NewProc("CreateDCW")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")
	pShellNotifyIconW   = shell32.NewProc("Shell_NotifyIconW")
	pSHChangeNotify     = shell32.NewProc("SHChangeNotify")
	pGetSaveFileNameW   = comdlg32.NewProc("GetSaveFileNameW")
	pChooseColorW       = comdlg32.NewProc("ChooseColorW")
)

// --- user32 helpers ---

func registerClassEx(wc *wndClassEx) (uint16, error) {
	r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(wc)))
	if r == 0 {
		return 0, err
	}
	return uint16(r), nil
}

func createWindowEx(exStyle uint32, class, title *uint16, style uint32, x, y, w, h int, parent hwnd, menu hmenu, inst hinstance, param unsafe.Pointer) (hwnd, error) {
	r, _, err := pCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), uintptr(style),
		uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(h)), uintptr(parent), uintptr(menu), uintptr(inst), uintptr(param))
	if r == 0 {
		return 0, err
	}
	return hwnd(r), nil
}

func defWindowProc(h hwnd, m uint32, wp, lp uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(m), wp, lp)
	return r
}

func destroyWindow(h hwnd) { pDestroyWindow.Call(uintptr(h)) }
func showWindow(h hwnd, cmd int32) bool {
	r, _, _ := pShowWindow.Call(uintptr(h), uintptr(cmd))
	return r != 0
}
func setForegroundWindow(h hwnd) bool {
	r, _, _ := pSetForegroundWindow.Call(uintptr(h))
	return r != 0
}
func setFocus(h hwnd) { pSetFocus.Call(uintptr(h)) }
func invalidateRect(h hwnd, r *rect, erase bool) bool {
	r1, _, _ := pInvalidateRect.Call(uintptr(h), uintptr(unsafe.Pointer(r)), boolToUint(erase))
	return r1 != 0
}
func updateWindow(h hwnd)      { pUpdateWindow.Call(uintptr(h)) }
func getDC(h hwnd) hdc         { r, _, _ := pGetDC.Call(uintptr(h)); return hdc(r) }
func releaseDC(h hwnd, dc hdc) { pReleaseDC.Call(uintptr(h), uintptr(dc)) }
func getClientRect(h hwnd) (Rect, bool) {
	var r rect
	res, _, _ := pGetClientRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
	return Rect{int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)}, res != 0
}

func beginPaint(h hwnd, ps *paintStruct) hdc {
	r, _, _ := pBeginPaint.Call(uintptr(h), uintptr(unsafe.Pointer(ps)))
	return hdc(r)
}
func endPaint(h hwnd, ps *paintStruct) { pEndPaint.Call(uintptr(h), uintptr(unsafe.Pointer(ps))) }

func loadCursor(id uintptr) hcursor {
	r, _, _ := pLoadCursorW.Call(0, id)
	return hcursor(r)
}

func setCursor(c hcursor) { pSetCursor.Call(uintptr(c)) }

func registerHotKey(h hwnd, id int32, mods, vk uint32) error {
	r, _, err := pRegisterHotKey.Call(uintptr(h), uintptr(id), uintptr(mods), uintptr(vk))
	if r == 0 {
		return err
	}
	return nil
}

func unregisterHotKey(h hwnd, id int32) { pUnregisterHotKey.Call(uintptr(h), uintptr(id)) }

func setWindowPos(h hwnd, x, y, w, hgt int, flags uint32) {
	pSetWindowPos.Call(uintptr(h), 0, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(hgt)), uintptr(flags))
}

func getWindowText(h hwnd) string {
	n, _, _ := pGetWindowTextLengthW.Call(uintptr(h))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), n+1)
	return utf16ToString(buf[:n])
}

func setWindowText(h hwnd, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	pSetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(p)))
}

func setWindowLongPtr(h hwnd, index int32, v uintptr) uintptr {
	r, _, _ := pSetWindowLongPtrW.Call(uintptr(h), uintptr(index), v)
	return r
}

func callWindowProc(prev uintptr, h hwnd, m uint32, wp, lp uintptr) uintptr {
	r, _, _ := pCallWindowProcW.Call(prev, uintptr(h), uintptr(m), wp, lp)
	return r
}

func getMessage(m *msg) int32 {
	r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(m)), 0, 0, 0)
	return int32(r)
}

func translateMessage(m *msg)                { pTranslateMessage.Call(uintptr(unsafe.Pointer(m))) }
func dispatchMessage(m *msg)                 { pDispatchMessageW.Call(uintptr(unsafe.Pointer(m))) }
func postQuitMessage(code int32)             { pPostQuitMessage.Call(uintptr(code)) }
func setTimer(h hwnd, id uintptr, ms uint32) { pSetTimer.Call(uintptr(h), id, uintptr(ms), 0) }
func killTimer(h hwnd, id uintptr)           { pKillTimer.Call(uintptr(h), id) }
func getTickCount64() uint64                 { r, _, _ := pGetTickCount64.Call(); return uint64(r) }
func getModuleHandle() hinstance             { r, _, _ := pGetModuleHandleW.Call(0); return hinstance(r) }
func createPopupMenu() hmenu                 { r, _, _ := pCreatePopupMenu.Call(); return hmenu(r) }
func destroyMenu(m hmenu)                    { pDestroyMenu.Call(uintptr(m)) }

func postMessage(h hwnd, m uint32, wp, lp uintptr) {
	pPostMessageW.Call(uintptr(h), uintptr(m), wp, lp)
}
func sendMessage(h hwnd, m uint32, wp, lp uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(uintptr(h), uintptr(m), wp, lp)
	return r
}

func keyDown(vk int32) bool { r, _, _ := pGetKeyState.Call(uintptr(vk)); return int16(r) < 0 }

func setCaptureMouse(h hwnd) { pSetCapture.Call(uintptr(h)) }
func releaseCaptureMouse()   { pReleaseCapture.Call() }

func cursorPos() (int, int) {
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return int(pt.X), int(pt.Y)
}

func dpiForWindow(h hwnd) int {
	r, _, _ := pGetDpiForWindow.Call(uintptr(h))
	if r == 0 {
		return 96
	}
	return int(r)
}

func enablePerMonitorV2() bool {
	const (
		dpiPerMonitorV2 = ^uintptr(3)
		dpiPerMonitor   = ^uintptr(2)
	)
	processAware := false
	if r, _, _ := pSetProcessDpiAwarenessContext.Call(dpiPerMonitorV2); r != 0 {
		processAware = true
	} else {
		if shcore := syscall.NewLazyDLL("shcore.dll"); shcore != nil {
			r, _, _ := shcore.NewProc("SetProcessDpiAwareness").Call(2)
			processAware = r == 0
		}
	}
	if r, _, _ := pSetThreadDpiAwarenessContext.Call(dpiPerMonitorV2); r != 0 {
		return true
	}
	if r, _, _ := pSetThreadDpiAwarenessContext.Call(dpiPerMonitor); r != 0 {
		return true
	}
	return processAware
}

func trackPopupMenu(m hmenu, x, y int, owner hwnd) int {
	r, _, _ := pTrackPopupMenu.Call(uintptr(m), tpmRightButton|tpmNonotify|tpmReturnCmd, uintptr(int32(x)), uintptr(int32(y)), 0, uintptr(owner), 0)
	return int(int32(r))
}

func appendMenu(m hmenu, flags uint32, id int, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	pAppendMenuW.Call(uintptr(m), uintptr(flags), uintptr(id), uintptr(unsafe.Pointer(p)))
}

func boolToUint(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func utf16ToString(s []uint16) string {
	for i, v := range s {
		if v == 0 {
			s = s[:i]
			break
		}
	}
	return string(utf16ToRunes(s))
}

// --- gdi32 helpers ---

func bitBlt(dst hdc, dx, dy, w, h int, src hdc, sx, sy int, rop uint32) bool {
	r, _, _ := pBitBlt.Call(uintptr(dst), uintptr(int32(dx)), uintptr(int32(dy)), uintptr(int32(w)), uintptr(int32(h)), uintptr(src), uintptr(int32(sx)), uintptr(int32(sy)), uintptr(rop))
	return r != 0
}

func createCompatibleDC(src hdc) hdc {
	r, _, _ := pCreateCompatibleDC.Call(uintptr(src))
	return hdc(r)
}
func deleteDC(dc hdc) { pDeleteDC.Call(uintptr(dc)) }
func selectObject(dc hdc, obj hgdiobj) hgdiobj {
	r, _, _ := pSelectObject.Call(uintptr(dc), uintptr(obj))
	return hgdiobj(r)
}
func deleteObject(obj hgdiobj) { pDeleteObject.Call(uintptr(obj)) }

// createDIB creates a 32bpp top-down DIB section and returns its bitmap and pixel pointer.
func createDIB(w, h int, dc hdc) (hbitmap, unsafe.Pointer, error) {
	var bi bitmapInfo
	bi.Hdr.Size = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	bi.Hdr.Width = int32(w)
	bi.Hdr.Height = -int32(h)
	bi.Hdr.Planes = 1
	bi.Hdr.Bits = 32
	var ptr unsafe.Pointer
	r, _, err := pCreateDIBSection.Call(uintptr(dc), uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if r == 0 {
		return 0, nil, err
	}
	return hbitmap(r), ptr, nil
}

func gdiFlush() { pGdiFlush.Call() }

func createFontW(height, escapement, weight int32, face string) hfont {
	p, _ := syscall.UTF16PtrFromString(face)
	r, _, _ := pCreateFontW.Call(uintptr(height), 0, uintptr(escapement), 0, uintptr(weight), 0, 0, 0, 1 /*DEFAULT_CHARSET*/, 0, 0, 4 /*ANTIALIASED_QUALITY*/, 0, uintptr(unsafe.Pointer(p)))
	return hfont(r)
}

func setTextColor(dc hdc, color uint32) { pSetTextColor.Call(uintptr(dc), uintptr(color)) }
func setBkMode(dc hdc, mode int32)      { pSetBkMode.Call(uintptr(dc), uintptr(mode)) }
func setBkColor(dc hdc, color uint32)   { pSetBkColor.Call(uintptr(dc), uintptr(color)) }

func drawTextW(dc hdc, text string, r *rect, flags uint32) int {
	u := utf16FromString(text)
	n, _, _ := pDrawTextW.Call(uintptr(dc), uintptr(unsafe.Pointer(&u[0])), ^uintptr(0), uintptr(unsafe.Pointer(r)), uintptr(flags))
	return int(int32(n))
}

func createSolidBrush(color uint32) hbrush {
	r, _, _ := pCreateSolidBrush.Call(uintptr(color))
	return hbrush(r)
}

func getStockObject(i int) hgdiobj {
	r, _, _ := pGetStockObject.Call(uintptr(i))
	return hgdiobj(r)
}

func createDCW(driver, device *uint16) hdc {
	r, _, _ := pCreateDCW.Call(uintptr(unsafe.Pointer(driver)), uintptr(unsafe.Pointer(device)), 0, 0)
	return hdc(r)
}

func createBitmap(w, h int) hbitmap {
	r, _, _ := pCreateBitmap.Call(uintptr(int32(w)), uintptr(int32(h)), 1, 1, 0)
	return hbitmap(r)
}

func createIconIndirect(ii *iconInfo) hicon {
	r, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(ii)))
	return hicon(r)
}

func destroyIcon(i hicon) { pDestroyIcon.Call(uintptr(i)) }

// --- shell32 / comdlg32 / kernel32 helpers ---

func shellNotifyIcon(msg uint32, nid *notifyIconData) bool {
	r, _, _ := pShellNotifyIconW.Call(uintptr(msg), uintptr(unsafe.Pointer(nid)))
	return r != 0
}

func getSaveFileName(ofn *openFileName) bool {
	r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(ofn)))
	return r != 0
}

func chooseColor(cc *chooseColorDlg) bool {
	r, _, _ := pChooseColorW.Call(uintptr(unsafe.Pointer(cc)))
	return r != 0
}

func registerWindowMessage(name string) uint32 {
	p, _ := syscall.UTF16PtrFromString(name)
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(p)))
	return uint32(r)
}

func mustUTF16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return p
}

func globalAlloc(size int) uintptr {
	r, _, _ := pGlobalAlloc.Call(gmemMoveable, uintptr(size))
	return r
}

func globalLock(h uintptr) uintptr {
	r, _, _ := pGlobalLock.Call(h)
	return r
}

func copyToAddress(dst uintptr, src unsafe.Pointer, size uintptr) {
	pRtlMoveMemory.Call(dst, uintptr(src), size)
	runtime.KeepAlive(src)
}

func copyFromAddress(dst unsafe.Pointer, src uintptr, size uintptr) {
	pRtlMoveMemory.Call(uintptr(dst), src, size)
	runtime.KeepAlive(dst)
}

func showMessageBox(text string, icon uint32) {
	message := utf16FromString(text)
	title := mustUTF16Ptr("snip")
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(&message[0])), uintptr(unsafe.Pointer(title)), uintptr(mbOK|icon|mbTopmost))
	runtime.KeepAlive(message)
	runtime.KeepAlive(title)
}

func notifyShellAssociationsChanged() {
	pSHChangeNotify.Call(0x08000000, 0, 0, 0)
}

func globalUnlock(h uintptr) { pGlobalUnlock.Call(h) }

func globalFree(h uintptr) { pGlobalFree.Call(h) }

func openClipboard(owner hwnd) error {
	for i := 0; i < 10; i++ {
		r, _, err := pOpenClipboard.Call(uintptr(owner))
		if r != 0 {
			return nil
		}
		if i == 9 {
			return err
		}
		sleep(30 * time.Millisecond)
	}
	return nil
}

func emptyClipboard() bool {
	r, _, _ := pEmptyClipboard.Call()
	return r != 0
}
func setClipboardData(format uint32, h uintptr) bool {
	r, _, _ := pSetClipboardData.Call(uintptr(format), h)
	return r != 0
}
func closeClipboard() { pCloseClipboard.Call() }
func registerClipboardFormat(name string) uint32 {
	p, _ := syscall.UTF16PtrFromString(name)
	r, _, _ := pRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(p)))
	return uint32(r)
}

func utf16FromString(s string) []uint16 {
	return utf16Encode([]rune(s))
}

func utf16Encode(r []rune) []uint16 {
	out := make([]uint16, 0, len(r)+1)
	for _, v := range r {
		if v < 0x10000 {
			out = append(out, uint16(v))
		} else {
			v -= 0x10000
			out = append(out, uint16(0xD800+(v>>10)), uint16(0xDC00+(v&0x3FF)))
		}
	}
	out = append(out, 0)
	return out
}

func utf16ToRunes(s []uint16) []rune {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s); i++ {
		v := s[i]
		if v >= 0xD800 && v < 0xDC00 && i+1 < len(s) && s[i+1] >= 0xDC00 && s[i+1] < 0xE000 {
			out = append(out, rune(0x10000+(rune(v)-0xD800)<<10+(rune(s[i+1])-0xDC00)))
			i++
		} else {
			out = append(out, rune(v))
		}
	}
	return out
}
