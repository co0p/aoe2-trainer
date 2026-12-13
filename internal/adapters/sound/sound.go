// Package sound plays the cues that mark step progress.
package sound

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// Name is the file name of a cue in the embedded sounds folder.
type Name string

// The cues the trainer plays.
const (
	// Step plays when a step is accomplished.
	Step Name = "step-complete.wav"
	// BuildOrder plays when the whole build order is accomplished.
	BuildOrder Name = "build-order-complete.wav"
)

// Player plays cues from files it writes to a temporary folder.
type Player struct {
	dir string
	run func(name string, args ...string) error
}

// NewPlayer copies the cues from files/sounds into a temporary folder and
// returns a player that plays them with afplay.
func NewPlayer(files fs.FS) (*Player, error) {
	dir, err := os.MkdirTemp("", "aoe2-trainer-sounds")
	if err != nil {
		return nil, fmt.Errorf("sound: create folder: %w", err)
	}

	for _, name := range []Name{Step, BuildOrder} {
		data, err := fs.ReadFile(files, "sounds/"+string(name))
		if err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("sound: read %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, string(name)), data, 0o600); err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("sound: write %s: %w", name, err)
		}
	}

	return &Player{dir: dir, run: startCommand}, nil
}

// Play starts the cue without waiting for it to finish.
func (p *Player) Play(name Name) error {
	return p.run("afplay", filepath.Join(p.dir, string(name)))
}

// Close removes the temporary folder.
func (p *Player) Close() error {
	return os.RemoveAll(p.dir)
}

func startCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("sound: play: %w", err)
	}
	go cmd.Wait()
	return nil
}
