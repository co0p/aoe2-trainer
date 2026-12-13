package parser

import (
	"os"
	"reflect"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/signal"
)

const sourceURL = "https://aoebuddy.com/build-orders/02-1-stable-scouts"

func TestParse(t *testing.T) {
	page, err := os.ReadFile("../../../testdata/02-1-stable-scouts.html")
	if err != nil {
		t.Fatal(err)
	}

	order, err := New().Parse(page, sourceURL)
	if err != nil {
		t.Fatal(err)
	}

	if order.ID != "02-1-stable-scouts" {
		t.Errorf("id = %q", order.ID)
	}
	if order.Name != "Scout Rush" {
		t.Errorf("name = %q", order.Name)
	}
	if order.Author != "Sitaux" {
		t.Errorf("author = %q", order.Author)
	}
	if order.GuideURL != "https://www.youtube.com/watch?v=jS5gr92wg7Y" {
		t.Errorf("guide url = %q", order.GuideURL)
	}
	if order.Summary == "" {
		t.Error("summary is empty")
	}
	if order.Target.Population != 21 || order.Target.Villagers != 20 || order.Target.FeudalTime != "9:40" {
		t.Errorf("target = %+v", order.Target)
	}

	if len(order.Steps) != 19 {
		t.Fatalf("steps = %d", len(order.Steps))
	}
	if got := countByAge(order.Steps); got["Dark Age"] != 11 || got["Feudal Age"] != 7 || got["Castle Age"] != 1 {
		t.Errorf("steps by age = %v", got)
	}

	first := order.Steps[0]
	if first.Number != 1 || first.Age != "Dark Age" {
		t.Errorf("first step = %+v", first)
	}
	if first.Text != "Build the 2 starting houses with the initial villagers, then establish the first 6 villagers on sheep under the Town Center" {
		t.Errorf("first text = %q", first.Text)
	}
	if first.Icon != "Sheep" {
		t.Errorf("first icon = %q", first.Icon)
	}
	if first.Villagers == nil || *first.Villagers != 6 {
		t.Errorf("first villagers = %v", first.Villagers)
	}
	if first.VillagerSplit == nil || first.VillagerSplit.Wood != 0 || first.VillagerSplit.Food != 6 || first.VillagerSplit.Gold != 0 || first.VillagerSplit.Stone != 0 {
		t.Errorf("first villager split = %+v", first.VillagerSplit)
	}
	last := order.Steps[18]
	if last.Number != 19 || last.Age != "Castle Age" {
		t.Errorf("last step = %+v", last)
	}
	if last.Villagers != nil || last.VillagerSplit != nil {
		t.Errorf("last step should have no villager numbers: %+v", last)
	}
}

func countByAge(steps []buildorder.Step) map[string]int {
	counts := map[string]int{}
	for _, step := range steps {
		counts[step.Age]++
	}
	return counts
}

func TestParseSignatureStrategy(t *testing.T) {
	page, err := os.ReadFile("../../../testdata/04-armenian-spear-rush-into-fast-castle-relic-control.html")
	if err != nil {
		t.Fatal(err)
	}

	order, err := New().Parse(page, "https://aoebuddy.com/build-orders/04-armenian-spear-rush-into-fast-castle-relic-control")
	if err != nil {
		t.Fatal(err)
	}
	if !order.Signature {
		t.Error("signature = false, want true for a signature strategy")
	}
}

func TestParseStandardStrategyIsNotSignature(t *testing.T) {
	page, err := os.ReadFile("../../../testdata/02-1-stable-scouts.html")
	if err != nil {
		t.Fatal(err)
	}

	order, err := New().Parse(page, sourceURL)
	if err != nil {
		t.Fatal(err)
	}
	if order.Signature {
		t.Error("signature = true, want false for a standard strategy")
	}
}

func TestParseStepSignals(t *testing.T) {
	page, err := os.ReadFile("../../../testdata/02-1-stable-scouts.html")
	if err != nil {
		t.Fatal(err)
	}

	order, err := New().Parse(page, sourceURL)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[int][]signal.Signal{
		12: {
			{Kind: signal.Building, ID: 86, Name: "Stable", Count: 1},
			{Kind: signal.Technology, ID: 202, Name: "Double-Bit Axe", Count: 1},
			{Kind: signal.Technology, ID: 14, Name: "Horse Collar", Count: 1},
			{Kind: signal.Technology, ID: 101, Name: "Feudal Age", Count: 1},
		},
		17: {
			{Kind: signal.Building, ID: 584, Name: "Mining Camp", Count: 1},
			{Kind: signal.Building, ID: 18, Name: "Blacksmith", Count: 1},
			{Kind: signal.Technology, ID: 102, Name: "Castle Age", Count: 1},
		},
		18: {
			{Kind: signal.Building, ID: 86, Name: "Stable", Count: 2},
			{Kind: signal.Technology, ID: 435, Name: "Bloodlines", Count: 1},
		},
		19: {
			{Kind: signal.Unit, ID: 38, Name: "Knight", Count: 1},
			{Kind: signal.Building, ID: 71, Name: "Town Center", Count: 1},
			{Kind: signal.Technology, ID: 102, Name: "Castle Age", Count: 1},
		},
	}

	for number, want := range tests {
		step := order.Steps[number-1]
		if !reflect.DeepEqual(step.Signals, want) {
			t.Errorf("step %d signals = %+v, want %+v", number, step.Signals, want)
		}
	}
}

func TestSignalsNeedABuildVerbBeforeTheName(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"Send villagers 11 and 12 to food under the Town Center", nil},
		{"Build a Mining Camp and a Blacksmith, then click Castle Age", []string{"Mining Camp", "Blacksmith", "Castle Age"}},
		{"Move out with 4 Scouts; refresh the Lumber Camp", nil},
	}
	for _, tt := range tests {
		var names []string
		for _, sig := range signalsFor(tt.text, "") {
			names = append(names, sig.Name)
		}
		if !reflect.DeepEqual(names, tt.want) {
			t.Errorf("signals for %q = %v, want %v", tt.text, names, tt.want)
		}
	}
}
