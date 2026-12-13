// Package xsdata reads game state snapshots written by the XS telemetry mod.
package xsdata

import (
	"encoding/binary"
	"fmt"
	"os"

	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/signal"
)

// The telemetry order comes from the signal catalog. Bit i of techBits reports
// telemetryTechs[i]; each building and unit count is written in the order of
// its list. The XS script uses the same order.
var (
	telemetryTechs     = signal.Default().IDs(signal.Technology)
	telemetryBuildings = signal.Default().IDs(signal.Building)
	telemetryUnits     = signal.Default().IDs(signal.Unit)
)

const (
	// snapshotMagic identifies an xsdata record. In the XS script the same
	// value is written as a decimal literal.
	snapshotMagic   = 481851953
	snapshotVersion = 3

	headerFields = 15
)

var (
	techBitsField  = headerFields
	buildingsField = headerFields + 1
	unitsField     = buildingsField + len(telemetryBuildings)
	recordFields   = unitsField + len(telemetryUnits) + 1
	recordSize     = recordFields * 4
)

// Version is the snapshot record version this reader accepts. It matches
// XSD_VERSION in resources/xs/xsdata.xs.
const Version = snapshotVersion

var ages = [...]string{"Dark Age", "Feudal Age", "Castle Age", "Imperial Age"}

// Snapshot is one decoded telemetry record.
type Snapshot struct {
	Sequence int
	GameTime int
	State    gamestate.State
}

// Reader reads the latest snapshot from an .xsdat file.
type Reader struct {
	path string
}

// NewReader returns a reader for the .xsdat file at path.
func NewReader(path string) *Reader {
	return &Reader{path: path}
}

// Read returns the latest complete snapshot in the file.
func (r *Reader) Read() (Snapshot, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		return Snapshot{}, fmt.Errorf("xsdata: read %s: %w", r.path, err)
	}

	snapshot, err := Parse(data)
	if err != nil {
		return Snapshot{}, fmt.Errorf("xsdata: %s: %w", r.path, err)
	}
	return snapshot, nil
}

// Parse returns the last complete, valid snapshot in data. Incomplete or
// corrupt records are skipped, so a reader can sample a file while it is being
// written.
func Parse(data []byte) (Snapshot, error) {
	var latest Snapshot
	found := false

	for offset := 0; offset+recordSize <= len(data); offset += recordSize {
		snapshot, ok := parseRecord(data[offset : offset+recordSize])
		if !ok {
			continue
		}
		latest = snapshot
		found = true
	}

	if !found {
		return Snapshot{}, fmt.Errorf("no complete snapshot")
	}
	return latest, nil
}

func parseRecord(data []byte) (Snapshot, bool) {
	fields := make([]int32, recordFields)
	for i := range fields {
		fields[i] = int32(binary.LittleEndian.Uint32(data[i*4:]))
	}

	if fields[0] != snapshotMagic || fields[1] != snapshotVersion {
		return Snapshot{}, false
	}

	var check int32
	for _, value := range fields[2 : recordFields-1] {
		check += value
	}
	if fields[recordFields-1] != check {
		return Snapshot{}, false
	}

	researched := make(map[int]bool)
	for i, id := range telemetryTechs {
		if fields[techBitsField]&(1<<i) != 0 {
			researched[id] = true
		}
	}
	buildings := make(map[int]int, len(telemetryBuildings))
	for i, id := range telemetryBuildings {
		buildings[id] = int(fields[buildingsField+i])
	}
	units := make(map[int]int, len(telemetryUnits))
	for i, id := range telemetryUnits {
		units[id] = int(fields[unitsField+i])
	}

	return Snapshot{
		Sequence: int(fields[2]),
		GameTime: int(fields[3]),
		State: gamestate.State{
			Resources: gamestate.Resources{
				Wood:  int(fields[4]),
				Food:  int(fields[5]),
				Gold:  int(fields[6]),
				Stone: int(fields[7]),
			},
			Villagers: gamestate.Villagers{
				Wood:  int(fields[8]),
				Food:  int(fields[9]),
				Gold:  int(fields[10]),
				Stone: int(fields[11]),
				Total: int(fields[12]),
				Idle:  int(fields[13]),
			},
			Age:        ageName(fields[14]),
			Researched: researched,
			Buildings:  buildings,
			Units:      units,
		},
	}, true
}

func ageName(value int32) string {
	if value < 0 || int(value) >= len(ages) {
		return ""
	}
	return ages[value]
}
