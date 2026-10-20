package compile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/i18n"
	"github.com/Alan/SoftwareCompiler/internal/lower"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
	"gopkg.in/yaml.v3"
)

// Pipeline selects the compiler pipeline. PipelineV2 is the sc-mini-style
// pipeline (CapIR → internal/lower → internal/tir) that lands across the S3a
// batches and is the only pipeline since S3d batch B removed the v1 pipeline.
// Since S3a-1 the v2 pipeline emits the v2 Target IRs (backend.ir.yaml /
// frontend.ir.yaml); since S3b batch 1 it renders the backend target, and
// since the vue batch the frontend target, through internal/render/v2 — always
// on an explicit target request, never by default.
const (
	PipelineV2 = "v2"
)

// Options controls a compile run.
type Options struct {
	InputDir       string
	OutputDir      string
	TemplatesDir   string // defaults to "templates"
	BackendTarget  string // empty = lowering only, no backend render
	FrontendTarget string // empty = no frontend render
	// Pipeline selects the compile pipeline. The empty string and any other
	// value both run the v2 pipeline; the v1 pipeline was removed at S3d
	// batch B.
	Pipeline string
}

// Result holds compile artifacts.
type Result struct {
	Business   *bir.Document
	Capability *capir.Document
	Projection *projection.Projection
	// BackendV2 / FrontendV2 are the v2 Target IRs emitted by the v2 pipeline.
	BackendV2   *tir.Backend  `yaml:"-"`
	FrontendV2  *tir.Frontend `yaml:"-"`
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

// Run loads Business IR, runs passes, writes Target IR, and renders code. The
// v1 pipeline was removed at S3d batch B; every compile now runs the v2
// pipeline (CapIR → internal/lower → internal/tir, rendering through
// internal/render/v2 on explicit target requests).
func Run(opts Options) (*Result, error) {
	if opts.Pipeline == "" {
		opts.Pipeline = PipelineV2
	}
	if opts.Pipeline != PipelineV2 {
		return nil, fmt.Errorf("unknown pipeline %q: only %q is supported since the v1 pipeline was removed", opts.Pipeline, PipelineV2)
	}
	return runV2(opts)
}

// runV2 executes the v2 pipeline (S3a): the shared front half — Normalize,
// relation validation, Pattern expansion, the same Check the v1 pipeline
// runs — produces the Capability IR, the Kernel builds its input contract,
// and internal/lower turns the document into the v2 Target IRs.
//
// Since S3b batch 1 the v2 pipeline also renders through internal/render/v2:
// v2 targets are discovered separately from v1 (templates/* directories,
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
	// Interaction Expand (S6a batch 1, 00-decisions §8 pipeline order:
	// PS Load → Interaction Expand → DP Derive → Lower → DP Wire → Render).
	//
	// It runs HERE, before the DP, and that position is load-bearing rather than
	// conventional: the rule-bound class resolves `binding` against the BIR and
	// the pure-presentation class resolves its slots against the view, so both
	// need a PS that has already passed validateStructure and a BIR that is
	// already in hand. Running it after the DP would make the expansion a second
	// reader of a projection it was supposed to inform — and the DP would have
	// already decided the view's consumption set without knowing which slots a
	// relation needs, so a relation targeting a slot the view does not list would
	// have been cropped away silently instead of reported.
	//
	// Its diagnostics join the pipeline's and fail the build like any other
	// error, for the same reason the R18 gate above does: a relation the
	// compiler has already declared unresolvable must not lower into a shell that
	// silently does nothing.
	relations, idiags := presentation.ExpandInteractions(spec, check.Business)
	check.Diagnostics = append(check.Diagnostics, idiags...)
	// Layout Expand (S6a batch 2, 00-decisions §8). It sits HERE for the same
	// reason the Interaction Expand above does and not later: layout is a
	// PRESENTATION-side declaration whose refusals are about the declaration
	// itself (PRES-051..055, PRES-018/019), so it needs the validated PS and
	// nothing from the DP. Running it after the DP would make a malformed page
	// region tree cost a full derive-and-lower cycle before anyone learns the
	// page has two $main markers.
	layouts, ldiags := presentation.ExpandLayouts(spec)
	check.Diagnostics = append(check.Diagnostics, ldiags...)
	// Every accepted advisory emits one info-grade notice (§2.3.3 restriction
	// 4: "advisory does not take effect silently"). The code is PRES-070,
	// assigned by D-44, and ExpandInteractions emits it per accepted advisory —
	// so it arrives on `idiags` above, not here. Info grade on purpose: the
	// advisory is legal, and only an error may fail the build.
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
		// The cross-slot relations (S6a batch 1) project here rather than in
		// ProjectV2 for a position reason: they are written onto the page AFTER
		// the authorization crop has decided which fields the page carries, so a
		// relation naming a cropped field can be reported instead of emitted
		// against a control that does not exist. The validation half already ran
		// before the DP (the Interaction Expand above); this is only the carrier.
		check.Diagnostics = append(check.Diagnostics, presentation.ProjectRelations(frontend, spec, relations)...)
		if diagnostic.HasErrors(check.Diagnostics) {
			return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
		}
		// The page-region tree (S6a batch 2) projects here beside the relations
		// for the same position reason: it is written onto the page AFTER the
		// authorization crop, so a layout that names a region the page cannot
		// carry is reported against a page that is the one the user gets.
		check.Diagnostics = append(check.Diagnostics, presentation.ProjectLayouts(frontend, spec, layouts)...)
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
	// i18n static track (S6b-B, RFC-0007 §11.1–§11.4). It runs AFTER the PS
	// projections above because the view-scope keys read the labels the
	// projection wrote onto the pages, and BEFORE the wire contract because
	// the derived key set is an input to rendering, not a wire fact.
	//
	// The input corpus is read here and never written: §11.2 forbids the
	// compile / validate path from writing into the input directory, so the
	// sc-mini `.source` lock is deliberately not carried over. The corpus is
	// not part of the product tree either — it lives at `<input>/i18n/`,
	// which is why it cannot be wiped by the publish step.
	var i18nCatalog *i18n.Catalog
	var i18nReport *i18n.Report
	if len(check.Business.Locales) != 0 {
		// C9's DP half: the crop set is read from the projection that Lower
		// itself consumed (projection.CroppedSet), never re-classified here.
		// A field cropped by field authorization therefore loses its label
		// and enum-value keys, and with them every translation of it.
		cropped := map[string]map[string]bool{}
		for _, entity := range check.Business.Entities {
			if set := proj.CroppedSet(entity.Name); len(set) != 0 {
				cropped[entity.Name] = set
			}
		}
		keys := i18n.Derive(check.Business, frontend, cropped)
		var idiags []diagnostic.Diagnostic
		i18nCatalog, i18nReport, idiags = i18n.Load(opts.InputDir, check.Business, keys)
		check.Diagnostics = append(check.Diagnostics, idiags...)
		if diagnostic.HasErrors(check.Diagnostics) {
			return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
		}
		carrier := &tir.I18N{Source: i18nCatalog.Source, Locales: i18nCatalog.Locales, Keys: keys}
		frontend.I18N = carrier
		backend.I18N = carrier
	}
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
	if err := writeYAML(filepath.Join(irDir, "backend.ir.yaml"), backend); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "frontend.ir.yaml"), frontend); err != nil {
		return nil, err
	}
	// The missing-key report (RFC-0007 §11.2): generated, written into the
	// PRODUCT tree (never back into the input corpus directory) and therefore
	// recorded in the manifest by the staging walk. It is written whenever
	// i18n is in use, even when nothing is missing, so a consumer can rely on
	// its presence instead of guessing from an absent file.
	if i18nCatalog != nil {
		if err := writeJSON(filepath.Join(irDir, "i18n.missing.json"), i18nReport); err != nil {
			return nil, err
		}
	}

	// v2 rendering (S3b), only on explicit target requests. The v2 target
	// namespace is separate from v1's: only templates/* directories are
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
			backendRenderer.SetI18N(i18nCatalog)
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
			frontendRenderer.SetI18N(i18nCatalog)
		}
		// The dynamic i18n track's target half (RFC-0007 §11.6, S6b-B). It
		// runs before any output exists: a target that cannot store a
		// declared `localized_string` field must fail the build, never emit
		// a string column that loses the translations.
		//
		// Judged per REQUESTED target, like the catalog half below. It used to
		// run only for the backend renderer (GAP-010): a frontend-only build
		// requests no backend, so a `localized_string` application compiled
		// with no target ever asked to honour the declaration. The loop stops
		// at the FIRST target that refuses — a build that already fails on
		// the backend keeps exactly the one diagnostic it produced before the
		// frontend arm existed, and keeps seeing it before I18N-013.
		for _, r := range []*render2.Renderer{backendRenderer, frontendRenderer} {
			if r == nil {
				continue
			}
			check.Diagnostics = append(check.Diagnostics, checkI18NTarget(backend, r.Target)...)
			if diagnostic.HasErrors(check.Diagnostics) {
				return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
			}
		}
		// The static track's target half (RFC-0007 §11.8, D-46): a build that
		// declares `locales:` needs a target with somewhere to write the
		// catalogs. Judged per REQUESTED target and before anything is
		// written, so laravel + vue-tdesign is two refusals rather than the
		// first one masking the second. It sits beside checkI18NTarget, after
		// it, so an application that also declares `localized_string` keeps
		// seeing its I18N-010 first.
		if len(check.Business.Locales) != 0 {
			for _, r := range []*render2.Renderer{backendRenderer, frontendRenderer} {
				if r == nil {
					continue
				}
				check.Diagnostics = append(check.Diagnostics, checkI18NTargetCatalog(check.Business.Locales, r.Target)...)
			}
			if diagnostic.HasErrors(check.Diagnostics) {
				return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{Diagnostics: check.Diagnostics}
			}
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
	capability, expandWarns, err := pass.ExpandPass(result.Business, pattern.DefaultRegistry())
	result.Diagnostics = append(result.Diagnostics, expandWarns...)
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
