package session

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"image/png"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/progression"
)

func TestGuideAdvancesHintOnGameState(t *testing.T) {
	six, nine, ten := 6, 9, 10
	steps := []buildorder.Step{
		{Number: 1, Villagers: &six},
		{Number: 2, Villagers: &nine},
		{Number: 3, Villagers: &ten},
	}
	tracker := progression.New(steps)

	var mu sync.Mutex
	calls := 0
	readState := func([]byte) (gamestate.State, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		switch calls {
		case 1:
			return gamestate.State{}, errors.New("ocr failed")
		case 2:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 3}}, nil
		case 3:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 6}}, nil
		default:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 9}}, nil
		}
	}
	capture := func() ([]byte, error) { return []byte("frame"), nil }

	images := make(chan []byte, 4)
	writer := recordingHintWriter{images: images}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = guide(ctx, tracker, Source{Capture: capture, Read: readState, Label: "game screen"}, writer, io.Discard, io.Discard, time.Millisecond)
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-images:
		case <-time.After(time.Second):
			cancel()
			<-done
			t.Fatal("timed out waiting for hint update")
		}
	}

	cancel()
	<-done

	if got := tracker.Current().Number; got != 3 {
		t.Fatalf("current step = %d, want 3", got)
	}
}

func TestGuideAlertsOnSplitMismatch(t *testing.T) {
	nine, ten := 9, 10
	steps := []buildorder.Step{
		{Number: 1, Villagers: &nine, VillagerSplit: &buildorder.VillagerSplit{Food: 3}},
		{Number: 2, Villagers: &ten},
	}
	tracker := progression.New(steps)

	calls := 0
	readState := func([]byte) (gamestate.State, error) {
		calls++
		if calls == 1 {
			return gamestate.State{Villagers: gamestate.Villagers{Total: 3}}, nil
		}
		return gamestate.State{Villagers: gamestate.Villagers{Food: 3, Total: 3}}, nil
	}
	capture := func() ([]byte, error) { return []byte("frame"), nil }

	images := make(chan []byte, 4)
	writer := recordingHintWriter{images: images}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = guide(ctx, tracker, Source{Capture: capture, Read: readState, Label: "game screen"}, writer, io.Discard, io.Discard, time.Millisecond)
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-images:
		case <-time.After(time.Second):
			cancel()
			<-done
			t.Fatal("timed out waiting for hint update")
		}
	}

	cancel()
	<-done
}

func TestGuideCompletesBuildOrder(t *testing.T) {
	six, ten := 6, 10
	steps := []buildorder.Step{
		{Number: 1, Villagers: &six},
		{Number: 2, Villagers: &ten},
		{Number: 3},
	}
	tracker := progression.New(steps)

	calls := 0
	readState := func([]byte) (gamestate.State, error) {
		calls++
		switch {
		case calls == 1:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 3}}, nil
		case calls == 2:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 6}}, nil
		default:
			return gamestate.State{Villagers: gamestate.Villagers{Total: 10}}, nil
		}
	}
	capture := func() ([]byte, error) { return []byte("frame"), nil }

	images := make(chan []byte, 4)
	writer := recordingHintWriter{images: images}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = guide(ctx, tracker, Source{Capture: capture, Read: readState, Label: "game screen"}, writer, io.Discard, io.Discard, time.Millisecond)
	}()

	var last []byte
	for i := 0; i < 2; i++ {
		select {
		case last = <-images:
		case <-time.After(time.Second):
			cancel()
			<-done
			t.Fatal("timed out waiting for hint update")
		}
	}

	cancel()
	<-done

	if !tracker.AtLast() {
		t.Fatal("tracker is not on the final step")
	}

	img, err := png.Decode(bytes.NewReader(last))
	if err != nil {
		t.Fatal(err)
	}
	got := color.RGBAModel.Convert(img.At(img.Bounds().Dx()-1, 24)).(color.RGBA)
	want := color.RGBA{64, 190, 110, 255}
	if got != want {
		t.Fatalf("border = %v, want completion green %v", got, want)
	}
}

func TestGuideReportsCurrentStep(t *testing.T) {
	six, nine, ten := 6, 9, 10
	steps := []buildorder.Step{
		{Number: 1, Villagers: &six},
		{Number: 2, Villagers: &nine, Text: "send villagers to wood"},
		{Number: 3, Villagers: &ten},
	}
	tracker := progression.New(steps)

	readState := func([]byte) (gamestate.State, error) {
		return gamestate.State{Villagers: gamestate.Villagers{Total: 6}}, nil
	}
	capture := func() ([]byte, error) { return []byte("frame"), nil }

	images := make(chan []byte, 4)
	writer := recordingHintWriter{images: images}

	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = guide(ctx, tracker, Source{Capture: capture, Read: readState, Label: "game screen"}, writer, &out, io.Discard, time.Millisecond)
	}()

	select {
	case <-images:
	case <-time.After(time.Second):
		cancel()
		<-done
		t.Fatal("timed out waiting for hint update")
	}
	cancel()
	<-done

	if got := out.String(); !strings.Contains(got, "step 2: send villagers to wood") {
		t.Fatalf("output missing step status:\n%s", got)
	}
}

func TestGuideLogsReadErrorOnce(t *testing.T) {
	tracker := progression.New([]buildorder.Step{{Number: 1}})

	readState := func([]byte) (gamestate.State, error) {
		return gamestate.State{}, errors.New("ocr failed")
	}
	capture := func() ([]byte, error) { return []byte("frame"), nil }

	writer := recordingHintWriter{images: make(chan []byte, 1)}

	ctx, cancel := context.WithCancel(context.Background())
	var errOut bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = guide(ctx, tracker, Source{Capture: capture, Read: readState, Label: "game screen"}, writer, io.Discard, &errOut, time.Millisecond)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()
	<-done

	const want = "could not read the game screen: ocr failed"
	got := errOut.String()
	if !strings.Contains(got, want) {
		t.Fatalf("output missing error:\n%s", got)
	}
	if count := strings.Count(got, want); count != 1 {
		t.Fatalf("error logged %d times, want 1:\n%s", count, got)
	}
}

type recordingHintWriter struct {
	images chan []byte
}

func (w recordingHintWriter) SetImage(image []byte) error {
	w.images <- image
	return nil
}
