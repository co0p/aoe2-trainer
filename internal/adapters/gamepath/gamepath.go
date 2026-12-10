// Package gamepath finds the Age of Empires II: Definitive Edition install and
// the user data folder that holds the mods and map scripts for one Steam ID.
package gamepath

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Paths locates the two folders the trainer writes to.
type Paths struct {
	// GameData is the AgeOfEmpires2Data folder inside the Steam install.
	GameData string
	// UserData is the per-profile folder under the Feral user data root.
	UserData string
}

var (
	libraryPath = regexp.MustCompile(`"path"\s+"([^"]+)"`)
	steamID     = regexp.MustCompile(`^\d{17}$`)
)

// Find returns the game install and the user data folder for the home directory.
func Find(home string) (Paths, error) {
	gameData, err := findGameData(home)
	if err != nil {
		return Paths{}, err
	}
	userData, err := findUserData(home)
	if err != nil {
		return Paths{}, err
	}
	return Paths{GameData: gameData, UserData: userData}, nil
}

func findGameData(home string) (string, error) {
	steam := filepath.Join(home, "Library", "Application Support", "Steam")
	libraries := []string{steam}

	if vdf, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf")); err == nil {
		for _, match := range libraryPath.FindAllSubmatch(vdf, -1) {
			libraries = append(libraries, string(match[1]))
		}
	}

	for _, library := range libraries {
		candidate := filepath.Join(library, "steamapps", "common", "AoE2DE", "AgeOfEmpires2Data")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("could not find the Age of Empires II: Definitive Edition install in any Steam library")
}

func findUserData(home string) (string, error) {
	root := filepath.Join(home, "Library", "Application Support", "Feral Interactive", "Age Of Empires II", "VFS", "User", "Games", "Age of Empires 2 DE")
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", fmt.Errorf("could not read the user data folder %s; start the game once: %w", root, err)
	}

	var profiles []string
	for _, entry := range entries {
		if entry.IsDir() && steamID.MatchString(entry.Name()) {
			profiles = append(profiles, entry.Name())
		}
	}

	switch len(profiles) {
	case 0:
		return "", fmt.Errorf("no profile folder in %s; start the game once", root)
	case 1:
		return filepath.Join(root, profiles[0]), nil
	default:
		return "", fmt.Errorf("found more than one profile folder in %s: %s", root, strings.Join(profiles, ", "))
	}
}
