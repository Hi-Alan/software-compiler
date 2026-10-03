# Data Projection 两层投影改造：设计与执行计划

> **历史存档，不再作为执行规格。** 2026-10-03 的修订已合并到本目录 README、00-decisions 和任务正文；原意见的采纳、改写或否决见 [修订报告](reports/plan-revision-2026-10-03.md)。以下保留原文及其历史事实/判断，执行者不需叠加勘误。

**As-of:** 2026-10-02
**落点仓库：** `/Users/edo/Projects/software-compiler`（父项目）
**状态：** 设计定稿，待评审后执行
**裁决状态：** D1 / D2 / D3 已定（§4）
**背景：** sc-mini 的 WireContract 语义已核实为「DP 吸收后的第二层投影」；本文档在父仓落地 DP 的两层投影结构。
**归档说明：** 本文为计划原文存档（自 WorkBuddy plans/stellar-vortex-babbage-Ni8osCnM.md）；配套审查报告见 `2026-10-02-data-projection-plan-review.md`。

---

## 1. 目标与边界

### 1.1 为什么现在做

父仓 `internal/projection` 的 DP 是**旁路观察者**，不是数据流的一环。三个已核实事实：

| 事实 | 证据 |
|---|---|
| DP 在 `LowerToTargetPass` **之后**生成，物理上不可能影响产物 | `compile.go:245`（Lower）→ `compile.go:272`（DP） |
| DP 唯一生产用途是 `writeYAML`；`cmd/scc` 从不读 `res.Projection` | `compile.go:126`；`compile.go:235` 注释「for tests」 |
| 真正的裁剪在 Lower 里独立重算，角色被丢弃 | `lower.go:78` → `restrictedFieldSet`（`lower.go:599-608`） |

后果：`readable_by: [finance]` 的字段 `ssn` 被**无条件**裁出 `Resource.Fields`，连被授权的 `finance` 角色也读不到（`lower.go:604` 只取 `g.Field`，丢弃 `g.ReadableBy`）。运行时 `sra-laravel` 无字段级接口（`SraAuthorizer` 7 个方法无一返回字段集）→ **无从补救**。这是一刀切裁剪冒充字段级授权。

### 1.2 目标（按可验证性排序）

| # | 目标 | 验收标准 |
|---|---|---|
| G1 | DP 前移到 Lower 之前，`buildResource` 消费 DP 结果 | 消除双链路；`grep -c restrictedFieldSet` 从 2 降到 1（定义被删） |
| G2 | 角色维度不再降维丢弃 | `finance` 角色可读到 `ssn`；`sales` 读不到。跨角色断言进 run.sh |
| G3 | DP 输出两层结构：per-view 投影 + per-entity 聚合 | `data.projection.yaml` 含 views + entities 两段 |
| G4 | `findResField` 静默失配改为显式诊断 | 不再出现「`search_fields` 引用已被裁字段」而无告警 |

### 1.3 明确不做（YAGNI）

| 不做 | 理由 |
|---|---|
| 引入 `detail` view kind | 父仓 `list` 与 `get` 共享 `tir.Resource`（`crud_backend_vm.go:584-590` 无条件输出全部 Fields）。GetKeys 层当前无必要，先作显式占位（≡ ListKeys） |
| 请求限定维度（TIR filter/sort/pagination） | 需新增一整层 TIR 形状（`tir.Endpoint` 当前无这些字段）。独立成 Phase 4 |
| `Floor`/`Ceiling`/`Admin` 三参数进 CapIR | registry 定义了但 `field_security.go` 解析后即丢。语义要求运行时主体 |
| DP 吸收 Wire 的 9 项结构类不变量 | WIRE-001/006/007/008/005/009/010/011/012/013 属 HTTP 词法、页面结构、pass 锁步、analytics 管线，与字段投影正交。详见 §5 |

---

## 2. 当前状态与目标状态

### 2.1 当前（旁路）

```
BIR ──→ Normalize ──→ Relation ──→ Expand ──→ Lower ──→ Project(PS) ──→ Render
                                                          │              ↑
                                                          └→ deriveProjection
                                                              （只落 data.projection.yaml）
```

裁剪在 Lower 内独立发生（`lower.go:78`），DP 是事后观察。

### 2.2 目标（正驱动）

```
BIR ──→ Normalize ──→ Relation ──→ Expand ──┐
                                             ├─→ LoadFromDir(PS) ──→ Derive(DP) ──→ Lower(消费 DP) ──→ Project ──→ Render
                                             │        ↑                                      ↑
capir.FieldGrants ──→ 授权矩阵 ──────────────┘        └────────── Granted 投影 ────────────────┘
```

DP 成为 Lower 的输入之一，两层投影结构进入产物。

### 2.3 两层投影结构

```
per-view（DP 原生粒度，授权语义）        per-entity（派生聚合，结构语义）
┌─────────────────────────────┐        ┌──────────────────────────────────┐
│ ProjectedView{              │        │ EntityProjection{               │
│   ViewID, Entity, Kind,     │        │   Entity,                       │
│   Mode,                     │        │   ListKeys,GetKeys,   │        │
│   Fields,                   │  聚合  │   AuthTrimmed,        │        │
│   WriteFields,              │ ──────>│   FieldAuthorizations │        │
│   Cropped[], RecordGates[]  │        │ }                        │        │
│ }                           │        └──────────────────────────────────┘
└─────────────────────────────┘
```

**方向不可逆**：per-view 是源，per-entity 是派生。反过来会永久丢失「哪一页允许读什么」——而这是 DP 的立论基础。

---

## 3. 关键事实（已核实，非推断）

| # | 事实 | 证据 | 对设计的影响 |
|---|---|---|---|
| F1 | `buildResource` 全仓**仅 1 个调用点** | `lower.go:82` | 爆炸半径收敛；cap/多公司/document-flow 都不调 |
| F2 | `internal/projection` 依赖闭包 = {trace, diagnostic, tir, presentation}，不含 pass | `go list -deps` | 新增 `pass → projection` **不成环** |
| F3 | `presentation.Project` 只接受 `*tir.FrontendIR` | `spec.go:384` | 重排 `Project` 到 Lower 之后不受影响 |
| F4 | `deriveProjection` 输入是 spec + BIR + Cap，**不需要 frontend IR** | `compile.go:285-306` | DP 可在 Lower 前算完 |
| F5 | 父仓 view kind 三处硬约束均为 `{list, form}` | `crud.go:12` / `spec.go:141` / `presentation.spec.schema.yaml:35-37` | 不引入 detail 就无需改这三处 |
| F6 | `list` 与 `get` 共享同一 `tir.Resource` | `crud_backend_vm.go:584-590` | GetKeys 当前 ≡ ListKeys |
| F7 | 全仓 `field_grants` 只出现在 1 套 golden | `conformance/extensions/presentation.x6/expected/capability.ir.yaml` | 爆炸半径限于一套 golden |
| F8 | `go build ./internal/...` 与 `go vet ./internal/compile/...` **通过** | 本次实测 | 工作树可编译，无阻塞（勘察报告的「编译失败」判断有误） |
| F9 | `restrictedFieldSet` 遇空 `Field`（org-scope/sharing 注入）产生 `set[""]`，永不匹配 | `org_scope.go:110-129` / `sharing.go:66-77` / `lower.go:319,336` | 当前无害；DP 需显式区分字段级/记录级 |
| F10 | `FieldGrant` 是**双语义载体**（13 字段） | `capir/types.go:462-478` | `Field`+`ReadableBy` = 字段级；`Name`+`Predicate` = 记录级 |
| F11 | 9 个授权维度进 `FieldGrant` 后全被丢弃 | `grep ReadableBy\|WritableBy\|Mask\|... internal/pass internal/render` → 0 | G2 只修 `ReadableBy`；其余留 Phase 4 |
| F12 | `SraAuthorizer` 是纯运行时求值器，无字段集接口 | `SraAuthorizer.php:26-305`，7 方法无一返回字段集 | 角色求值落点在运行时，非编译期变体 |

---

## 4. 三个语义分歧点（已裁决 2026-10-02）

三处均已定案，Phase 1/2 的验收标准据此变得可证伪。

### D1. writable-only grant **不算 restricted**，由运行时定

**裁决：不裁。** 仅有 `writable_by`（`ReadableBy` 为 nil）的字段**不从 `Resource.Fields` 裁出**。

依据：`field_security.go:95` 注释「writable implies reader」——可读 ≠ 不可默认返回。写入受限但读取开放，符合作者意图。现有 `restrictedFieldSet` 把两者混为一谈。

**代码落点**：`lower.go:599` 的替换实现必须区分三类 grant：

| FieldGrant 形态 | 来源 | 处理 |
|---|---|---|
| `Field != ""` 且 `ReadableBy` 非空 | field-security 有条件授权 | **不裁**，透传角色集给运行时（Phase 2） |
| `Field != ""` 且 `ReadableBy` 为空、`WritableBy` 非空 | field-security 写侧约束 | **不裁**（本裁决） |
| `Field == ""`（`Predicate` 非空） | org-scope / sharing 记录级 | 不参与字段裁剪；**显式分离**，不得混入字段集合 |

**验收**：`writable_by`-only 字段出现在 `Resource.Fields` 且无 `AuthTrimmed` 记录；同时 D2 的 warning 不触发。

### D2. `PRES-PROJ-001` **区分两类**

**裁决：二分判定。**

| 情形 | 判定 | 理由 |
|---|---|---|
| 字段 `readable_by` 与**所有已知角色无交集** | `PRES-PROJ-001` **error**（阻断编译） | 编译期可判定的真错误 |
| 字段 `readable_by` 与已知角色**有交集** | 新诊断码 **warning**（不阻断） | 该字段可被授权，只是不能进默认投影 |

**「已知角色」的来源**：`capir.EntityCapabilities.Permissions.Roles`（`capir/types.go:396`）。若该角色表为空（无 rbac pattern 声明），则退化为「不判定」——避免无授权模型的样例全部误报。

**代码落点**：
- `projection.go:142-152` 现有逻辑（`restrictedSet[field]` → error）拆为二分；新增 warning 码，语义「字段需运行时角色判定方可投影」
- `CroppedField.Reason` 从单值 `"authorization"` 扩展为可区分：`authorization`（无条件不可读）/ `role_conditional`（需运行时判定）
- 新码的编号需避开父仓现有 22 个码号（F: 父仓实有 `KERN`/`PAT`/`PROC`/`PRES`/`EXPR` 5 族 + `KERN-REL`/`PRES-PROJ` 复合段）。建议归入 `PRES-PROJ-005` 序列，沿用 `PRES-PROJ-*` 族避免新增前缀

**验收**：负例两条——`readable_by: [nonexistent_role]` 的字段被 PS 消费 → error 阻断；`readable_by: [finance]`（finance 在 rbac 声明内）→ warning 但编译通过。

### D3. `Floor` / `Ceiling` / `Admin` **登记为已知缺口**

**裁决：本轮不动，登记待办。** 理由：三者语义要求运行时主体（product posture 下的硬下限/上限/管理员 overlay），与 Phase 2 的运行时求值混在一起会破坏「编译期可判定」与「运行时求值」两条路径的验收分离。

**登记内容**（写入 `docs/DOC-MAP.md` 或 `known-gaps`）：

| 参数 | registry 位置 | 现状 |
|---|---|---|
| `floor` | `field-security.yaml:78-86` | 解析进 `field_security.go:31` 结构体后**全文 grep 零引用** |
| `ceiling` | `field-security.yaml:87-98` | 同上 |
| `admin` | `field-security.yaml:99-100` | 同上 |

**依赖关系**：`BM-SPEC §1.5` 的 product / embedded 双姿态依赖这三个参数才能在编译期生效，故它们是「product 姿态落地」的前置缺口。留待运行时形态明确后一并解决。

**禁止**：不得在 Phase 1/2 的任何提交中「顺手」把它们透传到 CapIR——会掩盖缺口，且使 Phase 5 的文档同步无法判断真实接线状态。

---

## 5. DP 能吸收与不能吸收的 Wire 不变量

这是「Wire ⊆ DP」的设计依据。分类标准：**该不变量是否只涉及「这一页允许读哪些键」**。

### 5.1 可吸收（7 项，形状一致性族）

| 码 | 不变量 | 吸收后形态 |
|---|---|---|
| WIRE-002 | `row_fields` 必须含 `id`；column 的 wire key ⊆ `row_fields` | DP derive 阶段不可能失败 |
| WIRE-003（双向） | 声明的行键必须存在于实体 JSON；ReadShape 闭集键必须存在 | 同上 |
| WRN-006 | 模型有键但无视图消费 | DP 从 warning 升级为正常输出（未消费键不出现） |
| WIRE-004（`input_fields` 不得含 `_label`） | 读写分离 | DP 区分 read/write 两个投影 |
| WIRE-004（edit 表单字段必须可从 GET 读到） | 写投影 ⊆ 读投影 | DP 投影间子集判定 |
| PRES-WIRE-001 | PS 不得消费被授权裁掉的字段 | **从事后检查升级为 derive 保证** |
| PRES-WIRE-002 | interaction 不得绑定被裁字段 | 同上 |

### 5.2 不能吸收（9 项，与字段投影正交）

| 类别 | 码 | 障碍 |
|---|---|---|
| HTTP 词法 | WIRE-001, 006 | DP 明确不描述 HTTP；Wire 的 `Sources` 带 method/path/response |
| query 面 | **WIRE-007** | 过滤/排序能力闭包与字段投影正交。**最大语义缺口**，留 Phase 4 |
| 页面结构 | WIRE-005, 008 | stat-bar 区块数与矩阵一致性；DP 无 block 概念 |
| 端点 + 命名约定 | WIRE-009 | breakdown 路由存在性 + 路径约定 |
| pass 锁步 | WIRE-010, 011 | lower ↔ wire 一致性、lowering 自检 |
| analytics 管线 | WIRE-012, 013 | `tir/analytics.go:6` 明说该管线「never builds Frontend or WireContract」 |

**结论**：Wire 的价值 7/16 在字段投影面（DP 可完全吸收），9/16 在结构与管线面（DP 表达不了）。**DP 不是 Wire 的替代品，是它的前置层。**

---

## 6. 执行阶段

### Phase 0：裁决与准备（前置，无代码）

| 任务 | 产出 |
|---|---|
| 裁决 D1 / D2 / D3 | ✅ 已完成（见 §4） |
| 记录 `git status` 基线 | 37 项改动清单存档 |
| **记录 `go test ./...` 基线** | ⚠️ **当前不是全绿**，见下 |

**基线实测（2026-10-02，本计划执行前）**：

| 检查 | 状态 |
|---|---|
| `go build ./internal/...` | ✅ 通过 |
| `go vet ./internal/compile/...` | ✅ 通过 |
| `scc conformance` | ✅ 全绿（含 `level2.backend_projection` / `frontend_projection` / `determinism`） |
| `go test ./...` | ❌ **两处既存失败**（与本计划无关） |

既存失败明细：

| 包 | 失败测试 | 症状 |
|---|---|---|
| `internal/bir` | `TestPositiveSamplesValidate/lifecycle` | `conformance/level-2/lifecycle/business.ir.yaml:3` 的 `resources` 字段在 `bir.Document` 中不存在 → `PROC-004` |
| `internal/pattern` | `registry_test.go:24` | `KnownNames()` 返回 28，测试期望 30 |
| `internal/pattern` | `registry_test.go:122` | 期望 `PAT-002`，实得 `PAT-003`（诊断码漂移） |
| `internal/pattern` | `registry_test.go:243` | 期望 `PAT-002`，实得 `PAT-003` |
| `internal/pattern` | `registry_test.go:377` | 期望 `PAT-SRCH-003`，实得其他码 |

**验收纪律**：
- 这 5 处**不是本计划引入的**，Phase 0 存档为**已知基线**（裁决：2026-10-02）
- 每阶段结束时对比：**新增失败数必须为 0**。既有失败数减少是意外收获，增加即阻塞
- **硬闸门是 `scc conformance`**（当前全绿），`go test` 的 5 处失败不阻塞阶段推进
- ⚠️ `registry_test.go` 的三处 `PAT-002` → `PAT-003` 漂移，说明父仓存在**与 sc-mini 同类的诊断码语义漂移问题**（同一个码在不同测试里期望不同）。这与 D2 的判定改造相邻——**Phase 2 动 `PRES-PROJ-001` 判定时须留意同类漂移**，但不应在 Phase 1 顺手修（越界）

**注意**：父仓工作树有 37 项未提交改动（`internal/render/pipeline/crud_backend.go|globals.go|ops.go` 共 +143 行，是 Gin target 改造）。但 `lower.go` / `compile.go` / `projection.go` **干净**。所以文件层面安全，但 `internal/compile` 的任何测试都会编译到 `render/pipeline`——两者在同一条依赖链上。

### Phase 1：DP 接线（G1，最小可验证步）

**目标**：DP 移到 Lower 之前，`buildResource` 消费 DP 结果。**不碰角色维度**（留 Phase 2），确保这一步单独可验证。

| 步 | 文件 | 改动 |
|---|---|---|
| 1.1 | `internal/compile/compile.go` | `LoadFromDir` 提前到 Lower 之前（`:255` → `:245` 前）；`deriveProjection` 紧随其后；`LowerToTargetPass` 接收新参数 |
| 1.2 | `internal/pass/lower.go:20` | `LowerToTargetPass` 增加 `proj *projection.Projection` 参数（**不塞进 `LowerOptions`**——它只有 2 个 renderer 名，塞进去语义变质） |
| 1.3 | `internal/pass/lower.go:302` | `buildResource(e, enr, restricted)` 保持签名；调用点的 `restricted` 改由 DP 提供 |
| 1.4 | `internal/pass/lower.go:599` | 删 `restrictedFieldSet`，替换为 `proj.croppedSet(entityName)`。**新实现必须按 D1 区分三类 grant**（`Field`+`ReadableBy` / `Field`+仅`WritableBy` / `Field==""` 记录级） |
| 1.5 | `internal/compile/compile.go:235` | `ProjectionOnly` 验证输出不变（它走同一 `runPasses`） |

**语义问题（必须处理）**：DP 的 `Granted` 是 **per-view 消费集 ∩ 授权**，而 `restrictedFieldSet` 是 **per-entity 授权集**。直接替换会让 x6 的 `Customer` 从 `[id, name, tier, created_at, updated_at]` 塌缩到 `[name, tier]`（x6 的 PS 只声明了这两列）。

**解法**：Phase 1 只传 **cropped 集合**（= 现在 `restrictedFieldSet` 的语义），**不传 granted**。DP 从 Lower 的输入变成 Lower 的授权真相源，但投影形状仍由 Lower 独立算。这是最小可行步，且 G3 的两层结构在 Phase 3 落地。

**验证**：
```bash
go build ./... && go vet ./internal/...
UPDATE_GOLDEN=1 go test ./internal/compile/...   # 重生成后逐行审 diff
go run ./cmd/scc conformance
git diff conformance/extensions/presentation.x6/expected/   # 期望：仅顺序变化
```
**负例先行**：先加一个测试断言「`restrictedFieldSet` 已不存在」（`grep` 断言），再改代码。

**D1 生效后的行为变化（与现状的差异，golden 会体现）**：

| 字段形态 | 现状 | Phase 1 后 |
|---|---|---|
| `Field` + `ReadableBy: [finance]` | 裁出 | **裁出**（保持——x6 的 `ssn` 属此类，golden 不变） |
| `Field` + 仅 `WritableBy` | 裁出 | **不裁**（D1 裁决）→ golden 会变 |
| `Field == ""`（记录级） | `set[""]` 永不匹配，无害 | **显式跳过**，不再产生死键 |

所以 x6 golden **可能变化也可能不变**——取决于其 fixture 是否含 writable-only 字段。必须在 `UPDATE_GOLDEN` 后逐行审 diff，确认变化行只来自 D1 裁决而非越界改动。

### Phase 2：角色维度（G2）

| 步 | 文件 | 改动 |
|---|---|---|
| 2.1 | `internal/projection/projection.go` | `ProjectedView` 新增 `FieldAuthorizations []FieldAuthorization`，从 `capir.FieldGrant` 透传 `ReadableBy`/`WritableBy` |
| 2.2 | `internal/projection/projection.go:68` | `Grants map[string][]string` **保留**（静态可判定部分），新增 `GrantsWithRoles map[string][]FieldAuthorization` |
| 2.3 | `internal/pass/lower.go` | 静态可判定裁剪：`readable_by` 与所有已知角色**无交集** → 可裁；有交集 → **不裁**，留运行时（D2 二分判定） |
| 2.4 | `internal/capir/types.go:462` | `FieldGrant` 拆分为字段级/记录级两个语义（**仅类型层可辨识**，不改 Expand 产出） |
| 2.5 | `packages/sra-laravel/` | `SraAuthorizer` 新增 `visibleFields(mixed $user, string $model): array`。**不能走 `Gate::before`**（只返回 `bool\|null`），须在 `toArray()` 显式调用 |
| 2.6 | `internal/projection/projection.go:142-152` | 按 D2 拆分 `PRES-PROJ-001` 判定：无角色可读 → error；有角色可读 → 新 warning 码（建议 `PRES-PROJ-005`）；角色表为空时不判定 |

**关键约束（来自勘察）**：`SraAuthorizer` 是纯运行时求值器（F12），`compileScope` 返回 `Closure(Builder)`。所以**不能生成 per-role 编译期变体**——那与整个 SRA 架构冲突。G2 的可行形态是「编译期裁掉无角色可读的 + 运行时按主体过滤」。

**验证**：新增跨角色 conformance 负例——`finance` 角色的响应含 `ssn`，`sales` 角色不含。**这是 G2 的唯一决定性验收。**

**D1/D2 在 Phase 2 的验收矩阵**（四条正负例，全部必须可证伪）：

| # | 场景 | 期望 |
|---|---|---|
| 1 | `readable_by: [finance]`，`finance` 在 rbac 角色表内，PS 消费该字段 | warning，编译通过，`Resource.Fields` **含**该字段 |
| 2 | `readable_by: [ghost_role]`，该角色不在任何 pattern 声明中，PS 消费 | `PRES-PROJ-001` **error**，编译阻断 |
| 3 | 仅 `writable_by: [ops]`，PS 消费 | 编译通过，字段在 `Resource.Fields` 内（D1：不裁），**不触发** warning |
| 4 | 实体仅受 org-scope（`Field == ""`）约束 | 字段级裁剪**不受影响**（记录级不混入字段集） |

第 3 条是 D1 的决定性验收——若仍被裁，说明 `restrictedFieldSet` 的旧逻辑残留。

### Phase 3：两层投影结构（G3）

| 步 | 改动 |
|---|---|
| 3.1 | `projection.go` 新增 `EntityProjection{Entity, ListKeys, GetKeys, AuthTrimmed, FieldAuthorizations}` |
| 3.2 | 新增 `aggregatePerEntity(views []ProjectedView) []EntityProjection`。**GetKeys ≡ ListKeys**（F6），显式建模为同一集合 |
| 3.3 | `ProjectedView` 新增 `Mode` 字段（消掉 Wire 侧 `modeByID` 反查的同款问题） |
| 3.4 | `data.projection.yaml` golden 重生成；`data.projection.schema.yaml` 补两段结构 |
| 3.5 | 修 `frontend.ir.yaml` 的既存不一致：`projectPage`（`lower.go:149`）**不感知 `restricted`**，导致 x6 的 `ssn` 仍在 `page.Columns` 和 `search_fields` 里，而 `backend.ir.yaml` 已裁掉 |

**3.5 是必须做的**——否则 DP 报出的 Granted 与前端实际渲染面不一致，G3 就是在不一致之上建模。

### Phase 4：请求限定（G-wire-007，独立立项）

`WIRE-007`（query 面闭包）无法被字段投影表达，需新增：

```go
// tir.Endpoint 扩展
Filterable []RequestField      // 逻辑名 + 允许的操作符
Sortable   []string
Pagination PaginationSpec      // mode / default / max / stable_sort_column
```

数据上游已有（`capir.EntityCapabilities.QueryIntents` / `DefaultPageSize` / `MaxPageSize` / `StableSortColumn`），但 `lower.go` 未投影——`grep` 确认这些字段在 pass/render/compile 全零消费者。

顺带修两处：
- `capir/types.go:94` 注释说 `DefaultPageSize` "defaults to 100"，模板实际用 20——注释与实现不一致
- `capir.QueryIntents` 在 Lower 完全没被消费；`search.yaml:265-266` 声明的 `filterable`/`sortable` 未投影成结构化字段

**注意**：这条也顺带解决 G4——`findResField`（`crud_backend_vm.go:504`）静默丢搜索列，x6 已存在 `search_fields: [name, tier, ssn]` vs `fields: [id, name, tier, ...]` 的错配。

### Phase 5：文档同步（G1-G3 完成后）

| 文件 | 改什么 |
|---|---|
| `internal/projection/projection.go:6-10` | 包注释称 DP「Lowered into the Backend IR resource shape」——**Phase 1 后才成为事实** |
| `schemas/presentation.spec.schema.yaml:6-8` | 「The intersection crops the Backend IR Resource.Fields」同样需在 Phase 1 后修正 |
| `docs/DOC-MAP.md:48`、`AGENTS-01.md:51` | 现标「已接线」，实为「已计算并落盘」。Phase 1 后前者成立 |
| `theory/DATA-PROJECTION.md` | 补 DP→Lower 集成契约（现无 `buildResource`/`Granted` 提及）+ 两层投影结构 |
| `docs/RFC-0XXX-data-projection-interface.md` | 已在途修改中，需与新顺序对齐 |
| `conformance/extensions/presentation.x6/manifest.yaml` | 三条契约（`derived` / `backend_crop` / `pres_proj_001`）按新语义重写 |

**唯一准确的现有表述**是 `theory/DATA-PROJECTION.md:225`「已落盘为 `data.projection.yaml`，供诊断与增量复用」——诊断成立，增量复用尚无消费路径。Phase 1 补上后者。

---

## 7. 风险登记

| # | 风险 | 等级 | 缓解 |
|---|---|---|---|
| R1 | **语义塌缩**：DP Granted（per-view 消费集）≠ restrictedFieldSet（per-entity 授权集） | 🔴 阻塞 | Phase 1 只传 cropped 不传 granted（§6 Phase 1 解法） |
| R2 | `search_fields` 引用已裁字段 → `findResField` 静默丢列 | 🟠 中 | Phase 3 的 3.5 + 显式诊断（禁止静默） |
| R3 | 诊断顺序变化：`PRES-PROJ-001` 从 Lower 后移到 Lower 前 | 🟡 低 | `x6/expected/diagnostics.json` 严格比对，须人工审阅顺序 |
| R4 | 工作树 37 项未提交，测试会编译到在途的 `render/pipeline` | 🟠 中 | Phase 0 存基线；文件层面不冲突（lower/compile/projection 干净） |
| R5 | G2 触碰 sra-laravel（PHP），跨语言验证链缺失 | 🟠 中 | G2 验收必须含真实 HTTP 响应断言，不能只测 IR |
| R6 | 记录级 grant（空 Field）与字段级混在同一 slice | 🟠 中 | Phase 1 显式分离；登记 `set[""]` 隐式契约为待清理项 |
| R7 | `LowerOptions` 语义变质 | 🟡 低 | 新增独立参数，不塞进 `LowerOptions` |

**已排除的伪风险**：
- ~~`pass → projection` 造成 import 环~~ → F2 已证无环
- ~~`buildResource` 多调用点~~ → F1 已证仅 1 处
- ~~工作树编译失败~~ → F8 已证 `go build` / `go vet` 通过

---

## 8. 验收纪律

1. **负例先行**：每条诊断码先写触发测试，确认改动前不触发、改动后触发
2. **golden 逐行审 diff**：`UPDATE_GOLDEN=1` 后必须 `git diff` 人工核对，删除行数应≈0、新增仅为本次意图
3. **回退语义禁止静默**：DP 若引入「无消费者则全量」回退，会屏蔽「过度返回」的唯一检测机制（WRN-006 盲区）。Phase 3 应改显式三态（有消费者→投影 / 显式保留→全量 / 无声明→不生成端点）
4. **不把自反检查当不变量**：Wire 的 `input_fields` ↔ `formFieldNames` 检查当前**永不可能失败**（同源纯函数），是回归护栏而非有效不变量。移植时要么让它真正独立，要么删掉
5. **文档不得超前于代码**：`DOC-MAP.md` / `AGENTS-01.md` 的「已接线」在 Phase 1 完成前应改为「已计算并落盘，暂未参与裁剪」
