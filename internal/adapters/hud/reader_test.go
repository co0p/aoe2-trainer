package hud

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/ocr"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
)

func TestReadFixture(t *testing.T) {
	frame, err := os.ReadFile("../../../testdata/chatmessage.png")
	if err != nil {
		t.Fatal(err)
	}

	reader := NewReader(ocr.RecognizeImage)
	got, err := reader.Read(frame)
	if err != nil {
		t.Fatal(err)
	}

	want := gamestate.State{
		Resources: gamestate.Resources{Wood: 200, Food: 200, Gold: 100, Stone: 200},
		Villagers: gamestate.Villagers{Wood: 0, Food: 0, Gold: 0, Stone: 0, Total: 3, Idle: 3},
		Age:       "Dark Age",
	}
	if got != want {
		t.Fatalf("Read() = %+v, want %+v", got, want)
	}
}

func TestReadInvalidFrame(t *testing.T) {
	reader := NewReader(ocr.RecognizeImage)
	if _, err := reader.Read(nil); err == nil {
		t.Fatal("Read(nil) error = nil")
	}
}

func TestReadDigitsRetriesAtOtherScales(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	img.Set(1, 1, color.White)

	calls := 0
	reader := NewReader(func([]byte) (string, error) {
		calls++
		if calls == 1 {
			return "", nil
		}
		return "134", nil
	})

	got, err := reader.readDigits(img, rect{0, 0, 3, 3}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if got.digits != "134" {
		t.Fatalf("digits = %q, want 134", got.digits)
	}
	if calls < 2 {
		t.Fatalf("recognizer calls = %d, want a retry", calls)
	}
}

func TestReadCountRetriesAtOtherScales(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	img.Set(1, 1, color.White)
	prefix := prefix{image: image.NewGray(image.Rect(0, 0, 1, 1)), digits: "134"}

	calls := 0
	reader := NewReader(func([]byte) (string, error) {
		calls++
		if calls == 1 {
			return "", nil
		}
		return "1347", nil
	})

	got, err := reader.readCount(img, rect{0, 0, 3, 3}, prefix, 3)
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("count = %d, want 7", got)
	}
	if calls < 2 {
		t.Fatalf("recognizer calls = %d, want a retry", calls)
	}
}
