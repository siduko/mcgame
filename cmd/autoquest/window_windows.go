// Win32 access to the projector window: capture, focus check and clicks.
package main

import (
	"errors"
	"image"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	setDPIAware   = user32.NewProc("SetProcessDPIAware")
	enumWindows   = user32.NewProc("EnumWindows")
	windowText    = user32.NewProc("GetWindowTextW")
	windowVisible = user32.NewProc("IsWindowVisible")
	setForeground = user32.NewProc("SetForegroundWindow")
	getForeground = user32.NewProc("GetForegroundWindow")
	clientRect    = user32.NewProc("GetClientRect")
	toScreen      = user32.NewProc("ClientToScreen")
	setCursor     = user32.NewProc("SetCursorPos")
	getCursor     = user32.NewProc("GetCursorPos")
	mouseEvent    = user32.NewProc("mouse_event")
	getDC         = user32.NewProc("GetDC")
	releaseDC     = user32.NewProc("ReleaseDC")

	createDC     = gdi32.NewProc("CreateCompatibleDC")
	createBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	selectObject = gdi32.NewProc("SelectObject")
	bitBlt       = gdi32.NewProc("BitBlt")
	getDIBits    = gdi32.NewProc("GetDIBits")
	deleteObject = gdi32.NewProc("DeleteObject")
	deleteDC     = gdi32.NewProc("DeleteDC")
)

type winPoint struct{ x, y int32 }

type winRect struct{ left, top, right, bottom int32 }

type bitmapHeader struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	xPels, yPels           int32
	clrUsed, clrImportant  uint32
}

type window struct{ handle uintptr }

func findWindow(title string) (window, error) {
	setDPIAware.Call()
	var found uintptr
	callback := syscall.NewCallback(func(h, _ uintptr) uintptr {
		buf := make([]uint16, 256)
		windowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		visible, _, _ := windowVisible.Call(h)
		if visible != 0 && strings.HasPrefix(syscall.UTF16ToString(buf), title) {
			found = h
			return 0
		}
		return 1
	})
	enumWindows.Call(callback, 0)
	if found == 0 {
		return window{}, errors.New("game window not found: open the client in the projector first")
	}
	return window{found}, nil
}

func (w window) focus() { setForeground.Call(w.handle) }

func (w window) focused() bool {
	h, _, _ := getForeground.Call()
	return h == w.handle
}

func (w window) origin() winPoint {
	var p winPoint
	toScreen.Call(w.handle, uintptr(unsafe.Pointer(&p)))
	return p
}

func (w window) move(p point) {
	o := w.origin()
	setCursor.Call(uintptr(int(o.x)+p.x), uintptr(int(o.y)+p.y))
}

func (w window) cursor() point {
	var p winPoint
	getCursor.Call(uintptr(unsafe.Pointer(&p)))
	o := w.origin()
	return point{int(p.x - o.x), int(p.y - o.y)}
}

func (w window) click(p point) {
	w.move(p)
	time.Sleep(200 * time.Millisecond)
	mouseEvent.Call(2, 0, 0, 0, 0)
	time.Sleep(80 * time.Millisecond)
	mouseEvent.Call(4, 0, 0, 0, 0)
	time.Sleep(200 * time.Millisecond)
}

func (w window) capture() (*image.RGBA, error) {
	var r winRect
	clientRect.Call(w.handle, uintptr(unsafe.Pointer(&r)))
	width, height := int(r.right), int(r.bottom)
	if width <= 0 || height <= 0 {
		return nil, errors.New("game window is minimized")
	}
	origin := w.origin()
	screen, _, _ := getDC.Call(0)
	defer releaseDC.Call(0, screen)
	memory, _, _ := createDC.Call(screen)
	defer deleteDC.Call(memory)
	bitmap, _, _ := createBitmap.Call(screen, uintptr(width), uintptr(height))
	defer deleteObject.Call(bitmap)
	previous, _, _ := selectObject.Call(memory, bitmap)
	ok, _, err := bitBlt.Call(memory, 0, 0, uintptr(width), uintptr(height), screen, uintptr(origin.x), uintptr(origin.y), 0x00CC0020)
	selectObject.Call(memory, previous)
	if ok == 0 {
		return nil, err
	}
	header := bitmapHeader{size: 40, width: int32(width), height: int32(-height), planes: 1, bitCount: 32}
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	lines, _, err := getDIBits.Call(memory, bitmap, 0, uintptr(height), uintptr(unsafe.Pointer(&out.Pix[0])), uintptr(unsafe.Pointer(&header)), 0)
	if lines == 0 {
		return nil, err
	}
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+2] = out.Pix[i+2], out.Pix[i]
		out.Pix[i+3] = 255
	}
	return out, nil
}
