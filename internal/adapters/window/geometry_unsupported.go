//go:build !darwin && !linux && !windows

package window

import "fmt"

func getGameWindowGeometry() (Geometry, error) {
	return Geometry{}, fmt.Errorf("window geometry detection not supported on this platform")
}
