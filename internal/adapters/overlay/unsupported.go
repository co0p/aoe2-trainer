//go:build !darwin || !cgo

package overlay

import (
	"context"
	"errors"
)

// MainScreenHeight is only implemented on macOS with cgo enabled.
func MainScreenHeight() float64 {
	return 0
}

// HintOverlay is only implemented on macOS with cgo enabled.
type HintOverlay struct{}

// NewHint is only implemented on macOS with cgo enabled.
func NewHint(frame Frame, image []byte) (*HintOverlay, error) {
	return nil, errors.New("overlay is only supported on macOS")
}

// SetImage is only implemented on macOS with cgo enabled.
func (o *HintOverlay) SetImage(image []byte) error {
	return errors.New("overlay is only supported on macOS")
}

// Run is only implemented on macOS with cgo enabled.
func (o *HintOverlay) Run(ctx context.Context) error {
	return errors.New("overlay is only supported on macOS")
}
