// Package progression selects the current build order step from the game state.
package progression

import (
	"time"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/signal"
)

// Tracker follows a build order as the game state changes.
type Tracker struct {
	steps          []buildorder.Step
	index          int
	stepStartTime  time.Time
	stepTimeoutSec int
}

// New returns a tracker positioned at the first step. Steps without villager
// targets or signals advance automatically after 30 seconds.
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

// Update advances the tracker when the current step is done. A step with
// signals is done when its villager target and its signals are met, and it
// holds until then. A step without signals follows the villager targets, and a
// step with neither advances on its timer. It never moves backwards.
func (t *Tracker) Update(state gamestate.State) bool {
	current := t.Current()
	totalVillagers := state.Villagers.Total

	if len(current.Signals) > 0 && t.index < len(t.steps)-1 {
		if !villagersMet(current, totalVillagers) || !signalsMet(current.Signals, state) {
			return false
		}
		t.advance()
		return true
	}

	// If current step has no villager target, it stays until timeout.
	if current.Villagers == nil {
		if t.index < len(t.steps)-1 && time.Since(t.stepStartTime) > time.Duration(t.stepTimeoutSec)*time.Second {
			t.advance()
			return true
		}
		// Don't advance further while on a no-target step (even if villagers increase).
		return false
	}

	next := t.firstHeld(selectStep(t.steps, t.index, totalVillagers), state)
	if next > t.index {
		t.index = next
		t.stepStartTime = time.Now()
		return true
	}

	// If no advancement based on villagers AND step has the same target as before,
	// timeout after 30 seconds (handles steps with duplicate villager targets).
	if next == t.index && t.index < len(t.steps)-1 && time.Since(t.stepStartTime) > time.Duration(t.stepTimeoutSec)*time.Second {
		t.advance()
		return true
	}

	return false
}

// firstHeld returns the index the villager rule may move to. It stops at the
// first step after the current one that still has unmet signals, so a villager
// target never skips a step the game has not yet met.
func (t *Tracker) firstHeld(to int, state gamestate.State) int {
	for i := t.index + 1; i < to; i++ {
		if len(t.steps[i].Signals) > 0 && !signalsMet(t.steps[i].Signals, state) {
			return i
		}
	}
	return to
}

func (t *Tracker) advance() {
	t.index++
	t.stepStartTime = time.Now()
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

// Complete reports whether the final step and its targets and signals are done.
func (t *Tracker) Complete(state gamestate.State) bool {
	if !t.AtLast() {
		return false
	}
	step := t.Current()
	if !villagersMet(step, state.Villagers.Total) {
		return false
	}
	if step.VillagerSplit != nil && !splitMatches(state.Villagers, *step.VillagerSplit) {
		return false
	}
	return signalsMet(step.Signals, state)
}

func villagersMet(step buildorder.Step, totalVillagers int) bool {
	return step.Villagers == nil || totalVillagers >= *step.Villagers
}

// signalsMet reports whether the game reports every signal at its count.
// Technologies are researched or not. A count below one is treated as one.
func signalsMet(signals []signal.Signal, state gamestate.State) bool {
	for _, s := range signals {
		want := max(s.Count, 1)
		switch s.Kind {
		case signal.Technology:
			if !state.Researched[s.ID] {
				return false
			}
		case signal.Building:
			if state.Buildings[s.ID] < want {
				return false
			}
		case signal.Unit:
			if state.Units[s.ID] < want {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func splitMatches(villagers gamestate.Villagers, split buildorder.VillagerSplit) bool {
	return villagers.Wood == split.Wood &&
		villagers.Food == split.Food &&
		villagers.Gold == split.Gold &&
		villagers.Stone == split.Stone
}
