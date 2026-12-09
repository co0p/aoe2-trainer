// Package jsonfile writes build orders as JSON files.
package jsonfile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// Writer writes build orders to a directory.
type Writer struct {
	dir string
}

// NewWriter returns a Writer that writes into dir.
func NewWriter(dir string) *Writer {
	return &Writer{dir: dir}
}

// Write writes order as <id>.json and returns the file path.
func (w *Writer) Write(order *buildorder.BuildOrder) (string, error) {
	data, err := json.MarshalIndent(order, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode json: %w", err)
	}
	data = append(data, '\n')

	path := filepath.Join(w.dir, order.ID+".json")
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return path, nil
}

// LoadDir reads every .json build order in dir, sorted by file name.
func LoadDir(dir string) ([]*buildorder.BuildOrder, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list build orders: %w", err)
	}
	sort.Strings(paths)

	orders := make([]*buildorder.BuildOrder, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var order buildorder.BuildOrder
		if err := json.Unmarshal(data, &order); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		orders = append(orders, &order)
	}
	return orders, nil
}
