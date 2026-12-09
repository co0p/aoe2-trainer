package xsdata

import (
	"encoding/binary"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

func TestParseReturnsLatestCompleteSnapshot(t *testing.T) {
	first := encodeRecord(1, 74, gamestate.State{
		Resources: gamestate.Resources{Wood: 100, Food: 200, Gold: 50, Stone: 10},
		Villagers: gamestate.Villagers{Wood: 8, Food: 5, Gold: 2, Stone: 1, Total: 16, Idle: 0},
		Age:       "Dark Age",
	}, 0)
	second := encodeRecord(2, 75, gamestate.State{
		Resources: gamestate.Resources{Wood: 123, Food: 456, Gold: 78, Stone: 9},
		Villagers: gamestate.Villagers{Wood: 10, Food: 6, Gold: 3, Stone: 1, Total: 20, Idle: 1},
		Age:       "Feudal Age",
	}, 1)

	// A partial trailing record must be ignored instead of failing the read.
	data := append(append(first, second...), encodeRecord(3, 76, gamestate.State{}, 1)[:12]...)

	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if got.Sequence != 2 || got.GameTime != 75 {
		t.Errorf("sequence, game time = %d, %d", got.Sequence, got.GameTime)
	}
	if got.State.Resources != (gamestate.Resources{Wood: 123, Food: 456, Gold: 78, Stone: 9}) {
		t.Errorf("resources = %+v", got.State.Resources)
	}
	if got.State.Villagers != (gamestate.Villagers{Wood: 10, Food: 6, Gold: 3, Stone: 1, Total: 20, Idle: 1}) {
		t.Errorf("villagers = %+v", got.State.Villagers)
	}
	if got.State.Age != "Feudal Age" {
		t.Errorf("age = %q", got.State.Age)
	}
}

func TestSnapshotMagicFitsXSLiteralLimit(t *testing.T) {
	if snapshotMagic > 999999999 {
		t.Fatalf("snapshot magic %d exceeds XS's 9-digit integer literal limit", snapshotMagic)
	}
}

func TestParseRejectsCorruptChecksum(t *testing.T) {
	record := encodeRecord(1, 10, gamestate.State{}, 0)
	record[len(record)-1] ^= 0xff

	if _, err := Parse(record); err == nil {
		t.Fatal("expected an error for a corrupt record")
	}
}

func TestParseRejectsEmptyData(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Fatal("expected an error for empty data")
	}
}

func TestReadFile(t *testing.T) {
	got, err := NewReader("testdata/snapshot.xsdat").Read()
	if err != nil {
		t.Fatal(err)
	}

	if got.Sequence != 2 || got.GameTime != 75 {
		t.Errorf("sequence, game time = %d, %d", got.Sequence, got.GameTime)
	}
	if got.State.Age != "Feudal Age" {
		t.Errorf("age = %q", got.State.Age)
	}
	if got.State.Villagers.Total != 20 || got.State.Villagers.Idle != 1 {
		t.Errorf("villagers = %+v", got.State.Villagers)
	}
}

func encodeRecord(sequence, gameTime int, state gamestate.State, age int) []byte {
	fields := []int32{
		snapshotMagic,
		snapshotVersion,
		int32(sequence),
		int32(gameTime),
		int32(state.Resources.Wood),
		int32(state.Resources.Food),
		int32(state.Resources.Gold),
		int32(state.Resources.Stone),
		int32(state.Villagers.Wood),
		int32(state.Villagers.Food),
		int32(state.Villagers.Gold),
		int32(state.Villagers.Stone),
		int32(state.Villagers.Total),
		int32(state.Villagers.Idle),
		int32(age),
	}

	var check int32
	for _, value := range fields[2:] {
		check += value
	}
	fields = append(fields, check)

	data := make([]byte, len(fields)*4)
	for i, value := range fields {
		binary.LittleEndian.PutUint32(data[i*4:], uint32(value))
	}
	return data
}
