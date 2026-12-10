// Command aoe2-trainer runs a build order training session from XS telemetry.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
	"github.com/co0p/aoe2-trainer/internal/application/session"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/resources"
)

const logo = `
    _    ___  _____ ____
   / \  / _ \| ____|___ \
  / _ \| | | |  _|   __) |
 / ___ \ |_| | |___ / __/
/_/   \_\___/|_____|_____|

 _____ ____      _    ___ _   _ _____ ____
|_   _|  _ \    / \  |_ _| \ | | ____|  _ \
  | | | |_) |  / _ \  | ||  \| |  _| | |_) |
  | | |  _ <  / ___ \ | || |\  | |___|  _ <
  |_| |_| \_\/_/   \_\___|_| \_|_____|_| \_\

  Age of Empires II · build order trainer

`

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: aoe2-trainer <snapshot.xsdat>")
		os.Exit(2)
	}
	path := os.Args[1]

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	orders, err := jsonfile.LoadFS(resources.Files, ".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
		os.Exit(1)
	}

	order, err := run(os.Stdin, os.Stdout, orders)
	if err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
		os.Exit(1)
	}

	if !waitForTelemetry(ctx, os.Stdout, path, time.Second) {
		fmt.Fprintln(os.Stdout, "\nbuild order stopped")
		return
	}
	fmt.Fprintf(os.Stdout, "build order started: %s\n", order.Name)

	reader := xsdata.NewReader(path)
	source := session.Source{
		Read: func() (gamestate.State, error) {
			snapshot, err := reader.Read()
			if err != nil {
				return gamestate.State{}, err
			}
			return snapshot.State, nil
		},
		Label: "telemetry data",
	}
	if err := session.Run(ctx, order, source, os.Stdout, os.Stderr, time.Second); err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stdout, "\nbuild order stopped")
}

func run(in io.Reader, out io.Writer, orders []*buildorder.BuildOrder) (*buildorder.BuildOrder, error) {
	fmt.Fprint(out, logo)
	order, err := session.SelectOrder(in, out, orders)
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(out, "\nSelected: %s\n\n", order.Name)
	return order, nil
}

// waitForTelemetry reports whether path holds a readable snapshot before ctx
// is canceled. It checks every interval.
func waitForTelemetry(ctx context.Context, out io.Writer, path string, interval time.Duration) bool {
	reader := xsdata.NewReader(path)
	fmt.Fprintf(out, "waiting for telemetry data at %s\n", path)
	return poll(ctx, interval, func() bool {
		_, err := reader.Read()
		return err == nil
	})
}

// poll calls check every interval until it reports done or ctx is canceled.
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
