package overlay

import "testing"

func TestHintFrameScaled(t *testing.T) {
	got := HintFrame(GameWindow{X: 100, Y: 50, Width: 1512, Height: 981}, 1000)
	want := Frame{X: 105.5, Y: 823, Width: 1496, Height: 49}
	if got != want {
		t.Errorf("HintFrame = %+v, want %+v", got, want)
	}
}

func TestHintFrameUnscaled(t *testing.T) {
	got := HintFrame(GameWindow{Width: 3024, Height: 1962}, 1962)
	want := Frame{X: 11, Y: 1708, Width: 2992, Height: 98}
	if got != want {
		t.Errorf("HintFrame = %+v, want %+v", got, want)
	}
}
