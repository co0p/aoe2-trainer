package telemetry

import (
	"context"
	"io"
	"os"
	"testing"
	"time"
)

// TestClear verifies that Clear removes the telemetry file.
func TestClear(t *testing.T) {
	f, err := os.CreateTemp("", "test-*.xsdat")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	path := f.Name()
	f.Close()

	if err := Clear(path); err != nil {
		t.Fatalf("Clear: %v", err)
	}

	if _, err := os.Stat(path); err == nil {
		t.Fatal("file still exists after Clear")
	}
}

// TestClearNonexistent verifies that Clear succeeds even if file doesn't exist.
func TestClearNonexistent(t *testing.T) {
	if err := Clear("/nonexistent/path.xsdat"); err != nil {
		t.Fatalf("Clear nonexistent file: %v", err)
	}
}

// TestWaitForFileTimeout verifies WaitForFile returns false when ctx is canceled.
func TestWaitForFileTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if WaitForFile(ctx, io.Discard, "/nonexistent.xsdat", time.Millisecond) {
		t.Fatal("WaitForFile returned true when ctx was canceled")
	}
}
