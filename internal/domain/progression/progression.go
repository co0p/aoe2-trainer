// Package progression selects the current build order step from the game state.
package progression

import (
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

// Tracker follows a build order as the villager count grows.
type Tracker struct {
	steps []buildorder.Step
	index int
}

// New returns a tracker positioned at the first step.
func New(steps []buildorder.Step) *Tracker {
	return &Tracker{steps: steps}
}

// Current returns the current step. It returns the zero step when there are no
// steps.
func (t *Tracker) Current() buildorder.Step {
	if t.index >= len(t.steps) {
		return buildorder.Step{}
	}
	return t.steps[t.index]
}

// AtLast reports whether the tracker is on the final step.
func (t *Tracker) AtLast() bool {
	return len(t.steps) > 0 && t.index == len(t.steps)-1
}

// Previous returns the step before the current one, if there is one.
func (t *Tracker) Previous() (buildorder.Step, bool) {
	if t.index <= 0 {
		return buildorder.Step{}, false
	}
	return t.steps[t.index-1], true
}

// Update advances to the first step whose target villager count is above the
// observed total. It never moves backwards, so an OCR misread cannot rewind the
// build order.
func (t *Tracker) Update(totalVillagers int) bool {
	next := selectStep(t.steps, totalVillagers)
	if next <= t.index {
		return false
	}
	t.index = next
	return true
}

func selectStep(steps []buildorder.Step, totalVillagers int) int {
	for i, step := range steps {
		if step.Villagers != nil && *step.Villagers > totalVillagers {
			return i
		}
	}
	return len(steps) - 1
}

// NeedsAction reports whether the live villager split differs from the split
// the current step asks for.
func (t *Tracker) NeedsAction(villagers gamestate.Villagers) bool {
	step := t.Current()
	return step.VillagerSplit != nil && !splitMatches(villagers, *step.VillagerSplit)
}

// Complete reports whether the final step and its targets are done.
func (t *Tracker) Complete(villagers gamestate.Villagers) bool {
	if !t.AtLast() {
		return false
	}
	step := t.Current()
	if step.Villagers != nil && villagers.Total < *step.Villagers {
		return false
	}
	if step.VillagerSplit != nil {
		return splitMatches(villagers, *step.VillagerSplit)
	}
	return true
}

func splitMatches(villagers gamestate.Villagers, split buildorder.VillagerSplit) bool {
	return villagers.Wood == split.Wood &&
		villagers.Food == split.Food &&
		villagers.Gold == split.Gold &&
		villagers.Stone == split.Stone
}
