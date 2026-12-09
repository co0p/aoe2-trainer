//go:build !darwin || !cgo

package screencapture

import "errors"

var (
	ErrGameNotRunning = errors.New("age of empires is not running")
	ErrGameNotVisible = errors.New("age of empires window is not visible")
)

// Window describes the game window in points.
type Window struct {
	ID       uint32
	X        float64
	Y        float64
	Width    float64
	Height   float64
	OnScreen bool
}

// FindGame is not implemented on this platform.
func FindGame() (Window, error) {
	return Window{}, errors.New("screen capture is only supported on macOS")
}

// Capture is not implemented on this platform.
func (w Window) Capture() ([]byte, error) {
	return nil, errors.New("screen capture is only supported on macOS")
}

// CaptureGame is not implemented on this platform.
func CaptureGame() ([]byte, error) {
	return nil, errors.New("screen capture is only supported on macOS")
}
