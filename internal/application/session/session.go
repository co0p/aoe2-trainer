// Package session runs a build-order practice session over the hint overlay.
package session

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/hint"
	"github.com/co0p/aoe2-trainer/internal/adapters/overlay"
	"github.com/co0p/aoe2-trainer/internal/adapters/sound"
	"github.com/co0p/aoe2-trainer/internal/adapters/window"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/progression"
)

// Source describes where the session reads the live game state from.
type Source struct {
	Read  func() (gamestate.State, error)
	Label string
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

// Sounder plays the cue for step progress.
type Sounder interface {
	Play(sound.Name) error
}

// completeExitDelay is how long the trainer stays open after the build order
// is complete before it closes.
const completeExitDelay = 30 * time.Second

// Run opens the hint overlay and keeps it in sync with the game state.
func Run(ctx context.Context, order *buildorder.BuildOrder, source Source, sounds Sounder, out, errOut io.Writer, interval time.Duration) error {
	fmt.Fprintln(out, "detecting the game window")
	geom, err := window.GetGameWindowGeometry()
	if err != nil {
		return fmt.Errorf("detect game window: %w", err)
	}
	fmt.Fprintln(out, "game window detected")

	frame := overlay.HintFrame(overlay.GameWindow{
		Width:  float64(geom.Width),
		Height: float64(geom.Height),
	}, overlay.MainScreenHeight())

	tracker := progression.New(order.Steps)
	initial, err := hint.PNG(tracker.Current(), nil, nil, hint.StatusIdle)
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
		if err := guide(guideCtx, tracker, source, hintWindow, sounds, out, errOut, interval, completeExitDelay); err != nil {
			fmt.Fprintln(errOut, "aoe2-trainer:", err)
		}
		cancel()
	}()

	return hintWindow.Run(guideCtx)
}

func guide(ctx context.Context, tracker *progression.Tracker, source Source, writer HintWriter, sounds Sounder, out, errOut io.Writer, interval, exitAfter time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	errors := errorLogger{out: errOut}
	lastStatus := hint.StatusIdle
	var lastVillagers gamestate.Villagers
	complete := false
	var completedAt time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		if complete && time.Since(completedAt) >= exitAfter {
			return nil
		}

		state, err := source.Read()
		if err != nil {
			errors.log("could not read the "+source.label(), err)
			continue
		}
		errors.reset()

		advanced := tracker.Update(state)
		current := tracker.Current()
		if advanced && current.Text != "" {
			fmt.Fprintf(out, "step %d: %s\n", current.Number, current.Text)
		}

		finished := false
		if !complete {
			complete = tracker.Complete(state)
			if complete {
				finished = true
				completedAt = time.Now()
				fmt.Fprintln(out, "build order complete")
			}
		}
		switch {
		case finished:
			play(sounds, sound.BuildOrder, errOut)
		case advanced:
			play(sounds, sound.Step, errOut)
		}

		status := hint.StatusIdle
		switch {
		case complete:
			status = hint.StatusComplete
		case tracker.NeedsAction(state.Villagers):
			status = hint.StatusAction
		}

		villagers := state.Villagers
		changed := villagers != lastVillagers
		if !advanced && status == lastStatus && !changed {
			continue
		}
		lastStatus = status
		lastVillagers = villagers

		previous, ok := tracker.Previous()
		var previousStep *buildorder.Step
		if ok {
			previousStep = &previous
		}

		image, err := hint.PNG(current, previousStep, &villagers, status)
		if err != nil {
			return err
		}
		if err := writer.SetImage(image); err != nil {
			return err
		}
	}
}

func play(sounds Sounder, name sound.Name, errOut io.Writer) {
	if err := sounds.Play(name); err != nil {
		fmt.Fprintln(errOut, "aoe2-trainer:", err)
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
