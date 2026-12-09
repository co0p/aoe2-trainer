package main

import (
	"path/filepath"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

func TestTelemetrySourceReadsSnapshot(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "adapters", "xsdata", "testdata", "snapshot.xsdat")
	source := telemetrySource(xsdata.NewReader(path))

	state, err := source.Read(nil)
	if err != nil {
		t.Fatal(err)
	}

	if state.Age != "Feudal Age" {
		t.Errorf("age = %q, want Feudal Age", state.Age)
	}
	if want := (gamestate.Resources{Wood: 123, Food: 456, Gold: 78, Stone: 9}); state.Resources != want {
		t.Errorf("resources = %+v, want %+v", state.Resources, want)
	}
	if want := (gamestate.Villagers{Wood: 10, Food: 6, Gold: 3, Stone: 1, Total: 20, Idle: 1}); state.Villagers != want {
		t.Errorf("villagers = %+v, want %+v", state.Villagers, want)
	}
}
