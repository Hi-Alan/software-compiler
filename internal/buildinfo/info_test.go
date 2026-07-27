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
	current := buildinfo.CurrentDeclaration()
	if !reflect.DeepEqual(published, current) {
		t.Fatalf("published declaration is stale\nwant: %#v\ngot:  %#v", current, published)
	}
}
