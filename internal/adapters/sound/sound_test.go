package sound

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/co0p/aoe2-trainer/resources"
)

func TestPlayRunsAfplayOnTheSoundFile(t *testing.T) {
	files := fstest.MapFS{
		"sounds/step-complete.wav":        {Data: []byte("RIFF-step")},
		"sounds/build-order-complete.wav": {Data: []byte("RIFF-done")},
	}
	player, err := NewPlayer(files)
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()

	var gotName string
	var gotArgs []string
	player.run = func(name string, args ...string) error {
		gotName, gotArgs = name, args
		return nil
	}

	if err := player.Play(Step); err != nil {
		t.Fatal(err)
	}
	if gotName != "afplay" {
		t.Fatalf("command = %q, want afplay", gotName)
	}
	if len(gotArgs) != 1 || filepath.Base(gotArgs[0]) != "step-complete.wav" {
		t.Fatalf("args = %q, want the step sound file", gotArgs)
	}
	data, err := os.ReadFile(gotArgs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, []byte("RIFF-step")) {
		t.Fatalf("file content = %q, want the embedded step sound", data)
	}
}

func TestEmbeddedSoundsAreWAV(t *testing.T) {
	for _, name := range []Name{Step, BuildOrder} {
		data, err := resources.Files.ReadFile("sounds/" + string(name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.HasPrefix(data, []byte("RIFF")) {
			t.Errorf("%s is not a WAV file", name)
		}
	}
}
