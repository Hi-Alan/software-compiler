package conformance

import (
	"strings"
	"testing"

	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The ready-URL expansion is the one thing that tells the readiness gate
// where the API actually is. These tests pin it at both ends: the expander
// (given a manifest template) and the shipped manifests (given their own
// transport section).

// readyURLTemplate is the shape both Laravel manifests declare: the port is
// allocated by the runner, the mount prefix comes from transport.api_prefix,
// and the probed resource path stays literal. The /customers tail survives on
// purpose — this task moves the prefix, not the resource.
const readyURLTemplate = "http://127.0.0.1:{{ .Port }}{{ .APIPrefix }}/customers"

func readyURLSession(prefix string) *runtimeSession {
	return &runtimeSession{
		target: &render2.Target{Transport: render2.TransportDesc{APIPrefix: prefix}},
		rt:     &render2.RuntimeDesc{ReadyURL: readyURLTemplate},
		port:   "8099",
		repo:   "/repo",
	}
}

func TestExpandReadyURLFollowsTheTargetsAPIPrefix(t *testing.T) {
	cases := []struct {
		name   string
		prefix string
		want   string
	}{
		// The default mount: unchanged from the literal it replaced.
		{"default", "/api", "http://127.0.0.1:8099/api/customers"},
		// A target that moves its mount must move the probe with it. This is
		// the case a hard-coded /api cannot answer.
		{"moved", "/v1", "http://127.0.0.1:8099/v1/customers"},
		// Root-mounted: the prefix contributes nothing, and the tail's own
		// leading slash must not double up into "//customers".
		{"root", "", "http://127.0.0.1:8099/customers"},
		// A trailing slash is the same mount, not "/api//customers".
		{"trailing slash", "/api/", "http://127.0.0.1:8099/api/customers"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := readyURLSession(c.prefix).readyURL()
			if got != c.want {
				t.Fatalf("ready URL with prefix %q = %q, want %q", c.prefix, got, c.want)
			}
			if strings.Contains(strings.TrimPrefix(got, "http://"), "//") {
				t.Fatalf("ready URL %q carries a doubled slash", got)
			}
		})
	}
}

// TestLaravelManifestsProbeTheirOwnMountedPrefix is the manifest half: the
// shipped ready_url must interpolate transport.api_prefix instead of naming a
// prefix of its own. The first assertion alone cannot prove that (a literal
// /api also passes while the prefix is /api), so the prefix is then moved to
// /v1 and the probe must follow — that is the variable change a hard-coded
// path fails.
func TestLaravelManifestsProbeTheirOwnMountedPrefix(t *testing.T) {
	for _, dir := range []string{"../../templates/laravel", "../../templates/laravel-cap"} {
		t.Run(dir, func(t *testing.T) {
			target, err := render2.LoadTarget(dir)
			if err != nil {
				t.Fatalf("load target %s: %v", dir, err)
			}
			if target.Runtime == nil {
				t.Fatalf("%s declares no runtime; the probe cannot be exercised", dir)
			}
			session := &runtimeSession{target: target, rt: target.Runtime, port: "8099", repo: "/repo"}

			// The declared mount, whatever it is, is where the probe goes.
			if got, want := session.readyURL(), "http://127.0.0.1:8099"+target.TransportURL("/customers"); got != want {
				t.Fatalf("%s ready URL = %q, want %q (transport.api_prefix = %q)",
					dir, got, want, target.Transport.APIPrefix)
			}
			// Move the one input and re-expand: a literal prefix in the
			// manifest stays at /api here and fails this assertion.
			target.Transport.APIPrefix = "/v1"
			if got, want := session.readyURL(), "http://127.0.0.1:8099/v1/customers"; got != want {
				t.Fatalf("%s ready URL does not follow transport.api_prefix: got %q, want %q — "+
					"a literal prefix in ready_url leaves the probe on a path nothing mounted",
					dir, got, want)
			}
		})
	}
}

// TestGinReadyURLIsUnchanged guards the deliberate outlier: gin's probe is
// its own /healthz route, not a mounted API path, so no prefix applies to it.
func TestGinReadyURLIsUnchanged(t *testing.T) {
	target, err := render2.LoadTarget("../../templates/gin")
	if err != nil {
		t.Fatalf("load gin target: %v", err)
	}
	if target.Runtime == nil {
		t.Fatal("gin declares no runtime")
	}
	session := &runtimeSession{target: target, rt: target.Runtime, port: "8099", repo: "/repo"}
	if got, want := session.readyURL(), "http://127.0.0.1:8099/healthz"; got != want {
		t.Fatalf("gin ready URL = %q, want %q", got, want)
	}
}
