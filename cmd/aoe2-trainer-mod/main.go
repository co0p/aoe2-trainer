// Command aoe2-trainer-mod runs a build order session from XS telemetry.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
	"github.com/co0p/aoe2-trainer/internal/application/session"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: aoe2-trainer-mod <snapshot.xsdat>")
		os.Exit(2)
	}
	path := os.Args[1]

	order, err := session.SelectOrder(os.Stdin, os.Stdout, "resources")
	if err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer-mod:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stdout, "\nSelected: %s\n\n", order.Name)

	source := telemetrySource(xsdata.NewReader(path))

	fmt.Fprintf(os.Stdout, "reading telemetry from %s\n", path)
	if err := session.Run(ctx, order, source, os.Stdout, os.Stderr, time.Second); err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer-mod:", err)
		os.Exit(1)
	}
}

func telemetrySource(reader *xsdata.Reader) session.Source {
	return session.Source{
		Read: func([]byte) (gamestate.State, error) {
			snapshot, err := reader.Read()
			if err != nil {
				return gamestate.State{}, err
			}
			return snapshot.State, nil
		},
		Label: "telemetry data",
	}
}
