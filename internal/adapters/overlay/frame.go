package overlay

// GameWindow is the game window in screen points, using the top-left screen
// origin used by ScreenCaptureKit.
type GameWindow struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// Frame is a rectangle in Cocoa screen points, where the origin is the
// bottom-left corner.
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
// window. screenHeight is the height of the main screen in points.
func HintFrame(window GameWindow, screenHeight float64) Frame {
	sx := window.Width / referenceWidth
	sy := window.Height / referenceHeight

	x := window.X + hintLeft*sx
	top := window.Y + hintTop*sy
	width := (hintRight - hintLeft) * sx
	height := (hintBottom - hintTop) * sy

	return Frame{
		X:      x,
		Y:      screenHeight - top - height,
		Width:  width,
		Height: height,
	}
}
