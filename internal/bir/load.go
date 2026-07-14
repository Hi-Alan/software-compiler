package bir

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// LoadFile loads a Business IR YAML file.
func LoadFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read business ir: %w", err)
	}
	return Parse(data)
}

// LoadFromDir loads examples/<name>/business.ir.yaml.
func LoadFromDir(dir string) (*Document, error) {
	path := filepath.Join(dir, "business.ir.yaml")
	return LoadFile(path)
}

// Parse parses Business IR from YAML bytes.
func Parse(data []byte) (*Document, error) {
	var doc Document
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse business ir: %w", err)
	}
	if err := Validate(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}
