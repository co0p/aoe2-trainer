package hint

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/resources"
)

func TestRenderSize(t *testing.T) {
	img := Render(buildorder.Step{}, nil, StatusIdle)
	if got := img.Bounds().Dx(); got != Width {
		t.Fatalf("width = %d, want %d", got, Width)
	}
	if got := img.Bounds().Dy(); got != Height {
		t.Fatalf("height = %d, want %d", got, Height)
	}
}

func TestRenderDistribution(t *testing.T) {
	split := &buildorder.VillagerSplit{Wood: 3, Food: 6, Gold: 0, Stone: 0}
	img := Render(buildorder.Step{VillagerSplit: split}, nil, StatusIdle)

	cell := resourceCells[0]
	if got := img.RGBAAt(cell.center-10, 16); got != cell.icon {
		t.Fatalf("wood icon pixel = %v, want %v", got, cell.icon)
	}
}

func TestRenderShowsStepText(t *testing.T) {
	step := buildorder.Step{Text: "Send 2 vills to build a mill"}
	img := Render(step, nil, StatusIdle)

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

func TestRenderKingAlert(t *testing.T) {
	split := &buildorder.VillagerSplit{Wood: 3}
	img := Render(buildorder.Step{VillagerSplit: split}, nil, StatusAction)

	if got := img.RGBAAt(kingBadgeX, kingBadgeY+kingBadgeSize/2); got != kingGold {
		t.Fatalf("king ring pixel = %v, want %v", got, kingGold)
	}
	if got := img.RGBAAt(kingBadgeX+kingBadgeSize-2+5, kingBadgeY+2); got != kingGold {
		t.Fatalf("king alert dot pixel = %v, want %v", got, kingGold)
	}
	if got := img.RGBAAt(kingBadgeX+kingBadgeSize+5, kingBadgeY+kingBadgeSize/2); got != background {
		t.Fatalf("area right of king = %v, want background %v", got, background)
	}
}

func TestRenderKingInTime(t *testing.T) {
	split := &buildorder.VillagerSplit{Wood: 3}
	img := Render(buildorder.Step{VillagerSplit: split}, nil, StatusIdle)

	if got := img.RGBAAt(kingBadgeX, kingBadgeY+kingBadgeSize/2); got != kingGreen {
		t.Fatalf("king ring pixel = %v, want %v", got, kingGreen)
	}
}

func TestRenderComplete(t *testing.T) {
	step := buildorder.Step{
		VillagerSplit: &buildorder.VillagerSplit{Wood: 8, Food: 12, Gold: 4},
	}
	img := Render(step, nil, StatusComplete)

	if got := img.RGBAAt(0, 0); got != completeGreen {
		t.Fatalf("border pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(kingBadgeX+kingBadgeSize/2, kingBadgeY); got != completeGreen {
		t.Fatalf("check ring pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(textStart+2, bannerY+2); got != completeDark {
		t.Fatalf("banner pixel = %v, want %v", got, completeDark)
	}
}

func TestRenderCompleteWithoutDistribution(t *testing.T) {
	img := Render(buildorder.Step{}, nil, StatusComplete)

	if got := img.RGBAAt(actionX, actionY); got != completeGreen {
		t.Fatalf("action border pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(kingBadgeX+kingBadgeSize/2, kingBadgeY); got != completeGreen {
		t.Fatalf("king ring pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(textStart+2, bannerY+2); got != completeDark {
		t.Fatalf("banner pixel = %v, want %v", got, completeDark)
	}
}

func TestRenderGapIsTransparent(t *testing.T) {
	img := Render(buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 3}}, nil, StatusIdle)

	if got := img.RGBAAt(distributionWidth+10, actionY+10); got.A != 0 {
		t.Fatalf("gap pixel = %v, want transparent", got)
	}
}

func TestRenderHidesDistributionWithoutSplit(t *testing.T) {
	img := Render(buildorder.Step{}, nil, StatusIdle)

	if got := img.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("distribution pixel = %v, want transparent", got)
	}
}

func TestRenderDrawsStepIcon(t *testing.T) {
	img := Render(buildorder.Step{Icon: "Boar"}, nil, StatusIdle)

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
	for _, order := range orders {
		for _, step := range order.Steps {
			if step.Icon == "" || resourceIcons[step.Icon] {
				continue
			}
			if _, ok := stepIconImage(step.Icon); !ok {
				t.Errorf("%s step %d: no icon for %q", order.Name, step.Number, step.Icon)
			}
		}
	}
}

func TestPNG(t *testing.T) {
	data, err := PNG(buildorder.Step{VillagerSplit: &buildorder.VillagerSplit{Wood: 1}}, nil, StatusIdle)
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
