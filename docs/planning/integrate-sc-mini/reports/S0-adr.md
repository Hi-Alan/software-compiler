# S0-adr 交付报告：底座决策 ADR

- **执行日期**：2026-10-03
- **任务**：[`../tasks/S0-adr.md`](../tasks/S0-adr.md)
- **性质**：纯文档。**写完后停下等人审。**
- **结论**：✅ 三份交付物已写入 WT；硬闸门绿；**两项提议值待人审**，**14 项待决问题已登记**。未开始 S1 / S2a。

---

## 0. 环境与路径纪律

| 项 | 值 |
|---|---|
| WT（唯一可写） | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini` |
| SC（只读） | `/Users/edo/Projects/sc-mini` — **本次零操作**。旧计划取代说明只写在 WT 的 ADR 头部，**未在 SC 内做任何标注** |
| PARENT（冻结） | `/Users/edo/Projects/software-compiler` — **本次零写操作**（未 stash / commit / checkout / 格式化） |
| 硬闸门 | `go build -o /tmp/scc-adr ./cmd/scc` → **exit 0**；`/tmp/scc-adr conformance` → **42/42 ✓、0 ✗、exit 0** |
| `go test ./...` | **5 处失败，与 S0 基线逐项一致**（详见 §3） |

**shell 纪律**：本机无 `rg`；BSD grep 的 `\|` 与 `\b` 会静默返回错误结果。
本报告 §3 的失败核对已用 `grep -E`；§2 的「应为空」类校验改用 `awk` 逐块扫描，不用 shell grep。

---

## 1. 交付物清单

| # | 文件 | 状态 | 行数 |
|---|---|---|---|
| 1 | `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md` | **新建** | ~1330 |
| 2 | `docs/rfcs/README.md` | **改 1 行**（索引加 ADR-0001，Status=`review`） | +1 |
| 3 | `docs/planning/integrate-sc-mini/reports/S0-adr.md` | **新建**（本文件） | — |

**未改动**：任何 `.go` 文件、`theory/`、`spec/`、`SC/` 任何文件、`PARENT` 任何文件。
**未开始**：S1、S2a、S3a 的任何实现。

---

## 2. 逐条验收自证

### 2.1 任务书「验收」节逐条

| 任务书验收要求 | 本次的对应 | 判定 |
|---|---|---|
| ADR 文件存在 | `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md` 已创建 | ✅ |
| **§0–§12 都有对应章节** | ADR 的 §1–§13 与 `00-decisions.md` §0–§12 **一一对应**（映射见 §2.2） | ✅ |
| **每个决策都能追溯到 `00-decisions.md` 的条目号** | 84 条决策全部含「依据」段并标注条目号；附录 A 是完整的追溯索引表 | ✅ |
| `rg -n "ADR-0001" WT/docs/rfcs/README.md` 有命中 | 用 `grep -n` 替代（本机无 `rg`）：`30:\| [ADR-0001](../../../rfcs/ADR-0001-integrate-sc-mini-foundation.md) \| … \| review \|` | ✅ |
| 报告列出两项待人审的提议值 | 本报告 §4 | ✅ |
| 逐项引用 S3-0 的 CapIR 输入契约 | ADR §13 D-mig-2（§7.1.1 三类来源 + §7.1.2 硬约束 + §7.1.3） | ✅ |
| 逐项引用跨 target 表达式/方言边界 | ADR §13 D-mig-4（12 行目标差异表，含负责人） | ✅ |
| 逐项引用分析独立消费契约 | ADR §3 D-dp-9 + §13 D-mig-11 | ✅ |
| 逐项引用兼容清单 | ADR §13 D-mig-12 三类登记（甲 21 / 乙 8 / 丙 13） | ✅ |
| **未决事项列出裁决与实现责任** | ADR §14 的 Q1–Q14，每项含「建议 + 归属任务」 | ✅ |
| **不得用「只读 TIR」代替可移植性证明** | ADR §13 D-mig-2 明确写：「『Renderer 只读 TIR』**不能**被当作 CapIR 可移植性的证明。可移植性由 CapIR 完备输入契约承担，不由架构口号承担」 | ✅ |
| §0–§12 明确区分「未接线」与「已落地」 | ADR §13 D-mig-12 开头：「若把这些算作『v1 已有能力』，T12a 会要求 v2 复现根本没实现的东西」 | ✅ |
| 注明旧计划已被本目录取代 | ADR 头部「取代」行 | ✅ |
| SC 只读，不给 SC 旧计划写标注 | SC 零操作；取代说明只写 WT | ✅ |
| 不推翻或扩充 `00-decisions.md` | 无任何决策被改动；唯一「偏离」是 D-money，而它是**人审已裁决**的 D2（见 §2.4） | ✅ |
| 不改 `theory/` 或 `spec/` 正文 | 零改动；相关修订全部登记为归属任务（Q10） | ✅ |
| 改任何代码 | 零代码改动 | ✅ |

### 2.2 §0–§12 章节映射（硬性要求 1）

`00-decisions.md` 的每一节都有对应章节，无遗漏：

| `00-decisions.md` | ADR 章节 | 该节决策条目 |
|---|---|---|
| **§0** 被否决的路线 | **§1 被否决的路线（D-neg）** | D-neg-1 ~ D-neg-4 |
| **§1** 底座与基础决策 | **§2 底座与基础决策** | D-base、D-bir、D-expr、D-target、D-engine、D-output、D-dp、D-freeze、D-verify（9 条，全部到位） |
| **§2** DP 统一模型 | **§3 DP 统一模型（四层）** | D-dp-1 ~ D-dp-11（L1/L2/L3/L4、两段编译、产物、两条硬约束、角色语义、分析轨 + V1 + V7） |
| **§3** Service | **§4 Service** | D-svc-1（command）、D-svc-2（export） |
| **§4** Metrics | **§5 Metrics** | D-met-1 ~ D-met-5 |
| **§5** Breakdown | **§6 Breakdown** | D-bd-1 ~ D-bd-3 |
| **§6** WireContract | **§7 WireContract（L4）** | D-wire-1 ~ D-wire-4 |
| **§7** Action | **§8 Action** | D-act-1 ~ D-act-7 |
| **§8** Presentation 与 Interaction Pattern | **§9 Presentation 与 Interaction Pattern** | D-pres-1 ~ D-pres-10 |
| **§9** 验证分层 | **§10 验证分层（替代 run.sh）** | D-t0、D-t1、D-t2、D-t3 |
| **§10** 编号冲突 | **§11 诊断码编号冲突（S2a 统一处理）** | D-code-1 ~ D-code-4 |
| **§11** 执行与验收边界 | **§12 执行与验收边界** | D-exec-1 ~ D-exec-8 |
| **§12** 跨项目实证后的迁移约束 | **§13 跨项目实证后的迁移约束** | D-mig-1 ~ D-mig-12（含 D-mig-3a） |

ADR 另有 §14 待决问题、§15 两项提议值、附录 A 追溯索引。

### 2.3 四段式完整性（硬性格式要求）

ADR 共 **84** 条决策，每条均为四段式。用 `awk` 逐块扫描（不用 shell grep，避免 BSD 陷阱）验证：

```
决策条目: 84
背景: 84
决策: 84
依据: 84
后果: 84
```

**零缺失**。（写作过程中曾有 48 条只有三段，已全部补齐 `**背景**：` 后复验。）

### 2.4 关键裁决整合自证（任务书表格逐行核对）

| 裁决 | 任务书要求 | ADR 位置 | 判定 |
|---|---|---|---|
| **D1** | CEL 与结构化谓词分层并存 | §2 D-expr + 实施约束 1–4 全部登记 | ✅ |
| **D2** | `money` 改 int 存储；⚠️ 必须显式登记为「已批准的 v1→v2 变化」 | **§13 D-mig-5**，标题即 `D-money：money 改 int 存储（**已批准的 v1→v2 变化**）`；含 6 项影响面表 + 归属 + T12a 义务 | ✅ |
| **D3** | `Validatable` 暂不删除，登记为无消费点扩展点 | §13 D-mig-6 | ✅ |
| **D4** | CapIR 保留完整 provenance + v2 TIR 可选旁挂 trace | §13 D-mig-7（含「不得削弱 PROC-TRACE-001」的硬边界） | ✅ |
| **D5** | 收款额累计进订单已收额；**退款/负数/多币种属业务决策，明确排除** | §13 D-mig-8（含范围收窄表 + 边界提醒 + 方法论登记） | ✅ |
| **D7** | acceptance 无执行入口 → 转 `gap.md` GAP-001，T12a 落地前必须关闭 | §13 D-mig-9 | ✅ |
| **V1** | 两层可见性模型 `write_only` + `sensitive`，含 sc-mini 三条配套规则 | §3 D-dp-10（5 条实施约束 + 2 个后果） | ✅ |
| **V7** | 卫星常量键需要输出，且不进入 DP 授权分拣 | §3 D-dp-11（含 6 个实测卫星键与机制出处） | ✅ |
| **V6 / D9** | v1 确实生成独立 transition 路由；S3a-2 需复现而非新建 | **§13 D-mig-3a**（含 `scc_api.php.jet:20-24` 模板原文 + 端到端复现表 + 「原推断错在哪」） | ✅ |

**任务书表格 9 行全部整合，无遗漏。**

### 2.5 未用「只读 TIR」代替可移植性证明（硬性要求 2）

三处证据：

1. **§2 D-base 的后果**显式写：「『Renderer 只读 TIR』**不能**被当作 CapIR 可移植性的证明。可移植性由 §13 的 CapIR 完备输入契约承担，不由架构口号承担。」
2. **§13 D-mig-2 的背景**点明逻辑链：D-base 只证明了**渲染阶段**的边界；若 CapIR 缺字段/关系语义，新 lower 必须回读 BIR → D-dp-7 硬约束同时破产。
3. **§13 D-mig-2 的依据**是 `S3-0-estimate.md` §7.1 的**实测契约**（三类来源划分 + 14 项逐项契约 + 硬约束「不含物理表名/列名/框架词法」+ §7.1.3 的 `Enrichment` 与双向校验），不是架构描述。

三类登记在 **§13 D-mig-12** 逐项落地：甲（已交付）21 项、乙（已有缺陷）8 项带证据与归属、丙（新增能力）13 项；另附 37 个完全未被 lower 消费的 CapIR 顶层键清单。

### 2.6 旧计划取代说明（硬性要求 3）

ADR 头部「取代」行：

> `SC/docs/archive/plans/merge-sc-into-parent.md`（历史来源，原位于 `SC/docs/integrate-into-parent/`）。**该计划已被本 ADR 与 `docs/planning/integrate-sc-mini/` 整个目录取代**，其「复制包 + 改写 import」路线被否决（见 §1）。**SC 仓库始终只读**，本 ADR 不在 SC 内做任何标注

另在 §1 D-neg-1 的背景中复述旧计划路径。**SC 目录本次零操作**。

### 2.7 两项提议值（硬性要求 2 / 交付物 2）

| 项 | 备选 | **ADR 中的提议值** | 理由摘要 | ADR 位置 |
|---|---|---|---|---|
| WIRE 码族前缀 | `WIRE-*` / `PROJ-WIRE-*` | **保留 `WIRE-*`**，在 DP 文档注明是 DP 码族子段 | WIRE 码是 HTTP 词法/线缆形状，语义独立于 DP 的授权投影；改前缀会让 233 个码的对齐更复杂 | §7 D-wire-3 + §15.1 |
| `InteractionRule` 改名 | — | **采纳 `PatternInteraction`** | 现有 `internal/pattern/interaction.go:18-21` 的 `InteractionRule` 指 Pattern 之间的非单调交互，与呈现侧「Interaction Pattern」同名不同义 | §9 D-pres-8 + §15.2 |

两项**均写为「提议值，待人审」**，未自行决定。ADR Status 保持 `review`。

---

## 3. 硬闸门与测试基线

### 3.1 `scc conformance`

```
$ go build -o /tmp/scc-adr ./cmd/scc && /tmp/scc-adr conformance
conformance exit=0
✓ 计数: 42
✗ 计数: 0
```

**42/42 通过，0 失败，exit 0**——与 S0 基线一致。本任务不改代码，此项只证明**没碰坏**。

### 3.2 `go test ./...`

`go test exit=1`，**5 处失败，与 S0 记录的基线逐项一致**：

| # | 包 | 测试 | 失败原因（实测输出） | 与基线一致 |
|---|---|---|---|---|
| 1 | `internal/bir` | `TestPositiveSamplesValidate`（子用例 `/lifecycle`） | `PROC-004 … field resources not found in type bir.Document`（`conformance/level-2/lifecycle/business.ir.yaml` line 3） | ✅ |
| 2 | `internal/pattern` | `TestDefaultRegistryHasExpectedPatterns` | `registry_test.go:24: KnownNames() count = 28, want 30` | ✅ |
| 3 | `internal/pattern` | `TestExpandEntity_DuplicatePattern` | `registry_test.go:122: expected PAT-002 in error, got: … (PAT-003)` | ✅ |
| 4 | `internal/pattern` | `TestExpandEntity_MultiPatternMerge` | `registry_test.go:243: unexpected error: … lifecycle field "name" must be an enum (PAT-003)` | ✅ |
| 5 | `internal/pattern` | `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` | `registry_test.go:377: unexpected error: … filter_operators must declare at least one operator (PAT-SRCH-003)` | ✅ |

**失败数未增加（5 = 5），失败原因未改变。**

**交叉印证**：这 5 处失败正是 ADR 登记的既有缺陷的**可执行证据**——
`28 ≠ 30` 对应 §11 D-code-2（「`TestDefaultRegistryHasExpectedPatterns` 期望 30 是**测试期望过时**」，实际注册 28）；
`PAT-002` vs `PAT-003` 对应 §11 D-code-2 的「父项目内部语义漂移」；
`PAT-SRCH-003` 的存在进一步印证 §11 D-code-4 的**前缀重编号**必要性（sc-mini 的 `PAT-*` 与父项目的 `PAT-*` 语义已经不同）。

---

## 4. 两项待人审的提议值（决策请求）

请就以下两项裁决。**未获批前 S1 / S2a 不解锁。**

### 4.1 提议值 A：WIRE 码族保留 `WIRE-*`

- **提议**：保留 `WIRE-*`，在 DP 文档注明它是 **DP 码族的子段**。
- **备选**：改为 `PROJ-WIRE-*`。
- **理由**：① WIRE 码是 **HTTP 词法 / 线缆形状**，语义独立于 DP 的授权投影；`PROJ-` 前缀会暗示这些检查属于授权投影，与「CrossCheck 是形状一致性检查，不是授权检查」冲突。② 改前缀会让 sc-mini 的 **233 个码**的对齐更复杂——每个 WIRE 码都要重命名并同步映射表，而映射表的唯一所有者是 S2a。
- **若采纳需连带处理**：① sc-mini 另有 `PRES-WIRE-*` 前缀，二者关系需在 S2a 映射表中一并明确；② `WIRE-*` 属**新增命名空间**（父项目 `spec/06` §5.3 现有 `KERN-*` / `PAT-*` / `EXPR-*` / `CAP-*` / `ACT-*` / `PROC-*`），须由 **S2a** 登记（**本 ADR 未改 `spec/06` 正文**）。
- **决策授权来源**：`00-decisions.md` §6「前缀由 S0-adr 决定」。

### 4.2 提议值 B：`InteractionRule` → `PatternInteraction`（采纳）

- **提议**：**采纳**。父项目 `internal/pattern/interaction.go:22` 的 `InteractionRule` 改名为 `PatternInteraction`；「Interaction Pattern」留给呈现侧。
- **同名不同义的实证**：`interaction.go:18-21` 注释写「a sparse, strong-typed **non-monotonic interaction**… applied after the monotonic merge… guards are ANDed (conjoined)」——它指 **Pattern 之间的非单调交互**（如 `approval.freeze_on_submit` × `field-security.writable_by`），与呈现侧的「Interaction Pattern」（`conditional-reveal` / `filter-linkage` 等）是两个不同层的概念。
- **实施归属 S6a**（代码改动，本 ADR 不执行）。涉及 `InteractionProvider`（`:36`）、`ApplyInteractions`（`:42`）、`addGuard`（`:69`）、`replaceIf`（`:124`）、`CreateFreezeInteraction`（`:174`）。
- **注**：`00-decisions.md` §8 第 7 条**已写明**「改名为 `PatternInteraction`」——本项实质是**确认而非新决策**。若人审否决，同名不同义的歧义将持续存在。

---

## 5. ADR 中标记为「待决问题」的项

ADR §14 登记 **14 项**。完整内容见 ADR；此处按优先级摘要：

| # | 问题 | 优先级 | 建议 | 归属 |
|---|---|---|---|---|
| **Q1** | GAP-001 关闭节点表述不一致（裁决记录「S3d 之前」vs `gap.md`「T12a 落地时」） | 高 | 确认 `gap.md` 表述，同步修订裁决记录措辞 | 人审（文档同步） |
| **Q2** | D2 的 int 位宽；`quantity` 是否也用 int；JPY 等无小币种货币如何表达 | 高 | int 位宽建议 **`bigint`**（约 9223 万亿元；`int` 只到 2147 万元） | S3a-4（不阻塞 S3a-0） |
| **Q3** | D1 实施约束 4：「走前端可见」的具体清单 | 高 | 原则已定，名单需 S3a-0 盘点后确定 | S3a-0 |
| **Q4** | D8：V1 / V2 / V3 是否接受建议 | 中 | V1 接受但**保留 `data` 为默认**；V2 接受；V3 接受但**分两步** | S3a-1 |
| **Q5** | `reporting.ranges` 跨实体同名 range 不一致：报诊断 vs 应用级词汇 | 中 | **报诊断**（推荐） | S4 RFC |
| **Q6** | H4 `edit-prefill` 是否进本轮 | 中 | v1 连可写字段的 prefill 也没有；若不进必须**显式标 `pending`** | S6a |
| **Q7** | F3：`tir.PageCol.CellExpr` 疑似死字段 | 中 | **不擅自删**；它是前端可见表达式本该承载降级诊断的位置 | S3a 首批 |
| **Q8** | D-output 的 manifest 覆盖面：9 类绕过输出会被清理契约误清 | 中 | S2b 已交付 manifest，但 S6b/S7 交付时须确认覆盖面已扩 | S6b / S7a / S7b |
| **Q9** | 命名切片（scope）的位置 | 中 | 候选：search `saved_views` 编译期声明 / lifecycle state 自动派生 | RFC |
| **Q10** | `INTERACTION.md` §2.3 / §9 的修订 | 中 | 已采纳三类划分；**本 ADR 未改 `theory/` 正文** | S6a |
| **Q11** | D3 三档中另 **14 个零消费能力**的处置 | 中 | ①接线 ②标 pending ③待人审移除；**不擅自移除任何一项** | S3a-5 |
| **Q12** | D6 Policy 边界：编译产物 vs 运行时装配 | 中 | **Policy 保持编译产物**，SRA 提供 `AuthzCompiler` | S3a-3 |
| **Q13** | GAP-002 软删除：v1 是否承诺软删除 | 中 | 若承诺 → 补 `use SoftDeletes` + acceptance；若不承诺 → **显式降级并发诊断，不静默硬删** | S3a |
| **Q14** | S6c 的 `INTERACTION.md` 修订与本 ADR §9 登记是否并案 | 低 | 若 S6c 只做 RFC，需确认三分法与 layout 分工是否一并定案 | S6a / S6c |

**三项高优先级（Q1 / Q2 / Q3）都不阻塞 S1 与 S2a**——Q2 属 S3a-4 实现细节，Q3 属 S3a-0，Q1 是文档同步。

---

## 6. 发现（任务范围外，仅记录不处理）

### F-ADR-1｜`docs/patterns/README.md` 有两处文档缺口（S3-0 已记录，本次复核仍在）

- **「实现进度」表缺 5 行**：`attachment`、`validation`、`webhook`、`reporting`、`search`——有 Go 实现、有 registry YAML、已注册（`KnownNames()` 28），但状态索引表只列 23 行。
- **「已知债务（merge 白名单）」段已过时**：该段称 `sequence`/`tree`/`pagination`/`webhook`/`reporting`/`SoDConstraints` 经 `capabilityMerger.merge()` 后会丢失；实测 `merge.go` 对这些字段**均有 `m.out.X` 赋值**，且探针样例实跑证实它们**确实出现在 `capability.ir.yaml` 中**。
- **重要区分**（S3-0 §8 F7 已强调）：**merge 白名单的债务已修**，但「**投影出来无人消费**」的债务仍在（37 个 CapIR 顶层键）。**两者不可混淆。**
- **归属**：文档 owner。**本次未改**。

### F-ADR-2｜`registry.go` 的注释与 README 不一致

`internal/pattern/registry.go:126-130` 仍称 `sequence` / `audit-log` / `snapshot` / `permission-propagation` / `ledger` / `multi-company` / `import-export` / `document-flow` 是「Validation-only expanders… project no capability in this wave」，但 `merge.go` 对这些字段**都有赋值**。注释需**按字段逐个改，不能整体删**（`permission-propagation` 确实无 CapIR 字段）。
**归属**：S3a-5 或独立文档修复。**本次未改。**

### F-ADR-3｜BSD grep 的 `\b` 陷阱已导致一次假阴性（方法论登记）

本轮撰写 ADR 时，`grep -n "merge-sc-into-parent\|docs/integrate-into-parent"` 返回**空**（因 `\|` 在 BRE 中不作交替），而该内容**确实存在于 ADR 第 9 行与第 46 行**。改用 `grep -n "取代"` 与 `grep -n "archive"` 后确认命中。
**这与 README §「本机 shell 陷阱」表记载完全一致**（该表已警告 `\|`；S3-0 §8 F2 另发现 BSD grep 也不支持 `\b`）。本报告 §2.3 的四段式完整性校验因此改用 `awk` 逐块扫描而非 shell grep。
**建议**：`00-decisions.md` 层面的「或」检索一律用 `grep -E`；「应为空」的校验不要只靠 shell grep。

### F-ADR-4｜S3-0 盘点结论曾被复核推翻一次（方法论登记）

S3-0 报告 §7.3 与 F4 记载「未找到『独立 transition 路由』的生成代码」，并列为 V6 阻塞项。§10.4 复核**推翻**了该推断：`templates/laravel/overlays/scc_api.php.jet:20-24` 在 `HasTransition` 为真时**确实**发一条独立路由。
**原推断错在**：从缺失证据推断不存在——只看了 `crudActions`（5 个 CRUD 动词）证明不了没有第三条路由。
**已在 ADR §13 D-mig-1 与 D-mig-3a 双处登记**，作为「盘点结论也需复核」的依据。

### F-ADR-5｜`restrictedFieldSet` 的注释与其行为矛盾（既有缺陷，已在 ADR 登记）

`internal/pass/lower.go:599-608` 的注释自述「hide the column, still return full data security illusion」，但它把「按角色授权」退化为「**全员剔除**」——它修的是**反方向**问题（避免无条件返回），代价是**授权角色也拿不到**。对应 §7.2.1（乙）缺陷 3 与 V4 语义修正，归属 S1/S3a。**本次仅登记，未改。**

---

## 7. 未完成项

| 项 | 状态 |
|---|---|
| ADR 的 `Status` 推为 `accepted` | **未做**，等人审批准后回填 |
| §15 两项提议值定稿 | **未做**，等人审裁决 |
| §14 的 Q1–Q14 裁决 | **未做**，登记完毕待人审 |
| S1 / S2a / S3a 实现 | **未开始**，按任务书停止条件 |

**停止条件已触发**：任务书「写完后停下等人审」。**本次到此为止，不开始 S1 或 S2a。**

---

## 8. 提交

**提交 SHA：`9bc9f88c7213a7b437593151328277646835d93c`**（短 SHA `9bc9f88`）

```
 docs/planning/integrate-sc-mini/reports/S0-adr.md  |  270 ++++
 docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md | 1329 ++++++++++++++++++++
 docs/rfcs/README.md                                |    1 +
 3 files changed, 1600 insertions(+)
```

**恰好 3 个文件**，与交付物清单一致。

**未卷入他人在途改动**——提交后工作区仍有：
```
 M docs/patterns/i18n.md
 M docs/rfcs/RFC-0007-i18n-localization.md
```
（这两项属其他 agent 的在途工作，**未暂存、未提交、未改动**。）

**未使用 `git commit --amend`**（本仓库已因此踩坑：amend 会把已暂存的他人在途改动一并卷入）。
