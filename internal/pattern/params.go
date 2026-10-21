package pattern

import (
	"bytes"
	"encoding/json"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

func decodeParams(name string, params map[string]any, out any) error {
	body, err := json.Marshal(params)
	if err != nil {
		return diagnostic.Wrapf("PAT-002", err, "pattern %s params", name)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return diagnostic.Wrapf("PAT-002", err, "pattern %s params", name)
	}
	return nil
}
