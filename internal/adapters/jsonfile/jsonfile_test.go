package jsonfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "b.json"), `{"id":"b","name":"Second","steps":[]}`)
	write(t, filepath.Join(dir, "a.json"), `{"id":"a","name":"First","steps":[]}`)
	write(t, filepath.Join(dir, "notes.txt"), `ignored`)

	orders, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 {
		t.Fatalf("orders = %d", len(orders))
	}
	if orders[0].ID != "a" || orders[1].ID != "b" {
		t.Errorf("order ids = %q, %q", orders[0].ID, orders[1].ID)
	}
	if orders[0].Name != "First" || orders[1].Name != "Second" {
		t.Errorf("order names = %q, %q", orders[0].Name, orders[1].Name)
	}
}

func TestLoadDirMissing(t *testing.T) {
	orders, err := LoadDir(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 0 {
		t.Errorf("orders = %d", len(orders))
	}
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}
