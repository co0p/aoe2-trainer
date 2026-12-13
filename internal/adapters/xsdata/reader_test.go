package xsdata

import (
	"encoding/binary"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/signal"
)

func TestParseReturnsLatestCompleteSnapshot(t *testing.T) {
	first := encodeRecord(1, 74, gamestate.State{
		Resources: gamestate.Resources{Wood: 100, Food: 200, Gold: 50, Stone: 10},
		Villagers: gamestate.Villagers{Wood: 8, Food: 5, Gold: 2, Stone: 1, Total: 16, Idle: 0},
		Age:       "Dark Age",
	}, 0, 0, nil, nil)
	second := encodeRecord(2, 75, gamestate.State{
		Resources: gamestate.Resources{Wood: 123, Food: 456, Gold: 78, Stone: 9},
		Villagers: gamestate.Villagers{Wood: 10, Food: 6, Gold: 3, Stone: 1, Total: 20, Idle: 1},
		Age:       "Feudal Age",
	}, 1, 0, nil, nil)

	// A partial trailing record must be ignored instead of failing the read.
	data := append(append(first, second...), encodeRecord(3, 76, gamestate.State{}, 1, 0, nil, nil)[:12]...)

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

func TestParseReadsResearchedTechsAndBuildings(t *testing.T) {
	// Bit 1 is Loom (22) and bit 5 is Fletching (199). Barracks (12) is at
	// index 1 of the building list, and Town Center (71) is at index 7.
	techBits := 1<<1 | 1<<5
	buildings := map[int]int{1: 2, 7: 1}
	data := encodeRecord(1, 60, gamestate.State{}, 0, techBits, buildings, nil)

	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if !got.State.Researched[22] || !got.State.Researched[199] {
		t.Errorf("researched = %v, want Loom and Fletching", got.State.Researched)
	}
	if got.State.Researched[101] {
		t.Error("Feudal Age reported researched, want not researched")
	}
	if got.State.Buildings[12] != 2 || got.State.Buildings[71] != 1 {
		t.Errorf("buildings = %v, want Barracks 2 and Town Center 1", got.State.Buildings)
	}
	if got.State.Buildings[10] != 0 {
		t.Errorf("Archery Range = %d, want 0", got.State.Buildings[10])
	}
}

func TestParseReadsMilitaryUnits(t *testing.T) {
	// Index 5 of the unit list is Knight (38).
	units := map[int]int{5: 3}
	data := encodeRecord(1, 60, gamestate.State{}, 0, 0, nil, units)

	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	if got.State.Units[38] != 3 {
		t.Errorf("units = %v, want Knight 3", got.State.Units)
	}
	if got.State.Units[448] != 0 {
		t.Errorf("Scout Cavalry = %d, want 0", got.State.Units[448])
	}
}

func TestParseRejectsVersionOne(t *testing.T) {
	data := encodeRecord(1, 10, gamestate.State{}, 0, 0, nil, nil)
	binary.LittleEndian.PutUint32(data[4:], 1)

	if _, err := Parse(data); err == nil {
		t.Fatal("expected an error for a version 1 record")
	}
}

func TestParseRejectsVersionTwo(t *testing.T) {
	data := encodeRecord(1, 10, gamestate.State{}, 0, 0, nil, nil)
	binary.LittleEndian.PutUint32(data[4:], 2)

	if _, err := Parse(data); err == nil {
		t.Fatal("expected an error for a version 2 record")
	}
}

func TestParseRejectsCorruptChecksum(t *testing.T) {
	record := encodeRecord(1, 10, gamestate.State{}, 0, 0, nil, nil)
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
	if !got.State.Researched[22] {
		t.Errorf("researched = %v, want Loom", got.State.Researched)
	}
	if got.State.Buildings[12] != 1 || got.State.Buildings[70] != 4 {
		t.Errorf("buildings = %v, want Barracks 1 and House 4", got.State.Buildings)
	}
}

// encodeRecord writes one version 3 record. buildings and units map an index
// in their telemetry list to a count.
func encodeRecord(sequence, gameTime int, state gamestate.State, age, techBits int, buildings, units map[int]int) []byte {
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
		int32(techBits),
	}
	for i := range telemetryBuildings {
		fields = append(fields, int32(buildings[i]))
	}
	for i := range telemetryUnits {
		fields = append(fields, int32(units[i]))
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

func TestVersionMatchesXSScript(t *testing.T) {
	script, err := os.ReadFile("../../../resources/xs/xsdata.xs")
	if err != nil {
		t.Fatal(err)
	}

	match := regexp.MustCompile(`const int XSD_VERSION = (\d+);`).FindSubmatch(script)
	if match == nil {
		t.Fatal("XSD_VERSION not found in xsdata.xs")
	}
	if got := string(match[1]); got != strconv.Itoa(Version) {
		t.Fatalf("XSD_VERSION = %s, want %d", got, Version)
	}

	chat := fmt.Sprintf(`"xsdata: writing snapshots, version %d"`, Version)
	if !strings.Contains(string(script), chat) {
		t.Fatalf("xsdata.xs does not write %s to the game chat", chat)
	}
}

func TestXSScriptDefinesEveryCatalogID(t *testing.T) {
	script, err := os.ReadFile("../../../resources/xs/xsdata.xs")
	if err != nil {
		t.Fatal(err)
	}

	defined := make(map[int]bool)
	for _, match := range regexp.MustCompile(`const int XSD_\w+ = (\d+);`).FindAllSubmatch(script, -1) {
		id, err := strconv.Atoi(string(match[1]))
		if err != nil {
			t.Fatal(err)
		}
		defined[id] = true
	}

	for _, entry := range signal.Default().Entries() {
		if !defined[entry.ID] {
			t.Errorf("%s %q (%d) is in the catalog but not defined in xsdata.xs", entry.Kind, entry.Name, entry.ID)
		}
	}
}
