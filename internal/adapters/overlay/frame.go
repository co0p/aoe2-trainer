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
func HintFrame(window GameWindow) Frame {
	sx := window.Width / referenceWidth
	sy := window.Height / referenceHeight

	x := hintLeft * sx
	top := hintTop * sy
	width := (hintRight - hintLeft) * sx
	height := (hintBottom - hintTop) * sy

	// On macOS, overlay uses bottom-left origin; on other platforms
	// this is window-relative positioning
	return Frame{
		X:      x,
		Y:      top,
		Width:  width,
		Height: height,
	}
}
