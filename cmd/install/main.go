// Command install copies the telemetry script into Age of Empires II and
// creates the Trainer Telemetry local mod.
package main

import (
	"fmt"
	"os"

	"github.com/co0p/aoe2-trainer/internal/adapters/gamepath"
	"github.com/co0p/aoe2-trainer/internal/application/install"
	"github.com/co0p/aoe2-trainer/resources"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "aoe2-trainer install:", err)
		os.Exit(1)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home folder: %w", err)
	}

	paths, err := gamepath.Find(home)
	if err != nil {
		return err
	}
	fmt.Printf("game install: %s\n", paths.GameData)
	fmt.Printf("profile:      %s\n", paths.UserData)

	script, err := resources.Files.ReadFile(resources.TelemetryScript)
	if err != nil {
		return fmt.Errorf("read the telemetry script: %w", err)
	}
	if err := install.Install(paths.GameData, paths.UserData, script); err != nil {
		return err
	}

	fmt.Println("installed Trainer Telemetry")
	fmt.Println("next: in the game, open Mods → My Mods, enable Trainer Telemetry, and restart the game")
	return nil
}
