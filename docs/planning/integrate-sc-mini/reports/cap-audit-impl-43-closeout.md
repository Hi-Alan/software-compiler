# 能力审计 · impl-43 closeout（P1 · STALE-CAP-TARGET-VOCAB-1：schema 与加载器/模板对齐 + 对账刷新）

- **日期**：2026-10-20
- **批次**：波次 6 / impl-43（M/S 面：schema + 一份守门测试 + 对账文本）
- **依据**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md) §4 P1/P2、
  [`CAP-TARGET-VOCAB-review.md`](sc-mini-capability-audit-2026-10-19/CAP-TARGET-VOCAB-review.md) §4 STALE-1
- **范围**：`schemas/target.manifest.schema.yaml`、`internal/render/v2/target_schema_test.go`（新增）、
  `docs/mvp/extending-targets.md` 一句、对账报告；未改模板、未 regen golden、未 commit、未写 memory

## 1. 结论

STALE-1 的原始事实是「schema 与 MVP 文档在立法一套加载器会拒绝的 v1 形状」。v1 两键
（`globals`、`steps`）在 S3d/impl-40 已从 schema 与文档删除；本批补的是**删除之后的
守门**：schema 与 `LoadTarget`、五份官方模板三者现在有机器可检的等值关系，
「已删除」不再只是一行注释。

## 2. 交付

| # | 项 | 路径 | 说明 |
|---|----|------|------|
| 1 | 顶层键闭集 | `schemas/target.manifest.schema.yaml` | 16 键与 `Target` struct 的 yaml tag 集合逐字相同；`additionalProperties: false`（镜像 `KnownFields(true)`）；`required` = `spec/10` §2 的 MUST 集 |
| 2 | 嵌套闭集补全 | 同上 | `language`/`storage`(含 `i18n`/`buckets`/`key_cast`/`link`/`per_avg`/`date_diff_days`)/`numeric`/`action`/`pagination`/`transport`/`service`/`verify[]`/`runtime` 均按 Go struct 声明；`paths` 保持开键（槽名由目标自定） |
| 3 | v1 键处置 | 同上文件头 | 选择「移除 + 显式拒绝」，不选 `deprecated`：加载器对未知顶层键直接 decode 失败，把 `globals`/`steps` 留在 schema 里等于让作者写出必炸的 manifest。头注释写明「禁止回潮」，并澄清 `verify[].steps` 是另一个活键 |
| 4 | 三方一致性守门 | `internal/render/v2/target_schema_test.go` | ① schema 顶层键 == struct tag 集合；② `templates/*/target.yaml` 逐层满足 schema（含嵌套闭集）；③ `globals`/`steps` 负例被 `LoadTarget` 拒绝，基线 manifest 可加载 |
| 5 | 文档一句 | `docs/mvp/extending-targets.md:39` | 补「顶层闭集、嵌套闭集与五份官方模板的一致性由 `target_schema_test.go` 守门」 |
| 6 | 对账刷新 | `cap-audit-index-reconciliation-2026-10-19.md` | §2 表 B 两行改「已闭合」（`GAP-KERN-TYPES-4` 回填 impl-39、`STALE-CAP-TARGET-VOCAB-1` 回填 impl-43）；§2 小计、§3 汇总、§4 P1/P2 行同步；新增 §10 附录 |

## 3. 依据核对

- `spec/10-target-vocabulary.md` §2：16 键闭集；`globals`/`steps` 明示「已废弃、加载器拒绝」。
- `internal/render/v2/target.go:65-118`：`Target` 的 16 个 yaml tag，与 schema `properties` 等值。
- `internal/render/v2/target.go:448` `dec.KnownFields(true)`：未知顶层键与未知嵌套键均拒载。
- 五份模板实测顶层键：`gin`/`laravel`/`laravel-cap` 全 16 键中的后端子集，
  `vue`/`vue-cap` 不含 `storage`/`numeric`/`action`/`service`/`runtime`——与 `spec/10` §2 的
  「后端 MUST / 前端部分」列一致。
- `caps`：模板 `pagination` 段仍同时承载 HTTP 键名与页大小默认值；`spec/10` §4 只约束
  `size_key`/`page_key` 的语义，缺口归 `GAP-CAP-TARGET-VOCAB-5`，不在本批。

## 4. 验收

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# 1) 三方一致性（新守门）
GOMODCACHE=$HOME/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
  go test ./internal/render/v2/ -run 'TestTargetSchema|TestTargetManifests|TestLoadTargetRejectsV1Shape' -count=1
# ok  ... internal/render/v2

# 2) 整个 v2 包不回归
GOMODCACHE=$HOME/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
  go test ./internal/render/v2/ -count=1
# ok

# 3) schema 不再出现 v1 键作为可声明属性
grep -nE '^  (globals|steps):' schemas/target.manifest.schema.yaml
# 无输出

# 4) 模板未被改动
git status --short templates/
# 无输出
```

## 5. 残余（登记，不立案）

1. `driver` 取值仍只在 schema 有 `enum: [generic]`，`LoadTarget` 不校验
   （`GAP-CAP-TARGET-VOCAB-2` 第 4 条）。
2. `skeleton`/`overlays` 在 `spec/10` 属 MUST，但 `LoadTarget` 缺省时静默取同名字
   （`target.go:506-511`）；schema 按规范列 `required`。这是 spec ↔ loader 的差，
   修它属行为变更，另派。
3. 五份模板头注释仍写 `internal/tir2`（`STALE-CAP-TARGET-VOCAB-2`，minor）。
4. `internal/lower/lower.go:329` 的 `onDeleteClosedSet` 仍三值（impl-42 已登记）。
5. JSON Schema 无法表达 `runtime.auth.roles` 需要 `header` 的条件约束；schema 注释已写明，
   加载期仍由 `target.go:502-504` 判定。

## 6. 边界遵守

- 未改 `templates/**` 任何文件，未 regen golden，未改 `internal/**` 生产代码。
- 未 commit，未写 memory。
- 改动仅：`schemas/target.manifest.schema.yaml`、
  `internal/render/v2/target_schema_test.go`（新增）、
  `docs/mvp/extending-targets.md`、对账报告、本 closeout、`PROGRESS.md`、
  `tasks/capability-audit-wave6.md`。
