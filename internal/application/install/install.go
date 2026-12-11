// Package install is the use case for installing the telemetry mod into the game.
// It copies the telemetry script into the profile and creates the local mod
// that loads it on a practice map (e.g., Arabia, Black Forest, etc.).
package install

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/co0p/aoe2-trainer/resources"
)

const (
	scriptName = "xsdata.xs"
	modName    = "Trainer Telemetry"
	mapName    = "Arabia (Trainer).rms"
	stockMap   = "Arabia.rms"

	modInfo = `{"Author":"aoe2-trainer","CacheStatus":0,"Description":"Standard maps with XS telemetry for the local build-order trainer.","Title":"Trainer Telemetry"}` + "\n"
)

// InstallMod is the use case that installs the telemetry mod.
// It reads the telemetry script from embedded resources and sets up the mod.
func InstallMod(gameDataPath, userDataPath, mapName string) error {
	script, err := resources.Files.ReadFile(resources.TelemetryScript)
	if err != nil {
		return fmt.Errorf("read embedded telemetry script: %w", err)
	}
	return Install(gameDataPath, userDataPath, script)
}

// Install copies script into the profile's XS folder, which the game loads
// scripts from, then creates the Trainer Telemetry local mod under userData.
// The practice map is a copy of the stock Arabia script with the telemetry
// script included, so no game file is shipped with the trainer. Any existing
// mod or map is removed first.
func Install(gameData, userData string, script []byte) error {
	stock, err := os.ReadFile(filepath.Join(gameData, "resources", "_common", "drs", "gamedata_x2", stockMap))
	if err != nil {
		return fmt.Errorf("read the stock %s from the game install: %w", stockMap, err)
	}

	if err := writeFile(filepath.Join(userData, "resources", "_common", "xs", scriptName), script); err != nil {
		return err
	}

	mod := filepath.Join(userData, "mods", "local", modName)
	// Remove the old mod and map to ensure a clean install.
	os.RemoveAll(mod)

	if err := writeFile(filepath.Join(mod, "info.json"), []byte(modInfo)); err != nil {
		return err
	}
	practiceMap := append([]byte("#includeXS "+scriptName+"\n\n"), stock...)
	return writeFile(filepath.Join(mod, "resources", "_common", "random-map-scripts", mapName), practiceMap)
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
