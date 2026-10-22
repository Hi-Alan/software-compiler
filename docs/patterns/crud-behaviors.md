# CRUD Behaviors Pattern

> **Doc-status:** living-spec
> **As-of:** 2026-10-19
> **Authority:** yes（`crud-behaviors` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-draft` (cap-audit batch 4.1)  
> Registry: [`patterns/registry/crud-behaviors.yaml`](../../patterns/registry/crud-behaviors.yaml)

## 用途

与 `crud` 正交的删除语义、系统字段与乐观锁等纪律。见 `internal/pattern/crud_behaviors.go`。
