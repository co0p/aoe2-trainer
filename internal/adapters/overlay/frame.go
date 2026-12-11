package overlay

// GameWindow is the game window dimensions.
type GameWindow struct {
	Width  float64
	Height float64
}

// Frame is a rectangle positioned relative to the game window.
// On macOS, coordinates use the bottom-left origin (Cocoa convention).
// On other platforms, coordinates are window-relative.
type Frame struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

const (
	referenceWidth  = 3024
	referenceHeight = 1962

	hintLeft   = 11
	hintTop    = 156
	hintRight  = 3003
	hintBottom = 254
)

// HintFrame maps the hint rectangle from the reference capture onto the game
// window based on its actual dimensions.
// On macOS, screenHeight is the main screen height in points (required for
// coordinate system conversion). On other platforms, pass 0.
func HintFrame(window GameWindow, screenHeight float64) Frame {
	sx := window.Width / referenceWidth
	sy := window.Height / referenceHeight

	x := hintLeft * sx
	top := hintTop * sy
	width := (hintRight - hintLeft) * sx
	height := (hintBottom - hintTop) * sy

	// On macOS, Cocoa uses bottom-left origin, so convert from top-left
	y := top
	if screenHeight > 0 {
		y = screenHeight - top - height
	}

	return Frame{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}
