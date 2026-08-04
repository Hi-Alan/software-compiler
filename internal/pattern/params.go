package pattern

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func decodeParams(name string, params map[string]any, out any) error {
	body, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("pattern %s params: %w (PAT-002)", name, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("pattern %s params: %w (PAT-002)", name, err)
	}
	return nil
}
