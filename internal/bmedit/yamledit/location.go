package yamledit

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Step is one segment of a diagnostic Location path.
type Step struct {
	Key   string
	Index int // >=0 for sequence index; -1 if not indexed
}

// ParseLocation parses paths like entities[2].fields[1].type or "$".
func ParseLocation(loc string) ([]Step, error) {
	loc = strings.TrimSpace(loc)
	if loc == "" || loc == "$" {
		return nil, nil
	}
	var steps []Step
	rest := loc
	for rest != "" {
		if rest[0] == '.' {
			rest = rest[1:]
			continue
		}
		end := 0
		for end < len(rest) && rest[end] != '.' && rest[end] != '[' {
			end++
		}
		if end == 0 {
			return nil, fmt.Errorf("invalid location at %q", rest)
		}
		key := rest[:end]
		rest = rest[end:]
		idx := -1
		if strings.HasPrefix(rest, "[") {
			close := strings.Index(rest, "]")
			if close < 0 {
				return nil, fmt.Errorf("unclosed index in %q", loc)
			}
			n, err := strconv.Atoi(rest[1:close])
			if err != nil {
				return nil, err
			}
			idx = n
			rest = rest[close+1:]
		}
		steps = append(steps, Step{Key: key, Index: idx})
	}
	return steps, nil
}

// ResolveNode walks the document root for a location.
func ResolveNode(root *yaml.Node, steps []Step) (*yaml.Node, error) {
	if len(steps) == 0 {
		return root, nil
	}
	cur := root
	if cur.Kind == yaml.DocumentNode && len(cur.Content) > 0 {
		cur = cur.Content[0]
	}
	for _, step := range steps {
		if cur.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("expected mapping at %q", step.Key)
		}
		var next *yaml.Node
		for i := 0; i < len(cur.Content); i += 2 {
			if cur.Content[i].Value == step.Key {
				next = cur.Content[i+1]
				break
			}
		}
		if next == nil {
			return nil, fmt.Errorf("key %q not found", step.Key)
		}
		if step.Index >= 0 {
			if next.Kind != yaml.SequenceNode {
				return nil, fmt.Errorf("%q is not a sequence", step.Key)
			}
			if step.Index >= len(next.Content) {
				return nil, fmt.Errorf("index %d out of range for %q", step.Index, step.Key)
			}
			next = next.Content[step.Index]
		}
		cur = next
	}
	return cur, nil
}

// SetScalar updates a scalar node's value in place.
func SetScalar(node *yaml.Node, value string) {
	node.Kind = yaml.ScalarNode
	node.Tag = ""
	node.Value = value
}
