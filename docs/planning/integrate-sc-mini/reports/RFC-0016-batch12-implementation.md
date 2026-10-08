# RFC-0016 批次 1 与批次 2 实施报告

| 项 | 值 |
|---|---|
| RFC | [RFC-0016-endpoint-identity-key.md](../../../rfcs/RFC-0016-endpoint-identity-key.md) |
| 范围 | 批次 1（规范变更）+ 批次 2（实现 + 配套测试 + 新增 golden） |
| 分支 | `integrate/sc-mini` |
| Commit 1（批次 1） | `537dccc` — `docs(spec): key endpoints on (resource, path) per RFC-0016` |
| Commit 2（批次 2） | `9604c6f` — `fix(pattern): key endpoints on (resource, path) per RFC-0016` |
| 硬闸门 | `scc conformance` **43/43、exit 0**；`go test ./...` **剩余 1 处失败**（既存、不涉及本变更） |
| 批次 3 | **不做**（路径映射规则归 target 词汇表，S3b 范围） |

---

## 1. 批次 1：规范变更 diff 摘要

单文件 `spec/03-pattern-composition.md`（+25 / -1），三处：

| # | 位置 | 变更 |
|---|---|---|
| 1 | §3.2 表格行（:69） | `resource` → `(resource, path)`；冲突面 `style`、`path` 或 `parameter` 不同 → `style` 或 `parameter` 不同 |
| 2 | §3.2 表下 | 新增说明段：`(resource, path)` 二元组语义；`path` 从 shape 面移入 identity key；`resource` 取值不受影响（仍是宿主 Entity，承担「对谁」维度，与 `path` 的「在哪」正交）；诊断键拼写 `endpoints[Invoice|invoices]` |
| 3 | §5 新增 §5.6 | `PAT-CONFLICT-001` 的确切诊断格式示例，与 §5.4 Relation 示例的 `key=relations[lines\|collection]` 同一 `\|` 分隔惯例对齐 |

**§4.2 的「Endpoint `resource` 等于宿主 Entity」不变量按 RFC §5.3 原样保留。**
这是本 RFC 最易被误读处，故在规范文本与 commit message 中都显式区分了
「`resource` 的取值约束」（§4.2 不变量，不变）与「Endpoint 的 identity key」
（§3.2 分组规则，改为二元组）两个概念。

**§5.2（§2 Terms）与 §5.5（§5.2 示例）经核对无需修改**：
Terms 的「Identity key」定义本身已足够，复合键先例由 `Relation` 行的
`(name, kind)` 确立；§5.2 的两个 fragment 恰好同 `resource` 同 `path`，
在新规则下依然成立且语义更正确。

`theory/mda/08-transformation-composition.md:121` 表述为「不同 identity key → 并存」，
与新规则**相容**，未改（符合批次 1 验收）。

---

## 2. 批次 2：代码变更 diff 摘要

### 2.1 实现（2 行）

`internal/pattern/merge.go:66-72`：

```go
 for _, incoming := range src.Endpoints {
-	key := incoming.Resource
+	key := incoming.Resource + "|" + incoming.Path
 	if idx, ok := m.endpointIndex[key]; ok {
 		current := &m.out.Endpoints[idx]
-		if current.Style != incoming.Style || current.Path != incoming.Path || current.Parameter != incoming.Parameter {
+		if current.Style != incoming.Style || current.Parameter != incoming.Parameter {
 			return m.conflict(origin, "endpoints["+key+"]", *current, incoming, m.endpointOwner[key])
 		}
```

诊断键 `"endpoints["+key+"]"` 拼写自动随 `key` 变为 `endpoints[Invoice|invoices]`，
无需另改。`appendUnique` 的 actions stable union 分支不变。

**未动的文件（按任务约束）**：`merge.go:553` 的 `resource == 宿主实体名`
`PAT-INV-001` 检查；`search.go` / `crud.go` / `attachment.go`（尤其未动斜杠，
RFC §8.3 已否证「统一斜杠」）。

### 2.2 fixture 修改的**理由**（不是放宽断言）

`internal/pattern/registry_merge_test.go:178-187`，`endpoint shape` 子用例：

```go
 a: {Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote"}
-b: {Resource: "Quote", Style: "rpc",         Path: "quote",  Parameter: "id"}
+b: {Resource: "Quote", Style: "rpc",         Path: "quotes", Parameter: "id"}
-key: "endpoints[Quote]"
+key: "endpoints[Quote|quotes]"
```

**原 fixture 在新键下根本不该报冲突**：它的 `a` 与 `b` 同 `Resource` 但
`Path` 不同（`quotes` vs `quote`），按 `(resource, path)` 键这是**两个不同端点**，
各自成格、不构成冲突。断言逻辑（`:232` 要求 `PAT-CONFLICT-001` 且错误文本含
`tc.key`）与两个 Origin 的检查（`:235`）**一字未改**，仍要求「同键不同 shape
必须被拒」。

改法是把 fixture 修正为「同一端点形状分歧」的**正确表达**——同 `Resource` +
同 `Path`，仅 `Style`/`Parameter` 不同。原 fixture 守的不变量需要一个真正
同键的样本；沿用旧 fixture 等于让断言自相矛盾（要么改断言放弃不变量，
要么换一个真正同键的样本）。这是 RFC §4 方案丁的前提条件：**方案甲
（只改索引不补形状检测）已被实测否证，正是因为它使本用例由绿转红。**

`TestCapabilityMergeRejectsConflictingClaims` 全部 **7 个子用例通过**
（`endpoint_shape` / `API` / `menu` / `page_shape` / `relation` /
`lookup_metadata` / `lookup_boolean_zero_value`）。

---

## 3. 新增 golden：位置与保护内容

### 位置

```
conformance/level-2/crud-search/input/business.ir.yaml      （28 行）
conformance/level-2/crud-search/expected/capability.ir.yaml （81 行）
```

登记点：`internal/conformance/runner.go` 新增 `runEndpointIdentityKeyGolden()`，
在 `runLevel2()` 末尾调用，`recordPass("level2.endpoint_identity_key")`。

### 沿用的既有惯例（未自创格式）

先查清了父项目三条惯例，全部沿用：

| 既有惯例 | 依据 | 本次沿用情况 |
|---|---|---|
| 正例 golden = `<case>/input/` + `<case>/expected/` | `conformance/level-1/quote-to-cash/`、`level-2/{quote-to-cash,procurement}/` | 完全同构 |
| 检查在 `runner.go` 显式登记并 `recordPass` | `runner.go:112` `positive.expand`、`:187` `level2.expand` | 同构，新增 `level2.endpoint_identity_key` |
| 证据索引登记在 `COVERAGE.md` | `conformance/level-2/COVERAGE.md`「Reference-implementation regressions outside Level 2 Core」表 | 已登记 |

**放在 level-2 而非 level-1 的理由**：`search` 需要 BIR 0.2
（`internal/bir/validate.go:129` 对 0.1 文档报 `PROC-001`），而 level-1 是
0.1-only profile，故 level-2 是唯一合法位置。

### 它保护什么

golden 断言三条 endpoint **按 path 分格**，与 RFC §9 F2 实测输出逐条一致：

```
ep[0] path="invoices"          actions=[list create get update delete]
ep[1] path="/invoices"         actions=[list]
ep[2] path="/invoices/search"  actions=[search_list list_saved_views create_saved_view
                                      update_saved_view delete_saved_view run_saved_view]
```

**这正是 RFC §6.4 指出的缺口**：修复前全部 checked-in golden 都出自单个
`crud` pattern，每条 endpoint 都是它的单条产物，identity 键分组对它们是
恒等变换——修复前后逐字节相同，同类回归会再次静默通过。

**已实测该 golden 有效**：临时把索引键回退为 `incoming.Resource`（并恢复
`Path` 比较）后，该检查立即失败：

```
CONF-001 level2.endpoint_identity_key: PAT-CONFLICT-001: entity Invoice:
capability endpoints[Invoice] conflicts between pattern "crud" ...
```

随后已完整还原（`git diff` 确认 `merge.go` 只余预期的 2 行改动）。

### 为何只断言 CapIR（不加 backend/frontend golden）

实测 `scc compile` 该输入会在 render 阶段硬失败：

```
laravel render: target.yaml: steps[1].id=crud op=backend_crud:
scc overlay: actions.search_list: not registered in
templates/laravel/overlays/registry.yaml
```

这正是 RFC §9 **F1**（search 的 6 个 action 未在 overlay registry 注册，属
S3b）。补 backend/frontend golden 会把该缺口**固化为期望行为**，反而阻碍
F1 修复。故本 case 只做 `compile.Check` + CapIR 比较，并额外断言
`len(Diagnostics) == 0`（保证输入本身干净，失败必来自 identity key 而非
其它原因）。这一取舍已写入 `runner.go` 的函数注释与 fixture 的头部注释。

---

## 4. 七项回归场景（RFC §8.1）逐项核对

全部**通过**。多数由既有测试直接覆盖，场景 5/6/7 另写临时探针**实测**
（探针已删除，未留在工作区）。

| # | 场景 | 核对方式 | 结果 |
|---|---|---|---|
| 1 | `crud × lookup` 两种声明顺序 | `TestRegistryMergesCrudAndLookupInEitherOrder` | ✅ PASS。断言 `len(Endpoints)==1` 不变（lookup 不发 endpoint；单 pattern `crud` 恒 1 条） |
| 2 | `crud + crud-behaviors` | `go test -run 'CrudBehaviors\|CrudBehavior'` | ✅ 15 个测试全绿。`crud_behaviors` 不发 endpoint，其字段增强经独立槽位（`DeleteSemantics`/`OptimisticLock`/`SystemFields`）合并，未被新分组拆开 |
| 3 | `crud + lifecycle + approval` | `TestApprovalFreezesUpdateViaInteraction`、`TestReplaceIfIsGatedUntilRealUseCases`，及 approval 全系列 | ✅ 全绿。guard 由 interaction phase 在 merge 之后挂载，不经索引键；单 endpoint 组合下 `Endpoints[0].Guards` 断言不变 |
| 4 | `master-detail` 组合 | `TestMasterDetailLevel2Golden`、`TestMasterDetailExamplesGolden`、`TestMasterDetailCascade`、`TestMasterDetailNegativeDiagnostics` | ✅ 全绿。Relation 键 `(name, kind)` 不受 Endpoint 键影响；同批次 endpoint 断言逐字节未变 |
| 5 | 多 Pattern 组合的顺序无关性 | **实测探针**：`crud+search` 与 `search+crud` 两种声明顺序 | ✅ PASS。两种顺序产出**完全相同的 3 个 endpoint 键集合**，`(resource, path)` 键与各 endpoint 的 actions 及其顺序逐一相等。序列化顺序稳定性另有 `positive.determinism` / `normalize_idempotence` 覆盖（conformance 已跑，exit 0） |
| 6 | `permission-propagation` / `rbac` 的 `actionVocabulary` | **实测探针**：`crud+search+ownership(read)` 与未声明 action 对照 | ✅ 无 masking。多 endpoint 使词表变大（放宽方向），实测：①`ownership(read)` 在 3 endpoint 下正常通过；②未声明的 `teleport` 仍报 `PAT-003 ... is not declared`；③加与不加 `search`，`PAT-003` 的判定**完全一致**，即词表变大未掩盖任何 `PAT-003` |
| 7 | `attachment`（若将来被 BIR 引用） | **实测探针**：`crud+attachment` | ✅ 仍报 `PAT-INV-001: endpoint resource "attachments" must equal its host entity`。与 RFC 预测一致——新键**不修复**这一点（`merge.go:553` 不在本 RFC 范围），attachment 仍需自行改名或另立 RFC（F5） |

---

## 5. 硬闸门结果

```
$ go build -o /tmp/scc-rfc ./cmd/scc          # OK
$ /tmp/scc-rfc conformance
  43 checks, exit 0                            # 42 → 43（新增 level2.endpoint_identity_key）

$ go test ./...
```

### conformance

**43/43 通过、exit 0**，无任何 `✗`。基线为 42/42，新增 1 项 golden 检查。

### go test 剩余失败：1 处

| 测试 | 状态 | 核对 |
|---|---|---|
| `TestPositiveSamplesValidate/lifecycle`（`internal/bir`） | **仍失败** | `PROC-004`：`conformance/level-2/lifecycle/business.ir.yaml:3` 的 `resources` 字段不在 `bir.Document`。**改前改后逐字相同**，既存问题（`PROC-004`），不涉及本变更 |
| `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`（`internal/pattern`） | **由红转绿** ✅ | 本 RFC 的目标用例。原错误 `PAT-CONFLICT-001: entity Invoice: capability endpoints[Invoice] conflicts` 已消失 |
| `TestDefaultRegistryHasExpectedPatterns` | 不在基线内 | 已在 `6fa589dd` 修复并转绿，与本任务无关 |

**基线核对**：动手前实测基线为 **2 处失败**（`TestPositiveSamplesValidate` +
`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`），与 team-lead
核实一致。改动后为 **1 处**，比基线少 1 处且**剩余失败原因不变**。
**未出现第 3 处失败**（即无回归），全部断言均未放宽。

### gofmt

四个改动过的 Go 文件（`merge.go`、`registry_merge_test.go`、`runner.go`、
`runner_test.go`）**改前改后均 gofmt-clean**（用 `git show HEAD:file | gofmt -l`
对比确认），无需格式化。`internal/pattern/` 目录整体的 gofmt 不干净问题
未被扩散——未触碰其他文件。

---

## 6. 检查数变更说明

新增 golden 使 conformance 检查数变化，已同步更新
`internal/conformance/runner_test.go`：

| 断言 | 改前 | 改后 |
|---|---|---|
| `TestLevel1Suite` | 25 | 25（不变，本 case 属 level-2） |
| `TestLevel2CumulativeSuite` | 42 | **43** |
| `TestPresentationExtensionSuite` | 60 | **61** |

顺带修正：extension 断言的说明文字原为 `41 core + 19 extension`（与实际的
42+18 不符），已改为准确的 `43 core + 18 extension`。**只改期望数字，未改
任何断言的严格程度。**

---

## 7. 发现（范围外，仅记录）

| # | 发现 | 归属 |
|---|---|---|
| **F1（复现确认）** | `search` 的 6 个 action 未在 `templates/laravel{,-cap}/overlays/registry.yaml` 的 `actions:` 注册 → `scc compile` 在 render 阶段硬失败。**本次实测复现**，故 `crud-search` case 只能做 CapIR golden | S3b（与 RFC §9 F1 一致）。**在 F1 修好前不得声称「search 已可用」** |
| **F2（复现确认）** | 新键下同一实体有 `invoices` 与 `/invoices` **两条并存 list 端点**，CapIR 层合法，但 `Route::apiResource` 会对两条各生成一次 `index` | S3b 批次 3（路径形态归 target 词汇表，RFC §8.6） |
| **新发现：conformance 检查数说明文字与实际不符** | `runner_test.go` 原写 `41 core + 19 extension`，而 `TestLevel2CumulativeSuite` 断言 42、`TestPresentationExtensionSuite` 断言 60（即 42+18）。文字自 42/60 起即已偏差 1 | 已在本次随期望值更新一并修正为 `43 core + 18 extension` |
| **新发现：`search` 需 BIR 0.2，故无法在 level-1 承载** | `validate.go:129` 对 0.1 文档报 `PROC-001`；level-1 是 0.1-only profile。这是本 case 只能落 level-2 的原因，非缺陷 | 仅记录，供后续 case 选址参考 |

---

## 8. 未完成项

| 项 | 原因 |
|---|---|
| 批次 3（路径映射规则归 target 词汇表） | 按任务约束**不做**。S3b 范围，RFC §7 / §8.6 有完整说明 |
| `crud-search` 的 backend/frontend golden | 阻塞于 F1（overlay registry 缺口）。F1 修好后可补，届时应同时加 `runDeterminism` 覆盖 |
| `spec/appendix-b-open-decisions.md` §1 跨切表新增 X10 建议 | RFC 头部「Spec impact」提及，但 §7 批次 1/2 的范围界定未含该文件，**未擅自扩大批次 1 范围**。建议在 RFC 转 `accepted` 的裁决批次一并处理 |
| `theory/` 正文 | 已核对 `theory/mda/08-transformation-composition.md:121` 表述为「不同 identity key → 并存」，与新规则**相容**，无需改 |
| `templates/`、新诊断码 | 均未涉及。`PAT-CONFLICT-001` 现有四条要求在新键下全部可满足（宿主来自 `m.out.Entity`、键来自新索引、Origin 来自 `endpointOwner`、差异值来自 `%v` 打印两端点） |

---

## 9. 停止条件核对

| 条件 | 是否触发 |
|---|---|
| 需改 `templates/` | ❌ 未触发 |
| 需新增诊断码 | ❌ 未触发 |
| 需改 `theory/` 正文 | ❌ 未触发 |
| 新增 golden 所需惯例与父项目现状冲突且无法沿用 | ❌ 未触发（三条惯例均成功沿用；唯一调整是按 `search` 的版本要求落 level-2） |
| 同一问题反复无进展 | ❌ 未触发 |

**未使用 `git add -A`，未使用 `git commit --amend`。** 每个 commit 前均以
`git show --stat HEAD` / `git diff --cached --stat` 确认文件清单。两个 commit
各含 1 个与 7 个文件，工作区内他人在途改动（`AGENTS.md`、`AGENTS-01.md`、
`docs/patterns/i18n.md`、`docs/rfcs/RFC-0007-i18n-localization.md`、
`docs/planning/.../S3-0-search-crud-merge-analysis.md`）**全部未被卷入**。
