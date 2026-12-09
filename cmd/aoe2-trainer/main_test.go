package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	writeOrder(t, filepath.Join(dir, "order.json"), `{"id":"test","name":"Test Order","steps":[]}`)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var out bytes.Buffer
	chat := func() (string, error) {
		return "", errors.New("not called")
	}
	order, started, err := run(ctx, strings.NewReader("1\n"), &out, dir, chat)
	if err != nil {
		t.Fatal(err)
	}
	if order != nil {
		t.Errorf("order = %+v, want nil", order)
	}
	if started {
		t.Error("started = true, want false")
	}

	got := out.String()
	for _, want := range []string{
		"Age of Empires II",
		"Test Order",
		"Select a build order",
		"aoe2-trainer start",
		"waiting for aoe2 game to start",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunDetectsStart(t *testing.T) {
	dir := t.TempDir()
	writeOrder(t, filepath.Join(dir, "order.json"), `{"id":"test","name":"Test Order","steps":[]}`)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var out bytes.Buffer
	chat := func() (string, error) {
		return "Chat: aoe2-trainer start", nil
	}
	order, started, err := run(ctx, strings.NewReader("1\n"), &out, dir, chat)
	if err != nil {
		t.Fatal(err)
	}
	if !started {
		t.Error("started = false, want true")
	}
	if order == nil || order.Name != "Test Order" {
		t.Fatalf("order = %+v, want Test Order", order)
	}

	if got := out.String(); !strings.Contains(got, "build order started: Test Order") {
		t.Errorf("output missing started message:\n%s", got)
	}
}

func writeOrder(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWaitForStop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	source := func() (string, error) {
		return "Chat: aoe2-trainer stop", nil
	}
	if !waitForStop(ctx, source, time.Millisecond) {
		t.Error("waitForStop = false, want true")
	}
}

func TestWaitForStopIgnoresStart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	source := func() (string, error) {
		return "Chat: aoe2-trainer start", nil
	}
	if waitForStop(ctx, source, time.Millisecond) {
		t.Error("waitForStop = true on the start command, want false")
	}
}

func TestWaitForStopReturnsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	source := func() (string, error) {
		return "", errors.New("not called")
	}
	if waitForStop(ctx, source, time.Millisecond) {
		t.Error("waitForStop = true, want false")
	}
}
