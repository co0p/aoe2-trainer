// Package hud reads the Age of Empires II HUD from captured frames.
package hud

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	xdraw "golang.org/x/image/draw"
)

// Recognizer returns the text found in an encoded image.
type Recognizer func([]byte) (string, error)

// Reader reads the game state from a captured frame.
type Reader struct {
	recognize Recognizer
}

// NewReader returns a reader that uses recognize for OCR.
func NewReader(recognize Recognizer) *Reader {
	return &Reader{recognize: recognize}
}

// Read returns the game state found in an encoded frame.
func (r *Reader) Read(frame []byte) (gamestate.State, error) {
	if r.recognize == nil {
		return gamestate.State{}, fmt.Errorf("hud: nil recognizer")
	}

	img, err := png.Decode(bytes.NewReader(frame))
	if err != nil {
		return gamestate.State{}, fmt.Errorf("hud: decode frame: %w", err)
	}

	layout := referenceLayout.scale(img.Bounds())

	var state gamestate.State

	amounts := []hudField{
		{"wood", layout.amounts[0], &state.Resources.Wood},
		{"food", layout.amounts[1], &state.Resources.Food},
		{"gold", layout.amounts[2], &state.Resources.Gold},
		{"stone", layout.amounts[3], &state.Resources.Stone},
	}

	prefixes := make([]prefix, 0, len(amounts))
	for _, amount := range amounts {
		value, prefix, err := r.readNumber(img, amount.box, 4)
		if err != nil {
			return gamestate.State{}, fmt.Errorf("hud: %s amount: %w", amount.name, err)
		}
		*amount.dst = value
		prefixes = append(prefixes, prefix)
	}

	best := prefixes[0]
	for _, candidate := range prefixes[1:] {
		if len(candidate.digits) > len(best.digits) {
			best = candidate
		}
	}

	if len(best.digits) < 2 {
		population, err := r.readDigits(img, layout.population, 6)
		if err != nil {
			return gamestate.State{}, fmt.Errorf("hud: population prefix: %w", err)
		}
		if len(population.digits) > len(best.digits) {
			best = population
		}
	}

	counts := []hudField{
		{"wood villagers", layout.counts[0], &state.Villagers.Wood},
		{"food villagers", layout.counts[1], &state.Villagers.Food},
		{"gold villagers", layout.counts[2], &state.Villagers.Gold},
		{"stone villagers", layout.counts[3], &state.Villagers.Stone},
		{"total villagers", layout.total, &state.Villagers.Total},
		{"idle villagers", layout.idle, &state.Villagers.Idle},
	}
	for _, count := range counts {
		value, err := r.readCount(img, count.box, best, layout.gap)
		if err != nil {
			return gamestate.State{}, fmt.Errorf("hud: %s: %w", count.name, err)
		}
		*count.dst = value
	}

	state.Age, err = r.readAge(img, layout.age)
	if err != nil {
		return gamestate.State{}, fmt.Errorf("hud: age: %w", err)
	}

	return state, nil
}

const (
	// referenceWidth and referenceHeight are the dimensions the HUD layout was
	// measured against.
	referenceWidth  = 3024
	referenceHeight = 1962

	// whiteThreshold keeps only pixels whose red, green, and blue channels are
	// all above it. This drops the coloured HUD icons while keeping the white
	// numbers and labels.
	whiteThreshold = 100
)

type rect struct {
	x0, y0, x1, y1 int
}

func (r rect) width() int {
	return r.x1 - r.x0
}

func (r rect) height() int {
	return r.y1 - r.y0
}

type layout struct {
	amounts    [4]rect
	counts     [4]rect
	total      rect
	idle       rect
	population rect
	age        rect
	gap        int
}

type hudField struct {
	name string
	box  rect
	dst  *int
}

var referenceLayout = layout{
	amounts: [4]rect{
		{65, 100, 145, 122},
		{235, 100, 315, 122},
		{390, 100, 470, 122},
		{548, 100, 628, 122},
	},
	counts: [4]rect{
		{40, 122, 100, 143},
		{198, 122, 258, 143},
		{355, 122, 415, 143},
		{515, 122, 575, 143},
	},
	total:      rect{685, 122, 715, 142},
	idle:       rect{858, 112, 890, 131},
	population: rect{700, 98, 830, 123},
	age:        rect{1040, 95, 1260, 128},
	gap:        3,
}

func (l layout) scale(bounds image.Rectangle) layout {
	sx := float64(bounds.Dx()) / referenceWidth
	sy := float64(bounds.Dy()) / referenceHeight

	scaleRect := func(r rect) rect {
		x0 := bounds.Min.X + int(math.Round(float64(r.x0)*sx))
		y0 := bounds.Min.Y + int(math.Round(float64(r.y0)*sy))
		x1 := bounds.Min.X + int(math.Round(float64(r.x1)*sx))
		y1 := bounds.Min.Y + int(math.Round(float64(r.y1)*sy))

		x0 = clamp(x0, bounds.Min.X, bounds.Max.X)
		y0 = clamp(y0, bounds.Min.Y, bounds.Max.Y)
		x1 = clamp(x1, bounds.Min.X, bounds.Max.X)
		y1 = clamp(y1, bounds.Min.Y, bounds.Max.Y)

		if x1 <= x0 {
			x1 = min(x0+1, bounds.Max.X)
		}
		if y1 <= y0 {
			y1 = min(y0+1, bounds.Max.Y)
		}
		return rect{x0, y0, x1, y1}
	}

	return layout{
		amounts: [4]rect{
			scaleRect(l.amounts[0]),
			scaleRect(l.amounts[1]),
			scaleRect(l.amounts[2]),
			scaleRect(l.amounts[3]),
		},
		counts: [4]rect{
			scaleRect(l.counts[0]),
			scaleRect(l.counts[1]),
			scaleRect(l.counts[2]),
			scaleRect(l.counts[3]),
		},
		total:      scaleRect(l.total),
		idle:       scaleRect(l.idle),
		population: scaleRect(l.population),
		age:        scaleRect(l.age),
		gap:        max(2, int(math.Round(float64(l.gap)*sx))),
	}
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

type prefix struct {
	image  *image.Gray
	digits string
}

func (r *Reader) readNumber(img image.Image, box rect, upscaleFactor int) (int, prefix, error) {
	p, err := r.readDigits(img, box, upscaleFactor)
	if err != nil {
		return 0, prefix{}, err
	}

	value, err := strconv.Atoi(p.digits)
	if err != nil {
		return 0, prefix{}, fmt.Errorf("parse %q: %w", p.digits, err)
	}
	return value, p, nil
}

func (r *Reader) readDigits(img image.Image, box rect, upscaleFactor int) (prefix, error) {
	glyph := tightAll(crop(img, box), whiteThreshold)
	digits, err := r.recognizeDigits(glyph, upscaleFactor)
	if err != nil {
		return prefix{}, err
	}
	return prefix{image: glyph, digits: digits}, nil
}

// recognizeDigits OCRs a glyph, retrying at other scales. The text recognizer
// occasionally returns nothing for a clean glyph at one particular scale.
func (r *Reader) recognizeDigits(glyph *image.Gray, preferred int) (string, error) {
	var lastErr error
	for _, factor := range digitFactors(preferred) {
		text, err := r.recognizeGray(upscale(glyph, factor))
		if err != nil {
			lastErr = err
			continue
		}
		if digits := onlyDigits(text); digits != "" {
			return digits, nil
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("no digits")
}

func digitFactors(preferred int) []int {
	factors := []int{preferred}
	for _, factor := range []int{2, 3, 4, 5, 6} {
		if factor != preferred {
			factors = append(factors, factor)
		}
	}
	return factors
}

func (r *Reader) readCount(img image.Image, box rect, prefix prefix, gap int) (int, error) {
	glyph := tightGlyph(crop(img, box), whiteThreshold)
	composed := compose(prefix.image, glyph, gap)

	var lastErr error
	for _, factor := range digitFactors(6) {
		text, err := r.recognizeGray(upscale(composed, factor))
		if err != nil {
			lastErr = err
			continue
		}

		digits := onlyDigits(text)
		if !strings.HasPrefix(digits, prefix.digits) {
			continue
		}
		value := strings.TrimPrefix(digits, prefix.digits)
		if value == "" {
			continue
		}

		count, err := strconv.Atoi(value)
		if err != nil || count < 0 || count > 200 {
			lastErr = fmt.Errorf("count %q out of range", value)
			continue
		}
		return count, nil
	}
	if lastErr != nil {
		return 0, lastErr
	}
	return 0, fmt.Errorf("prefix %q not found", prefix.digits)
}

func (r *Reader) readAge(img image.Image, box rect) (string, error) {
	glyph := tightAll(crop(img, box), whiteThreshold)

	var lastErr error
	for _, factor := range []int{2, 3, 4} {
		text, err := r.recognizeGray(upscale(glyph, factor))
		if err != nil {
			lastErr = err
			continue
		}

		age := strings.Join(strings.Fields(text), " ")
		if age != "" {
			return age, nil
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("no text")
}

func (r *Reader) recognizeGray(img *image.Gray) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("encode crop: %w", err)
	}
	return r.recognize(buf.Bytes())
}

func crop(img image.Image, box rect) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, box.width(), box.height()))
	draw.Draw(dst, dst.Bounds(), img, image.Pt(box.x0, box.y0), draw.Src)
	return dst
}

func tightAll(img *image.RGBA, threshold uint8) *image.Gray {
	bounds := img.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := -1, -1

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !isWhite(img.RGBAAt(x, y), threshold) {
				continue
			}
			minX = min(minX, x)
			minY = min(minY, y)
			maxX = max(maxX, x)
			maxY = max(maxY, y)
		}
	}

	if maxX < 0 {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}
	return grayMask(img, rect{minX, minY, maxX + 1, maxY + 1}, threshold)
}

func tightGlyph(img *image.RGBA, threshold uint8) *image.Gray {
	components := whiteComponents(img, threshold)
	if len(components) == 0 {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}

	maxHeight := 0
	for _, component := range components {
		maxHeight = max(maxHeight, component.height())
	}

	minHeight := int(math.Ceil(float64(maxHeight) * 0.7))

	var box rect
	found := false
	for _, component := range components {
		if component.height() < minHeight {
			continue
		}
		if !found {
			box = component
			found = true
			continue
		}
		box.x0 = min(box.x0, component.x0)
		box.y0 = min(box.y0, component.y0)
		box.x1 = max(box.x1, component.x1)
		box.y1 = max(box.y1, component.y1)
	}

	if !found {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}
	return grayMask(img, box, threshold)
}

func whiteComponents(img *image.RGBA, threshold uint8) []rect {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	seen := make([]bool, width*height)

	var components []rect
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			if seen[index] || !isWhite(img.RGBAAt(bounds.Min.X+x, bounds.Min.Y+y), threshold) {
				continue
			}

			seen[index] = true
			stack := []image.Point{{X: x, Y: y}}
			box := rect{x, y, x + 1, y + 1}

			for len(stack) > 0 {
				point := stack[len(stack)-1]
				stack = stack[:len(stack)-1]

				box.x0 = min(box.x0, point.X)
				box.y0 = min(box.y0, point.Y)
				box.x1 = max(box.x1, point.X+1)
				box.y1 = max(box.y1, point.Y+1)

				neighbours := [4]image.Point{
					{X: point.X + 1, Y: point.Y},
					{X: point.X - 1, Y: point.Y},
					{X: point.X, Y: point.Y + 1},
					{X: point.X, Y: point.Y - 1},
				}
				for _, neighbour := range neighbours {
					if neighbour.X < 0 || neighbour.Y < 0 || neighbour.X >= width || neighbour.Y >= height {
						continue
					}
					next := neighbour.Y*width + neighbour.X
					if seen[next] || !isWhite(img.RGBAAt(bounds.Min.X+neighbour.X, bounds.Min.Y+neighbour.Y), threshold) {
						continue
					}
					seen[next] = true
					stack = append(stack, neighbour)
				}
			}

			components = append(components, box)
		}
	}
	return components
}

func isWhite(pixel color.RGBA, threshold uint8) bool {
	return pixel.R > threshold && pixel.G > threshold && pixel.B > threshold
}

func grayMask(img *image.RGBA, box rect, threshold uint8) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, box.width(), box.height()))
	for y := box.y0; y < box.y1; y++ {
		for x := box.x0; x < box.x1; x++ {
			pixel := img.RGBAAt(x, y)
			if !isWhite(pixel, threshold) {
				continue
			}
			gray := (299*uint32(pixel.R) + 587*uint32(pixel.G) + 114*uint32(pixel.B)) / 1000
			dst.SetGray(x-box.x0, y-box.y0, color.Gray{Y: uint8(gray)})
		}
	}
	return dst
}

func upscale(img *image.Gray, factor int) *image.Gray {
	if factor < 1 {
		factor = 1
	}

	bounds := img.Bounds()
	dst := image.NewGray(image.Rect(0, 0, bounds.Dx()*factor, bounds.Dy()*factor))
	xdraw.NearestNeighbor.Scale(dst, dst.Bounds(), img, bounds, draw.Src, nil)
	return dst
}

func compose(prefix, glyph *image.Gray, gap int) *image.Gray {
	height := max(prefix.Bounds().Dy(), glyph.Bounds().Dy())
	width := prefix.Bounds().Dx() + gap + glyph.Bounds().Dx()

	dst := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < prefix.Bounds().Dy(); y++ {
		for x := 0; x < prefix.Bounds().Dx(); x++ {
			dst.SetGray(x, height-prefix.Bounds().Dy()+y, prefix.GrayAt(x, y))
		}
	}
	for y := 0; y < glyph.Bounds().Dy(); y++ {
		for x := 0; x < glyph.Bounds().Dx(); x++ {
			dst.SetGray(prefix.Bounds().Dx()+gap+x, height-glyph.Bounds().Dy()+y, glyph.GrayAt(x, y))
		}
	}
	return dst
}

func onlyDigits(text string) string {
	var digits strings.Builder
	for _, r := range text {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	return digits.String()
}
