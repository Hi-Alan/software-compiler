# SRA Schema

Portable authorization schema and golden fixtures for cross-language **structure** checks.

| Path | Purpose |
|------|---------|
| `schemas/ability-metadata.schema.json` | JSON Schema（含 abilities；stakeholders / state constraints 等为嵌套字段描述，非独立 schema 文件） |
| `golden/` | YAML fixtures：user×record×ability 等结构化用例 |

PHP 实现：[`packages/sra-laravel`](../sra-laravel)。

## Go golden runner

From repository root:

```bash
go test ./internal/sra/golden/...
go run ./cmd/sra-golden packages/sra-schema
```

Validates:

1. `schemas/ability-metadata.schema.json` is parseable and has `abilities`
2. Every `golden/*.yaml` loads and each case has an `id`

**Does not** execute authorization decisions. PHPUnit in `sra-laravel` does not yet consume these golden files for semantic parity.
