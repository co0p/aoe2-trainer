package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/telemetry"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

func TestRun(t *testing.T) {
	orders := []*buildorder.BuildOrder{{ID: "test", Name: "Test Order", Author: "Tester"}}

	var out bytes.Buffer
	order, err := run(strings.NewReader("1\n"), &out, orders)
	if err != nil {
		t.Fatal(err)
	}
	if order == nil || order.Name != "Test Order" {
		t.Fatalf("order = %+v, want Test Order", order)
	}

	got := out.String()
	for _, want := range []string{"Age of Empires II", "Test Order", "Select a build order"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestWaitForTelemetryReturnsWhenFileIsReady(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Arabia (Trainer).xsdat")
	fixture, err := os.ReadFile(filepath.Join("..", "..", "internal", "adapters", "xsdata", "testdata", "snapshot.xsdat"))
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = os.WriteFile(path, fixture, 0o644)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var out bytes.Buffer
	if !telemetry.WaitForFile(ctx, &out, path, time.Millisecond) {
		t.Fatal("WaitForFile = false, want true once the file is ready")
	}
	if !strings.Contains(out.String(), "waiting for telemetry") {
		t.Errorf("output missing wait message:\n%s", out.String())
	}
}

func TestWaitForTelemetryIgnoresCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Arabia (Trainer).xsdat")
	writeOrder(t, path, "not a snapshot")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	var out bytes.Buffer
	if telemetry.WaitForFile(ctx, &out, path, time.Millisecond) {
		t.Fatal("WaitForFile = true for a corrupt file, want false")
	}
}

func TestWaitForTelemetryReturnsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var out bytes.Buffer
	if telemetry.WaitForFile(ctx, &out, filepath.Join(t.TempDir(), "missing.xsdat"), time.Millisecond) {
		t.Fatal("WaitForFile = true, want false")
	}
}

func writeOrder(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}
