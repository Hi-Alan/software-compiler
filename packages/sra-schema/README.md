# SRA Schema

Portable authorization schema and golden fixtures for cross-language conformance.

| Path | Purpose |
|------|---------|
| `schemas/` | JSON Schema for abilities, stakeholders, state constraints |
| `golden/` | YAML fixtures: user×record×ability → allow+paths |

PHP implementation: [`packages/sra-laravel`](../sra-laravel).
