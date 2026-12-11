// Package dump is the use case for printing game state from a telemetry file.
package dump

import (
	"fmt"
	"io"
	"sort"

	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
)

// DumpSnapshot prints the latest game state snapshot from a telemetry file.
func DumpSnapshot(telemetryPath string, out io.Writer) error {
	snapshot, err := xsdata.NewReader(telemetryPath).Read()
	if err != nil {
		return err
	}

	state := snapshot.State
	fmt.Fprintf(out, "sequence: %d\n", snapshot.Sequence)
	fmt.Fprintf(out, "game time: %ds\n", snapshot.GameTime)
	fmt.Fprintf(out, "age: %s\n", state.Age)
	fmt.Fprintf(out, "resources: wood=%d food=%d gold=%d stone=%d\n",
		state.Resources.Wood, state.Resources.Food, state.Resources.Gold, state.Resources.Stone)
	fmt.Fprintf(out, "villagers: wood=%d food=%d gold=%d stone=%d total=%d idle=%d\n",
		state.Villagers.Wood, state.Villagers.Food, state.Villagers.Gold, state.Villagers.Stone,
		state.Villagers.Total, state.Villagers.Idle)

	researched := make([]int, 0, len(state.Researched))
	for id, done := range state.Researched {
		if done {
			researched = append(researched, id)
		}
	}
	sort.Ints(researched)
	fmt.Fprintf(out, "researched: %v\n", researched)

	buildings := make([]int, 0, len(state.Buildings))
	for id := range state.Buildings {
		buildings = append(buildings, id)
	}
	sort.Ints(buildings)
	for _, id := range buildings {
		fmt.Fprintf(out, "building %d: %d\n", id, state.Buildings[id])
	}

	return nil
}
