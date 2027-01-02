//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const appClassName = "SnipTrayWindow"

// App owns the tray icon, the global hotkey and the upload pipeline.
type App struct {
	cfg         *Config
	cfgPath     string
	theme       Theme
	inst        hinstance
	hwnd        hwnd
	nid         notifyIconData
	icon        hicon
	uploader    *Uploader
	hotkeySet   bool
	hotkeyLabel string
	uploadMu    sync.Mutex
	uploading   bool
	uploadQueue []*uploadJob
}

type uploadJob struct {
	image *Img
	name  string
}

var (
	theApp            *App
	appProc           = syscall.NewCallback(appWndProc)
	appClass          = mustUTF16Ptr(appClassName)
	taskbarCreatedMsg = registerWindowMessage("TaskbarCreated")
)

func appWndProc(h hwnd, m uint32, wp, lp uintptr) uintptr {
	defer func() {
		if r := recover(); r != nil {
			logf("app panic: %v", r)
		}
	}()
	app := theApp
	switch m {
	case wmHotkey:
		app.startCapture()
		return 0
	case wmAppTray:
		switch uint32(lp) {
		case wmLButtonUp:
			if !app.retryUpload() {
				app.startCapture()
			}
		case wmRButtonUp:
			app.trayMenu()
		case ninBalloonUserClick:
			app.retryUpload()
		}
		return 0
	case taskbarCreatedMsg:
		if app.icon != 0 {
			app.addTrayIcon()
		}
		return 0
	case wmDestroy:
		if app.hotkeySet {
			unregisterHotKey(h, 1)
		}
		shellNotifyIcon(nimDelete, &app.nid)
		postQuitMessage(0)
		return 0
	}
	return defWindowProc(h, m, wp, lp)
}

func runWindows(cfg *Config, cfgPath string, created bool, configErr error) int {
	runtime.LockOSThread()
	if !enablePerMonitorV2() {
		logf("could not set per-monitor DPI awareness")
	}

	theme, themeErr := resolveConfiguredTheme(cfg.Theme)
	if themeErr != nil {
		logf("theme: %v", themeErr)
	}
	app := &App{cfg: cfg, cfgPath: cfgPath, theme: theme, uploader: NewUploader(cfg.SFTP)}
	app.hotkeyLabel = cfg.Hotkey
	theApp = app
	app.inst = getModuleHandle()

	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   appProc,
		Instance:  app.inst,
		ClassName: appClass,
	}
	if _, err := registerClassEx(&wc); err != nil {
		logf("RegisterClass: %v", err)
		return 1
	}
	h, err := createWindowEx(0, appClass, nil, wsOverlapped, 0, 0, 0, 0, 0, 0, app.inst, nil)
	if err != nil {
		logf("CreateWindow: %v", err)
		return 1
	}
	app.hwnd = h

	editorWC := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		Style:     0x0008, // CS_DBLCLKS
		WndProc:   editorProc,
		Instance:  app.inst,
		Cursor:    loadCursor(32512),
		ClassName: editorClass,
	}
	if _, err := registerClassEx(&editorWC); err != nil {
		logf("RegisterClass editor: %v", err)
		return 1
	}

	app.icon = createAppIcon(app.theme)
	app.addTrayIcon()
	app.registerHotkey()
	if configErr != nil {
		app.balloon("Configuration error: "+configErr.Error(), true)
	} else if themeErr != nil {
		app.balloon("Theme detection failed; using Loveship light: "+themeErr.Error(), true)
	} else if created {
		app.balloon("Configuration created: "+cfgPath, false)
	}

	var m msg
	for {
		r := getMessage(&m)
		if r == 0 || r == -1 {
			break
		}
		translateMessage(&m)
		dispatchMessage(&m)
	}
	if app.icon != 0 {
		destroyIcon(app.icon)
	}
	return 0
}

func (app *App) startCapture() {
	if activeEditor != nil {
		setForegroundWindow(activeEditor.hwnd)
		return
	}
	sc, err := captureScreen()
	if err != nil {
		logf("capture: %v", err)
		app.balloon("Capture failed: "+err.Error(), true)
		return
	}
	e := &editor{app: app, cfg: app.cfg, img: sc.img, vx: sc.vx, vy: sc.vy, primary: sc.primary}
	h, err := createWindowEx(wsExTopmost|wsExToolWindow, editorClass, nil, wsPopup|wsClipChildren,
		sc.vx, sc.vy, sc.img.W, sc.img.H, 0, 0, app.inst, unsafe.Pointer(e))
	if err != nil {
		logf("editor window: %v", err)
		app.balloon("Capture failed: "+err.Error(), true)
		return
	}
	showWindow(h, swShow)
	if !setForegroundWindow(h) {
		// the usual workaround for foreground-lock: synthesize an ALT key press
		pKeybdEvent.Call(vkMenu, 0, 0, 0)
		pKeybdEvent.Call(vkMenu, 0, 2, 0)
		setForegroundWindow(h)
	}
	setFocus(h)
}

func (app *App) onCaptureDone(res *CaptureResult) {
	if res == nil {
		return
	}
	switch res.Action {
	case ActionCopy:
		if res.Image == nil {
			return
		}
		if err := copyImageToClipboard(app.hwnd, res.Image); err != nil {
			app.balloon("Clipboard failed: "+err.Error(), true)
		} else {
			app.balloon("Image copied to clipboard", false)
		}
	case ActionSave:
		app.balloon("Saved to "+res.Path, false)
	case ActionUpload:
		if res.Image == nil {
			return
		}
		app.upload(res.Image)
	}
}

func (app *App) upload(img *Img) {
	job := &uploadJob{image: img, name: GenerateFileName(time.Now())}
	logf("annotation upload %s: queued", job.name)
	app.uploadMu.Lock()
	app.uploadQueue = append(app.uploadQueue, job)
	if !app.uploading {
		app.startNextUploadLocked()
	}
	app.uploadMu.Unlock()
}

func (app *App) retryUpload() bool {
	app.uploadMu.Lock()
	defer app.uploadMu.Unlock()
	if app.uploading {
		return true
	}
	if len(app.uploadQueue) == 0 {
		return false
	}
	app.startNextUploadLocked()
	return true
}

func (app *App) startNextUploadLocked() {
	job := app.uploadQueue[0]
	app.uploadQueue = app.uploadQueue[1:]
	app.uploading = true
	go app.performUpload(job)
}

func (app *App) finishUpload(failed *uploadJob) {
	app.uploadMu.Lock()
	app.uploading = false
	if failed != nil {
		app.uploadQueue = append([]*uploadJob{failed}, app.uploadQueue...)
	} else if len(app.uploadQueue) > 0 {
		app.startNextUploadLocked()
	}
	app.uploadMu.Unlock()
}

func (app *App) performUpload(job *uploadJob) {
	started := time.Now()
	logf("annotation upload %s: encoding PNG", job.name)
	data, err := EncodePNG(job.image)
	if err != nil {
		logf("annotation upload %s: PNG encoding failed after %s: %v", job.name, time.Since(started).Round(time.Millisecond), err)
		app.finishUpload(job)
		app.balloon("PNG encoding failed. Click this notification to retry: "+err.Error(), true)
		return
	}
	logf("annotation upload %s: PNG encoded (%d bytes); starting SFTP transfer", job.name, len(data))
	remote, err := app.uploader.Upload(data, job.name)
	if err != nil {
		logf("annotation upload %s: SFTP transfer failed after %s: %v", job.name, time.Since(started).Round(time.Millisecond), err)
		app.finishUpload(job)
		app.balloon("Upload failed. Click this notification to retry: "+err.Error(), true)
		return
	}
	logf("annotation upload %s: SFTP transfer completed in %s (%s)", job.name, time.Since(started).Round(time.Millisecond), remote)
	app.finishUpload(nil)
	link := app.cfg.BuildLink(job.name)
	if err := setClipboardText(app.hwnd, link); err != nil {
		logf("clipboard: %v", err)
		app.balloon("Uploaded "+remote+" but the clipboard failed: "+err.Error(), true)
		return
	}
	logf("uploaded %s -> %s", remote, link)
	app.balloon("Link copied to clipboard:\n"+link, false)
}

// --- tray ---

func setUTF16Array(dst []uint16, s string) {
	u := utf16FromString(s)
	n := copy(dst, u)
	if n >= len(dst) {
		dst[len(dst)-1] = 0
	}
}

func (app *App) addTrayIcon() {
	var nid notifyIconData
	nid.Size = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = app.hwnd
	nid.ID = 1
	nid.Flags = nifMessage | nifIcon | nifTip
	nid.Callback = wmAppTray
	nid.Icon = app.icon
	setUTF16Array(nid.Tip[:], "snip — "+app.hotkeyLabel)
	if !shellNotifyIcon(nimAdd, &nid) {
		shellNotifyIcon(nimModify, &nid)
	}
	app.nid = nid
}

func (app *App) balloon(text string, isErr bool) {
	if !app.cfg.Notifications || app.hwnd == 0 {
		return
	}
	nid := app.nid
	nid.Size = uint32(unsafe.Sizeof(nid))
	nid.Flags = nifInfo
	nid.InfoFlags = niifInfo
	if isErr {
		nid.InfoFlags = niifError
	}
	setUTF16Array(nid.InfoTitle[:], "snip")
	setUTF16Array(nid.Info[:], text)
	shellNotifyIcon(nimModify, &nid)
}

func (app *App) trayMenu() {
	x, y := cursorPos()
	m := createPopupMenu()
	label := app.hotkeyLabel
	if label != "" {
		label = "\t" + label
	}
	appendMenu(m, 0, 1, "Capture region"+label)
	appendMenu(m, 0, 2, "Edit config")
	appendMenu(m, mfSeparator, 0, "")
	appendMenu(m, 0, 3, "Exit")
	setForegroundWindow(app.hwnd)
	cmd := trackPopupMenu(m, x, y, app.hwnd)
	postMessage(app.hwnd, wmNull, 0, 0)
	destroyMenu(m)
	switch cmd {
	case 1:
		app.startCapture()
	case 2:
		cmd := exec.Command("notepad.exe", app.cfgPath)
		if err := cmd.Start(); err != nil {
			app.balloon("Cannot open config: "+err.Error(), true)
		}
	case 3:
		destroyWindow(app.hwnd)
	}
}

func (app *App) registerHotkey() {
	if app.cfg.Hotkey == "" {
		return
	}
	hk, err := ParseHotkey(app.cfg.Hotkey)
	if err != nil {
		app.balloon("Invalid hotkey in config.yaml: "+err.Error(), true)
		return
	}
	if err := registerHotKey(app.hwnd, 1, hk.Mods|modNoRepeat, hk.VK); err != nil {
		app.balloon(fmt.Sprintf("Hotkey %s is unavailable (used by another program?): %v", app.cfg.Hotkey, err), true)
		return
	}
	app.hotkeySet = true
}

// createAppIcon draws a simple rounded-square camera icon.
func createAppIcon(theme Theme) hicon {
	const size = 40
	img := NewImg(size, size)
	r := Rect{1, 1, size - 1, size - 1}
	c := &Canvas{pix: img.Pix, w: size, h: size, keepAlpha: true}
	// background with alpha from the rounded-rect coverage
	col := theme.Color(ColorPrimary50)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := c.rectSDF(float64(x)+0.5, float64(y)+0.5, r, 9)
			cov := 0.5 - d
			if cov <= 0 {
				continue
			}
			cov = math.Min(cov, 1)
			img.Pix[y*size+x] = uint32(int(cov*255))<<24 | col&0xFFFFFF
		}
	}
	white := theme.Color(ColorNeutral0)
	lw := 3.2
	// viewfinder corners
	for _, s := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		cx := float64(size)/2 + s[0]*11
		cy := float64(size)/2 + s[1]*11
		c.StrokeLine(cx, cy, cx-s[0]*6, cy, lw, white)
		c.StrokeLine(cx, cy, cx, cy-s[1]*6, lw, white)
	}
	c.StrokeEllipse(float64(size)/2, float64(size)/2+0.5, 7, 7, lw, white)
	c.FillEllipse(float64(size)/2, float64(size)/2+0.5, 2.5, 2.5, white)

	dc := createCompatibleDC(0)
	bmp, ptr, err := createDIB(size, size, dc)
	if err != nil {
		deleteDC(dc)
		return 0
	}
	copy(unsafe.Slice((*uint32)(ptr), size*size), img.Pix)
	mask := createBitmap(size, size)
	ii := iconInfo{Icon: 1, Mask: mask, Color: bmp}
	ic := createIconIndirect(&ii)
	deleteObject(hgdiobj(mask))
	deleteObject(hgdiobj(bmp))
	deleteDC(dc)
	return ic
}

// --- clipboard ---

func setClipboardText(owner hwnd, s string) error {
	u := utf16FromString(s)
	if err := openClipboard(owner); err != nil {
		return err
	}
	defer closeClipboard()
	if !emptyClipboard() {
		return fmt.Errorf("EmptyClipboard failed")
	}
	h := globalAlloc(len(u) * 2)
	if h == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	p := globalLock(h)
	if p == 0 {
		globalFree(h)
		return fmt.Errorf("GlobalLock failed")
	}
	copyToAddress(p, unsafe.Pointer(&u[0]), uintptr(len(u)*2))
	globalUnlock(h)
	if !setClipboardData(cfUnicodeText, h) {
		globalFree(h)
		return fmt.Errorf("SetClipboardData(CF_UNICODETEXT) failed")
	}
	return nil
}

// copyImageToClipboard puts the image as CF_DIB (24bpp) and as a registered "PNG" format.
func copyImageToClipboard(owner hwnd, img *Img) error {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return fmt.Errorf("image is empty")
	}
	rowBytes := (img.W*3 + 3) &^ 3
	hdrSize := int(unsafe.Sizeof(bitmapInfoHeader{}))
	size := hdrSize + rowBytes*img.H
	png, err := EncodePNG(img)
	if err != nil {
		return err
	}
	if err := openClipboard(owner); err != nil {
		return err
	}
	defer closeClipboard()
	if !emptyClipboard() {
		return fmt.Errorf("EmptyClipboard failed")
	}

	h := globalAlloc(size)
	if h == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	p := globalLock(h)
	if p == 0 {
		globalFree(h)
		return fmt.Errorf("GlobalLock failed")
	}
	hdr := bitmapInfoHeader{Size: uint32(hdrSize), Width: int32(img.W), Height: int32(img.H), Planes: 1, Bits: 24, ImageSize: uint32(rowBytes * img.H)}
	copyToAddress(p, unsafe.Pointer(&hdr), uintptr(hdrSize))
	row := make([]byte, rowBytes)
	for y := 0; y < img.H; y++ {
		clear(row)
		src := img.Pix[(img.H-1-y)*img.W:][:img.W]
		for x, px := range src {
			row[x*3] = byte(px)
			row[x*3+1] = byte(px >> 8)
			row[x*3+2] = byte(px >> 16)
		}
		copyToAddress(p+uintptr(hdrSize+y*rowBytes), unsafe.Pointer(&row[0]), uintptr(rowBytes))
	}
	globalUnlock(h)
	if !setClipboardData(cfDib, h) {
		globalFree(h)
		return fmt.Errorf("SetClipboardData(CF_DIB) failed")
	}

	h2 := globalAlloc(len(png))
	if h2 == 0 {
		return fmt.Errorf("GlobalAlloc for PNG clipboard data failed")
	}
	p2 := globalLock(h2)
	if p2 == 0 {
		globalFree(h2)
		return fmt.Errorf("GlobalLock for PNG clipboard data failed")
	}
	copyToAddress(p2, unsafe.Pointer(&png[0]), uintptr(len(png)))
	globalUnlock(h2)
	pngFormat := registerClipboardFormat("PNG")
	if pngFormat == 0 {
		globalFree(h2)
		return fmt.Errorf("RegisterClipboardFormat(PNG) failed")
	}
	if !setClipboardData(pngFormat, h2) {
		globalFree(h2)
		return fmt.Errorf("SetClipboardData(PNG) failed")
	}
	return nil
}

// --- logging ---

var logFile *os.File

func initLog(path string) {
	if fi, err := os.Stat(path); err == nil && fi.Size() > 1<<20 {
		os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	logFile = f
}

func logf(format string, args ...any) {
	if logFile == nil {
		return
	}
	fmt.Fprintf(logFile, time.Now().Format("2006-01-02 15:04:05 ")+format+"\n", args...)
}
