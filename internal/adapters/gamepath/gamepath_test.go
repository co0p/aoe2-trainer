package gamepath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindLocatesInstallAndUserData(t *testing.T) {
	home := t.TempDir()
	library := filepath.Join(home, "SteamLibrary")
	install := filepath.Join(library, "steamapps", "common", "AoE2DE", "AgeOfEmpires2Data")
	mkdir(t, install)

	steam := filepath.Join(home, "Library", "Application Support", "Steam", "steamapps")
	mkdir(t, steam)
	writeFile(t, filepath.Join(steam, "libraryfolders.vdf"), `"libraryfolders"
{
	"0"
	{
		"path"		"`+library+`"
	}
}
`)

	user := userRoot(home)
	mkdir(t, filepath.Join(user, "76561198062944622"))

	paths, err := Find(home)
	if err != nil {
		t.Fatal(err)
	}
	if paths.GameData != install {
		t.Errorf("GameData = %q, want %q", paths.GameData, install)
	}
	if want := filepath.Join(user, "76561198062944622"); paths.UserData != want {
		t.Errorf("UserData = %q, want %q", paths.UserData, want)
	}
}

func TestFindReportsMissingInstall(t *testing.T) {
	home := t.TempDir()
	mkdir(t, userRoot(home))

	_, err := Find(home)
	if err == nil || !strings.Contains(err.Error(), "install") {
		t.Fatalf("err = %v, want a missing install error", err)
	}
}

func TestFindRequiresOneSteamID(t *testing.T) {
	home := t.TempDir()
	mkdir(t, filepath.Join(home, "Library", "Application Support", "Steam", "steamapps", "common", "AoE2DE", "AgeOfEmpires2Data"))
	mkdir(t, filepath.Join(userRoot(home), "76561198062944622"))
	mkdir(t, filepath.Join(userRoot(home), "76561190000000000"))

	_, err := Find(home)
	if err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Fatalf("err = %v, want a more than one profile error", err)
	}
}

func userRoot(home string) string {
	return filepath.Join(home, "Library", "Application Support", "Feral Interactive", "Age Of Empires II", "VFS", "User", "Games", "Age of Empires 2 DE")
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindIgnoresLocalProfile(t *testing.T) {
	home := t.TempDir()
	mkdir(t, filepath.Join(home, "Library", "Application Support", "Steam", "steamapps", "common", "AoE2DE", "AgeOfEmpires2Data"))
	mkdir(t, filepath.Join(userRoot(home), "0"))
	steamProfile := filepath.Join(userRoot(home), "76561198062944622")
	mkdir(t, steamProfile)

	paths, err := Find(home)
	if err != nil {
		t.Fatal(err)
	}
	if paths.UserData != steamProfile {
		t.Errorf("UserData = %q, want the Steam profile %q", paths.UserData, steamProfile)
	}
}
