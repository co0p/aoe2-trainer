// Package usecases bundles the main functionality for each CLI command.
//
// Use cases are application services that orchestrate domain logic and adapters
// to handle user requests. They do not contain business rules; those belong in
// the domain layer.
package usecases

import (
	"context"
	"io"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// Run executes a build order training session from XS telemetry.
//
// It waits for telemetry to appear in the file, selects a build order,
// and executes the training session with the overlay.
//
// TODO: implement after refactoring cmd/aoe2-trainer
func Run(ctx context.Context, telemetryPath string, orders []*buildorder.BuildOrder, in io.Reader, out io.Writer, errOut io.Writer) error {
	panic("not yet implemented")
}

// InstallMod installs the telemetry script and optionally prepares a map.
//
// If mapName is empty, only the mod is set up and the default Arabia map is created.
// If mapName is provided, a custom version of that map is added to the mod.
//
// TODO: implement after refactoring cmd/aoe2-trainer
func InstallMod(gameDataPath, userDataPath, mapName string) error {
	panic("not yet implemented")
}

// DumpSnapshot prints the latest game state from a telemetry file.
//
// It reads the file and writes formatted output to the writer.
//
// TODO: implement after refactoring cmd/aoe2-trainer
func DumpSnapshot(telemetryPath string, out io.Writer) error {
	panic("not yet implemented")
}
