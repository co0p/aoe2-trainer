// Package window provides platform-specific window geometry detection for the
// Age of Empires II game window.
package window

// Geometry represents the width and height of the game window.
type Geometry struct {
	Width  int32
	Height int32
}

// GetGameWindowGeometry returns the dimensions of the Age of Empires II game
// window. It queries the active game window using platform-specific APIs.
//
// The geometry is read once at startup and remains fixed for the session, even
// if the player resizes the window.
func GetGameWindowGeometry() (Geometry, error) {
	return getGameWindowGeometry()
}
