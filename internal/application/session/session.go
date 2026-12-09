// Package session runs a build-order practice session over the hint overlay.
package session

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/hint"
	"github.com/co0p/aoe2-trainer/internal/adapters/overlay"
	"github.com/co0p/aoe2-trainer/internal/adapters/screencapture"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/progression"
)

// FrameSource captures the game window. It is nil when the state source reads
// from somewhere other than a captured frame.
type FrameSource func() ([]byte, error)

// StateReader turns a captured frame into the live game state. When the source
// has no FrameSource, the frame is nil.
type StateReader func([]byte) (gamestate.State, error)

// Source describes where the session reads the live game state from.
type Source struct {
	Capture FrameSource
	Read    StateReader
	Label   string
}

func (s Source) label() string {
	if s.Label == "" {
		return "game screen"
	}
	return s.Label
}

// HintWriter shows the rendered hint.
type HintWriter interface {
	SetImage([]byte) error
}

// Run opens the hint overlay and keeps it in sync with the game state.
func Run(ctx context.Context, order *buildorder.BuildOrder, source Source, out, errOut io.Writer, interval time.Duration) error {
	fmt.Fprintln(out, "finding the game window")
	window, err := screencapture.FindGame()
	if err != nil {
		return fmt.Errorf("find game window: %w", err)
	}
	fmt.Fprintln(out, "found the game window")

	frame := overlay.HintFrame(overlay.GameWindow{
		X:      window.X,
		Y:      window.Y,
		Width:  window.Width,
		Height: window.Height,
	}, overlay.MainScreenHeight())

	tracker := progression.New(order.Steps)
	initial, err := hint.PNG(tracker.Current(), nil, hint.StatusIdle)
	if err != nil {
		return err
	}

	fmt.Fprintln(out, "opening the hint overlay")
	hintWindow, err := overlay.NewHint(frame, initial)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "hint overlay ready; tracking the %s\n", source.label())

	if step := tracker.Current(); step.Text != "" {
		fmt.Fprintf(out, "step %d: %s\n", step.Number, step.Text)
	}

	guideCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		if err := guide(guideCtx, tracker, source, hintWindow, out, errOut, interval); err != nil {
			fmt.Fprintln(errOut, "aoe2-trainer:", err)
			cancel()
		}
	}()

	return hintWindow.Run(guideCtx)
}

func guide(ctx context.Context, tracker *progression.Tracker, source Source, writer HintWriter, out, errOut io.Writer, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	errors := errorLogger{out: errOut}
	lastStatus := hint.StatusIdle
	complete := false
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		var frame []byte
		if source.Capture != nil {
			var err error
			frame, err = source.Capture()
			if err != nil {
				errors.log("could not capture the game window", err)
				continue
			}
		}

		state, err := source.Read(frame)
		if err != nil {
			errors.log("could not read the "+source.label(), err)
			continue
		}
		errors.reset()

		advanced := tracker.Update(state.Villagers.Total)
		current := tracker.Current()
		if advanced && current.Text != "" {
			fmt.Fprintf(out, "step %d: %s\n", current.Number, current.Text)
		}

		if !complete {
			complete = tracker.Complete(state.Villagers)
			if complete {
				fmt.Fprintln(out, "build order complete")
			}
		}

		status := hint.StatusIdle
		switch {
		case complete:
			status = hint.StatusComplete
		case tracker.NeedsAction(state.Villagers):
			status = hint.StatusAction
		}

		if !advanced && status == lastStatus {
			continue
		}
		lastStatus = status

		previous, ok := tracker.Previous()
		var previousStep *buildorder.Step
		if ok {
			previousStep = &previous
		}

		image, err := hint.PNG(current, previousStep, status)
		if err != nil {
			return err
		}
		if err := writer.SetImage(image); err != nil {
			return err
		}
	}
}

// errorLogger writes human-readable errors and suppresses repeats of the same
// message until the next successful read.
type errorLogger struct {
	out  io.Writer
	last string
}

func (l *errorLogger) log(message string, err error) {
	line := fmt.Sprintf("%s: %v", message, err)
	if line == l.last {
		return
	}
	l.last = line
	fmt.Fprintf(l.out, "aoe2-trainer: %s\n", line)
}

func (l *errorLogger) reset() {
	l.last = ""
}
