# SRA Schema

Portable authorization schema and golden fixtures for cross-language conformance.

| Path | Purpose |
|------|---------|
| `schemas/` | JSON Schema for abilities, stakeholders, state constraints |
| `golden/` | YAML fixtures: user×record×ability → allow+paths |

PHP implementation: [`packages/sra-laravel`](../sra-laravel).

## Go golden runner

From repository root:

```bash
go test ./internal/sra/golden/...
go run ./cmd/sra-golden packages/sra-schema
```

Validates:

1. `schemas/ability-metadata.schema.json` is parseable and has `abilities`
2. Every `golden/*.yaml` loads and each case has an `id`
