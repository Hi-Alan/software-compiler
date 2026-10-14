package compile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/lower"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"github.com/Alan/SoftwareCompiler/internal/trace"
	"gopkg.in/yaml.v3"
)

// Pipeline selects the compiler pipeline. PipelineV1 is the shipped v1
// pipeline (pass → tir → render); PipelineV2 is the sc-mini-style pipeline
// (CapIR → internal/lower → internal/tir2) that lands across the S3a batches
// and switches at S3d. Since S3a-1 the v2 pipeline emits the v2 Target IRs
// (backend.ir.v2.yaml / frontend.ir.v2.yaml); since S3b batch 1 it renders
// the backend target, and since the vue batch the frontend target, through
// internal/render/v2 — always on an explicit target request, never by
// default.
const (
	PipelineV1 = "v1"
	PipelineV2 = "v2"
)

// Options controls a compile run.
type Options struct {
	InputDir       string
	OutputDir      string
	TemplatesDir   string // defaults to "templates"
	BackendTarget  string // defaults to "laravel"
	FrontendTarget string // defaults to "vue-tdesign"
	// Pipeline selects v1 (default, empty string counts as v1) or v2. v2
	// lowers the CapIR to the v2 TIR, writes the .v2 IR artifacts and
	// renders the backend target through the v2 renderer (S3b).
	Pipeline string
}

// Result holds compile artifacts.
type Result struct {
	Business   *bir.Document
	Capability *capir.Document
	Backend    *tir.BackendIR
	Frontend   *tir.FrontendIR
	Projection *projection.Projection
	// BackendV2 / FrontendV2 are the v2 Target IRs; non-nil when Pipeline is
	// v2.
	BackendV2   *tir2.Backend  `yaml:"-"`
	FrontendV2  *tir2.Frontend `yaml:"-"`
	Diagnostics []diagnostic.Diagnostic
}

// CheckResult is the BM Spec result before Target lowering.
type CheckResult struct {
	Business    *bir.Document
	Capability  *capir.Document
	Diagnostics []diagnostic.Diagnostic
	enrichment  *pass.Enrichment
}

// NormalizeResult is the strict parse and Normalize output before relation
// validation or Pattern expansion.
type NormalizeResult struct {
	Business    *bir.Document
	Diagnostics []diagnostic.Diagnostic
}

// Run loads Business IR, runs passes, writes Target IR, and renders code.
func Run(opts Options) (*Result, error) {
	if opts.Pipeline == "" {
		opts.Pipeline = PipelineV2
	}
	switch opts.Pipeline {
	case PipelineV1:
		// shipped pipeline, runs below
	case PipelineV2:
		// The v2 pipeline shares the front half (Normalize → relation
		// validation → Pattern expansion) and lowers the CapIR into the v2
		// Target IRs. It renders nothing yet (S3b).
		return runV2(opts)
	default:
		return nil, fmt.Errorf("unknown pipeline %q (allowed: v1, v2)", opts.Pipeline)
	}
	if opts.TemplatesDir == "" {
		opts.TemplatesDir = "templates"
	}
	if opts.BackendTarget == "" {
		opts.BackendTarget = "laravel"
	}
	if opts.FrontendTarget == "" {
		opts.FrontendTarget = "vue-tdesign"
	}

	outputDir, err := validateOutputDir(opts.OutputDir, opts.InputDir, opts.TemplatesDir)
	if err != nil {
		return nil, err
	}

	if err := pipeline.DiscoverTargets(opts.TemplatesDir); err != nil {
		return nil, fmt.Errorf("discover targets: %w", err)
	}

	backendRenderer, err := render.LookupBackend(opts.BackendTarget)
	if err != nil {
		return nil, err
	}
	frontendRenderer, err := render.LookupFrontend(opts.FrontendTarget)
	if err != nil {
		return nil, err
	}

	doc, cap, backend, frontend, proj, diagnostics, err := runPasses(opts.InputDir, pass.LowerOptions{
		BackendTarget:  opts.BackendTarget,
		FrontendTarget: opts.FrontendTarget,
	})
	if err != nil {
		return &Result{Diagnostics: diagnostics}, err
	}

	stagingDir, err := newStagingDir(outputDir)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(stagingDir)

	irDir := filepath.Join(stagingDir, "ir")
	if err := os.MkdirAll(irDir, 0o755); err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(irDir, "diagnostics.json"), diagnostics); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "business.ir.normalized.yaml"), doc); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "conformance.yaml"), buildinfo.CurrentDeclaration()); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "capability.ir.yaml"), cap); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "backend.ir.yaml"), backend); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "frontend.ir.yaml"), frontend); err != nil {
		return nil, err
	}
	if proj != nil {
		if err := writeYAML(filepath.Join(irDir, "data.projection.yaml"), proj); err != nil {
			return nil, err
		}
	}

	backendOut := filepath.Join(stagingDir, "backend")
	frontendOut := filepath.Join(stagingDir, "frontend")

	if err := backendRenderer.Render(backend, backendOut, opts.TemplatesDir); err != nil {
		return nil, fmt.Errorf("%s render: %w", opts.BackendTarget, err)
	}
	if err := frontendRenderer.Render(frontend, frontendOut, opts.TemplatesDir); err != nil {
		return nil, fmt.Errorf("%s render: %w", opts.FrontendTarget, err)
	}

	// Developer-owned files survive the build. A path counts as developer-owned
	// if the target's overlay registry declares it, or if a previous build
	// recorded it as once — a declaration that disappears must not turn a
	// developer's file back into a generated one. They are carried into staging
	// before the new log is written, so a preserved file and a freshly rendered
	// one are told apart by the log rather than by their contents.
	oncePaths, err := declaredOnceOutputs(opts, backendRenderer.Name(), frontendRenderer.Name())
	if err != nil {
		return nil, err
	}
	previous, err := readOutputManifest(outputDir)
	if err != nil {
		return nil, err
	}
	for path := range oncePathsFromManifest(previous) {
		oncePaths[path] = true
	}
	preserved, err := preserveOnceFiles(stagingDir, outputDir, oncePaths)
	if err != nil {
		return nil, err
	}

	manifest, err := buildOutputManifest(stagingDir, oncePaths, preserved)
	if err != nil {
		return nil, err
	}
	if err := writeOutputManifest(stagingDir, manifest); err != nil {
		return nil, err
	}
	if note := describeMissingOnceOutputs(manifest, oncePaths); note != "" {
		fmt.Fprintf(os.Stderr, "scc: %s\n", note)
	}

	if err := publishStagingDir(stagingDir, outputDir); err != nil {
		return nil, err
	}
	stagingDir = ""

	return &Result{
		Business: doc, Capability: cap, Backend: backend, Frontend: frontend,
		Projection: proj, Diagnostics: diagnostics,
	}, nil
}

// runV2 executes the v2 pipeline (S3a): the shared front half — Normalize,
// relation validation, Pattern expansion, the same Check the v1 pipeline
// runs — produces the Capability IR, the Kernel builds its input contract,
// and internal/lower turns the document into the v2 Target IRs.
//
// Since S3b batch 1 the v2 pipeline also renders through internal/render/v2:
// v2 targets are discovered separately from v1 (templates/*.v2 directories,
// keyed by the manifest's name — never the directory name), the rendered
// trees land in the same staging tree, and the output is published through
// the S2b writer path (preserve once files, manifest, atomic publish). The
// backend renders on an explicit backend target request, the frontend on an
// explicit frontend target request; without one, the absence of the tree is
// reported, never silent.
func runV2(opts Options) (*Result, error) {
	// Pipeline contract (S3a-0 report §2.1 decision B; lead ruling 2026-10-05):
	// without an explicit backend target the v2 pipeline is target-independent —
	// it lowers to the .v2 IR and stops, touching no templates directory at all.
	// Rendering is the product of an explicit target request, never a default:
	// the previous silent "laravel" default broke the T0-layer IR golden tests
	// (TestV2IRGolden and the conformance v2 closed-set tests compile without a
	// target and must not pay for template discovery).
	renderBackend := opts.BackendTarget != ""
	if renderBackend && opts.TemplatesDir == "" {
		opts.TemplatesDir = "templates"
	}
	outputDir, err := validateOutputDir(opts.OutputDir, opts.InputDir, "")
	if err != nil {
		return nil, err
	}

	check, err := Check(opts.InputDir)
	if err != nil {
		return &Result{Diagnostics: check.Diagnostics}, err
	}
	// The input contract is the only sanctioned field/relation source for the
	// v2 lowering (S3-0 §7.1.2): it is built Kernel-side from the BIR so the
	// lower never reads the Business IR. The unit tables were already
	// validated during load (bir validate); the no-op callback matches the
	// established re-derivation pattern (pass/lower.go's own table build).
	tables := bir.ValidateUnitTables(check.Business, func(string, diagnostic.Severity, string, string) {})
	check.Capability.InputContract = pass.BuildInputContract(check.Business, tables)
	// The DP (L2 read contracts, L3 request surfaces) derives before Lower
	// and Lower consumes it (S3c): the read shape joins the DP's key lists
	// and the endpoints copy the request surfaces. Deriving here — once, in
	// the projection package — is what keeps the two from disagreeing.
	//
	// The L2 read shape is PS-derived (R12 wiring). The owner's ruling: BIR is
	// the business substrate and the PS is the product design — the PS decides
	// what a page shows, so it decides what the API must return. A response
	// shape nobody declared is how phantom keys and silent drift get in, so
	// the key sets are the UNION OF WHAT THE VIEWS GRANT
	// (projection.DeriveV2FromPS, which mirrors sc-mini's
	// internal/pass/wire_readshape.go), not the input contract's full field
	// table.
	//
	// ⛔ The no-PS fallback is a DESIGN RULE, not a degradation: sc-mini
	// states it as "an endpoint no view consumes falls back to the full model
	// key set, so an API surface that outlives its screens keeps its shape
	// instead of collapsing". DeriveV2FromPS applies that fallback per
	// endpoint internally, and DeriveV2 stays the whole-input fallback for an
	// input that carries no presentation.yaml at all — so DeriveV2 is NOT
	// deprecated and must NOT be deleted.
	//
	// ⚠️ One thing this wiring does NOT do: it does not populate the DP's L1
	// `views:` section. DeriveV2FromPS derives L2/L3 only; L1 stays empty,
	// which is what `dp:l1` on the frontend pending list already says.
	//
	// The PS **is** a build-fatal gate on the v2 path (owner's R18 ruling).
	// This was previously recorded as an open hole: v2 loaded the PS and threw
	// the validation diagnostics away, so an input that fails validateStructure
	// still lowered — leaving the read shape on whatever the baseline gave it.
	// The gate now mirrors v1's (runPasses: the PS diagnostics join the
	// pipeline's and an error fails the build), so the one pipeline that is
	// the CLI default (cmd/scc's `pipeline := compile.PipelineV2`) can no
	// longer compile a presentation spec it has already declared invalid.
	// Absent presentation.yaml stays non-fatal: LoadFromDir reports found=false
	// with no diagnostics, so "no PS" keeps driving the UI from BIR alone.
	spec, found, psDiags, perr := presentation.LoadFromDir(opts.InputDir)
	if perr != nil {
		return &Result{Diagnostics: append(check.Diagnostics, diagnostic.FromError(perr)...)}, perr
	}
	check.Diagnostics = append(check.Diagnostics, psDiags...)
	if diagnostic.HasErrors(check.Diagnostics) {
		return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
	}
	var proj *projection.Projection
	var pdiags []diagnostic.Diagnostic
	if found && spec != nil {
		proj, pdiags = projection.DeriveV2FromPS(check.Capability, spec)
	} else {
		proj, pdiags = projection.DeriveV2(check.Capability)
	}
	check.Diagnostics = append(check.Diagnostics, pdiags...)
	if diagnostic.HasErrors(check.Diagnostics) {
		return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
	}
	backend, frontend, err := lower.Lower(check.Capability, proj)
	if err != nil {
		diags := append(check.Diagnostics, diagnostic.FromError(err)...)
		return &Result{Diagnostics: diags}, err
	}
	// X6 (R50 slices A/B/C, R53 slice D): project the Presentation Spec facts
	// whose v2 carriers exist — the list-column label override (ps:label), the
	// form field order (ps:form-order), the plain list-column emphasis
	// (ps:emphasis), the form field-group blocks (ps:blocks) and the composed
	// list column with its Format/Parts/CellExpr carrier (ps:compose). Mirrors
	// v1's presentation.Project (runPasses, compile.go:639), which runs after
	// Lower for the same reason: it rewrites the frontend IR the lowering just
	// produced. Runs before wire.Wire so the L4 contract reads the projected
	// page surface (a composed column's row keys are its Parts).
	//
	// The remaining PS capabilities stay pending: ps:overlay and
	// ps:interaction have no v2 carrier, so ProjectV2 overlays only what it
	// can and leaves the rest to the frontend pending list.
	//
	// ProjectV2 now also cross-checks a composed column's Parts against the
	// entity's fields (PRES-002, mirroring v1 spec.go:391-396) — an unknown
	// Part is an error and the column is skipped, never spliced half-filled
	// into the IR.
	//
	// The R18 gate above only validated the PS against ITSELF. ProjectV2 now
	// cross-checks the form field names it is about to consume against the BIR
	// page — a name that matches nothing would otherwise be projected as a
	// zero-valued field with no diagnostic (an error that does not error). Its
	// PRES-002 diagnostics join the pipeline's and fail the build, exactly as
	// the R18 gate does: the CLI-default pipeline must not compile a
	// presentation spec it has already declared invalid — and a PS naming an
	// unknown field is precisely the invalid PS v1's Project rejects.
	if found {
		check.Diagnostics = append(check.Diagnostics, presentation.ProjectV2(frontend, spec)...)
		if diagnostic.HasErrors(check.Diagnostics) {
			return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
		}
	}
	// Declared-but-unexecuted strong semantics (S3a-5 §4 item 3): parameter
	// declarations naming runtime behaviors the v2 pipeline does not execute
	// surface as KERN-017 warnings — carried, never silently dropped, and
	// never left to a pending-list entry a completion claim could gloss
	// over. Warnings do not stop the compile.
	check.Diagnostics = append(check.Diagnostics, lower.DeclaredButUnexecuted(check.Capability)...)
	// L4 (S3c): the wire contract derives after Lower, from the DP and the
	// two lowered IRs, read-only. It lands in the projection document's
	// `wire` section and never flows back into the IRs. The composition's
	// cross-check diagnostics (WIRE-001: a composed source no backend route
	// implements) join the pipeline's diagnostics — the build fails on them
	// like any other error.
	contract, wdiags, err := wire.Wire(proj, backend, frontend)
	if err != nil {
		diags := append(check.Diagnostics, diagnostic.FromError(err)...)
		return &Result{Diagnostics: diags}, err
	}
	check.Diagnostics = append(check.Diagnostics, wdiags...)
	// The action face of the wire contract (RFC-0020 §4.3, S5b-B batch 3):
	// the L4 routes and call-site faces derive from the Canonical Action
	// Contracts — the truth source; EndpointCap.Actions is the
	// derived-compatibility field §4.4 downgrades. Its composability
	// diagnostics (WIRE-001: an action contract with no resource base)
	// join the pipeline's diagnostics the same way the read half's do.
	adiags := wire.AttachActions(contract, check.Capability)
	check.Diagnostics = append(check.Diagnostics, adiags...)
	if diagnostic.HasErrors(check.Diagnostics) {
		return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
	}
	proj.Wire = contract

	stagingDir, err := newStagingDir(outputDir)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(stagingDir)

	irDir := filepath.Join(stagingDir, "ir")
	if err := os.MkdirAll(irDir, 0o755); err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(irDir, "diagnostics.json"), check.Diagnostics); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "business.ir.normalized.yaml"), check.Business); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "capability.ir.yaml"), check.Capability); err != nil {
		return nil, err
	}
	// The DP artifact (S3c): the entities section carries L2+L3. Written on
	// the v2 pipeline because the DP is derived there unconditionally — the
	// v1 artifact stays PS-driven and keeps the same name.
	if err := writeYAML(filepath.Join(irDir, "data.projection.yaml"), proj); err != nil {
		return nil, err
	}
	// The .v2 suffix keeps the two pipelines' IR artifacts from colliding: a
	// v1 golden and a v2 golden never name the same file.
	if err := writeYAML(filepath.Join(irDir, "backend.ir.v2.yaml"), backend); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "frontend.ir.v2.yaml"), frontend); err != nil {
		return nil, err
	}

	// v2 rendering (S3b), only on explicit target requests. The v2 target
	// namespace is separate from v1's: only templates/*.v2 directories are
	// visible here, keyed by the manifest's name. A requested target with no
	// v2 directory is a hard error — the build must not fall back to the v1
	// renderer. The IR-only path above never reaches this code.
	var onceSet, preserved map[string]bool
	if renderBackend || opts.FrontendTarget != "" {
		if opts.FrontendTarget != "" && opts.TemplatesDir == "" {
			opts.TemplatesDir = "templates"
		}
		targets, err := render2.Discover(opts.TemplatesDir)
		if err != nil {
			return nil, err
		}
		var backendRenderer, frontendRenderer *render2.Renderer
		if renderBackend {
			target, ok := targets[opts.BackendTarget]
			if !ok || target.Kind != render2.KindBackend {
				return nil, fmt.Errorf("v2 pipeline: no v2 backend target %q under %s (discovered: %s)",
					opts.BackendTarget, opts.TemplatesDir, strings.Join(render2.Names(targets), ", "))
			}
			backendRenderer, err = render2.New(target)
			if err != nil {
				return nil, fmt.Errorf("v2 target %s: %w", opts.BackendTarget, err)
			}
			backendRenderer.SetWire(contract)
			// The action gate's rings read contract facts the wire face does
			// not carry (RFC-0020 §11, S5b-B batch 6).
			backendRenderer.SetActionContracts(check.Capability)
		}
		if opts.FrontendTarget != "" {
			target, ok := targets[opts.FrontendTarget]
			if !ok || target.Kind != render2.KindFrontend {
				return nil, fmt.Errorf("v2 pipeline: no v2 frontend target %q under %s (discovered: %s)",
					opts.FrontendTarget, opts.TemplatesDir, strings.Join(render2.Names(targets), ", "))
			}
			frontendRenderer, err = render2.New(target)
			if err != nil {
				return nil, fmt.Errorf("v2 target %s: %w", opts.FrontendTarget, err)
			}
			frontendRenderer.SetWire(contract)
		}

		// The S2b writer path: once-declared outputs are expanded against the
		// IR first, the previous build's developer-owned files are carried into
		// staging, and only then does the render run — its once writes seed
		// nothing that a developer already owns.
		var oncePaths []string
		if backendRenderer != nil {
			paths, err := backendRenderer.OnceOutputs(backend)
			if err != nil {
				return nil, err
			}
			oncePaths = append(oncePaths, paths...)
		}
		if frontendRenderer != nil {
			paths, err := frontendRenderer.OnceOutputsFrontend(frontend, backend)
			if err != nil {
				return nil, err
			}
			oncePaths = append(oncePaths, paths...)
		}
		onceSet = make(map[string]bool, len(oncePaths))
		for _, p := range oncePaths {
			onceSet[p] = true
		}
		preserved, err = preserveOnceFiles(stagingDir, outputDir, onceSet)
		if err != nil {
			return nil, err
		}
		writer := render2.NewWriter(stagingDir)
		if backendRenderer != nil {
			if _, err := backendRenderer.RenderBackend(backend, writer); err != nil {
				return nil, fmt.Errorf("v2 %s render: %w", opts.BackendTarget, err)
			}
		}
		if frontendRenderer != nil {
			if _, err := frontendRenderer.RenderFrontend(frontend, backend, writer); err != nil {
				return nil, fmt.Errorf("v2 %s render: %w", opts.FrontendTarget, err)
			}
		} else {
			// No frontend request: backend-only or IR-only. Reported, never
			// silent — the missing tree is a pipeline state, not an accident.
			fmt.Fprintf(os.Stderr, "scc: v2 pipeline: no frontend target requested; the frontend tree was not rendered\n")
		}
	}

	// Both branches publish through the same S2b staging path; the IR-only
	// branch carries an empty once set, so every record is ModeGenerated.
	manifest, err := buildOutputManifest(stagingDir, onceSet, preserved)
	if err != nil {
		return nil, err
	}
	if err := writeOutputManifest(stagingDir, manifest); err != nil {
		return nil, err
	}
	if note := describeMissingOnceOutputs(manifest, onceSet); note != "" {
		fmt.Fprintf(os.Stderr, "scc: %s\n", note)
	}
	if err := publishStagingDir(stagingDir, outputDir); err != nil {
		return nil, err
	}
	stagingDir = ""

	return &Result{
		Business: check.Business, Capability: check.Capability,
		BackendV2: backend, FrontendV2: frontend,
		Projection:  proj,
		Diagnostics: check.Diagnostics,
	}, nil
}

// ExpandOnly runs through Expand Pass and returns Capability IR (for tests).
func ExpandOnly(inputDir string) (*capir.Document, error) {
	result, err := Check(inputDir)
	if err != nil {
		return nil, err
	}
	return result.Capability, nil
}

// Check executes BM Spec Normalize, relation validation, and
// Pattern Expand stages without Target lowering or rendering.
func Check(inputDir string) (*CheckResult, error) {
	result := &CheckResult{}
	normalized, err := Normalize(inputDir)
	result.Diagnostics = normalized.Diagnostics
	if err != nil {
		return result, err
	}
	result.Business = normalized.Business
	enrichment, err := pass.RelationPass(result.Business)
	if err != nil {
		result.Diagnostics = append(result.Diagnostics, diagnostic.FromError(err)...)
		return result, err
	}
	result.enrichment = enrichment
	capability, err := pass.ExpandPass(result.Business, pattern.DefaultRegistry())
	if err != nil {
		diags := diagnostic.FromError(err)
		if len(diags) == 0 {
			diags = []diagnostic.Diagnostic{passDiagnostic(err)}
		}
		result.Diagnostics = append(result.Diagnostics, diags...)
		return result, &diagnostic.Error{Diagnostics: result.Diagnostics}
	}
	result.Capability = capability
	return result, nil
}

var passDiagnosticCode = regexp.MustCompile(`\(([A-Z][A-Z0-9-]+)\)`)

func passDiagnostic(err error) diagnostic.Diagnostic {
	code := "PROC-002"
	matches := passDiagnosticCode.FindAllStringSubmatch(err.Error(), -1)
	if len(matches) != 0 {
		code = matches[len(matches)-1][1]
	}
	return diagnostic.Diagnostic{
		Code: code, Severity: diagnostic.SeverityError,
		Message: err.Error(), Location: "$", Source: trace.DocumentElement("business.ir.yaml"),
	}
}

// Normalize strictly parses Business IR and applies versioned defaults.
func Normalize(inputDir string) (*NormalizeResult, error) {
	result := &NormalizeResult{}
	doc, diagnostics, err := bir.LoadFromDirWithDiagnostics(inputDir)
	result.Diagnostics = diagnostics
	if err != nil {
		return result, err
	}
	if err := pass.NormalizePass(doc); err != nil {
		return result, err
	}
	result.Business = doc
	return result, nil
}

// LowerOnly runs passes and returns Target IR without rendering (for tests).
func LowerOnly(inputDir string) (*tir.BackendIR, *tir.FrontendIR, error) {
	return LowerOnlyWithTargets(inputDir, "laravel", "vue-tdesign")
}

// LowerOnlyWithTargets runs passes with explicit target names.
func LowerOnlyWithTargets(inputDir, backendTarget, frontendTarget string) (*tir.BackendIR, *tir.FrontendIR, error) {
	_, _, backend, frontend, _, _, err := runPasses(inputDir, pass.LowerOptions{
		BackendTarget:  backendTarget,
		FrontendTarget: frontendTarget,
	})
	return backend, frontend, err
}

// ProjectionOnly derives the Data Projection without rendering (for tests).
// Returns nil when no presentation.yaml is present (DP is PS-driven).
func ProjectionOnly(inputDir string) (*projection.Projection, error) {
	_, _, _, _, proj, _, err := runPasses(inputDir, pass.LowerOptions{})
	return proj, err
}

func runPasses(inputDir string, opts pass.LowerOptions) (*bir.Document, *capir.Document, *tir.BackendIR, *tir.FrontendIR, *projection.Projection, []diagnostic.Diagnostic, error) {
	check, err := Check(inputDir)
	if err != nil {
		return nil, nil, nil, nil, nil, check.Diagnostics, err
	}

	// DP is derived before Lower because Lower consumes it: the per-entity
	// authorization-restricted set shapes the resource, so deriving afterwards
	// would mean Lower classifies grants itself and the two could disagree.
	//
	// The entities section is built from CapIR alone, so it exists whether or
	// not a PS is present — a readable_by-restricted field must be cropped
	// from the resource shape on the no-PS path too.
	spec, found, pdiags, perr := presentation.LoadFromDir(inputDir)
	if perr != nil {
		return nil, nil, nil, nil, nil, check.Diagnostics, perr
	}
	diagnostics := check.Diagnostics
	if diagnostics == nil {
		diagnostics = []diagnostic.Diagnostic{}
	}
	diagnostics = append(diagnostics, pdiags...)
	if diagnostic.HasErrors(diagnostics) {
		return nil, nil, nil, nil, nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
	}
	proj, ddiags := deriveProjection(spec, check.Business, check.Capability)
	diagnostics = append(diagnostics, ddiags...)
	// DP's errors are held back until after Lower and presentation.Project.
	// Deriving DP first is what lets Lower consume it, but DP and the
	// presentation validator check overlapping conditions against different
	// sources of truth (BIR entity fields vs. the generated page surface), and
	// a field declared in neither trips both. Returning here would report only
	// the DP code and silently drop PRES-002 for a case that has always
	// reported it — a diagnostic-behavior change this stage must not make.
	// Nothing publishes either way: runPasses still returns an error below.

	backend, frontend, err := pass.LowerToTargetPass(check.Business, check.enrichment, check.Capability, proj, opts)
	if err != nil {
		diagnostics = append(diagnostics, diagnostic.FromError(err)...)
		return nil, nil, nil, nil, nil, diagnostics, err
	}

	// X6: project the Presentation Spec (if present) onto the frontend IR.
	// Absent presentation.yaml leaves BIR in full control. This runs after
	// Lower because it rewrites the frontend IR Lower just produced.
	// Done here so both Run and LowerOnly see the projection.
	if found {
		diagnostics = append(diagnostics, presentation.Project(frontend, spec)...)
		if diagnostic.HasErrors(diagnostics) {
			return nil, nil, nil, nil, nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
		}
		return check.Business, check.Capability, backend, frontend, proj, diagnostics, nil
	}

	// No PS: the views section stays empty, so no data.projection.yaml is
	// written (the artifact is PS-driven). The entities aggregate was still
	// derived and still shaped the resource above.
	return check.Business, check.Capability, backend, frontend, nil, diagnostics, nil
}

// deriveProjection materializes the Data Projection: the L2 per-entity
// authorization aggregate plus the L1 per-view consumption set intersected
// with it.
//
// The authorization input comes from projection's single bridge from CapIR
// (see projection.AuthorizationFromCapIR) — this function builds no
// authorization semantics of its own, so the view-level crop, the
// resource-level crop and the runtime filter can never disagree about what is
// restricted.
func deriveProjection(spec *presentation.Spec, doc *bir.Document, cap *capir.Document) (*projection.Projection, []diagnostic.Diagnostic) {
	auth := projection.AuthorizationFromCapIR(cap.Entities)
	known := projection.KnownFields{}
	for _, e := range doc.Entities {
		set := make(map[string]bool, len(e.Fields))
		for _, f := range e.Fields {
			set[f.Name] = true
		}
		known[e.Name] = set
	}
	return projection.Derive(spec, auth, known)
}

// DeclaredOnceOutputs returns the developer-owned paths both targets declare in
// their overlay registries, as paths under the output root.
//
// It is exported so a caller can inspect ownership without running a build: the
// declarations are the contract S3b's registry loader and S5's service emission
// have to satisfy, and being able to read them directly is what makes that
// contract checkable.
func DeclaredOnceOutputs(templatesDir, backendName, frontendName string) ([]string, error) {
	paths, err := declaredOnceOutputs(Options{TemplatesDir: templatesDir}, backendName, frontendName)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(paths))
	for path := range paths {
		out = append(out, path)
	}
	sort.Strings(out)
	return out, nil
}

// declaredOnceOutputs collects the developer-owned paths both targets declare in
// their overlay registries, keyed by path under the output root.
func declaredOnceOutputs(opts Options, backendName, frontendName string) (map[string]bool, error) {
	paths := map[string]bool{}
	for _, target := range []struct {
		name string
		kind pipeline.Kind
	}{
		{backendName, pipeline.KindBackend},
		{frontendName, pipeline.KindFrontend},
	} {
		declared, err := pipeline.OnceOutputsForTarget(opts.TemplatesDir, target.name, target.kind)
		if err != nil {
			return nil, err
		}
		for _, relative := range declared {
			paths[relative] = true
		}
	}
	return paths, nil
}

func writeYAML(path string, v any) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
