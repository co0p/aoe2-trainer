package parser

import (
	"os"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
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
