package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallWritesScriptAndLocalMod(t *testing.T) {
	gameData := t.TempDir()
	userData := t.TempDir()
	stock := "/* stock Arabia */\n#const X 1\n"
	mustWrite(t, filepath.Join(gameData, "resources", "_common", "drs", "gamedata_x2", "Arabia.rms"), stock)
	script := []byte("// xsdata\n")

	if err := Install(gameData, userData, script); err != nil {
		t.Fatal(err)
	}

	if got := mustRead(t, filepath.Join(userData, "resources", "_common", "xs", "xsdata.xs")); got != string(script) {
		t.Errorf("profile XS script = %q, want the script", got)
	}
	if _, err := os.Stat(filepath.Join(gameData, "resources", "_common", "xs", "xsdata.xs")); !os.IsNotExist(err) {
		t.Errorf("game install XS folder was written: %v", err)
	}

	mod := filepath.Join(userData, "mods", "local", "Trainer Telemetry")
	if got := mustRead(t, filepath.Join(mod, "info.json")); !strings.Contains(got, `"Title":"Trainer Telemetry"`) {
		t.Errorf("info.json = %q, want the mod title", got)
	}
	want := "#includeXS xsdata.xs\n\n" + stock
	if got := mustRead(t, filepath.Join(mod, "resources", "_common", "random-map-scripts", "Arabia (Trainer).rms")); got != want {
		t.Errorf("map script = %q, want %q", got, want)
	}
}

func TestInstallFailsWithoutStockMapAndWritesNothing(t *testing.T) {
	gameData := t.TempDir()
	userData := t.TempDir()

	if err := Install(gameData, userData, []byte("// xsdata\n")); err == nil {
		t.Fatal("Install succeeded without the stock Arabia.rms")
	}
	if _, err := os.Stat(filepath.Join(userData, "mods")); !os.IsNotExist(err) {
		t.Errorf("mods folder was created despite the failure: %v", err)
	}
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
