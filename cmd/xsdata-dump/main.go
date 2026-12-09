// Command xsdata-dump prints the latest game-state snapshot from an .xsdat file.
package main

import (
	"fmt"
	"os"

	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: xsdata-dump <file.xsdat>")
		os.Exit(2)
	}

	snapshot, err := xsdata.NewReader(os.Args[1]).Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, "xsdata-dump:", err)
		os.Exit(1)
	}

	state := snapshot.State
	fmt.Printf("sequence: %d\n", snapshot.Sequence)
	fmt.Printf("game time: %ds\n", snapshot.GameTime)
	fmt.Printf("age: %s\n", state.Age)
	fmt.Printf("resources: wood=%d food=%d gold=%d stone=%d\n",
		state.Resources.Wood, state.Resources.Food, state.Resources.Gold, state.Resources.Stone)
	fmt.Printf("villagers: wood=%d food=%d gold=%d stone=%d total=%d idle=%d\n",
		state.Villagers.Wood, state.Villagers.Food, state.Villagers.Gold, state.Villagers.Stone,
		state.Villagers.Total, state.Villagers.Idle)
}
