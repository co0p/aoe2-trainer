// Package telemetry handles reading and waiting for XS telemetry data.
package telemetry

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
)

// Clear removes any stale telemetry data from a previous game.
// It succeeds even if the file does not exist.
func Clear(path string) error {
	err := os.Remove(path)
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

// WaitForFile waits for a telemetry file to become readable and returns
// whether it succeeded before ctx was canceled. It checks every interval.
func WaitForFile(ctx context.Context, out io.Writer, path string, interval time.Duration) bool {
	reader := xsdata.NewReader(path)
	fmt.Fprintf(out, "waiting for telemetry data at %s\n", path)
	return poll(ctx, interval, func() bool {
		_, err := reader.Read()
		return err == nil
	})
}

// poll calls check every interval until it succeeds or ctx is canceled.
func poll(ctx context.Context, interval time.Duration, check func() bool) bool {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}

		if check() {
			return true
		}
	}
}
