// Command agui-emit maps analytics.json + result rows to AG-UI CUSTOM NDJSON events.
//
// It is intentionally outside the compiler: scc must never call or import this
// package (phase-6 decision 4 / compiler purity). See docs/plans/phase-6/agui-events.md.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	contractPath := flag.String("contract", "", "path to analytics.json")
	resultsPath := flag.String("results", "", "path to result rows JSON (query id → []row)")
	queryID := flag.String("query", "", "optional: emit only these query ids (comma-separated)")
	flag.Parse()
	if *contractPath == "" || *resultsPath == "" {
		fmt.Fprintln(os.Stderr, "usage: agui-emit -contract analytics.json -results results.json [-query id[,id...]]")
		os.Exit(2)
	}
	if err := emit(*contractPath, *resultsPath, parseQueryFilter(*queryID)); err != nil {
		fmt.Fprintf(os.Stderr, "agui-emit: %v\n", err)
		os.Exit(1)
	}
}

type contract struct {
	Queries []query `json:"queries"`
}

type query struct {
	ID      string          `json:"id"`
	Label   string          `json:"label"`
	Params  json.RawMessage `json:"params"`
	Columns []column        `json:"columns"`
}

type column struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Agg   string `json:"agg,omitempty"`
	Label string `json:"label,omitempty"`
}

type event struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// parseQueryFilter returns nil when s is empty (emit all contract queries).
func parseQueryFilter(s string) map[string]bool {
	if s == "" {
		return nil
	}
	out := make(map[string]bool)
	for _, part := range strings.Split(s, ",") {
		id := strings.TrimSpace(part)
		if id != "" {
			out[id] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func emit(contractPath, resultsPath string, only map[string]bool) error {
	cRaw, err := os.ReadFile(contractPath)
	if err != nil {
		return err
	}
	var c contract
	if err := json.Unmarshal(cRaw, &c); err != nil {
		return fmt.Errorf("contract: %w", err)
	}

	rRaw, err := os.ReadFile(resultsPath)
	if err != nil {
		return err
	}
	var results map[string][]map[string]any
	if err := json.Unmarshal(rRaw, &results); err != nil {
		return fmt.Errorf("results: %w", err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)

	for _, q := range c.Queries {
		if only != nil && !only[q.ID] {
			continue
		}
		rows, ok := results[q.ID]
		if !ok {
			return fmt.Errorf("results missing query %q", q.ID)
		}
		if err := writeEvent(enc, "analytics.columns", map[string]any{
			"queryId": q.ID,
			"label":   q.Label,
			"columns": columnsPayload(q.Columns),
		}); err != nil {
			return err
		}
		for i, row := range rows {
			cells := normalizeCells(row, q.Columns)
			if err := writeEvent(enc, "analytics.row", map[string]any{
				"queryId": q.ID,
				"index":   i,
				"cells":   cells,
			}); err != nil {
				return err
			}
		}
		paramsVal, err := paramsPayload(q.Params)
		if err != nil {
			return fmt.Errorf("query %s params: %w", q.ID, err)
		}
		if err := writeEvent(enc, "analytics.params", map[string]any{
			"queryId": q.ID,
			"params":  paramsVal,
		}); err != nil {
			return err
		}
	}
	return nil
}

func writeEvent(enc *json.Encoder, name string, value any) error {
	return enc.Encode(event{Type: "CUSTOM", Name: name, Value: value})
}

func columnsPayload(cols []column) []map[string]any {
	out := make([]map[string]any, 0, len(cols))
	for _, c := range cols {
		m := map[string]any{
			"name": c.Name,
			"role": c.Role,
		}
		if c.Agg != "" {
			m["agg"] = c.Agg
		}
		if c.Label != "" {
			m["label"] = c.Label
		}
		out = append(out, m)
	}
	return out
}

func paramsPayload(raw json.RawMessage) (any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []any{}, nil
	}
	var params []map[string]any
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, err
	}
	// Re-encode via ordered maps: keep array order; drop unknown fluff by
	// projecting the contract fields only.
	out := make([]map[string]any, 0, len(params))
	for _, p := range params {
		item := map[string]any{}
		if v, ok := p["name"]; ok {
			item["name"] = v
		}
		if v, ok := p["kind"]; ok {
			item["kind"] = v
		}
		if v, ok := p["layout"]; ok {
			item["layout"] = v
		}
		if v, ok := p["bound"]; ok {
			item["bound"] = compactBound(v)
		}
		out = append(out, item)
	}
	return out, nil
}

func compactBound(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := map[string]any{}
	if a, ok := m["anchor"]; ok {
		out["anchor"] = a
	}
	for _, k := range []string{"years", "months", "days"} {
		if n, ok := m[k]; ok {
			// omit zero offsets for stable minimal payload matching analytics.json
			switch t := n.(type) {
			case float64:
				if t != 0 {
					out[k] = int64(t)
				}
			case json.Number:
				if i, err := t.Int64(); err == nil && i != 0 {
					out[k] = i
				}
			default:
				out[k] = n
			}
		}
	}
	return out
}

func normalizeCells(row map[string]any, cols []column) map[string]any {
	// Emit cells in column order for stable key order when re-marshaled via
	// encoding/json (map keys are sorted alphabetically — document that).
	// Prefer declared columns; fall back to sorted keys if columns empty.
	cells := map[string]any{}
	if len(cols) == 0 {
		keys := make([]string, 0, len(row))
		for k := range row {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			cells[k] = normalizeScalar(row[k])
		}
		return cells
	}
	for _, c := range cols {
		if v, ok := row[c.Name]; ok {
			cells[c.Name] = normalizeScalar(v)
		}
	}
	return cells
}

func normalizeScalar(v any) any {
	switch t := v.(type) {
	case float64:
		if t == float64(int64(t)) {
			return int64(t)
		}
		return t
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		if f, err := t.Float64(); err == nil {
			return f
		}
		return t.String()
	default:
		return v
	}
}
