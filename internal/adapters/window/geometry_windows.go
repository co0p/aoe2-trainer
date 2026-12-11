//go:build windows

package window

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	user32             = syscall.NewLazyDLL("user32.dll")
	procFindWindowW    = user32.NewLazyProc("FindWindowW")
	procGetWindowRect  = user32.NewLazyProc("GetWindowRect")
	procGetForeground  = user32.NewLazyProc("GetForegroundWindow")
)

type rect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

func getGameWindowGeometry() (Geometry, error) {
	// Try to find the AoE2 window by class name or window name
	// AoE2 DE window class is typically "Age of Empires II: Definitive Edition"
	windowClass, _ := syscall.UTF16PtrFromString("AGE2_WINDOW")
	windowTitle, _ := syscall.UTF16PtrFromString("Age of Empires")

	// First try FindWindowW with the specific class name
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(windowClass)), 0)
	if hwnd == 0 {
		// Try finding by window title
		hwnd, _, _ = procFindWindowW.Call(0, uintptr(unsafe.Pointer(windowTitle)))
	}

	// If still not found, try the foreground window (last resort)
	if hwnd == 0 {
		hwnd, _, _ = procGetForeground.Call()
	}

	if hwnd == 0 {
		return Geometry{}, fmt.Errorf("failed to find Age of Empires II window")
	}

	// Get the window rectangle
	var r rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ret == 0 {
		return Geometry{}, fmt.Errorf("failed to get window rectangle")
	}

	width := r.right - r.left
	height := r.bottom - r.top

	return Geometry{
		Width:  width,
		Height: height,
	}, nil
}
