package aoebuddy

import (
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const fixture = `<!doctype html>
<html>
<head>
<meta name="description" content="A test build order.">
</head>
<body>
<h1 class="_h_detailTitle">Test Rush</h1>
<p class="_h_byline"><span><strong>Author Name</strong></span><a href="https://example.com/guide">Creator guide</a></p>
<dl class="_h_tiles">
  <div class="_h_tile"><dt>Target timing</dt><dd class="_h_tileBig">21 pop</dd><dd class="_h_tileSub">20 villagers</dd></div>
  <div class="_h_tile"><dt>Feudal arrival</dt><dd class="_h_tileBig">9:40</dd></div>
</dl>
<div class="_h_phaseGroup">
  <h3 class="_h_phaseTitle"><img alt=""/>Dark Age<small>2 steps</small></h3>
  <ol>
    <li data-step-index="0">
      <button><img title="Sheep"/><span class="_h_stepNumber">1</span></button>
      <div>
        <p class="_h_stepText">Six on sheep</p>
        <p class="_h_moves"><span class="_h_movesLabel">Start</span><span class="_h_move" aria-label="+6 → Food"><b>+6</b></span></p>
      </div>
      <div>
        <span class="_h_stepPop" title="Villagers">6</span>
        <span title="Wood">0</span>
        <span title="Food">6</span>
        <span title="Gold">0</span>
        <span title="Stone">0</span>
      </div>
    </li>
    <li data-step-index="1">
      <img title="Lumber Camp"/>
      <div>
        <p class="_h_stepText">Send villagers to wood</p>
        <p><span class="_h_move" aria-label="2 Food → Wood"><b>2</b></span></p>
      </div>
      <div>
        <span class="_h_stepPop" title="Villagers">8</span>
        <span title="Wood">2</span>
        <span title="Food">6</span>
        <span title="Gold">0</span>
        <span title="Stone">0</span>
      </div>
    </li>
  </ol>
</div>
<div class="_h_phaseGroup">
  <h3 class="_h_phaseTitle">Castle Age</h3>
  <ol>
    <li data-step-index="2">
      <span class="_h_stepNumber">3</span>
      <p class="_h_stepText">Build a Town Center</p>
    </li>
  </ol>
</div>
</body>
</html>`

func TestParse(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	source, err := url.Parse("https://aoebuddy.com/build-orders/02-1-stable-scouts")
	if err != nil {
		t.Fatal(err)
	}

	order, err := parse(doc, source)
	if err != nil {
		t.Fatal(err)
	}

	if order.ID != "02-1-stable-scouts" {
		t.Errorf("id = %q", order.ID)
	}
	if order.Name != "Test Rush" {
		t.Errorf("name = %q", order.Name)
	}
	if order.Author != "Author Name" {
		t.Errorf("author = %q", order.Author)
	}
	if order.GuideURL != "https://example.com/guide" {
		t.Errorf("guide url = %q", order.GuideURL)
	}
	if order.Summary != "A test build order." {
		t.Errorf("summary = %q", order.Summary)
	}
	if order.Target.Population != 21 || order.Target.Villagers != 20 || order.Target.FeudalTime != "9:40" {
		t.Errorf("target = %+v", order.Target)
	}
	if len(order.Steps) != 3 {
		t.Fatalf("steps = %d", len(order.Steps))
	}

	first := order.Steps[0]
	if first.Number != 1 || first.Age != "Dark Age" || first.Text != "Six on sheep" {
		t.Errorf("first step = %+v", first)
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
	if len(first.Moves) != 1 || first.Moves[0].Amount != 6 || first.Moves[0].To != "food" || first.Moves[0].From != "" {
		t.Errorf("first moves = %+v", first.Moves)
	}

	second := order.Steps[1]
	if len(second.Moves) != 1 || second.Moves[0].Amount != 2 || second.Moves[0].From != "food" || second.Moves[0].To != "wood" {
		t.Errorf("second moves = %+v", second.Moves)
	}

	third := order.Steps[2]
	if third.Age != "Castle Age" {
		t.Errorf("third age = %q", third.Age)
	}
	if third.Villagers != nil || third.VillagerSplit != nil {
		t.Errorf("third should have no villager numbers: %+v", third)
	}
}
