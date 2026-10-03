# S1：执行父项目 DP 两层计划的 Phase 0–3（含审查修正）

- **依赖**：S0-adr（已获批），T0（需要用补丁负例写 D1/D2 的负例）
- **性质**：代码（Go），外加 `packages/sra-laravel`（PHP）的一处改动
- **规模**：大。建议按 Phase 拆成 S1-P1、S1-P2、S1-P3 三次分别派发，每次结束后写一份报告

## 背景

父项目的 DP（`internal/projection`）现在只是旁路观察者：它在 Lower 之后才生成，只写出 `data.projection.yaml`，渲染不读它。真正的字段裁剪发生在 `lower.go` 的 `restrictedFieldSet` 里，而且会丢掉角色维度（`readable_by: [finance]` 的字段对 finance 也被裁掉）。

父项目已有一份计划和一份审查报告（S0 已复制进 WT）。本任务按审查结论修正计划后执行 Phase 0–3。Phase 4（请求限定）推迟到 S3c。

## 必读

- `WT/docs/planning/2026-10-02-data-projection-two-layer-plan.md`（全文）
- `WT/docs/planning/2026-10-02-data-projection-plan-review.md`（全文）
- `../00-decisions.md` §2、§10
- 代码：
  - `WT/internal/compile/compile.go`：`runPasses`、`deriveProjection`
  - `WT/internal/pass/lower.go`：`LowerToTargetPass`、`buildResource`、`restrictedFieldSet`、`projectPage`
  - `WT/internal/projection/projection.go`
  - `WT/internal/capir/types.go`：`FieldGrant`、`PermissionPolicy`
  - `WT/packages/sra-laravel/` 中的 `SraAuthorizer`
- 参考命名：`SC/internal/tir/frontend.go` 中的 `ReadShape` 类型（第 318 行附近）

## 在原计划之上必须先修的问题

1. **审查 P0**：
   - 在 projection 包里新增一个"每个实体的授权受限集"，D1 的三类分拣只在这一处实现：
     - `ReadableBy` 非空 → 受限；
     - 仅有 `WritableBy` → 不受限；
     - `Field == ""`（记录级） → 不混入字段集合。
   - `compile.go` 中 `deriveProjection` 构建 grants 的代码改为调用这处分拣。
   - 受限集**写入** `data.projection.yaml` 的 `entities` 段。这相当于把 L2 的一部分提前到 Phase 1；x6 golden 在 Phase 1 就会变，这是预期的。
2. **审查 P1**：计划 §5 中所有 WIRE / WRN 码都注明"来源：sc-mini 码表"，并更正计数（可吸收 6 个码，不能吸收 10 个码）。
3. **审查 P2**：
   - 新增一个 `writable_by`-only 的 fixture，供 D1 的决定性验收使用；
   - 跨角色验收改用 conformance 负例，或在 `packages/sra-laravel` 中做 PHP 测试（父项目没有 run.sh）；
   - 每个阶段的 vet 统一为 `go vet ./internal/...`。
4. **撞号**：D2 新增的 warning **不得**使用 `PRES-PROJ-005`（已被 reporting/RFC 预留为"聚合了未声明的 metric"），也不得使用 006。在 `PRES-PROJ-*` 段内选第一个在 Go 代码、registry YAML、`docs/`、`spec/` 中**都未出现**的编号。用 `rg -n "PRES-PROJ-0" WT` 全仓检查。

先把这四项修正写回计划文档的一个新版本（在原文件末尾追加"执行修订"一节，不删原文），然后再写代码。

## 两条额外约束（来自 00-decisions §2）

- DP 的全部语义（分拣、受限集、两层聚合）只写在 `internal/projection`；`lower.go` 只调用它，不自己分拣。
- per-entity 结构命名为 `EntityProjection`，字段 `ListKeys / GetKeys / AuthTrimmed / FieldAuthorizations`，与 sc-mini 的 `ReadShape` 对齐。它将来是 Wire 读侧的唯一来源。

## 目标（按原计划的 G1–G3）

- **G1**：DP 移到 Lower 之前，`buildResource` 消费 DP；删除 `restrictedFieldSet`。
- **G2**：角色维度不再被丢弃。编译期只裁掉"与所有已知角色都无交集"的字段；与某个已知角色有交集的字段保留，并发出 warning，由运行时 SRA 新增的 `visibleFields` 按主体过滤。
- **G3**：`data.projection.yaml` 包含 `views` 和 `entities` 两段；修复 `projectPage` 不感知 restricted 的问题（原计划 3.5）。

## 不做

- Phase 4（请求限定、`tir.Endpoint` 扩展）：推迟到 S3c，到时在新 TIR 上做。
- `Floor / Ceiling / Admin` 参数（原计划 D3：登记为缺口，禁止透传）。
- 顺手修 `PAT-002/003` 的漂移（S2a 处理）。
- 引入 `detail` view kind（S3a / S6a 处理）。

## 验收

- `rg -n "restrictedFieldSet" WT/internal` 无命中。
- 原计划 Phase 2 的四条验收矩阵全部有 conformance 用例（用 T0 的 `negative_patch` 或 fixture 实现）：
  1. finance 角色在 rbac 内、字段被 PS 消费 → warning，编译通过，`Resource.Fields` 含该字段；
  2. `readable_by: [ghost_role]` → `PRES-PROJ-001` error；
  3. 仅 `writable_by` → 字段不被裁，不发 warning；
  4. 只有 org-scope → 字段级裁剪不受影响。
- `packages/sra-laravel` 中 `visibleFields` 有 PHP 单测：finance 能看到 `ssn`，sales 看不到。
- 每次刷新 golden 后附 diff 摘要：每一行变化都能归因到 D1、P0 或 G3。
- `/tmp/scc-wt conformance` 全绿；`go test ./...` 的失败数不多于基线。

## 交付物

- 代码与 golden 变更
- 计划文档的"执行修订"一节
- `reports/S1-P1.md`、`S1-P2.md`、`S1-P3.md`
