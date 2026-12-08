// Package jsonfile writes build orders as JSON files.
package jsonfile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/co0p/aoe2-trainer/internal/buildorder"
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
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return path, nil
}
