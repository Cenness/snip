//go:build windows

package main

import "unsafe"

// Compile-time checks that the Go structs match the Win32 x64/arm64 ABI layouts.
// A wrong size or offset makes the array length negative, which fails the build.
var (
	_ = [unsafe.Sizeof(rect{}) - 16]byte{}
	_ = [16 - unsafe.Sizeof(rect{})]byte{}
	_ = [unsafe.Sizeof(point{}) - 8]byte{}
	_ = [8 - unsafe.Sizeof(point{})]byte{}
	_ = [unsafe.Sizeof(msg{}) - 48]byte{}
	_ = [48 - unsafe.Sizeof(msg{})]byte{}
	_ = [unsafe.Sizeof(wndClassEx{}) - 80]byte{}
	_ = [80 - unsafe.Sizeof(wndClassEx{})]byte{}
	_ = [unsafe.Sizeof(paintStruct{}) - 72]byte{}
	_ = [72 - unsafe.Sizeof(paintStruct{})]byte{}
	_ = [unsafe.Sizeof(bitmapInfoHeader{}) - 40]byte{}
	_ = [40 - unsafe.Sizeof(bitmapInfoHeader{})]byte{}
	_ = [unsafe.Sizeof(monitorInfoEx{}) - 104]byte{}
	_ = [104 - unsafe.Sizeof(monitorInfoEx{})]byte{}
	_ = [unsafe.Sizeof(createStruct{}) - 80]byte{}
	_ = [80 - unsafe.Sizeof(createStruct{})]byte{}
	_ = [unsafe.Sizeof(notifyIconData{}) - 976]byte{}
	_ = [976 - unsafe.Sizeof(notifyIconData{})]byte{}
	_ = [unsafe.Sizeof(openFileName{}) - 152]byte{}
	_ = [152 - unsafe.Sizeof(openFileName{})]byte{}
	_ = [unsafe.Sizeof(chooseColorDlg{}) - 72]byte{}
	_ = [72 - unsafe.Sizeof(chooseColorDlg{})]byte{}
	_ = [unsafe.Sizeof(iconInfo{}) - 32]byte{}
	_ = [32 - unsafe.Sizeof(iconInfo{})]byte{}
	_ = [unsafe.Offsetof(notifyIconData{}.BalloonIcon) - 968]byte{}
	_ = [968 - unsafe.Offsetof(notifyIconData{}.BalloonIcon)]byte{}
	_ = [unsafe.Offsetof(notifyIconData{}.Guid) - 952]byte{}
	_ = [952 - unsafe.Offsetof(notifyIconData{}.Guid)]byte{}
	_ = [unsafe.Offsetof(openFileName{}.DefaultExt) - 104]byte{}
	_ = [104 - unsafe.Offsetof(openFileName{}.DefaultExt)]byte{}
	_ = [unsafe.Offsetof(createStruct{}.Style) - 48]byte{}
	_ = [48 - unsafe.Offsetof(createStruct{}.Style)]byte{}
	_ = [unsafe.Offsetof(createStruct{}.Name) - 56]byte{}
	_ = [56 - unsafe.Offsetof(createStruct{}.Name)]byte{}
)
