package pattern

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

func decodeParams(name string, params map[string]any, out any) error {
	body, err := yaml.Marshal(params)
	if err != nil {
		return fmt.Errorf("pattern %s params: %w (PAT-002)", name, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	decoder.KnownFields(true)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("pattern %s params: %w (PAT-002)", name, err)
	}
	return nil
}
