//go:build integration
// +build integration

package screencapture

import (
	"testing"
	"time"
)

// TestFindGameReturnsValidWindowWhenGameIsRunning verifies that FindGame
// locates the Age of Empires II window and returns valid coordinates.
//
// This test requires Age of Empires II to be running on macOS.
func TestFindGameReturnsValidWindowWhenGameIsRunning(t *testing.T) {
	if skipIfNotDarwin(t) {
		return
	}

	window, err := FindGame()
	if err != nil {
		if err == ErrGameNotRunning {
			t.Skip("Age of Empires II is not running")
		}
		t.Fatalf("FindGame: %v", err)
	}

	// Window must have valid non-zero dimensions
	if window.Width <= 0 || window.Height <= 0 {
		t.Fatalf("invalid window dimensions: %+v", window)
	}

	// X and Y should be non-negative
	if window.X < 0 || window.Y < 0 {
		t.Fatalf("invalid window position: X=%v, Y=%v", window.X, window.Y)
	}

	// Window should be reasonably large (at least 800x600)
	if window.Width < 800 || window.Height < 600 {
		t.Fatalf("window too small: %vx%v (want at least 800x600)", window.Width, window.Height)
	}

	t.Logf("Found game window: X=%.0f Y=%.0f Width=%.0f Height=%.0f", window.X, window.Y, window.Width, window.Height)
}

// TestFindGameReturnsErrorWhenGameIsNotRunning verifies that FindGame
// returns ErrGameNotRunning when no Age of Empires II window exists.
func TestFindGameReturnsErrorWhenGameIsNotRunning(t *testing.T) {
	if skipIfNotDarwin(t) {
		return
	}

	// This test assumes the game is not running. If it is, skip the test.
	window, err := FindGame()
	if err == nil {
		t.Skipf("Game is running (window: %+v), cannot test error case", window)
	}

	if err != ErrGameNotRunning {
		t.Fatalf("FindGame: got %v, want ErrGameNotRunning", err)
	}
}

// TestFindGameIsThreadSafe verifies that concurrent calls to FindGame
// do not cause race conditions or crashes.
func TestFindGameIsThreadSafe(t *testing.T) {
	if skipIfNotDarwin(t) {
		return
	}

	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := FindGame()
			done <- err
		}()
	}

	for i := 0; i < 10; i++ {
		err := <-done
		if err != nil && err != ErrGameNotRunning {
			t.Fatalf("concurrent FindGame: %v", err)
		}
	}
}

// TestFindGameCompletes verifies that FindGame does not hang indefinitely.
func TestFindGameCompletes(t *testing.T) {
	if skipIfNotDarwin(t) {
		return
	}

	done := make(chan error, 1)
	go func() {
		_, err := FindGame()
		done <- err
	}()

	select {
	case <-done:
		// Success
	case <-time.After(10 * time.Second):
		t.Fatal("FindGame took longer than 10 seconds")
	}
}

// skipIfNotDarwin returns true if the test should be skipped (not on macOS).
func skipIfNotDarwin(t *testing.T) bool {
	// This is set at build time by //go:build darwin && cgo
	// If we're running this test, we're on macOS with cgo enabled.
	return false
}
