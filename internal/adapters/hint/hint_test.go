package hint

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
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

func TestRenderMovesWithoutDistribution(t *testing.T) {
	step := buildorder.Step{
		Moves: []buildorder.Move{{Amount: 2, From: "food", To: "wood"}},
	}
	img := Render(step, nil, StatusIdle)

	if got := img.RGBAAt(movesEnd-moveChipWidth+2, moveChipY+2); got != moveChipColor {
		t.Fatalf("move chip pixel = %v, want %v", got, moveChipColor)
	}
}

func TestRenderMovesWithDistribution(t *testing.T) {
	step := buildorder.Step{
		VillagerSplit: &buildorder.VillagerSplit{Wood: 3, Food: 6},
		Moves:         []buildorder.Move{{Amount: 2, From: "food", To: "wood"}},
	}
	img := Render(step, nil, StatusIdle)

	if got := img.RGBAAt(movesEnd-moveChipWidth+2, moveChipY+2); got != moveChipColor {
		t.Fatalf("move chip pixel = %v, want %v", got, moveChipColor)
	}
}

func TestRenderMoveOverflow(t *testing.T) {
	moves := make([]buildorder.Move, 8)
	for i := range moves {
		moves[i] = buildorder.Move{Amount: 1, From: "food", To: "wood"}
	}
	img := Render(buildorder.Step{Moves: moves}, nil, StatusIdle)

	available := movesEnd - moveStart
	fits := (available + moveChipGap) / (moveChipWidth + moveChipGap)
	if fits < 2 {
		t.Fatalf("moves area fits %d chips, want at least 2", fits)
	}
	overflowX := movesEnd - moveChipWidth

	if got := img.RGBAAt(overflowX+2, moveChipY+2); got != moveChipColor {
		t.Fatalf("overflow chip pixel = %v, want %v", got, moveChipColor)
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

func TestRenderActionKeepsMoves(t *testing.T) {
	step := buildorder.Step{
		VillagerSplit: &buildorder.VillagerSplit{Wood: 3},
		Moves:         []buildorder.Move{{Amount: 2, From: "food", To: "wood"}},
	}
	img := Render(step, nil, StatusAction)

	if got := img.RGBAAt(movesEnd-moveChipWidth+2, moveChipY+2); got != moveChipColor {
		t.Fatalf("move chip pixel = %v, want %v", got, moveChipColor)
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
		Moves:         []buildorder.Move{{Amount: 2, From: "food", To: "wood"}},
	}
	img := Render(step, nil, StatusComplete)

	if got := img.RGBAAt(0, 0); got != completeGreen {
		t.Fatalf("border pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(kingBadgeX+kingBadgeSize/2, kingBadgeY); got != completeGreen {
		t.Fatalf("check ring pixel = %v, want %v", got, completeGreen)
	}
	if got := img.RGBAAt(moveStart+2, moveChipY+2); got != completeDark {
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
	if got := img.RGBAAt(moveStart+2, moveChipY+2); got != completeDark {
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
	orders, err := jsonfile.LoadDir("../../../resources")
	if err != nil {
		t.Fatal(err)
	}

	resourceIcons := map[string]bool{"Wood": true, "Gold": true}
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
