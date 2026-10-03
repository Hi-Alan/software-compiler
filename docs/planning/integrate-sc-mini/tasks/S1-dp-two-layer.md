# S1：执行父项目 DP 两层计划的 Phase 0–3（含审查修正）

- **依赖**：S0-adr（已获批），T0（需要用补丁负例写 D1/D2 的负例）
- **性质**：代码（Go），外加 `packages/sra-laravel`（PHP）的一处改动
- **规模**：大。建议按 Phase 拆成 S1-P1、S1-P2、S1-P3 三次分别派发，每次结束后写一份报告

## 背景

父项目的 DP（`internal/projection`）现在只是旁路观察者：它在 Lower 之后才生成，只写出 `data.projection.yaml`，渲染不读它。真正的字段裁剪发生在 `lower.go` 的 `restrictedFieldSet` 里，而且会丢掉角色维度（`readable_by: [finance]` 的字段对 finance 也被裁掉）。

父项目已有一份计划和一份审查报告（S0 已复制进 WT）。本任务正文已经吸收审查结论，按下述规格执行 Phase 0–3。Phase 4（请求限定）推迟到 S3c。

## 必读

- `WT/docs/planning/integrate-sc-mini/2026-10-02-data-projection-two-layer-plan.md`（历史背景；本任务正文为执行规格）
- `WT/docs/planning/integrate-sc-mini/2026-10-02-data-projection-plan-review.md`（历史背景；本任务正文为执行规格）
- `../00-decisions.md` §2、§10
- 代码：
  - `WT/internal/compile/compile.go`：`runPasses`、`deriveProjection`
  - `WT/internal/pass/lower.go`：`LowerToTargetPass`、`buildResource`、`restrictedFieldSet`、`projectPage`
  - `WT/internal/projection/projection.go`
  - `WT/internal/capir/types.go`：`FieldGrant`、`PermissionPolicy`
  - `WT/packages/sra-laravel/` 中的 `SraAuthorizer`
- 参考命名：`SC/internal/tir/frontend.go` 中的 `ReadShape` 类型（第 318 行附近）

## 已吸收的审查修正（执行规格）

1. **审查 P0**：
   - 在 projection 包里新增一个"每个实体的授权受限集"，D1 的三类分拣只在这一处实现：
     - `ReadableBy` 非空 → 受限；
     - 仅有 `WritableBy` → 不受限；
     - `Field == ""`（记录级） → 不混入字段集合。
   - `compile.go` 中 `deriveProjection` 构建 grants 的代码改为调用这处分拣。
   - 受限集**写入** `data.projection.yaml` 的 `entities` 段。这相当于把 L2 的一部分提前到 Phase 1；x6 golden 在 Phase 1 就会变，这是预期的。
2. **审查 P1**：WIRE / WRN 证据来源为 SC，不是父项目已有实现；按码计数可吸收 6 个、不能吸收 10 个。历史 §5 不再修写，跨仓迁移以 S3c 的正文为准。
3. **审查 P2**：
   - 新增一个 `writable_by`-only 的 fixture，供 D1 的决定性验收使用；
   - 编译诊断验收用 conformance；跨角色验收同时使用 `packages/sra-laravel` PHP 单测及生成应用的真实 HTTP acceptance（父项目没有 run.sh）；
   - 每个阶段的 vet 统一为 `go vet ./internal/...`。
4. **撞号**：D2 新增的 warning **不得**使用 `PRES-PROJ-005`（已被 reporting/RFC 预留为"聚合了未声明的 metric"），也不得使用 006。在 `PRES-PROJ-*` 段内选第一个在 Go 代码、registry YAML、`docs/`、`spec/` 中**都未出现**的编号。用 `rg -n "PRES-PROJ-0" WT` 全仓检查。

原 DP 计划及审查保留为历史存档，不追加执行补丁；本任务正文是唯一执行规格。

## 两条额外约束（来自 00-decisions §2）

- DP 的全部语义（分拣、受限集、两层聚合）只写在 `internal/projection`；`lower.go` 只调用它，不自己分拣。
- per-entity 结构命名为 `EntityProjection`，字段 `ListKeys / GetKeys / AuthTrimmed / FieldAuthorizations`，与 sc-mini 的 `ReadShape` 对齐。S1 阶段 `GetKeys ≡ ListKeys`，用测试固定该契约；S3a 引入 detail 后分别聚合。它将来是 Wire 读侧的唯一来源。

## 目标（G1–G3）

- **G1**：DP 移到 Lower 之前，`buildResource` 消费 DP；删除 `restrictedFieldSet`。
- **G2**：角色维度不再被丢弃。编译期只裁掉"与所有已知角色都无交集"的字段；与某个已知角色有交集的字段保留，并发出 warning，由运行时 SRA 新增的 `visibleFields` 按主体过滤。
- **G2 接线顺序**：先透传 `FieldAuthorizations` 到 Target IR/Resource 上下文，生成 Resource 的 `toArray()` 显式调用 SRA `visibleFields`。运行时过滤接通前，角色条件字段继续静态裁出；同一批交付必须完成过滤、保留字段与 HTTP 验收，不能只交付 Authorizer 单测。列表、详情及已支持关联响应均过滤，授权元数据不含框架词法。
- **G3**：`data.projection.yaml` 包含 `views` 和 `entities` 两段；修复 `projectPage` 不感知 restricted 的问题（原计划 3.5）。

## 分阶段实施

- **S1-P1**：PS Load 与 DP Derive 移到 Lower 前；在 projection 集中构建 per-entity 授权受限集，Lower 只消费。保留角色条件字段的旧静态裁剪，删除 `restrictedFieldSet`。受限集落入 entities 段，per-view Cropped 不作实体受限集来源；writable-only 不裁，空 Field 的记录级 grant 跳过。
- **S1-P2**：从 CapIR Permissions.Roles 判定角色交集：无交集且被 PS 消费时报 PRES-PROJ-001；有交集发 warning；无 rbac 角色表时不做静态角色存在性判定，受限字段仍必须受运行时过滤。先接通授权元数据与 Resource/SRA，再保留角色条件字段。PHP 单测与生成应用真实 HTTP 跨角色验收同批通过。
- **S1-P3**：按视图聚合 L2 完整结构，固定 GetKeys ≡ ListKeys；ProjectedView 记录 mode。同步 projection schema / golden，前端列和搜索面不得引用静态裁掉的字段；条件授权字段保留并由运行时供数过滤。更新 DP 接线说明，不把未实现的 floor/ceiling/admin 标为完成。
- 各阶段负例先行、逐行解释 golden 增删；按 README 验证纪律核对，不依赖历史计划中的过时路径、码号或测试计数。

## 跨项目盘点约束

实施前读取 `../reports/S3-0-estimate.md` 的输入契约和行为矩阵。字段授权仍集中在 projection；只补本任务所需的最小 CapIR/授权元数据，不提前实现 S3a 全部 schema 快照。SRA 是旁路运行时，不能以“包已存在”证明生成应用完成接线；依据当前 HTTP 行为明确身份、角色、记录级 grant 和关联资源的过滤路径。既有 API 没有 PS 时的响应、系统字段、关联 label 与复合键按获批矩阵保持兼容，不能误把无消费字段视为可以静默删除。

## 不做

- Phase 4（请求限定、`tir.Endpoint` 扩展）：推迟到 S3c，到时在新 TIR 上做。
- `Floor / Ceiling / Admin` 参数（原计划 D3：登记为缺口，禁止透传）。
- 顺手修 `PAT-002/003` 的漂移（S2a 处理）。
- 引入 `detail` view kind（S3a / S6a 处理）。

## 验收

- `rg -n "restrictedFieldSet" WT/internal` 无命中。
- 以下四条验收矩阵全部有 conformance 用例（用 T0 的 `negative_patch` 或 fixture 实现）：
  1. finance 角色在 rbac 内、字段被 PS 消费 → warning，编译通过，`Resource.Fields` 含该字段；
  2. `readable_by: [ghost_role]` → `PRES-PROJ-001` error；
  3. 仅 `writable_by` → 字段不被裁，不发 warning；
  4. 只有 org-scope → 字段级裁剪不受影响。
- `packages/sra-laravel` 中 `visibleFields` 有 PHP 单测；在生成应用上新增真实 HTTP 验收：finance 的列表、详情及已支持关联响应含 `ssn`，sales 对应响应不含。未被 PS 消费的受限字段也必须覆盖，证明不存在绕过 per-view 裁剪的泄漏。T12a 尚未实现时，使用现有注入式 PHP acceptance；不能用 IR 或包级单测替代 HTTP 证据。
- 每个阶段统一执行 `go vet ./internal/...`；writable-only、未知角色、空 Field 的记录级 grant 均有正负例。
- L2 结构和 `GetKeys ≡ ListKeys` 的阶段性不变量有 golden/断言。
- 每次刷新 golden 后附 diff 摘要：每条变化标注所属变更：`restricted-set` / `entities-section` / `views-section` / `runtime-authorization`。
- `/tmp/scc-wt conformance` 全绿；`go test ./...` 无新增失败或失败原因变化（按 S0 测试名称清单核对）。

## 交付物

- 代码与 golden 变更
- DP schema、接线文档与阶段性契约说明（不追加历史存档执行补丁）
- `reports/S1-P1.md`、`S1-P2.md`、`S1-P3.md`
