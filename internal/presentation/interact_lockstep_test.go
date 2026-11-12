package presentation

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"gopkg.in/yaml.v3"
)

func interactRegistryYAML() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "patterns", "interaction", "interact.yaml")
}

type interactRegistry struct {
	RuleBoundKinds         []string          `yaml:"rule_bound_kinds"`
	RuleBoundEffects       []string          `yaml:"rule_bound_effects"`
	PurePresentationKinds  []string          `yaml:"pure_presentation_kinds"`
	BusinessLayerKinds     []string          `yaml:"business_layer_kinds"`
	BusinessLayerCorrect   map[string]string `yaml:"business_layer_correction"`
}

func loadInteractRegistry(t *testing.T) interactRegistry {
	t.Helper()
	body, err := os.ReadFile(interactRegistryYAML())
	if err != nil {
		t.Fatal(err)
	}
	var e interactRegistry
	if err := yaml.Unmarshal(body, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestInteractRegistryMatchesGoPartition(t *testing.T) {
	reg := loadInteractRegistry(t)
	assertSetEq(t, "rule_bound", reg.RuleBoundKinds, ruleBoundKinds)
	assertSetEq(t, "pure_presentation", reg.PurePresentationKinds, purePresentationKinds)
	assertSetEq(t, "business_layer", reg.BusinessLayerKinds, businessLayerKinds)
	for k, want := range reg.BusinessLayerCorrect {
		got := businessLayerCorrection[k]
		if got != want {
			t.Errorf("business_layer_correction[%q]: registry %q, Go %q", k, want, got)
		}
	}
	for k := range businessLayerCorrection {
		if _, ok := reg.BusinessLayerCorrect[k]; !ok {
			t.Errorf("Go business_layer_correction has %q but registry omits it", k)
		}
	}
	effects := map[string]bool{}
	for _, e := range reg.RuleBoundEffects {
		effects[e] = true
	}
	for e := range ruleBoundEffects {
		if !effects[e] {
			t.Errorf("registry rule_bound_effects missing %q", e)
		}
	}
	for e := range effects {
		if !ruleBoundEffects[e] {
			t.Errorf("registry declares effect %q not in Go ruleBoundEffects", e)
		}
	}
}

func assertSetEq(t *testing.T, label string, yamlList []string, goMap map[string]bool) {
	t.Helper()
	y := map[string]bool{}
	for _, k := range yamlList {
		y[k] = true
	}
	for k := range goMap {
		if !y[k] {
			t.Errorf("%s: Go has kind %q missing from registry", label, k)
		}
	}
	for k := range y {
		if !goMap[k] {
			t.Errorf("%s: registry has kind %q missing from Go", label, k)
		}
	}
	sort.Strings(yamlList)
}
