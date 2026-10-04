# RFC-0016 起草报告（Endpoint Identity Key）

> 性质：**只起草 RFC，未写任何产品代码，未改 `spec/` 正文**。
> 起草过程中做过一次**已完整还原**的验证性实验（见 §4），仓库 md5 逐一比对通过。
> 交付物：[`docs/rfcs/RFC-0016-endpoint-identity-key.md`](../../../rfcs/RFC-0016-endpoint-identity-key.md)、
> `docs/rfcs/README.md` 加一行、本报告。

---

## 1. 交付物清单

| 文件 | 动作 | 状态 |
|---|---|---|
| `docs/rfcs/RFC-0016-endpoint-identity-key.md` | 新建 | 12 节，Status=`draft` |
| `docs/rfcs/README.md` | 加索引一行 | 插在 RFC-0015 与 ADR-0001 之间 |
| `docs/planning/integrate-sc-mini/reports/RFC-0016-draft-report.md` | 新建 | 本文件 |

---

## 2. 采纳的规范变更（RFC §5 核心）

### 2.1 §3.2 表格行替换（`spec/03-pattern-composition.md:69`）

**现文本：**

```
| Endpoint | `resource` | shape 相同时，`actions` stable union | `style`、`path` 或 `parameter` 不同 |
```

**提议替换为：**

```
| Endpoint | `(resource, path)` | shape 相同时，`actions` stable union | `style` 或 `parameter` 不同 |
```

并提议在 §3.2 表后补一段说明：identity key 是 `(resource, path)` 二元组；
`path` 不同即为不同端点、不再是形状分歧面；诊断键拼写为 `endpoints[Invoice|invoices]`。

### 2.2 §4.2 不变量：**保留不变**（这是本RFC 最易被误读之处）

`spec/03-pattern-composition.md:153` 的「Endpoint `resource` 等于宿主 Entity」
**明确不改**。RFC 用一张表区分了两个被混谈的概念：

| 概念 | 由谁保证 | 本 RFC 是否改变 |
|---|---|---|
| `resource` 的**取值约束**（MUST = 宿主 Entity） | §4.2 + `merge.go:553` 的 `PAT-INV-001` | **否** |
| Endpoint 的 **identity key**（分组规则） | §3.2 + `merge.go:67` | **是** → `(resource, path)` |

把 `path` 加进键**不放宽任何不变量**：`invoices` 与 `/invoices/search` 的 `resource`
仍然都是 `Invoice`，仍必须等于宿主。

### 2.3 §4.1 诊断：`PAT-CONFLICT-001` 不新增码，但键文本变

§4.1 现有四条要求（宿主 / 身份键/ 两个 Origin / 差异值）在新键下**全部可满足**，
故**不需要新诊断码**。变的只是键文本：`endpoints[Invoice]` → `endpoints[Invoice|invoices]`。
RFC 提议在 §5 新增 §5.6 给出确切格式，与已有的 §5.4 Relation 冲突示例
（`key=relations[lines|collection]`）**格式对齐**——Relation 行已用 `|` 分隔复合键，
Endpoint 采用同一拼写惯例。

### 2.4 方案丁的论证（RFC §4.1）

用形式化论证而非直觉。设端点 `e = (r, p, s, t)`：

- **等价关系**（是不是同一个）：`e₁ ≡ e₂ ⟺ r₁ = r₂ ∧ p₁ = p₂`
- **冲突条件**（同键不同shape）：`e₁ ≡ e₂ ∧ (s₁ ≠ s₂ ∨ t₁ ≠ t₂)`

**现状下二者自相矛盾**：`e₁ ≡ e₂ ⟺ r₁ = r₂`，而冲突条件含 `p₁ ≠ p₂`。
于是「`p` 不同」既被判为「不等价」（触发不了合并）又被判为「等价但冲突」（触发冲突）
——同一事实得到两条矛盾判定。这就是缺陷的形式本质。

方案丁把 `p` 从冲突面移出后，「不等价」与「等价但冲突」**恰好互补**，partition 干净，
三情形互斥且穷尽：

| 条件 | 判定 | 结果 |
|---|---|---|
| `p₁ ≠ p₂` | 不同端点，各自成格 | 新增能力，**不冲突** |
| `p₁ = p₂ ∧ s₁ ≠ s₂` | 同一端点，形状分歧 | `PAT-CONFLICT-001`（**保住检测**） |
| `p₁ = p₂ ∧ s₁ = s₂ ∧ t₁ = t₂` | 同一端点，形状一致 | `actions` stable union（**保住单调并**） |

并论证了「为什么是 `(resource, path)` 而非其他组合」：`path` 是唯一可由调用方观测的
物理寻址符（`scc_api.php.jet:17` 直接以它为路由前缀）；`{style, parameter}` 是「同一路由
如何解释」的约定，与「路由在哪」正交；四字段恰好构成「谁-在哪-怎么解释」完整三元组。
另论证了「为什么不能把 `resource` 从键里删掉」（会使 §4.2 不变量失去约束力、
诊断丢宿主维度、跨实体动作串味）。

---

## 3. 已否证方案的记录（写入 RFC §8.3）

| 方案 | 实测结论 |
|---|---|
| 甲：仅改索引 `Resource+Path`，不补形状检测 | 使 `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape` **由绿转红**。必须与丁合用。 |
| 丙：删掉 search 的 `listEndpoint` | **实测仍红**。search 仍发 `Resource:Invoice, Path:/invoices/search`，与 crud 同 Resource 撞格。 |
| 统一斜杠（`crud.go:37` → `"/"+path`） | **实测破坏 conformance**（`CONF-001 golden mismatch level-1/quote-to-cash`）。**裸 `invoices` 才自洽**——`scc_api.php.jet:17` 的 `Route::apiResource` 要求不带前导斜杠。涉及 52 处/ 12 个 golden 文件。 |
| 「根因是 `list` 重复声明」 | **否证**。重复 `list` 被 `appendUnique` 自动去重，是唯一被自动消解的部分。 |
| 乙：索引改 `'search/'+Resource+Path` | 语义上是「给 search 开后门」，等于 `spec:171` 禁止的变体。否决。 |

---

## 4. 起草期间的验证性实验（已完整还原）

为核实方案丁的实测结论（而非仅采信 S3-0 报告），我做了一次临时实验：
改 `merge.go:67/70` + `registry_merge_test.go:178-187`的 fixture，跑测试，再`git checkout`还原。

**结果（方案丁 + 配套 fixture 修正）：**

```
--- PASS: TestCapabilityMergeRejectsConflictingClaims        （含全部 7 个子用例）
--- PASS: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns
```

`go test ./...`：**恰好 2 处失败**（`TestPositiveSamplesValidate`、
`TestDefaultRegistryHasExpectedPatterns`），比基线少 1 处，**失败原因不变**。
`scc conformance`：**42/42、exit 0**。

**还原证据：**

```
$ git checkout -- internal/pattern/merge.go internal/pattern/registry_merge_test.go
$ md5 -q internal/pattern/merge.go            → 575f310d805871e2c8fa7d560ebae50c
$ md5 -q internal/pattern/registry_merge_test.go → 8a1ae9a585c9c7ec7f17250c1d25296c
  （与实验前记录值逐一相符）
$ git status --short
 M docs/patterns/i18n.md                      ← 起草前既存，非本次产生
 M docs/rfcs/RFC-0007-i18n-localization.md     ← 同上
?? docs/planning/.../S3-0-search-crud-merge-analysis.md  ← 起草前既存
$ git diff --stat -- internal/                （空）
```

另用两个临时探针测试文件取得实测数据，**均已 `rm`**：

1. **方案丁下 crud+search 的合并结果**（写入 RFC §9 F2）：

```
ep[0] resource="Invoice" path="invoices"         actions=[list create get update delete]
ep[1] resource="Invoice" path="/invoices"        actions=[list]
ep[2] resource="Invoice" path="/invoices/search" actions=[search_list list_saved_views ...]
patterns=[crud search] queryIntents=5
```

2. **attachment 的同源缺陷**（写入 RFC §2.3 / §9 F5）：

```
refs=[crud attachment]  err=PAT-INV-001: endpoint resource "attachments" must equal its host entity
refs=[attachment]       err=PAT-004: pattern "attachment" requires missing pattern "crud"
```

**未跑 gofmt**（未改任何产品文件），**未对 `spec/` 做任何写操作**。

---

## 5. 影响的测试/golden 清单

### 5.1 必改（1 处，含 2 项内容）

| 位置 | 改什么 |
|---|---|
| `internal/pattern/registry_merge_test.go:178-187` | fixture 的 `b` 改为同 `Path: quotes`（仅 `Style`/`Parameter` 不同）；`key` 改为 `"endpoints[Quote\|quotes]"` |

改法**不是放宽断言**，而是把 fixture 修正为「同一端点形状分歧」的**正确表达**——
原 fixture 同 `Resource` 但 `Path` 不同，按新键那是**两个不同端点**，本不该报冲突。

### 5.2 无需改动（已逐一核实，见 RFC §6.3）

`registry_merge_test.go` 的 `AllowsMonotoneEndpointActions`（两fragment 同 resource 同 path，
恰好是规范 §5.2 的示例，语义更正确）、`crud × lookup`、`UnionsPageFields`、
`DeduplicatesEqualClaims`、approval guard 系列；`crud_test.go`、`registry_test.go`
的 `len(Endpoints) != 1` 断言；`interaction_test.go`（直接调 `ApplyInteractions`，不经 merge）；
`contract_test.go`、`lookup_test.go`、`crud_behaviors_test.go`。

### 5.3 golden：零改动（已实测 42/42）

**当前无任何 BIR 引用 `search` 或 `attachment`**（已核实 `examples/` 与 `conformance/`
下均无 `- search` / `- attachment` 声明）。故所有 checked-in golden 中的每条 endpoint
都是单 pattern `crud` 的单条产物，identity 键分组对它们是恒等变换。

> ⚠️ **已写入 RFC 的重要提醒**：golden 因此**无法为本 RFC 提供回归保护**（修复前后
> golden 逐字节相同）。RFC §6.4 建议批次 2 **同时补一条 `crud + search` 的 CapIR golden
> 快照**，否则同类回归会再次静默通过。

---

## 6. 连带缺陷的归属建议（RFC §9）

| # | 发现 | 归属 | 是否阻塞本 RFC |
|---|---|---|---|
| **F1** | **search 的 6 个 action 未在 overlay 注册 → render 硬失败。** `search.go:151-153` vs `templates/laravel{,-cap}/overlays/registry.yaml`（只注册了 5 个 CRUD action）。链路 `crud_backend.go:93` `MapActionMethods` → `overlay_registry.go:192` `Preflight` → `Resolve` 失败 | **S3b**（target 词汇表与overlay 注册表正是该任务职责） | **否。** 批次 2 只保证 CapIR 层可合并，F1 属渲染层词汇表缺口。**但 F1 修好前不得声称「search 已可用」**——这正是「修好合并冲突就完事」会再次失败的地方。 |
| **F2** | 方案丁落地后同一实体有 `invoices` 与 `/invoices` **两条并存的 list 端点**（§4 实测输出），CapIR 层合法但会产生重复 Laravel `index` 路由 | **S3b 批次 3**（路径形态归一，属 target 拼写职责） | 否。**明确划在本 RFC 之外** |
| **F3** | `PAT-SRCH-002` 是死代码（`PAT-004` 先触发），却登记为 Active 且零 conformance 覆盖 | S2a 或 S3-0 后续 | 否 |
| **F4** | `PageCap` 合并键为 `path`，但 `samePageShape` 不清空 `Search`/`SearchFields`，而 `spec:72` 规定 Page 冲突面含 `search`。crud 与 search 的 list page `SearchFields` **可能分叉**（当前 fixture 恰好未触发） | 独立短任务（Page 身份键，非 Endpoint） | 否 |
| **F5** | `attachment` 用伪资源名，违反 §4.2 不变量。**本 RFC 不修复**（`resource` 仍 MUST = 宿主 Entity） | 随 attachment 被实际引用时另议 | 否 |

按 lead 要求，**F1 只记录归属，未塞进本 RFC 的规范变更**。本 RFC 只解决 identity key。

---

## 7. 实施批次建议（RFC §7，属 S3b 范畴）

| 批次 | 范围 | 验收要点 |
|---|---|---|
| **1 — 规范变更** | 仅 `spec/03-pattern-composition.md` §3.2 表格行 + 表下说明段 + §5.6 示例。**不改 §4.2** | 规范三处自洽（§3.2 键 / §4.1 诊断 / §4.2 不变量）；全仓无残留「Endpoint identity key = resource」表述 |
| **2 — 实现 + 配套测试** | `merge.go:67`（索引键）、`:70`（形状面去 `Path` 比较）、`registry_merge_test.go:178-187`。**`search.go`/`crud.go`/`attachment.go` 一律不动，尤其不动斜杠** | conformance 42/42 exit 0；`go test ./...` **恰好 2 处失败**（比基线少 1，原因不变）；7 个冲突子用例全绿；**新增 crud+search CapIR golden 快照** |
| **3 — 路径形态归一** | **不属于本 RFC**，由 S3b 承接（F2） | 由 S3b 自定 |

---

## 8. 风险与回归重点（RFC §8.1）

`merge.go` 是全部 Pattern 组合的唯一入口，identity 键变更对任一多 Pattern 组合都可能有
语义影响。**必须重点回归 7 个场景**，其中两个是本次新识别的：

1. `crud × lookup` 两种声明顺序（`comp.permutation.semantic_equivalence`）；
2. `crud + crud-behaviors`；
3. `crud + lifecycle + approval`（`Endpoints[0].Guards` 断言依赖「只有一条endpoint」）；
4. `master-detail` 组合；
5. **多 Pattern 组合的顺序无关性**——新键下两条不同 path 的 endpoint **并存且顺序由声明顺序
   决定**，序列化顺序需保持稳定（`determinism` / `normalize_idempotence` 已覆盖，需显式确认）；
6. **`actionVocabulary` 放宽**——`merge.go:558-565` 从**全部** endpoint 汇入 action 词表再校验
   `PAT-003`，多 endpoint 会让词表变大（放宽），需确认不会掩盖 `PAT-003`；
7. `attachment`（若将来被引用）——新键**不修复**其 `PAT-INV-001`。

另记录风险 R2：形状面收窄后，若某 target 的 `Style`/`Parameter` 是自由文本且允许同一路径
两种写法，则该 target 需把区分维度也并入 identity key。**届时应扩展键，而不是回退本 RFC。**

---

## 9. Closes 字段的说明

**填「非 appendix-b 单号」。** 已查 `spec/appendix-b-open-decisions.md` §1：
Decision Registry（G1–G15）与跨切表（X1–X9）**均无对应条目**——
最接近的 G9「实体合并」是业务实体合并，与 Pattern Capability 内的 endpoint 分组规则无关。
X3/X4/X6/X7/X8/X9 亦不相关。

按 `RFC-0004` / `RFC-0011` 的先例写「非 appendix-b 单号」并在正文说明。
RFC §9 另建议：若人审认为需要长期登记，可在 appendix-b 跨切表新增 **X10**
（Endpoint 身份键定义），并把本 RFC 挂上去——但**该登记动作属spec 变更批次 1，不在本 RFC 起草范围**。

---

## 10. 硬闸门核验（起草期间）

| 闸门 | 期望 | 实际 | 结论 |
|---|---|---|---|
| `git status --short` | 只有我新建的 3 个文件 | 起草前既存：`M docs/patterns/i18n.md`、`M docs/rfcs/RFC-0007-i18n-localization.md`、`?? docs/planning/.../S3-0-search-crud-merge-analysis.md`；本次新增 3 个；`internal/` 与 `spec/` **零改动** | ✅ 未破坏仓库 |
| `scc conformance` | 42/42、exit 0 | `conformant: BM Spec 0.3.0-rc.1 Level 2`、`checks: 42`、全部 ✓、`CONFORMANCE_EXIT=0` | ✅ |
| `go test ./...` | 恰好 3 处既存失败 | `TestPositiveSamplesValidate`（`PROC-004` lifecycle 样例）、`TestDefaultRegistryHasExpectedPatterns`（`KnownNames() count = 28, want 30`）、`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`（`PAT-CONFLICT-001`） | ✅ 按名称核对一致 |

**未触碰** `PARENT`（`/Users/edo/Projects/software-compiler`）与 `SC`（`/Users/edo/Projects/sc-mini`）。
**未改** `theory/` 正文。**未决定** `PAT-ATT` vs `PAT-ATTC` 的统一（另有归属）。