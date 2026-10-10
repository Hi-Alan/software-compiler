package conformance

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"gopkg.in/yaml.v3"
)

// The T2 behavioral scenario format (task T12a). A scenario file is target
// independent: it speaks the application's semantic vocabulary — paths,
// roles, JSON expectations — and never names a framework or a toolchain. The
// target's runtime section supplies the process mechanics and the
// role→credential mapping; this file's assertions are judged against the
// HTTP responses alone.
//
// Expectation values are closed:
//
//   a plain literal   — the JSON value must equal it,
//   {regex: "..."}    — a string value must match the RE2,
//   {exists: true}    — the key must be present,
//   {absent: true}    — the key must NOT be present (a cropped field's echo).
//
// {absent: true} is the load-bearing one: the expectation comes from the
// declaration (the wire contract, the visibility tiers), never from calling
// the code under test, so "the filtered field is gone" is a real assertion
// and not a tautology.

type scenarioFile struct {
	Name        string         `yaml:"name"`
	Description string         `yaml:"description,omitempty"`
	Steps       []scenarioStep `yaml:"steps"`
	// Prepare, when set, declares the seed commands this scenario's
	// assertions depend on — data that only direct database access can
	// express (a reporting scenario needs rows whose created_at sits in
	// specific windows, which no HTTP POST can set). The runner executes
	// them after the target's reset re-provisions the artifact and before
	// the first request; the commands stay declarative, the runner names no
	// toolchain. Without a target reset the seeds never run (there would be
	// nothing to reset between scenarios, but also no clean slate to seed).
	//
	// Each step may restrict itself to named targets with its own `targets:`
	// (see render2.RuntimeStep), so one scenario can carry a different seed
	// per target and stay a single scenario.
	Prepare []render2.RuntimeStep `yaml:"prepare,omitempty"`
	// Targets restricts the whole scenario to the named backend targets; an
	// absent or empty list means every target.
	//
	// This is the coarser of the two filters, and the one a scenario needs
	// when its *assertions* only make sense where its seeds can run. Filtering
	// the prepare steps alone is not enough there: a scenario with no seed on
	// this target would still execute its requests, and would then assert
	// against an empty database — a red that reads like a product defect but
	// is really a missing declaration. Declaring the scenario's target set
	// makes the runner skip it and *count the skip*, which is the T12a
	// convention: a skip is never a pass.
	Targets []string `yaml:"targets,omitempty"`
}

// appliesTo reports whether the scenario is declared for the named target. An
// empty Targets list applies to every target, which is what keeps every
// scenario written before the field existed running exactly as it did.
func (s *scenarioFile) appliesTo(targetName string) bool {
	if len(s.Targets) == 0 {
		return true
	}
	for _, name := range s.Targets {
		if name == targetName {
			return true
		}
	}
	return false
}

type scenarioStep struct {
	Request scenarioRequest   `yaml:"request"`
	Expect  scenarioExpect    `yaml:"expect"`
	Save    map[string]string `yaml:"save,omitempty"`
	// Name names the step in failure reports; optional.
	Name string `yaml:"name,omitempty"`
}

type scenarioRequest struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	AsRole  string            `yaml:"as_role,omitempty"`
	Body    map[string]any    `yaml:"body,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty"`
}

type scenarioExpect struct {
	// Status is the single expected status code. Zero = not asserted through
	// this field (a step that asserts neither Status nor StatusIn is a
	// loader error).
	Status int `yaml:"status"`
	// StatusIn is the closed set of acceptable status codes (the
	// missing-required scenarios use it: a form-request rejection may spell
	// 422 or 400 depending on the framework's validation entry point).
	StatusIn []int          `yaml:"status_in,omitempty"`
	JSON     map[string]any `yaml:"json,omitempty"`
	// BodyContains / BodyAbsent assert on the raw response text, for the
	// responses that are not JSON (the S5-B export's streamed CSV): the
	// header line is the declared column set's runtime echo, so "the column
	// the authorization pruned never reaches the header or the rows" is a
	// substring assertion over the file's bytes.
	BodyContains []string `yaml:"body_contains,omitempty"`
	BodyAbsent   []string `yaml:"body_absent,omitempty"`
	// Keyset, when set, asserts that one object of the response carries
	// exactly the key set the wire contract declares for an entity's read
	// endpoint — the runtime echo of the closed set.
	Keyset *keysetExpect `yaml:"keyset,omitempty"`
}

// statusMatches judges the actual status against the declared expectation.
func (e scenarioExpect) statusMatches(actual int) bool {
	if e.Status != 0 && actual == e.Status {
		return true
	}
	for _, allowed := range e.StatusIn {
		if actual == allowed {
			return true
		}
	}
	return false
}

type keysetExpect struct {
	// Path locates the object inside the response whose key set is compared;
	// empty = the whole response body must be a flat object.
	Path string `yaml:"path,omitempty"`
	// Equals is a wire reference: wire.read_shapes.<Entity>.<list_keys|get_keys>.
	Equals string `yaml:"equals"`
}

// loadScenarioFile parses one scenarios/*.yaml file.
func loadScenarioFile(path string) (*scenarioFile, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s scenarioFile
	dec := yaml.NewDecoder(strings.NewReader(string(body)))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	if s.Name == "" {
		return nil, fmt.Errorf("%s: a scenario is missing its name", filepath.Base(path))
	}
	if len(s.Steps) == 0 {
		return nil, fmt.Errorf("%s: scenario %q declares no steps", filepath.Base(path), s.Name)
	}
	for i, step := range s.Steps {
		if step.Request.Method == "" || step.Request.Path == "" {
			return nil, fmt.Errorf("%s: scenario %q step %d needs a request method and path", filepath.Base(path), s.Name, i)
		}
		if step.Expect.Status == 0 && len(step.Expect.StatusIn) == 0 {
			return nil, fmt.Errorf("%s: scenario %q step %d declares no expected status (a step that asserts nothing is not a check)", filepath.Base(path), s.Name, i)
		}
	}
	return &s, nil
}

// parseBody serializes the declared body into a JSON string with the session
// variables substituted. A value that is exactly one placeholder resolves to
// the variable's own type — a numeric variable lands as a JSON number, a
// quoted token would arrive as a string and fail the server's integer rules.
// Substituting on the serialized string (not per value) still lets inline
// placeholders inside larger strings work.
func (s *scenarioStep) requestBody(vars map[string]string) (string, error) {
	if s.Request.Body == nil {
		return "", nil
	}
	raw, err := json.Marshal(resolveBodyValues(s.Request.Body, vars))
	if err != nil {
		return "", err
	}
	return substituteVars(string(raw), vars), nil
}

// resolveBodyValues replaces string values that are exactly "{name}" with a
// json.Number when the variable is numeric, so ids bind as numbers.
func resolveBodyValues(body map[string]any, vars map[string]string) map[string]any {
	out := make(map[string]any, len(body))
	for k, v := range body {
		if s, ok := v.(string); ok {
			if name, found := singlePlaceholder(s); found {
				if value, known := vars[name]; known {
					if _, numErr := strconv.ParseFloat(value, 64); numErr == nil {
						out[k] = json.Number(value)
						continue
					}
				}
			}
		}
		out[k] = v
	}
	return out
}

// singlePlaceholder reports whether s is exactly one "{name}" reference.
func singlePlaceholder(s string) (string, bool) {
	if len(s) < 3 || s[0] != '{' || s[len(s)-1] != '}' {
		return "", false
	}
	name := s[1 : len(s)-1]
	if name == "" || strings.ContainsAny(name, "{} ") {
		return "", false
	}
	return name, true
}

// substituteVars replaces every {name} the vars map knows about. Unknown
// placeholders are left in place and will fail downstream (an unknown path
// segment or an invalid JSON token) — silent empty-string substitution is
// how a broken test starts passing.
func substituteVars(s string, vars map[string]string) string {
	for _, k := range sortedVarNames(vars) {
		s = strings.ReplaceAll(s, "{"+k+"}", vars[k])
	}
	return s
}

func sortedVarNames(vars map[string]string) []string {
	out := make([]string, 0, len(vars))
	for k := range vars {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// substituteExpectations returns a deep copy of the declared expectations
// with saved variables substituted into string values — an expectation that
// references "{customer_id}" judges against the id the earlier step saved.
func substituteExpectations(expects map[string]any, vars map[string]string) map[string]any {
	out := make(map[string]any, len(expects))
	for k, v := range expects {
		switch value := v.(type) {
		case string:
			out[k] = substituteVars(value, vars)
		case map[string]any:
			out[k] = substituteExpectations(value, vars)
		default:
			out[k] = v
		}
	}
	return out
}

// assertJSONExpectations judges the expect.json block against one decoded
// response. Every declared expectation must hold; an empty block asserts
// only the status code.
func assertJSONExpectations(root any, expects map[string]any) error {
	keys := make([]string, 0, len(expects))
	for k := range expects {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		want := expects[key]
		got, present, err := jsonLookup(root, key)
		if err != nil {
			return err
		}
		if m, ok := want.(map[string]any); ok {
			flag, flagValue := matcherOf(m)
			switch flag {
			case "absent":
				if present {
					return fmt.Errorf("json path %q must be absent, got %v", key, got)
				}
			case "exists":
				if !present {
					return fmt.Errorf("json path %q must exist, response has no such key", key)
				}
				_ = flagValue
			case "regex":
				if !present {
					return fmt.Errorf("json path %q must match %q but is absent", key, flagValue)
				}
				re, compileErr := regexp.Compile(flagValue)
				if compileErr != nil {
					return fmt.Errorf("json path %q regex is not valid RE2: %w", key, compileErr)
				}
				if !re.MatchString(fmt.Sprintf("%v", got)) {
					return fmt.Errorf("json path %q = %v does not match %q", key, got, flagValue)
				}
			default:
				return fmt.Errorf("json path %q uses an unknown matcher %q (allowed: absent, exists, regex)", key, flag)
			}
			continue
		}
		if !present {
			return fmt.Errorf("json path %q must equal %v but is absent", key, want)
		}
		if !jsonValueEqual(got, want) {
			return fmt.Errorf("json path %q = %v, want %v", key, got, want)
		}
	}
	return nil
}

// matcherOf decodes a single-key matcher object. A multi-key object is not a
// matcher the closed set knows — treated as a literal comparison would
// silently re-interpret authorial errors, so it reports through the unknown
// matcher path.
func matcherOf(m map[string]any) (string, string) {
	if len(m) != 1 {
		return "", ""
	}
	for k, v := range m {
		return k, fmt.Sprintf("%v", v)
	}
	return "", ""
}

// jsonValueEqual compares a decoded response value with the expectation.
// encoding/json decodes every JSON number to float64 while the manifest
// supplies Go ints, so numeric comparisons normalize both sides to float64.
// A numeric string expectation (a saved id is carried as a string) compares
// equal to the numeric value the response echoes.
func jsonValueEqual(got, want any) bool {
	gf, gok := toFloat(got)
	wf, wok := toFloat(want)
	if gok && wok {
		return gf == wf
	}
	if ws, wstr := want.(string); wstr {
		if wfNum, err := strconv.ParseFloat(ws, 64); err == nil {
			if gfNum, gNum := toFloat(got); gNum {
				return gfNum == wfNum
			}
		}
		if got == nil {
			return false
		}
	}
	if gs, gok := got.(string); gok {
		if ws, wok := want.(string); wok {
			return gs == ws
		}
	}
	if gb, gok := got.(bool); gok {
		if wb, wok := want.(bool); wok {
			return gb == wb
		}
	}
	if got == nil && want == nil {
		return true
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

// jsonLookup walks a dot path ("a.b.0.c") through a decoded JSON document.
func jsonLookup(root any, path string) (any, bool, error) {
	if path == "" {
		return root, true, nil
	}
	node := root
	for _, token := range strings.Split(path, ".") {
		switch cur := node.(type) {
		case map[string]any:
			next, ok := cur[token]
			if !ok {
				return nil, false, nil
			}
			node = next
		case []any:
			index := -1
			if _, err := fmt.Sscanf(token, "%d", &index); err != nil || index < 0 || index >= len(cur) {
				return nil, false, fmt.Errorf("json path element %q is not an index into the array", token)
			}
			node = cur[index]
		default:
			return nil, false, fmt.Errorf("json path %q descends into a non-object at %q", path, token)
		}
	}
	return node, true, nil
}

// objectKeysOf extracts the key set of one object in the response for a
// keyset assertion.
func objectKeysOf(root any, path string) ([]string, error) {
	node, present, err := jsonLookup(root, path)
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, fmt.Errorf("keyset path %q is absent from the response", path)
	}
	obj, ok := node.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("keyset path %q does not locate an object", path)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

// resolveWireKeyset resolves a keyset reference against the wire contract:
// wire.read_shapes.<Entity>.<list_keys|get_keys>. The contract is the L4
// artifact the compiler derived from the DP — the expectation's independent
// source. A reference this form cannot answer is an error, never an empty
// comparison.
func resolveWireKeyset(contract *wirepkg.Contract, ref string) ([]string, error) {
	parts := strings.Split(ref, ".")
	if len(parts) != 4 || parts[0] != "wire" || parts[1] != "read_shapes" {
		return nil, fmt.Errorf("keyset reference %q is not of the form wire.read_shapes.<Entity>.<list_keys|get_keys>", ref)
	}
	entity, side := parts[2], parts[3]
	if side != "list_keys" && side != "get_keys" {
		return nil, fmt.Errorf("keyset reference %q names unknown side %q (allowed: list_keys, get_keys)", ref, side)
	}
	for _, shape := range contract.ReadShapes {
		if shape.Entity != entity {
			continue
		}
		keys := shape.ListKeys
		if side == "get_keys" {
			keys = shape.GetKeys
		}
		out := append([]string(nil), keys...)
		sort.Strings(out)
		return out, nil
	}
	return nil, fmt.Errorf("keyset reference %q: the wire contract declares no read shape for entity %q", ref, entity)
}
