//go:build !darwin || !cgo

package screencapture

import "errors"

var (
	ErrGameNotRunning = errors.New("age of empires is not running")
)

// Window describes the game window in points.
type Window struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// FindGame is not implemented on this platform.
func FindGame() (Window, error) {
	return Window{}, errors.New("screen capture is only supported on macOS")
}
