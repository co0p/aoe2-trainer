// Package hint renders the build order hint strip.
package hint

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// The overlay is measured against the game's HUD at the reference size. The
// distribution panel sits below the resource bar, and the action panel sits at
// the far right of the strip.
const (
	Width  = 2992
	Height = 98
)

const (
	distributionWidth  = 1301
	distributionHeight = 60

	actionWidth  = 900
	actionHeight = 88
	actionX      = Width - actionWidth
	actionY      = 5

	stepIconSize = 48
	stepIconX    = actionX + 10
	textStart    = stepIconX + stepIconSize + 10
	textEnd      = Width - 10

	signalIconSize = 28
	signalIconGap  = 6
	maxSignalIcons = 4

	bannerHeight   = 48
	bannerY        = actionY + (actionHeight-bannerHeight)/2
	textLineHeight = 22
	textAscent     = 17
	maxTextLines   = 4
)

var (
	background = color.RGBA{0, 0, 0, 200}
	border     = color.RGBA{40, 80, 200, 255}
	textColor  = color.RGBA{240, 240, 240, 255}
	positive   = color.RGBA{80, 220, 120, 255}
	negative   = color.RGBA{230, 90, 90, 255}

	completeGreen = color.RGBA{64, 190, 110, 255}
	completeDark  = color.RGBA{28, 92, 52, 255}
	completeLine  = color.RGBA{90, 210, 130, 255}
	completeText  = color.RGBA{245, 250, 245, 255}
)

// Status describes what the hint strip is communicating.
type Status int

const (
	// StatusIdle shows the step in its normal style.
	StatusIdle Status = iota
	// StatusAction shows the step in its action-needed style.
	StatusAction
	// StatusComplete shows the completion banner.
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
	faceText  font.Face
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

	faceText, err = opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    18,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("hint: create text face: " + err.Error())
	}
}

// Render draws the hint overlay for step. previous is used to show how the
// distribution changed and may be nil. live is the current villager split and
// may be nil. status selects the action or completion styling.
func Render(step buildorder.Step, previous *buildorder.Step, live *gamestate.Villagers, status Status) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, Width, Height))

	borderColor := border
	if status == StatusComplete {
		borderColor = completeGreen
	}

	if step.VillagerSplit != nil {
		drawPanel(dst, 0, 0, distributionWidth, distributionHeight, borderColor)
		drawDistribution(dst, *step.VillagerSplit, previous, live)
	}

	icon, hasIcon := stepIconImage(step.Icon)
	hasIcon = hasIcon && status != StatusComplete

	panelStart := textEnd
	if status == StatusComplete || hasIcon || step.Text != "" {
		panelStart = actionX
	}

	drawPanel(dst, panelStart, actionY, Width-panelStart, actionHeight, borderColor)
	if hasIcon {
		drawStepIcon(dst, icon, stepIconX, actionY+(actionHeight-stepIconSize)/2, stepIconSize)
	}
	textX := textStart
	if status != StatusComplete {
		textX = drawSignalIcons(dst, step, textStart)
	}
	if status == StatusComplete {
		drawCompleteBanner(dst, textStart, textEnd)
	} else if step.Text != "" {
		drawStepText(dst, step.Text, textX, textEnd)
	}

	return dst
}

// PNG renders step and encodes it as a PNG.
func PNG(step buildorder.Step, previous *buildorder.Step, live *gamestate.Villagers, status Status) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, Render(step, previous, live, status)); err != nil {
		return nil, fmt.Errorf("encode hint: %w", err)
	}
	return buf.Bytes(), nil
}

// drawSignalIcons draws the icons of the step's signals from x and returns the
// x where the step text starts. A signal that repeats the step icon or has no
// icon is skipped.
func drawSignalIcons(dst *image.RGBA, step buildorder.Step, x int) int {
	y := actionY + (actionHeight-signalIconSize)/2
	drawn := 0
	for _, sig := range step.Signals {
		if drawn == maxSignalIcons {
			break
		}
		if sig.Name == step.Icon {
			continue
		}
		icon, ok := stepIconImage(sig.Name)
		if !ok {
			continue
		}
		drawStepIcon(dst, icon, x+drawn*(signalIconSize+signalIconGap), y, signalIconSize)
		drawn++
	}
	if drawn == 0 {
		return x
	}
	return x + drawn*(signalIconSize+signalIconGap)
}

func drawStepIcon(dst *image.RGBA, icon image.Image, x, y, size int) {
	xdraw.BiLinear.Scale(dst, image.Rect(x, y, x+size, y+size), icon, icon.Bounds(), xdraw.Over, nil)
}

func drawPanel(dst *image.RGBA, x, y, width, height int, c color.Color) {
	r := image.Rect(x, y, x+width, y+height)
	fillRect(dst, r, background)
	strokeRect(dst, r, c, 1)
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
	r := image.Rect(start, bannerY, end, bannerY+bannerHeight)
	fillRect(dst, r, completeDark)
	strokeRect(dst, r, completeLine, 2)

	text := "Build order complete"
	x := start + (end-start-textWidth(faceBold, text))/2
	drawText(dst, x, bannerY+bannerHeight/2+7, faceBold, completeText, text)
}

// drawStepText wraps text to the space between start and end and draws it
// vertically centred in the action strip.
func drawStepText(dst *image.RGBA, text string, start, end int) {
	lines := wrapText(faceText, text, end-start, maxTextLines)
	top := actionY + (actionHeight-len(lines)*textLineHeight)/2
	for i, line := range lines {
		drawText(dst, start, top+textAscent+i*textLineHeight, faceText, textColor, line)
	}
}

// wrapText splits text into at most maxLines lines no wider than width. When
// the text does not fit, the last line ends with an ellipsis.
func wrapText(face font.Face, text string, width, maxLines int) []string {
	words := strings.Fields(text)
	var lines []string
	line := ""
	for _, word := range words {
		candidate := word
		if line != "" {
			candidate = line + " " + word
		}
		if textWidth(face, candidate) <= width {
			line = candidate
			continue
		}

		lines = append(lines, line)
		if len(lines) == maxLines {
			lines[maxLines-1] = ellipsize(face, lines[maxLines-1], width)
			return lines
		}
		line = word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func ellipsize(face font.Face, text string, width int) string {
	runes := []rune(text)
	for len(runes) > 0 && textWidth(face, string(runes)+"…") > width {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimRight(string(runes), " ") + "…"
}

func strokeRect(dst *image.RGBA, r image.Rectangle, c color.Color, width int) {
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+width), c)
	fillRect(dst, image.Rect(r.Min.X, r.Max.Y-width, r.Max.X, r.Max.Y), c)
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y+width, r.Min.X+width, r.Max.Y-width), c)
	fillRect(dst, image.Rect(r.Max.X-width, r.Min.Y+width, r.Max.X, r.Max.Y-width), c)
}

// missingVillagers returns how many more villagers each resource needs to reach
// the split, in wood, food, gold, stone order. Surplus villagers count as zero.
func missingVillagers(split buildorder.VillagerSplit, live gamestate.Villagers) [4]int {
	wanted := [4]int{split.Wood, split.Food, split.Gold, split.Stone}
	have := [4]int{live.Wood, live.Food, live.Gold, live.Stone}
	var missing [4]int
	for i := range wanted {
		if delta := wanted[i] - have[i]; delta > 0 {
			missing[i] = delta
		}
	}
	return missing
}

func drawDistribution(dst *image.RGBA, split buildorder.VillagerSplit, previous *buildorder.Step, live *gamestate.Villagers) {
	counts := [4]int{split.Wood, split.Food, split.Gold, split.Stone}

	var missing [4]int
	if live != nil {
		missing = missingVillagers(split, *live)
	}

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
		endX := countX + textWidth(faceLarge, countText) + 4

		if missing[i] > 0 {
			missingText := fmt.Sprintf("+%d", missing[i])
			drawText(dst, endX, 40, faceSmall, positive, missingText)
			endX += textWidth(faceSmall, missingText) + 4
		}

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
		drawText(dst, endX, 40, faceSmall, deltaColor, fmt.Sprintf("%+d", delta))
	}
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
