package golden

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Fixture is a loosely typed golden document (cases-oriented).
type Fixture struct {
	Algebra string           `yaml:"algebra"`
	Cases   []map[string]any `yaml:"cases"`
}

// ValidateSchemaFile ensures ability-metadata.schema.json is parseable JSON with expected keys.
func ValidateSchemaFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("schema JSON: %w", err)
	}
	if doc["$schema"] == nil && doc["title"] == nil {
		return fmt.Errorf("schema missing $schema/title: %s", path)
	}
	props, _ := doc["properties"].(map[string]any)
	if props == nil || props["abilities"] == nil {
		return fmt.Errorf("schema missing properties.abilities: %s", path)
	}
	return nil
}

// LoadFixture reads and lightly validates a golden YAML file.
func LoadFixture(path string) (*Fixture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fix Fixture
	if err := yaml.Unmarshal(raw, &fix); err != nil {
		return nil, fmt.Errorf("yaml %s: %w", path, err)
	}
	if len(fix.Cases) == 0 {
		return nil, fmt.Errorf("golden %s: empty cases", path)
	}
	for i, c := range fix.Cases {
		id, _ := c["id"].(string)
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("golden %s: case[%d] missing id", path, i)
		}
		if c["expect"] == nil && c["given"] == nil {
			// allow matrix-style rows that only have expect at top via nested maps
			if _, hasUser := c["user"]; !hasUser {
				if _, hasExpect := c["expect"]; !hasExpect {
					// still require some assertion-shaped key
					if len(c) < 2 {
						return nil, fmt.Errorf("golden %s: case %s too sparse", path, id)
					}
				}
			}
		}
	}
	return &fix, nil
}

// ValidateTree validates schema + all golden YAML under schemaRoot.
func ValidateTree(schemaRoot string) error {
	schemaPath := filepath.Join(schemaRoot, "schemas", "ability-metadata.schema.json")
	if err := ValidateSchemaFile(schemaPath); err != nil {
		return err
	}
	goldenDir := filepath.Join(schemaRoot, "golden")
	entries, err := os.ReadDir(goldenDir)
	if err != nil {
		return err
	}
	var count int
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(goldenDir, e.Name())
		if _, err := LoadFixture(path); err != nil {
			return err
		}
		count++
	}
	if count == 0 {
		return fmt.Errorf("no golden yaml under %s", goldenDir)
	}
	return nil
}
