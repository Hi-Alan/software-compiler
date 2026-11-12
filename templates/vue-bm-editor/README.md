# vue-bm-editor

`vue-bm-editor` is a normal v2 frontend target. It is built through the standard
compiler pipeline:

```bash
GOCACHE=/tmp/scc-regress/gocache go run ./cmd/scc compile examples/bm-editor-ui \
  -o /tmp/scc-bm-editor-target-probe \
  --backend gin --frontend vue-bm-editor --pipeline v2
```

`scc compile-editor-ui` is only a build wrapper around this same `compile.Run`
pass: it renders the target, runs Vite in its temporary output, and embeds the
result. It is not a second renderer and never falls back to the legacy UI.

`examples/bm-editor-ui/business.ir.yaml` and `presentation.yaml` are the BIR/PS
inputs for the editor tool's own application model. `scc compile` lowers them
through `BIR → CapIR → TIR` and renders this target with the generic v2 driver.
The IR artifacts are written to `ir/*.yaml` in the output root.

`skeleton/app/` is the developer-owned Vue/Vite shell. This target copies that
clean subtree to `frontend/`, then app-scoped overlays derive two generated
files from Target IR:

- `frontend/src/generated/editor-manifest.json` — app name/title, menus,
  routes, landing path, and page list.
- `frontend/src/generated/editor-routes.ts` — the same route facts as typed
  TypeScript exports, including `appTitle`, `routes`, `landing`, and
  `landingPath`.

No business vocabulary is hardcoded in the Vue shell or overlays. The generic
frontend context supplies `.App`, `.Menus`, `.Routes`, and `.LandingPath`; the
Jet templates serialize those facts deterministically in IR order. `target.yaml`
declares the output slots and vocabulary, `overlays/registry.yaml` declares the
overlay/fragment tables, and `overlays/*.jet` contains the actual emitters.

`scc compile-editor-ui` is the production build chain for the embedded editor:
it stages `skeleton/app` together with these generated declarations, then builds
and embeds the resulting Vue app. It consumes the same compiler-generated
manifest/routes rather than running a parallel UI-generation path.

The copied skeleton root is deliberately `skeleton/app`, not `skeleton`, so
local `node_modules/` and `dist/` residue under `skeleton/` is never copied into
the generated frontend tree.
