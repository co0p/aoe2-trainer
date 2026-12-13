// Command aoe2-trainer runs a build order training session from XS telemetry.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"sort"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/gamepath"
	"github.com/co0p/aoe2-trainer/internal/adapters/sound"
	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/adapters/telemetry"
	"github.com/co0p/aoe2-trainer/internal/adapters/xsdata"
	"github.com/co0p/aoe2-trainer/internal/application/install"
	"github.com/co0p/aoe2-trainer/internal/application/session"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
	"github.com/co0p/aoe2-trainer/internal/domain/gamestate"
	"github.com/co0p/aoe2-trainer/resources"
)

// Text constants for CLI output
const (
	// Logo displayed at the start of the session
	logo = `
    _    ___  _____ ____
   / \  / _ \| ____|___ \
  / _ \| | | |  _|   __) |
 / ___ \ |_| | |___ / __/
/_/   \_\___/|_____|_____|

 _____ ____      _    ___ _   _ _____ ____
|_   _|  _ \    / \  |_ _| \ | | ____|  _ \
  | | | |_) |  / _ \  | ||  \| |  _| | |_) |
  | | |  _ <  / ___ \ | || |\  | |___|  _ <
  |_| |_| \_\/_/   \_\___|_| \_|_____|_| \_\

  Age of Empires II · build order trainer

`

	// Main help text
	usageText = `usage: aoe2-trainer <command> [options]

commands:
  train <file.xsdat>    Run a build order training session (default if file path given)
  install [options]     Install the telemetry script into Age of Empires II
  dump <file.xsdat>     Print the latest snapshot from a telemetry file
  help, -h, --help      Show this help message

examples:
  aoe2-trainer train "$HOME/.../Arabia (Trainer).xsdat"
  aoe2-trainer install                    # Auto-detect game and profile
  aoe2-trainer install -game /path/to/game -user /path/to/profile
  aoe2-trainer dump "$HOME/.../Arabia (Trainer).xsdat"

For detailed help on a command, run:
  aoe2-trainer install -h
`

	// Train command usage
	trainUsage = "usage: aoe2-trainer train <snapshot.xsdat>"

	// Install command usage
	installUsageText = `usage: aoe2-trainer install [options]

Installs the telemetry script and creates the Trainer Telemetry mod.
If no paths are provided, attempts to auto-detect them.

options:
`

	installExamplesText = `
examples:
  aoe2-trainer install
  aoe2-trainer install -game "/path/to/game" -user "/path/to/profile"
`

	// Error messages
	errInstallPathsIncomplete = "aoe2-trainer install: both -game and -user must be provided, or neither"
	errGameInstall            = "aoe2-trainer install:"
	errTrain                  = "aoe2-trainer:"
	errDump                   = "aoe2-trainer dump:"

	// Status messages
	msgBuildOrderStarted    = "build order started: %s\n"
	msgTelemetryVersion     = "telemetry version: %d\n"
	msgBuildOrderStopped    = "\nbuild order stopped"
	msgGameInstall          = "game install: %s\n"
	msgProfile              = "profile:      %s\n"
	msgInstalledMod         = "installed Trainer Telemetry"
	msgNextSteps            = "next: in the game, open Mods → My Mods, enable Trainer Telemetry, and restart the game"
	msgSelected             = "\nSelected: %s\n\n"

	// Dump output format strings
	dumpSequence      = "sequence: %d\n"
	dumpGameTime      = "game time: %ds\n"
	dumpAge           = "age: %s\n"
	dumpResources     = "resources: wood=%d food=%d gold=%d stone=%d\n"
	dumpVillagers     = "villagers: wood=%d food=%d gold=%d stone=%d total=%d idle=%d\n"
	dumpResearched    = "researched: %v\n"
	dumpBuilding      = "building %d: %d\n"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	cmd := os.Args[1]
	switch cmd {
	case "install":
		installCmd()
	case "dump":
		dumpCmd()
	case "train":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, trainUsage)
			os.Exit(2)
		}
		trainCmd(os.Args[2])
	case "-h", "--help", "help":
		printUsage()
		os.Exit(0)
	default:
		if cmd[0] == '-' || cmd == "help" {
			printUsage()
			os.Exit(0)
		}
		// Legacy behavior: if first arg looks like a file path, treat as train command
		trainCmd(cmd)
	}
}

func printUsage() {
	fmt.Fprint(os.Stderr, usageText)
}

func trainCmd(path string) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	orders, err := jsonfile.LoadFS(resources.Files, ".")
	if err != nil {
		fmt.Fprintln(os.Stderr, errTrain, err)
		os.Exit(1)
	}

	order, err := run(os.Stdin, os.Stdout, orders)
	if err != nil {
		fmt.Fprintln(os.Stderr, errTrain, err)
		os.Exit(1)
	}

	if err := telemetry.Clear(path); err != nil {
		fmt.Fprintln(os.Stderr, errTrain, err)
		os.Exit(1)
	}

	if !telemetry.WaitForFile(ctx, os.Stdout, path, time.Second) {
		fmt.Fprint(os.Stdout, msgBuildOrderStopped)
		return
	}
	fmt.Fprintf(os.Stdout, msgTelemetryVersion, xsdata.Version)
	fmt.Fprintf(os.Stdout, msgBuildOrderStarted, order.Name)

	reader := xsdata.NewReader(path)
	source := session.Source{
		Read: func() (gamestate.State, error) {
			snapshot, err := reader.Read()
			if err != nil {
				return gamestate.State{}, err
			}
			return snapshot.State, nil
		},
		Label: "telemetry data",
	}
	sounds, err := sound.NewPlayer(resources.Files)
	if err != nil {
		fmt.Fprintln(os.Stderr, errTrain, err)
		os.Exit(1)
	}
	defer sounds.Close()

	if err := session.Run(ctx, order, source, sounds, os.Stdout, os.Stderr, time.Second); err != nil {
		fmt.Fprintln(os.Stderr, errTrain, err)
		os.Exit(1)
	}
	fmt.Fprint(os.Stdout, msgBuildOrderStopped)
}

func installCmd() {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	gameDataPtr := fs.String("game", "", "path to the game install (required)")
	userDataPtr := fs.String("user", "", "path to the user profile (required)")
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, installUsageText)
		fs.PrintDefaults()
		fmt.Fprint(os.Stderr, installExamplesText)
	}
	fs.Parse(os.Args[2:])

	var paths gamepath.Paths
	var err error

	// If both are provided, use them directly
	if *gameDataPtr != "" && *userDataPtr != "" {
		paths.GameData = *gameDataPtr
		paths.UserData = *userDataPtr
	} else if *gameDataPtr != "" || *userDataPtr != "" {
		// If only one is provided, that's an error
		fmt.Fprintln(os.Stderr, errInstallPathsIncomplete)
		os.Exit(2)
	} else {
		// Auto-detect
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, errGameInstall, err)
			os.Exit(1)
		}

		paths, err = gamepath.Find(home)
		if err != nil {
			fmt.Fprintln(os.Stderr, errGameInstall, err)
			os.Exit(1)
		}
	}

	fmt.Printf(msgGameInstall, paths.GameData)
	fmt.Printf(msgProfile, paths.UserData)

	script, err := resources.Files.ReadFile(resources.TelemetryScript)
	if err != nil {
		fmt.Fprintln(os.Stderr, errGameInstall, err)
		os.Exit(1)
	}
	if err := install.Install(paths.GameData, paths.UserData, script); err != nil {
		fmt.Fprintln(os.Stderr, errGameInstall, err)
		os.Exit(1)
	}

	fmt.Println(msgInstalledMod)
	fmt.Println(msgNextSteps)
}

func dumpCmd() {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: aoe2-trainer dump [options] <file.xsdat>\n\noptions:\n")
		fs.PrintDefaults()
	}
	fs.Parse(os.Args[2:])

	args := fs.Args()
	if len(args) != 1 {
		fs.Usage()
		os.Exit(2)
	}
	path := args[0]

	snapshot, err := xsdata.NewReader(path).Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, errDump, err)
		os.Exit(1)
	}

	state := snapshot.State
	fmt.Printf(dumpSequence, snapshot.Sequence)
	fmt.Printf(dumpGameTime, snapshot.GameTime)
	fmt.Printf(dumpAge, state.Age)
	fmt.Printf(dumpResources,
		state.Resources.Wood, state.Resources.Food, state.Resources.Gold, state.Resources.Stone)
	fmt.Printf(dumpVillagers,
		state.Villagers.Wood, state.Villagers.Food, state.Villagers.Gold, state.Villagers.Stone,
		state.Villagers.Total, state.Villagers.Idle)

	researched := make([]int, 0, len(state.Researched))
	for id, done := range state.Researched {
		if done {
			researched = append(researched, id)
		}
	}
	sort.Ints(researched)
	fmt.Printf(dumpResearched, researched)

	buildings := make([]int, 0, len(state.Buildings))
	for id := range state.Buildings {
		buildings = append(buildings, id)
	}
	sort.Ints(buildings)
	for _, id := range buildings {
		fmt.Printf(dumpBuilding, id, state.Buildings[id])
	}
}

func run(in io.Reader, out io.Writer, orders []*buildorder.BuildOrder) (*buildorder.BuildOrder, error) {
	fmt.Fprint(out, logo)
	order, err := session.SelectOrder(in, out, orders)
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(out, msgSelected, order.Name)
	return order, nil
}
