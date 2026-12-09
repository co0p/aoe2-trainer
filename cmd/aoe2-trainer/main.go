// Command aoe2-trainer runs a build order training session.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/hud"
	"github.com/co0p/aoe2-trainer/internal/adapters/ocr"
	"github.com/co0p/aoe2-trainer/internal/adapters/screencapture"
	"github.com/co0p/aoe2-trainer/internal/application/chat"
	"github.com/co0p/aoe2-trainer/internal/application/session"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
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

type chatSource func() (string, error)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	order, started, err := run(ctx, os.Stdin, os.Stdout, "resources", readChat)
	if err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
		os.Exit(1)
	}
	if !started {
		return
	}

	go func() {
		if waitForStop(ctx, readChat, 2*time.Second) {
			fmt.Fprintln(os.Stdout, "\nbuild order stopped")
		}
		cancel()
	}()

	source := session.Source{
		Capture: screencapture.CaptureGame,
		Read:    hud.NewReader(ocr.RecognizeImage).Read,
		Label:   "game screen",
	}
	if err := session.Run(ctx, order, source, os.Stdout, os.Stderr, 3*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
		os.Exit(1)
	}
}

func readChat() (string, error) {
	frame, err := screencapture.CaptureGame()
	if err != nil {
		return "", err
	}
	return ocr.RecognizeImage(frame)
}

func run(ctx context.Context, in io.Reader, out io.Writer, dir string, source chatSource) (*buildorder.BuildOrder, bool, error) {
	fmt.Fprint(out, logo)
	order, err := session.SelectOrder(in, out, dir)
	if err != nil {
		return nil, false, err
	}

	fmt.Fprintf(out, "\nSelected: %s\n\n", order.Name)
	fmt.Fprintln(out, "Start Age of Empires II, then type this in the in-game chat:")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "  %s\n\n", chat.StartCommand)
	fmt.Fprintln(out, "waiting for aoe2 game to start")

	started := waitForStart(ctx, out, order.Name, source)
	if !started {
		return nil, false, nil
	}
	return order, true, nil
}

func waitForStart(ctx context.Context, out io.Writer, name string, source chatSource) bool {
	const interval = 2 * time.Second

	state := "waiting for aoe2 game to start"
	return poll(ctx, interval, func() bool {
		text, err := source()
		next := "waiting for 'aoe2-trainer start' in the in-game chat"
		switch {
		case errors.Is(err, screencapture.ErrGameNotRunning):
			next = "waiting for aoe2 game to start"
		case errors.Is(err, screencapture.ErrGameNotVisible):
			next = "waiting for the aoe2 game to be in focus"
		case err != nil:
			next = fmt.Sprintf("could not read the game screen: %v", err)
		case chat.IsStart(text):
			fmt.Fprintf(out, "\nbuild order started: %s\n", name)
			return true
		}

		if next != state {
			fmt.Fprintln(out, next)
			state = next
		}
		return false
	})
}

func waitForStop(ctx context.Context, source chatSource, interval time.Duration) bool {
	return poll(ctx, interval, func() bool {
		text, err := source()
		return err == nil && chat.IsStop(text)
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
