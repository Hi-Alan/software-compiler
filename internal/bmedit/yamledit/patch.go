package yamledit

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// PatchScalar resolves location and sets scalar value. If value is unchanged, returns original bytes.
func PatchScalar(root *yaml.Node, original []byte, location, value string) ([]byte, error) {
	steps, err := ParseLocation(location)
	if err != nil {
		return nil, err
	}
	n, err := ResolveNode(root, steps)
	if err != nil {
		return nil, err
	}
	if n.Kind == yaml.ScalarNode && n.Value == value {
		return original, nil
	}
	SetScalar(n, value)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}

// IdentityUnchanged asserts that loading raw and applying a no-op patch preserves bytes.
func IdentityUnchanged(raw []byte, location string) error {
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		return err
	}
	n, err := ResolveNode(&node, mustParse(location))
	if err != nil {
		return err
	}
	out, err := PatchScalar(&node, raw, location, n.Value)
	if err != nil {
		return err
	}
	if !bytes.Equal(out, raw) {
		return fmt.Errorf("identity patch changed %d -> %d bytes", len(raw), len(out))
	}
	return nil
}

func mustParse(loc string) []Step {
	steps, err := ParseLocation(loc)
	if err != nil {
		panic(err)
	}
	return steps
}
