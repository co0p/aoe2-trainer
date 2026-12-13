// Package progression selects the current build order step from the game state.
package progression

import (
	"time"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

// Tracker follows a build order as the villager count grows.
type Tracker struct {
	steps          []buildorder.Step
	index          int
	stepStartTime  time.Time
	stepTimeoutSec int
}

// New returns a tracker positioned at the first step. Steps without villager
// signals advance automatically after 30 seconds.
func New(steps []buildorder.Step) *Tracker {
	return &Tracker{
		steps:          steps,
		stepStartTime:  time.Now(),
		stepTimeoutSec: 30,
	}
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
// observed total, or to the next step if the current step lacks a villager
// signal and the timeout has elapsed. It never moves backwards.
func (t *Tracker) Update(totalVillagers int) bool {
	current := t.Current()

	// If current step has no villager target, it stays until timeout.
	if current.Villagers == nil {
		if t.index < len(t.steps)-1 && time.Since(t.stepStartTime) > time.Duration(t.stepTimeoutSec)*time.Second {
			t.index++
			t.stepStartTime = time.Now()
			return true
		}
		// Don't advance further while on a no-target step (even if villagers increase).
		return false
	}

	next := selectStep(t.steps, t.index, totalVillagers)
	if next > t.index {
		t.index = next
		t.stepStartTime = time.Now()
		return true
	}

	// If no advancement based on villagers AND step has the same target as before,
	// timeout after 30 seconds (handles steps with duplicate villager targets).
	if next == t.index && t.index < len(t.steps)-1 && time.Since(t.stepStartTime) > time.Duration(t.stepTimeoutSec)*time.Second {
		t.index++
		t.stepStartTime = time.Now()
		return true
	}

	return false
}

// selectStep returns the first step whose target is above the total. When every
// target is met, it returns the first step without a target from index from
// onwards, so those steps advance on their timers instead of jumping to the end.
func selectStep(steps []buildorder.Step, from, totalVillagers int) int {
	for i, step := range steps {
		if step.Villagers != nil && *step.Villagers > totalVillagers {
			return i
		}
	}
	for i := from; i < len(steps); i++ {
		if steps[i].Villagers == nil {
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
