package buildinfo_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"gopkg.in/yaml.v3"
)

func TestPublishedConformanceDeclarationMatchesBuildInfo(t *testing.T) {
	body, err := os.ReadFile("../../conformance.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var published buildinfo.Declaration
	if err := yaml.Unmarshal(body, &published); err != nil {
		t.Fatal(err)
	}
	// The published level is a claim about a suite run, not about this binary,
	// so it is not compared with buildinfo. The identity and capability
	// extensions still must match: a stale capability list is a stale build
	// fact. The runner reads the level and checks it against a run's result.
	published.Conformance.Level = 0
	current := buildinfo.CurrentDeclaration()
	if !reflect.DeepEqual(published, current) {
		t.Fatalf("published declaration is stale\nwant: %#v\ngot:  %#v", current, published)
	}
}
