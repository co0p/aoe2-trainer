package hint

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/internal/domain/signal"
	"github.com/co0p/aoe2-trainer/resources"
)

func TestRenderSize(t *testing.T) {
	img := Render(buildorder.Step{}, nil, nil, StatusIdle)
	if got := img.Bounds().Dx(); got != Width {
		t.Fatalf("width = %d, want %d", got, Width)
	}
	if got := img.Bounds().Dy(); got != Height {
		t.Fatalf("height = %d, want %d", got, Height)
	}
}

func TestRenderDistribution(t *testing.T) {
	split := &buildorder.VillagerSplit{Wood: 3, Food: 6, Gold: 0, Stone: 0}
	img := Render(buildorder.Step{VillagerSplit: split}, nil, nil, StatusIdle)

	cell := resourceCells[0]
	if got := img.RGBAAt(cell.center-10, 16); got != cell.icon {
		t.Fatalf("wood icon pixel = %v, want %v", got, cell.icon)
	}
}

func TestMissingVillagers(t *testing.T) {
	split := buildorder.VillagerSplit{Wood: 5, Food: 6, Gold: 2, Stone: 0}
	live := gamestate.Villagers{Wood: 2, Food: 7, Gold: 2, Stone: 1}

	got := missingVillagers(split, live)
	want := [4]int{3, 0, 0, 0}
	if got != want {
		t.Fatalf("missing = %v, want %v", got, want)
	}
}

func hasGreenText(img *image.RGBA, x0, x1, y0, y1 int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if c := img.RGBAAt(x, y); c.G > 180 && c.R < 150 && c.B < 170 {
				return true
			}
		}
	}
	return false
}

func TestRenderShowsMissingVillagers(t *testing.T) {
	step := buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 5}}
	img := Render(step, nil, &gamestate.Villagers{Wood: 2}, StatusIdle)

	cell := resourceCells[0]
	if !hasGreenText(img, cell.center+18, cell.center+150, 16, 44) {
		t.Fatal("missing wood villagers not drawn in green, want +3 beside the count")
	}
}

func TestRenderHidesMissingVillagersWhenFilled(t *testing.T) {
	step := buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 5}}
	img := Render(step, nil, &gamestate.Villagers{Wood: 5}, StatusIdle)

	cell := resourceCells[0]
	if hasGreenText(img, cell.center+18, cell.center+150, 16, 44) {
		t.Fatal("green marker drawn although wood is filled, want none")
	}
}

func TestRenderShowsStepText(t *testing.T) {
	step := buildorder.Step{Text: "Send 2 vills to build a mill"}
	img := Render(step, nil, nil, StatusIdle)

	drawn := 0
	for y := actionY; y < actionY+actionHeight; y++ {
		for x := textStart; x < textEnd; x++ {
			if c := img.RGBAAt(x, y); c.R > 200 && c.G > 200 && c.B > 200 {
				drawn++
			}
		}
	}
	if drawn == 0 {
		t.Fatal("step text area is empty, want the step text drawn")
	}
}

func TestWrapTextKeepsShortTextOnOneLine(t *testing.T) {
	lines := wrapText(faceText, "Send 2 vills", 500, 2)
	if len(lines) != 1 || lines[0] != "Send 2 vills" {
		t.Fatalf("lines = %q, want one line", lines)
	}
}

func TestWrapTextFitsWidthAndTruncates(t *testing.T) {
	text := "Send 9 vills to berries then build a house, then send the next four to wood and make a second lumber camp before the castle"
	lines := wrapText(faceText, text, 400, 2)
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	for _, line := range lines {
		if w := textWidth(faceText, line); w > 400 {
			t.Errorf("line %q is %d px wide, want at most 400", line, w)
		}
	}
	if !strings.HasSuffix(lines[1], "…") {
		t.Errorf("last line = %q, want it to end with an ellipsis", lines[1])
	}
}

func TestRenderComplete(t *testing.T) {
	step := buildorder.Step{
		VillagerSplit: &buildorder.VillagerSplit{Wood: 8, Food: 12, Gold: 4},
	}
	img := Render(step, nil, nil, StatusComplete)

	if got := img.RGBAAt(0, 0); got != completeGreen {
		t.Fatalf("border pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(textStart+2, bannerY+2); got != completeDark {
		t.Fatalf("banner pixel = %v, want %v", got, completeDark)
	}
}

func TestRenderCompleteWithoutDistribution(t *testing.T) {
	img := Render(buildorder.Step{}, nil, nil, StatusComplete)

	if got := img.RGBAAt(actionX, actionY); got != completeGreen {
		t.Fatalf("action border pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(textStart+2, bannerY+2); got != completeDark {
		t.Fatalf("banner pixel = %v, want %v", got, completeDark)
	}
}

func TestRenderGapIsTransparent(t *testing.T) {
	img := Render(buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 3}}, nil, nil, StatusIdle)

	if got := img.RGBAAt(distributionWidth+10, actionY+10); got.A != 0 {
		t.Fatalf("gap pixel = %v, want transparent", got)
	}
}

func TestRenderHidesDistributionWithoutSplit(t *testing.T) {
	img := Render(buildorder.Step{}, nil, nil, StatusIdle)

	if got := img.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("distribution pixel = %v, want transparent", got)
	}
}

func TestRenderDrawsStepIcon(t *testing.T) {
	img := Render(buildorder.Step{Icon: "Boar"}, nil, nil, StatusIdle)

	drawn := 0
	for y := actionY; y < actionY+actionHeight; y++ {
		for x := actionX + 10; x < actionX+10+48; x++ {
			if img.RGBAAt(x, y) != background {
				drawn++
			}
		}
	}
	if drawn == 0 {
		t.Fatal("step icon area is empty, want the Boar icon drawn")
	}
}

func TestStepIconsCoverBuildOrders(t *testing.T) {
	orders, err := jsonfile.LoadFS(resources.Files, ".")
	if err != nil {
		t.Fatal(err)
	}

	resourceIcons := map[string]bool{"Wood": true, "Food": true, "Gold": true, "Stone": true}
	// Known missing icons documented in fixme.md
	missingIcons := map[string]bool{"Dock": true, "Fortified Church": true}

	for _, order := range orders {
		for _, step := range order.Steps {
			if step.Icon == "" || resourceIcons[step.Icon] {
				continue
			}
			// Skip known missing icons; see fixme.md for details
			if missingIcons[step.Icon] {
				continue
			}
			if _, ok := stepIconImage(step.Icon); !ok {
				t.Errorf("%s step %d: no icon for %q", order.Name, step.Number, step.Icon)
			}
		}
	}
}

func TestPNG(t *testing.T) {
	data, err := PNG(buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 1}}, nil, nil, StatusIdle)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Dx(); got != Width {
		t.Fatalf("decoded width = %d, want %d", got, Width)
	}
	if got := img.Bounds().Dy(); got != Height {
		t.Fatalf("decoded height = %d, want %d", got, Height)
	}
}

func TestRenderDrawsSignalIcons(t *testing.T) {
	step := buildorder.Step{
		Icon: "Castle Age",
		Signals: []signal.Signal{
			{Kind: signal.Unit, ID: 38, Name: "Knight", Count: 1},
			{Kind: signal.Building, ID: 71, Name: "Town Center", Count: 1},
		},
	}
	img := Render(step, nil, nil, StatusIdle)

	for i := range 2 {
		x := textStart + i*(signalIconSize+signalIconGap)
		if !hasIconPixels(img, x, x+signalIconSize) {
			t.Fatalf("signal icon %d is empty, want an icon drawn", i+1)
		}
	}
}

func TestRenderSkipsSignalIconMatchingStepIcon(t *testing.T) {
	step := buildorder.Step{
		Icon:    "Castle Age",
		Signals: []signal.Signal{{Kind: signal.Technology, ID: 102, Name: "Castle Age", Count: 1}},
	}
	img := Render(step, nil, nil, StatusIdle)

	x := textStart + signalIconSize + signalIconGap
	if hasIconPixels(img, x, x+signalIconSize) {
		t.Fatal("step icon repeated as a signal icon")
	}
}

func TestSignalIconsCoverCatalog(t *testing.T) {
	// Dock has no icon file; see fixme.md.
	for _, entry := range signal.Default().Entries() {
		if entry.Name == "Dock" {
			continue
		}
		if _, ok := stepIconImage(entry.Name); !ok {
			t.Errorf("no icon for %s %q", entry.Kind, entry.Name)
		}
	}
}

// hasIconPixels reports whether the signal icon slot from x0 to x1 has any
// pixel that is not the strip background.
func hasIconPixels(img *image.RGBA, x0, x1 int) bool {
	y0 := actionY + (actionHeight-signalIconSize)/2
	for y := y0; y < y0+signalIconSize; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != background {
				return true
			}
		}
	}
	return false
}
