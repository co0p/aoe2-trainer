// Package hint renders the build order hint strip.
package hint

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed king-east-asian.png
var kingAsset []byte

var kingImage image.Image

// The overlay is measured in the reference capture. The distribution panel
// matches the blue rectangle below the resource bar in testdata/chatmessage.png.
// The action panel sits at the far right, at the red square.
const (
	Width  = 2992
	Height = 98
)

const (
	distributionWidth  = 1301
	distributionHeight = 60

	actionWidth  = 900
	actionHeight = 60
	actionX      = Width - actionWidth
	actionY      = 24

	stepIconSize = 48
	stepIconX    = actionX + 10
	moveStart    = stepIconX + stepIconSize + 10

	moveChipWidth  = 220
	moveChipHeight = 48
	moveChipGap    = 8
	moveChipY      = actionY + (actionHeight-moveChipHeight)/2

	kingBadgeSize = 48
	kingBadgeX    = Width - kingBadgeSize - 10
	kingBadgeY    = actionY + (actionHeight-kingBadgeSize)/2
	movesEnd      = kingBadgeX - 10
)

var (
	background    = color.RGBA{0, 0, 0, 200}
	border        = color.RGBA{40, 80, 200, 255}
	moveChipColor = color.RGBA{35, 35, 35, 255}
	textColor     = color.RGBA{240, 240, 240, 255}
	positive      = color.RGBA{80, 220, 120, 255}
	negative      = color.RGBA{230, 90, 90, 255}
	kingGreen     = color.RGBA{90, 210, 130, 255}
	kingGold      = color.RGBA{255, 200, 80, 255}
	kingInk       = color.RGBA{20, 20, 20, 255}

	completeGreen = color.RGBA{64, 190, 110, 255}
	completeDark  = color.RGBA{28, 92, 52, 255}
	completeLine  = color.RGBA{90, 210, 130, 255}
	completeText  = color.RGBA{245, 250, 245, 255}
)

// Status describes what the hint strip is communicating.
type Status int

const (
	// StatusIdle shows the step with the king in its in-time style.
	StatusIdle Status = iota
	// StatusAction shows the king in its action-needed style.
	StatusAction
	// StatusComplete shows the completion banner and the king in its done style.
	StatusComplete
)

type resourceCell struct {
	name        string
	letter      string
	center      int
	icon        color.RGBA
	label       color.RGBA
	letterColor color.RGBA
}

// resourceCells are laid out in strip-local coordinates: the reference centres
// from ADR 0004 minus the strip's left edge at x 11.
var resourceCells = [4]resourceCell{
	{
		name:        "wood",
		letter:      "W",
		center:      57,
		icon:        color.RGBA{107, 66, 38, 255},
		label:       color.RGBA{210, 166, 121, 255},
		letterColor: color.RGBA{255, 255, 255, 255},
	},
	{
		name:        "food",
		letter:      "F",
		center:      214,
		icon:        color.RGBA{139, 46, 46, 255},
		label:       color.RGBA{255, 123, 107, 255},
		letterColor: color.RGBA{255, 255, 255, 255},
	},
	{
		name:        "gold",
		letter:      "G",
		center:      371,
		icon:        color.RGBA{166, 124, 0, 255},
		label:       color.RGBA{255, 217, 102, 255},
		letterColor: color.RGBA{0, 0, 0, 255},
	},
	{
		name:        "stone",
		letter:      "S",
		center:      528,
		icon:        color.RGBA{93, 109, 126, 255},
		label:       color.RGBA{201, 214, 223, 255},
		letterColor: color.RGBA{255, 255, 255, 255},
	},
}

var (
	faceLarge font.Face
	faceSmall font.Face
	faceBold  font.Face
)

func init() {
	parsed, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic("hint: parse font: " + err.Error())
	}

	faceLarge, err = opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    28,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("hint: create large face: " + err.Error())
	}

	faceSmall, err = opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    14,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("hint: create small face: " + err.Error())
	}

	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		panic("hint: parse bold font: " + err.Error())
	}
	faceBold, err = opentype.NewFace(bold, &opentype.FaceOptions{
		Size:    20,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("hint: create bold face: " + err.Error())
	}

	kingImage, err = png.Decode(bytes.NewReader(kingAsset))
	if err != nil {
		panic("hint: decode king icon: " + err.Error())
	}
}

// Render draws the hint overlay for step. previous is used to show how the
// distribution changed and may be nil. status selects the action or completion
// styling.
func Render(step buildorder.Step, previous *buildorder.Step, status Status) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, Width, Height))

	borderColor := border
	if status == StatusComplete {
		borderColor = completeGreen
	}

	if step.VillagerSplit != nil {
		drawPanel(dst, 0, 0, distributionWidth, distributionHeight, borderColor)
		drawDistribution(dst, *step.VillagerSplit, previous)
	}

	icon, hasIcon := stepIconImage(step.Icon)
	hasIcon = hasIcon && status != StatusComplete

	panelStart := movesEnd
	if status == StatusComplete {
		panelStart = actionX
	} else if hasIcon {
		panelStart = actionX
	} else if len(step.Moves) > 0 {
		layout := layoutMoves(step.Moves, moveStart, movesEnd)
		if layout.show > 0 || layout.overflow > 0 {
			panelStart = layout.x - 10
		}
	}
	if panelStart < actionX {
		panelStart = actionX
	}

	drawPanel(dst, panelStart, actionY, Width-panelStart, actionHeight, borderColor)
	if hasIcon {
		drawStepIcon(dst, icon, stepIconX, actionY+(actionHeight-stepIconSize)/2, stepIconSize)
	}
	if status == StatusComplete {
		drawCompleteBanner(dst, moveStart, movesEnd)
	} else if len(step.Moves) > 0 {
		drawMoves(dst, step.Moves, moveStart, movesEnd)
	}
	drawKingBadge(dst, kingBadgeX, kingBadgeY, kingBadgeSize, status)

	return dst
}

// PNG renders step and encodes it as a PNG.
func PNG(step buildorder.Step, previous *buildorder.Step, status Status) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, Render(step, previous, status)); err != nil {
		return nil, fmt.Errorf("encode hint: %w", err)
	}
	return buf.Bytes(), nil
}

func drawStepIcon(dst *image.RGBA, icon image.Image, x, y, size int) {
	xdraw.BiLinear.Scale(dst, image.Rect(x, y, x+size, y+size), icon, icon.Bounds(), xdraw.Over, nil)
}

func drawPanel(dst *image.RGBA, x, y, width, height int, c color.Color) {
	r := image.Rect(x, y, x+width, y+height)
	fillRect(dst, r, background)
	strokeRect(dst, r, c, 1)
}

// kingCrop is the head-and-shoulders region of the source portrait.
var kingCrop = image.Rect(48, 8, 212, 172)

func drawKingBadge(dst *image.RGBA, x, y, size int, status Status) {
	radius := float64(size) / 2
	center := radius

	// Scaled portrait inside a circular mask.
	badge := image.NewRGBA(image.Rect(0, 0, size, size))
	xdraw.BiLinear.Scale(badge, badge.Bounds(), kingImage, kingCrop, xdraw.Src, nil)

	mask := image.NewAlpha(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			dx := float64(px) + 0.5 - center
			dy := float64(py) + 0.5 - center
			if math.Hypot(dx, dy) <= radius {
				mask.SetAlpha(px, py, color.Alpha{A: 255})
			}
		}
	}
	draw.DrawMask(dst, image.Rect(x, y, x+size, y+size), badge, image.Point{}, mask, image.Point{}, draw.Over)

	ring := kingGreen
	switch status {
	case StatusAction:
		ring = kingGold
	case StatusComplete:
		ring = completeGreen
	}

	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			dx := float64(px) + 0.5 - center
			dy := float64(py) + 0.5 - center
			d := math.Hypot(dx, dy)
			if d >= radius-3 && d <= radius {
				dst.SetRGBA(x+px, y+py, ring)
			}
		}
	}

	badgeX := x + size - 2
	badgeY := y + 2
	switch status {
	case StatusAction:
		drawDisc(dst, badgeX, badgeY, 7, kingGold)
		drawCenteredText(dst, badgeX, badgeY+5, faceSmall, kingInk, "!")
	case StatusComplete:
		drawDisc(dst, badgeX, badgeY, 7, completeGreen)
		drawCheckmark(dst, badgeX-6, badgeY-6, 12, completeText)
	}
}

func drawDisc(dst *image.RGBA, cx, cy, radius int, c color.Color) {
	for py := cy - radius; py <= cy+radius; py++ {
		for px := cx - radius; px <= cx+radius; px++ {
			dx := float64(px - cx)
			dy := float64(py - cy)
			if math.Hypot(dx, dy) <= float64(radius) {
				dst.Set(px, py, c)
			}
		}
	}
}

func drawCheckmark(dst *image.RGBA, x, y, size int, c color.Color) {
	a := image.Pt(x+size*11/40, y+size*21/40)
	b := image.Pt(x+size*17/40, y+size*27/40)
	z := image.Pt(x+size*29/40, y+size*13/40)
	thickness := float64(size) * 0.1
	for py := y; py < y+size; py++ {
		for px := x; px < x+size; px++ {
			cx := float64(px) + 0.5
			cy := float64(py) + 0.5
			if distanceToSegment(cx, cy, a, b) <= thickness/2 ||
				distanceToSegment(cx, cy, b, z) <= thickness/2 {
				dst.Set(px, py, c)
			}
		}
	}
}

func distanceToSegment(px, py float64, a, b image.Point) float64 {
	ax, ay := float64(a.X), float64(a.Y)
	bx, by := float64(b.X), float64(b.Y)
	dx, dy := bx-ax, by-ay
	if dx == 0 && dy == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

func drawCompleteBanner(dst *image.RGBA, start, end int) {
	r := image.Rect(start, moveChipY, end, moveChipY+moveChipHeight)
	fillRect(dst, r, completeDark)
	strokeRect(dst, r, completeLine, 2)

	text := "Build order complete"
	x := start + (end-start-textWidth(faceBold, text))/2
	drawText(dst, x, moveChipY+moveChipHeight/2+7, faceBold, completeText, text)
}

func strokeRect(dst *image.RGBA, r image.Rectangle, c color.Color, width int) {
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+width), c)
	fillRect(dst, image.Rect(r.Min.X, r.Max.Y-width, r.Max.X, r.Max.Y), c)
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y+width, r.Min.X+width, r.Max.Y-width), c)
	fillRect(dst, image.Rect(r.Max.X-width, r.Min.Y+width, r.Max.X, r.Max.Y-width), c)
}

func drawDistribution(dst *image.RGBA, split buildorder.VillagerSplit, previous *buildorder.Step) {
	counts := [4]int{split.Wood, split.Food, split.Gold, split.Stone}

	var previousCounts [4]int
	hasPrevious := previous != nil && previous.VillagerSplit != nil
	if hasPrevious {
		previousCounts = [4]int{
			previous.VillagerSplit.Wood,
			previous.VillagerSplit.Food,
			previous.VillagerSplit.Gold,
			previous.VillagerSplit.Stone,
		}
	}

	const iconSize = 24
	for i, cell := range resourceCells {
		iconX := cell.center - iconSize/2
		iconY := 14
		fillRect(dst, image.Rect(iconX, iconY, iconX+iconSize, iconY+iconSize), cell.icon)
		drawCenteredText(dst, cell.center, iconY+19, faceSmall, cell.letterColor, cell.letter)

		countText := fmt.Sprintf("%d", counts[i])
		countX := cell.center + 18
		drawText(dst, countX, 40, faceLarge, textColor, countText)

		if !hasPrevious {
			continue
		}
		delta := counts[i] - previousCounts[i]
		if delta == 0 {
			continue
		}
		deltaColor := positive
		if delta < 0 {
			deltaColor = negative
		}
		drawText(dst, countX+textWidth(faceLarge, countText)+4, 40, faceSmall, deltaColor, fmt.Sprintf("%+d", delta))
	}
}

type moveLayout struct {
	x        int
	show     int
	overflow int
}

func layoutMoves(moves []buildorder.Move, start, end int) moveLayout {
	available := end - start
	fits := (available + moveChipGap) / (moveChipWidth + moveChipGap)
	if fits < 1 {
		return moveLayout{}
	}

	show := len(moves)
	overflow := 0
	if show > fits {
		show = fits - 1
		overflow = len(moves) - show
	}

	count := show
	if overflow > 0 {
		count++
	}
	x := end - count*moveChipWidth - (count-1)*moveChipGap
	return moveLayout{x: x, show: show, overflow: overflow}
}

func drawMoves(dst *image.RGBA, moves []buildorder.Move, start, end int) {
	layout := layoutMoves(moves, start, end)
	x := layout.x
	for i := 0; i < layout.show; i++ {
		drawMoveChip(dst, x, moveChipY, moves[i])
		x += moveChipWidth + moveChipGap
	}
	if layout.overflow > 0 {
		drawOverflowChip(dst, x, moveChipY, layout.overflow)
	}
}

func drawMoveChip(dst *image.RGBA, x, y int, move buildorder.Move) {
	fillRect(dst, image.Rect(x, y, x+moveChipWidth, y+moveChipHeight), moveChipColor)

	baseline := y + moveChipHeight/2 + 10
	cursor := x + 10

	amount := fmt.Sprintf("%d", move.Amount)
	if move.From == "" {
		amount = fmt.Sprintf("+%d", move.Amount)
	}
	drawText(dst, cursor, baseline, faceLarge, textColor, amount)
	cursor += textWidth(faceLarge, amount) + 6

	if move.From != "" {
		letter, label := resourceLabel(move.From)
		drawText(dst, cursor, baseline, faceLarge, label, letter)
		cursor += textWidth(faceLarge, letter) + 6
	}

	drawText(dst, cursor, baseline, faceLarge, textColor, "->")
	cursor += textWidth(faceLarge, "->") + 6

	letter, label := resourceLabel(move.To)
	drawText(dst, cursor, baseline, faceLarge, label, letter)
}

func drawOverflowChip(dst *image.RGBA, x, y, overflow int) {
	fillRect(dst, image.Rect(x, y, x+moveChipWidth, y+moveChipHeight), moveChipColor)
	drawText(dst, x+10, y+moveChipHeight/2+10, faceLarge, textColor, fmt.Sprintf("+%d more", overflow))
}

func resourceLabel(name string) (string, color.RGBA) {
	for _, cell := range resourceCells {
		if strings.EqualFold(name, cell.name) {
			return cell.letter, cell.label
		}
	}
	if name == "" {
		return "?", textColor
	}
	return strings.ToUpper(name[:1]), textColor
}

func fillRect(dst *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(dst, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func drawText(dst *image.RGBA, x, baseline int, face font.Face, c color.Color, text string) {
	drawer := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, baseline),
	}
	drawer.DrawString(text)
}

func drawCenteredText(dst *image.RGBA, center, baseline int, face font.Face, c color.Color, text string) {
	drawText(dst, center-textWidth(face, text)/2, baseline, face, c, text)
}

func textWidth(face font.Face, text string) int {
	return font.MeasureString(face, text).Ceil()
}
