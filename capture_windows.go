//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type monitorInfo struct {
	r       Rect
	device  string
	primary bool
}

type screenCapture struct {
	img     *Img
	vx, vy  int // virtual screen origin (physical pixels)
	primary Rect
}

var (
	monCollect  *[]monitorInfo
	monEnumProc = syscall.NewCallback(func(hmon uintptr, dc hdc, rc *rect, data uintptr) uintptr {
		var mi monitorInfoEx
		mi.Size = uint32(unsafe.Sizeof(mi))
		if r, _, _ := pGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); r != 0 {
			*monCollect = append(*monCollect, monitorInfo{
				r:       Rect{int(mi.Monitor.Left), int(mi.Monitor.Top), int(mi.Monitor.Right), int(mi.Monitor.Bottom)},
				device:  utf16ToString(mi.Device[:]),
				primary: mi.Flags&monitorInfoFPrimary != 0,
			})
		}
		return 1
	})
)

// captureScreen captures all monitors at native resolution into one image of the virtual screen.
func captureScreen() (*screenCapture, error) {
	var mons []monitorInfo
	monCollect = &mons
	if r, _, err := pEnumDisplayMonitors.Call(0, 0, monEnumProc, 0); r == 0 {
		return nil, fmt.Errorf("EnumDisplayMonitors: %w", err)
	}
	monCollect = nil
	if len(mons) == 0 {
		return nil, fmt.Errorf("no monitors")
	}
	x0, y0, x1, y1 := mons[0].r.X0, mons[0].r.Y0, mons[0].r.X1, mons[0].r.Y1
	for _, m := range mons[1:] {
		x0, y0 = min(x0, m.r.X0), min(y0, m.r.Y0)
		x1, y1 = max(x1, m.r.X1), max(y1, m.r.Y1)
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 || w*h > 200_000_000 {
		return nil, fmt.Errorf("invalid virtual screen size %dx%d", w, h)
	}

	memDC := createCompatibleDC(0)
	bmp, ptr, err := createDIB(w, h, memDC)
	if err != nil {
		deleteDC(memDC)
		return nil, fmt.Errorf("create capture bitmap: %w", err)
	}
	old := selectObject(memDC, hgdiobj(bmp))
	for _, m := range mons {
		sdc := openMonitorDC(m.device)
		if sdc == 0 {
			continue
		}
		bitBlt(memDC, m.r.X0-x0, m.r.Y0-y0, m.r.W(), m.r.H(), sdc, 0, 0, srccopy|captureBlt)
		deleteDC(sdc)
	}
	gdiFlush()
	src := unsafe.Slice((*uint32)(ptr), w*h)
	img := &Img{W: w, H: h, Pix: make([]uint32, w*h)}
	for i, p := range src {
		img.Pix[i] = p | 0xFF000000
	}
	selectObject(memDC, old)
	deleteObject(hgdiobj(bmp))
	deleteDC(memDC)

	sc := &screenCapture{img: img, vx: x0, vy: y0, primary: Rect{0, 0, w, h}}
	for _, m := range mons {
		if m.primary {
			sc.primary = m.r.Translate(-x0, -y0)
		}
	}
	return sc, nil
}

// openMonitorDC creates a DC for a specific display device.
func openMonitorDC(device string) hdc {
	d, _ := syscall.UTF16PtrFromString(device)
	if dc := createDCW(nil, d); dc != 0 {
		return dc
	}
	if dc := createDCW(d, nil); dc != 0 {
		return dc
	}
	return 0
}
