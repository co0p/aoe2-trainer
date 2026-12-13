package progression

import (
	"reflect"
	"testing"
	"time"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

func villagers(n int) *int {
	return &n
}

func TestTrackerSelectsCurrentStep(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2, Villagers: villagers(9)},
		{Number: 3, Villagers: villagers(10)},
		{Number: 4},
	}

	tracker := New(steps)
	if got := tracker.Current().Number; got != 1 {
		t.Fatalf("initial step = %d, want 1", got)
	}

	if tracker.Update(3) {
		t.Fatal("Update(3) advanced, want no change")
	}
	if !tracker.Update(6) {
		t.Fatal("Update(6) did not advance")
	}
	if got := tracker.Current().Number; got != 2 {
		t.Fatalf("step after 6 villagers = %d, want 2", got)
	}

	if tracker.Update(5) {
		t.Fatal("Update(5) advanced, want no change")
	}
	if !tracker.Update(9) {
		t.Fatal("Update(9) did not advance")
	}
	if got := tracker.Current().Number; got != 3 {
		t.Fatalf("step after 9 villagers = %d, want 3", got)
	}

	if !tracker.Update(10) {
		t.Fatal("Update(10) did not advance")
	}
	if got := tracker.Current().Number; got != 4 {
		t.Fatalf("step after 10 villagers = %d, want 4", got)
	}
}

func TestTrackerSkipsStepsWithoutVillagers(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2},
		{Number: 3, Villagers: villagers(9)},
	}

	tracker := New(steps)
	tracker.Update(6)

	if got := tracker.Current().Number; got != 3 {
		t.Fatalf("step after 6 villagers = %d, want 3", got)
	}
}

func TestTrackerDoesNotJumpToLastStepWhenTargetsAreMet(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2, Villagers: villagers(20)},
		{Number: 3, Villagers: villagers(20)},
		{Number: 4},
		{Number: 5},
	}

	tracker := New(steps)
	tracker.Update(20)

	if got := tracker.Current().Number; got != 4 {
		t.Fatalf("step after 20 villagers = %d, want 4", got)
	}
	if tracker.AtLast() {
		t.Fatal("AtLast() = true after 20 villagers, want the steps without targets to run first")
	}
}

func TestTrackerPrevious(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2, Villagers: villagers(9)},
	}

	tracker := New(steps)
	if _, ok := tracker.Previous(); ok {
		t.Fatal("Previous() on first step reported a step")
	}

	tracker.Update(6)
	previous, ok := tracker.Previous()
	if !ok {
		t.Fatal("Previous() after advancing reported no step")
	}
	if previous.Number != 1 {
		t.Fatalf("Previous().Number = %d, want 1", previous.Number)
	}
}

func TestTrackerAtLast(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2, Villagers: villagers(9)},
	}

	tracker := New(steps)
	if tracker.AtLast() {
		t.Fatal("AtLast() = true at the first step")
	}
	tracker.Update(6)
	if !tracker.AtLast() {
		t.Fatal("AtLast() = false on the final step")
	}

	if New(nil).AtLast() {
		t.Fatal("AtLast() = true without steps")
	}
}

func TestTrackerWithoutSteps(t *testing.T) {
	tracker := New(nil)
	if got := tracker.Current(); !reflect.DeepEqual(got, buildorder.Step{}) {
		t.Fatalf("Current() = %+v, want zero", got)
	}
	if tracker.Update(10) {
		t.Fatal("Update() advanced without steps")
	}
	if _, ok := tracker.Previous(); ok {
		t.Fatal("Previous() reported a step without steps")
	}
}

func TestNeedsAction(t *testing.T) {
	split := &buildorder.VillagerSplit{Wood: 3, Food: 6}
	tracker := &Tracker{steps: []buildorder.Step{{VillagerSplit: split}}}

	if tracker.NeedsAction(gamestate.Villagers{Wood: 3, Food: 6}) {
		t.Error("NeedsAction = true for a matching split")
	}
	if !tracker.NeedsAction(gamestate.Villagers{Wood: 2, Food: 7}) {
		t.Error("NeedsAction = false for a different split")
	}

	withoutSplit := &Tracker{steps: []buildorder.Step{{}}}
	if withoutSplit.NeedsAction(gamestate.Villagers{Wood: 1}) {
		t.Error("NeedsAction = true without a split")
	}
}

func TestTrackerAdvancesOnTimeout(t *testing.T) {
	steps := []buildorder.Step{
		{Number: 1, Villagers: villagers(6)},
		{Number: 2},          // No villager signal
		{Number: 3, Villagers: villagers(10)},
	}

	tracker := New(steps)
	tracker.Update(6) // Advance to step 2 (no target, skipped by old logic, but reached)

	// Since step 2 has no villager count, selectStep skips it and goes to 3.
	// But we want to test the timeout feature. So manually set to step 2.
	tracker.index = 1
	tracker.stepStartTime = time.Now()

	if got := tracker.Current().Number; got != 2 {
		t.Fatalf("manually set to step %d, want 2", got)
	}

	// Not enough time has passed
	if tracker.Update(6) {
		t.Fatal("Update(6) advanced before timeout")
	}
	if got := tracker.Current().Number; got != 2 {
		t.Fatalf("still on step %d, want 2", got)
	}

	// Simulate timeout
	tracker.stepStartTime = time.Now().Add(-31 * time.Second)

	// Should advance to step 3
	if !tracker.Update(6) {
		t.Fatal("Update(6) did not advance after timeout")
	}
	if got := tracker.Current().Number; got != 3 {
		t.Fatalf("after timeout = step %d, want 3", got)
	}
}

func TestComplete(t *testing.T) {
	six := 6
	split := &buildorder.VillagerSplit{Food: 6}

	notFinal := &Tracker{steps: []buildorder.Step{{Villagers: &six}, {}}}
	if notFinal.Complete(gamestate.Villagers{Total: 6}) {
		t.Error("Complete = true before the final step")
	}

	belowTarget := &Tracker{steps: []buildorder.Step{{Villagers: &six}}}
	if belowTarget.Complete(gamestate.Villagers{Total: 3}) {
		t.Error("Complete = true below the final villager target")
	}
	if !belowTarget.Complete(gamestate.Villagers{Total: 6}) {
		t.Error("Complete = false at the final villager target")
	}

	withSplit := &Tracker{steps: []buildorder.Step{{Villagers: &six, VillagerSplit: split}}}
	if withSplit.Complete(gamestate.Villagers{Total: 6, Food: 5}) {
		t.Error("Complete = true with a different split")
	}
	if !withSplit.Complete(gamestate.Villagers{Total: 6, Food: 6}) {
		t.Error("Complete = false with a matching split")
	}

	withoutTargets := &Tracker{steps: []buildorder.Step{{}}}
	if !withoutTargets.Complete(gamestate.Villagers{}) {
		t.Error("Complete = false for a final step without targets")
	}
}
