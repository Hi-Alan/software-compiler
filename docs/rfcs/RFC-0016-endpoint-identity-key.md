# RFC-0016: Endpoint Identity Key in Pattern Composition

| Field | Value |
|-------|-------|
| **Status** | `accepted`（owner 批准 2026-10-04）· 批次 1+2 已实施 |
| **Created** | 2026-10-04 |
| **Closes** | 非 appendix-b 单号（Endpoint 身份键定义空白；见 §9 说明） |
| **Spec impact** | [03-pattern-composition.md](../../spec/03-pattern-composition.md) §2 / §3.2 / §4.1 / §4.2 / §5.2；[appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md) §1 跨切表 **X10**（已登记） |
| **Conformance** | Level 1 + Level 2；新增 `level2.endpoint_identity_key`（`conformance/level-2/crud-search/`） |
| **Reference** | [S3-0-search-crud-merge-analysis.md](../planning/integrate-sc-mini/reports/S3-0-search-crud-merge-analysis.md)；[S2a.md](../planning/integrate-sc-mini/reports/S2a.md) §PAT-CONFLICT-001；[实施报告](RFC-0016-batch12-implementation.md) |
| **Implemented** | 批次 1 = `537dccc`（规范）；批次 2 = `9604c6f`（实现 + 测试 + 新 golden） |

> **实施状态（2026-10-04）**：批次 1、2 已完成并通过硬闸门——`scc conformance` 43/43、
> `go test ./...` 仅剩 1 处既存失败（`TestPositiveSamplesValidate`，与本变更无关）。
> `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` **由红转绿**。
> 批次 3（路径映射规则归 target 词汇表）仍属 S3b，见 §8.6。
> `appendix-b` 的 X10 登记已在 RFC 转 accepted 的裁决批次中补上（owner 批准 2026-10-04）。

---

## 1. Summary

把BM Spec §3.2 中Endpoint 的 **identity key 从 `resource` 改为 `(resource, path)`**，
并相应把 shape 分歧面从 `{style, path, parameter}` 收窄为 `{style, parameter}`。

`resource` 字段本身的语义**不变**：它仍然是宿主 Entity 名，仍是 post-merge 不变量
`PAT-INV-001` 的检查对象。改变的只是「用哪几个字段判定两个 endpoint 是不是同一个」
这一条**分组规则**。

| 项 | 现状 | 本 RFC 之后 |
|---|---|---|
| Endpoint identity key | `resource` | `(resource, path)` |
| Endpoint shape（冲突面） | `style`、`path`、`parameter` | `style`、`parameter` |
| `resource` 的取值 | MUST = 宿主 Entity | **不变** |
| 一个实体可拥有的 endpoint 数上限 | **1** | 不限（受path 唯一性约束） |

净效果：一个宿主实体**可以拥有多条 endpoint**（如 `GET /invoices` 与
`POST /invoices/search`），而「同一路径上形状分歧」仍被 `PAT-CONFLICT-001` 拒绝。

---

## 2. Motivation

### 2.1 缺陷：`EndpointCap.Resource` 一身二职

`spec/03-pattern-composition.md:69` 规定Endpoint 的 identity key 是 `resource`：

```
| Endpoint | `resource` | shape 相同时，`actions` stable union | `style`、`path` 或 `parameter` 不同 |
```

而 `spec/03-pattern-composition.md:153`（§4.2 post-merge 不变量）规定：

```
- Endpoint `resource` 等于宿主 Entity；
```

参考实现同时强制了这两条：

- `internal/pattern/merge.go:67` — `key := incoming.Resource`（身份键 = `resource`）
- `internal/pattern/merge.go:553` — `if endpoint.Resource == "" || endpoint.Resource != entity { return PAT-INV-001 }`

**两条相加的后果是：`resource` 被完全钉死成宿主实体名，因此一个实体在合法 CapIR 中
最多只能有 1 个 endpoint。** 这不是实现疏漏，而是规范自身把「身份键」与「宿主归属」
两个概念压进同一个字段造成的建模错误。

`spec/03-pattern-composition.md:157` 还要求「每类 identity key 在合并结果中唯一」。
identity key = `resource` = 宿主实体名，而宿主实体名只有一个，所以endpoint 数量上限为 1。

### 2.2 实际触发：`crud` + `search` 无法共存

| 来源 | Resource | Style | Path | Actions |
|---|---|---|---|---|
| `internal/pattern/crud.go:34-40` | `Invoice` | `rest_resource` | `invoices`（**裸**） | list/create/get/update/delete |
| `internal/pattern/search.go:135-141`（`listEndpoint`） | `Invoice` | `rest_resource` | `/invoices`（带斜杠） | `list` |
| `internal/pattern/search.go:144-149`（`searchEndpoint`） | `Invoice` | `rest_resource` | `/invoices/search` | `search_list` / `list_saved_views` / …（6 个） |

三者 Resource 相同 → 落入同一索引格 → Path 不同 → `PAT-CONFLICT-001`。

基线复现（`internal/pattern/registry_test.go:427`）：

```
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns
    PAT-CONFLICT-001: entity Invoice: capability endpoints[Invoice] conflicts
    between pattern "crud" ({Invoice rest_resource invoices  invoice [list create get update delete] []})
    and pattern "search" ({Invoice rest_resource /invoices invoice [list] []})
```

这是 `go test ./...` 三处既存基线失败之一
（`TestPositiveSamplesValidate`、`TestDefaultRegistryHasExpectedPatterns`、
`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`）。

### 2.3 同源缺陷：`attachment` 是第二个实例

`internal/pattern/attachment.go:91-113` 一个 Pattern 内部声明**三条** endpoint，
靠把 `Resource` 写成伪资源名 `attachments` / `attachment` / `attachment_preview`
来彼此区分。实测（`crud + attachment` 组合）：

```
PAT-INV-001: entity Invoice: endpoint resource "attachments" must equal its host entity
```

即 `attachment` 为了自保而违反 §4.2 不变量。它与 `search` 是同一个结构性缺陷的两个
实例，只是 `attachment` 目前未被任何 BIR 引用，缺陷尚未暴露。

**因此本RFC 不是为`search` 开的特例，而是修一个规范层的建模错误。**

---

## 3. Corpus Evidence

**本 RFC 不以语料驱动。** 规范缺陷的判定依据是**规范自身的内在矛盾**
（§3.2 的 identity key 与 §4.2 的不变量不能同时满足），语料只用于确认修复方向与
多 endpoint 的现实合理性。

| 观察 | 证据 | 强度 |
|---|---|---|
| 同一实体需要多条独立路径的端点 | `search.go:144-149` 的 `/invoices/search` 与 crud 的 `invoices` 是**语义不同的两个端点**（前者是查询动作族，后者是 CRUD 族），不是同一端点的两种写法 | **strong**（代码内证） |
| 真实系统的 REST 路由集合普遍含集合根+ 子动作 | Laravel `Route::apiResource('invoices')` 自带 `index`；追加 `POST /invoices/search` 是标准做法，不与`index` 冲突 | **convergent** |
| 多端点归属同一实体 | `attachment.go:91-113`（3 条）、`search.go:160`（2 条） | **strong**（代码内证） |

**不得声称语料完备。** 未对任何外部系统语料做端点形态统计；上述 strong 证据全部来自
本仓代码。

---

## 4. Alternatives

### A. 保持 `key = resource`，修正 `search` 使其不发endpoint

search 只发 `QueryIntents` + `PageCap.Search/SearchFields`，不发 endpoint。

- **优点：** 不动规范，零冲突。
- **缺点：** `search_list` 等 6 个 action 无处落地，`search` 路由无从生成，功能名存实亡。
  已实测 search 的 `QueryIntents` 在 `internal/pass/` / `internal/render/` /
  `templates/` **零消费**，删掉 endpoint 等于 search 完全无产物。
- **结论：否决。** 这是把功能删掉而非修 bug。

### B. 索引改 `Resource + "|" + Path`，不补形状检测（又称「方案甲」）

- **优点：** 一行改动消除冲突。
- **缺点：** 用「放弃形状冲突检测」换取「允许多 endpoint」。实测使
  `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape`
  （`internal/pattern/registry_merge_test.go:178-187`）**由绿转红**。该用例守的是
  「两个 Pattern 对同一资源的形状分歧必须被拒」这条不变量；按 `Resource+Path` 分组后
  两者成为独立端点，冲突检测静默失效。
- **结论：否决。** 详见 §5.1。

### C. 删掉 `search` 的 `listEndpoint`（又称「方案丙」）

- **实测失败。** 删掉后 search 仍发 `Resource:Invoice, Path:/invoices/search`，
  与 crud 的 `Resource:Invoice, Path:invoices` 依然同 Resource 撞格。
- **结论：否决。** 详见 §5.2。

### D. 索引改 `(Resource, Path)` + 补回形状冲突检测（又称「方案丁」，**采纳**）

```go
key := incoming.Resource + "|" + incoming.Path
if idx, ok := m.endpointIndex[key]; ok {
    current := &m.out.Endpoints[idx]
    if current.Style != incoming.Style || current.Parameter != incoming.Parameter {
        return m.conflict(origin, "endpoints["+key+"]", *current, incoming, m.endpointOwner[key])
    }
    current.Actions = appendUnique(current.Actions, incoming.Actions...)
    continue
}
```

配套把 `endpoint shape` 测试的 fixture 改为「同 `Resource` + **同 `Path`**、仅
`Style`/`Parameter` 不同」——那才是「同一端点形状分歧」的正确表达。

- **优点：** 见§4.1 论证。
- **缺点：** 诊断键文本变化（`endpoints[Quote]` → `endpoints[Quote|quotes]`），
  需同步测试；Path 从 shape 移入 identity key，需在规范中显式说明（§5.3）。
- **结论：采纳。**

### 4.1 方案丁为何能同时做到「允许多 endpoint」与「保住形状冲突检测」

这是本RFC 的核心论证。关键在于**把两个被混在一起的问题拆开**：

| 问题 | 现状的回答 | 为什么错 | 方案丁的回答 |
|---|---|---|---|
| 「两个 endpoint 是不是同一个？」 | `resource` 相等 | `resource` 被钉死成宿主实体名，答案恒为「是」，导致不同端点被误判为同一 | `(resource, path)` 都相等。`invoices` 与 `/invoices/search` 路径不同 ⇒ 不同端点 ✓ |
| 「同一端点的形状是否一致？」 | `style`/`path`/`parameter` 任一不同 | `path` 已经是身份键的一部分，再把它当冲突面是**自相矛盾**：同一性已由 path 保证，却又要为 path 不同报冲突 | `style`/`parameter` 任一不同。path 相同已蕴含于身份键 ✓ |

形式化地：设端点 `e = (r, p, s, t)`（resource, path, style, parameter）。
方案丁的代数是：

- **等价关系**（判定「同一个」）：`e₁ ≡ e₂ ⟺ r₁ = r₂ ∧ p₁ = p₂`
- **冲突条件**（判定「同键不同shape」）：`e₁ ≡ e₂ ∧ (s₁ ≠ s₂ ∨ t₁ ≠ t₂)`

这两个关系**不再互相拆台**：现状下 `e₁ ≡ e₂ ⟺ r₁ = r₂` 而冲突条件包含 `p₁ ≠ p₂`，
于是「`p` 不同」既是「不等价」（触发不了合并）又是「等价但冲突」（触发冲突）——
同一事实在两条规则下得到矛盾判定，这是 §2.1 缺陷的形式本质。方案丁把 `p` 从冲突面
移出后，**「不等价」与「等价但冲突」恰好互补**，partition 干净：

```
p₁ ≠ p₂          →  不同端点，各自成格        （新增能力，不冲突）
p₁ = p₂ ∧ s₁ ≠ s₂ →  同一端点，形状分歧        → PAT-CONFLICT-001（保住检测）
p₁ = p₂ ∧ s₁ = s₂ ∧ t₁ = t₂ → 同一端点，形状一致 → actions stable union（保住单调并）
```

三種情形互斥且穷尽。这就是方案丁同时满足两个目标的机制。

**为什么 `(resource, path)` 是正确的身份键，而不是别的组合：**

1. **`path` 是端点唯一可由调用方观测到的物理寻址符**。`Route::apiResource('{{ .Path }}')`
   （`templates/laravel/overlays/scc_api.php.jet:17`）直接以它为路由前缀。
   两条 `path` 不同的 endpoint 在目标后端就是两条不同的路由，不是同一路由的两种描述。
2. **形状面收窄到 `{style, parameter}` 是完备的**：二者都是「同一路由如何解释」的
   约定（REST 风格 vs RPC；路径参数名），与「路由在哪」正交。`Resource` 是「对谁」，
   `path` 是「在哪」，`style`/`parameter` 是「怎么解释」，四者恰好构成
   「谁-在哪-怎么解释」的完整三元组，不留可分辨而未纳入的字段。
3. **保留 `resource` 在键内是必要的**：它让冲突诊断能直接指出宿主，且使
   §4.2「`resource` = 宿主 Entity」的不变量继续有意义——否则实现可以在键里省略
   `resource`，使该不变量形同虚设。

### 4.2 为什么不干脆把 `resource` 从 identity key 里删掉

只按 `path` 分组也能让上例通过，但会：

1. 使§4.2 的「`resource` = 宿主 Entity」不变量失去约束力（同一路径被两个不同实体
   声明时不再有冲突，而这是必须报错的）；
2. 让诊断消息丢掉宿主维度，只剩 `endpoints[invoices]`，可读性下降；
3. 允许两个不同实体的 endpoint 因路径相同而合并动作，造成跨实体动作串味。

**结论：`resource` 必须在键内。**

### 4.3 Pattern vs Kernel

本变更**不引入任何新概念**，也不新增 Kernel 载体：

- `EndpointCap` 的字段集合不变（`internal/capir/types.go:653-660`），无 schema 变更；
- 变的只是 §3.2 表格中「哪几个字段参与分组」这一条规则；
- `resource` / `path` / `style` / `parameter` 四个字段早已存在。

按 [spec/08 §6](../../spec/08-versioning-and-evolution.md) 「Kernel 概念数增速是体系健康度
信号」，本RFC **不增加 Kernel 概念数**，无需「为什么不能是 Pattern」的论证。

---

## 5. Normative Text

> **已落地（informative）**：本节提议的表格与示例文本已于批次 1（`537dccc`）写入
> [spec/03-pattern-composition.md](../../spec/03-pattern-composition.md) §3.2 / §4.1 / §5.6；
> `path` 的形态（目标无关逻辑路径、无前导斜杠、斜杠归一是生产者义务）由 D-47 收口批
> 补入 spec §3.2。**符合性判定以 spec 正文为准**；本节保留为决策档案，不得与 spec
> 并列作为第二份 MUST。
>
> 以下为起草时的原文（历史记录），**不再单独生效**。

### 5.1 §3.2 表格行替换（`spec/03-pattern-composition.md:69`）

**现文本（单行表格）：**

```
| Endpoint | `resource` | shape 相同时，`actions` stable union | `style`、`path` 或 `parameter` 不同 |
```

**提议替换为（单行表格）：**

```
| Endpoint | `(resource, path)` | shape 相同时，`actions` stable union | `style` 或 `parameter` 不同 |
```

**表下补一段说明（提议新增，置于现有 §3.2 表后的 Endpoint 段落处）：**

> Endpoint 的 identity key 是 `(resource, path)` 二元组。两个 endpoint 只有在
> `resource` 与 `path` **同时**相等时才主张同一逻辑端点。`path` 从 shape 面移入
> identity key：`path` 不同即为不同端点（各自成格），不再作为形状分歧面。
>
> `resource` 的取值不受本条影响：它仍是宿主 Entity 名（见 §4.2 不变量），
> 在 identity key 中承担「对谁」的维度，与 `path` 承担的「在哪」维度正交。
> 形态为 `<resource>|<path>` 的诊断键按下例拼写：
> `endpoints[Invoice|invoices]`。

### 5.2 §2 Terms 补正（`spec/03-pattern-composition.md:34-35`）

现文本：

```
- **Identity key**：判断两个构造是否主张同一逻辑对象的稳定键。
- **Shape**：身份键以外、决定构造含义的标量字段。
```

**该定义本身已足够**，「identity key 可由多个字段组成」由 `Relation` 行的
`(name, kind)` 先行例确立（`:73`），故**无需修改**。此处仅记录：Endpoint 从单字段键
改为二元组键，与 Relation 行的既有写法一致。

### 5.3 §4.2 post-merge 不变量（`spec/03-pattern-composition.md:153`）—— **保留不变**

现文本：

```
- Endpoint `resource` 等于宿主 Entity；
```

**提议：保留原样，不作修改。**

**必须区分两个概念（本RFC 的关键区分点）：**

| 概念 | 含义 | 由谁保证 | 本 RFC 是否改变 |
|---|---|---|---|
| **`resource` 的取值约束** | `endpoint.resource` MUST 等于宿主 Entity 名 | §4.2 不变量 + `merge.go:553` 的 `PAT-INV-001` | **否。不变。** |
| **Endpoint 的 identity key** | 用哪几个字段判定两个 endpoint 是不是同一个 | §3.2 表格 + `merge.go:67` 的索引键 | **是。改为 `(resource, path)`。** |

这两者**不是同一件事**。§4.2 约束的是「单个 endpoint 声称自己属于谁」；
identity key 决定的是「两个 endpoint 算不算同一个」。前者是**正确性不变量**，
后者是**分组规则**。把 `path` 加入 identity key 并不放宽任何不变量——
`invoices` 与 `/invoices/search` 的 `resource` 仍然都是 `Invoice`，仍然必须等于宿主。

`spec/03-pattern-composition.md:157` 的「每类 identity key 在合并结果中唯一」**无需修改**：
它是对新键 `(resource, path)` 的唯一性要求，恰好就是「同一实体不出现两条同路径 endpoint」，
语义正确。

### 5.4 §4.1 冲突诊断内容（`spec/03-pattern-composition.md:137-142`）

现文本要求诊断 MUST 至少包含：宿主 Entity、冲突的 identity key、两个 Origin Pattern、
双方发生差异的值。

**提议：§4.1 正文不改，但为 Endpoint 补充一条具体消息格式示例。**

因为 identity key 定义变了，诊断内容**确实要随之变**：键文本从 `endpoints[Invoice]`
变为 `endpoints[Invoice|invoices]`。§4.1 已有的四条要求在新键下全部可满足
（宿主来自 `m.out.Entity`，键来自新索引，Origin 来自 `endpointOwner`，
差异值来自 `%v` 打印的两个端点），故**无需新增诊断码**。

**提议在 §5 Examples 新增 §5.6，给出确切格式：**

```text
PAT-CONFLICT-001
entity=Invoice
key=endpoints[Invoice|invoices]
origins=(crud, approval)
diff=style: "rest_resource" != "rpc"
```

与 §5.4 的 Relation 冲突示例（`key=relations[lines|collection]`）**格式对齐**——
Relation 行已经用 `|` 分隔复合键，Endpoint 采用同一拼写惯例。

参考实现侧的对应拼写（`internal/pattern/merge.go:505-511`的 `conflict()`，伪码）：

```go
fmt.Sprintf("entity %s: capability %s conflicts between pattern %q (%v) and pattern %q (%v)",
    m.out.Entity, "endpoints["+key+"]", currentOwner, current, origin, incoming)
// key = Resource + "|" + Path
```

### 5.5 §5.2 示例补正（`spec/03-pattern-composition.md:218-246`）

§5.2「单调增加：Endpoint actions」的两个 fragment 已经**恰好是同 `resource` 同 `path`**
（`resource: Quote` + `path: quotes` 两处相同），故示例**在新规则下依然成立**，
且比旧规则更好地体现了「同一端点」的正确含义。**无需修改。**

---

## 6. 对既有测试与 golden 的影响

> **本节为实施记录（informative）**。规范语义以
> [spec/03-pattern-composition.md §3.2](../../spec/03-pattern-composition.md) 为准；
> 本节只保留批次 1+2 的实测与迁移记录。

### 6.1 必须修改的测试（1 处）

| 文件:行 | 用例 | 现状 | 必改内容 |
|---|---|---|---|
| `internal/pattern/registry_merge_test.go:178-187` | `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape` | `a: {Quote, rest_resource, quotes, quote}` vs `b: {Quote, rpc, quote, id}`，`key: "endpoints[Quote]"` | 改为 `b: {Quote, rpc, **quotes**, id}`（同 Path），`key: "endpoints[Quote\|quotes]"` |

**实测（本次起草已独立验证，方案丁 + 配套 fixture 修改）**：

```
--- PASS: TestCapabilityMergeRejectsConflictingClaims        （含全部 7 个子用例）
--- PASS: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns
```

改法**不是把断言删掉或放宽**，而是把 fixture 修正为「同一端点形状分歧」的**正确表达**：
原fixture 同 `Resource` 但 `Path` 不同，按新键那是**两个不同端点**，根本不该报冲突——
它的原意（守「形状分歧必须被拒」）需要一个真正同键的样本。

### 6.2 必须同步的诊断键文本

| 位置 | 内容 |
|---|---|
| `internal/pattern/registry_merge_test.go:186` | `key: "endpoints[Quote]"` → `"endpoints[Quote\|quotes]"`（与 6.1 同一处） |

### 6.3 无需改动的测试（已逐一核实）

| 文件 | 为什么不受影响 |
|---|---|
| `internal/pattern/registry_merge_test.go:70-95`（`AllowsMonotoneEndpointActions`） | 两 fragment 同 `resource` 同 `path` → 同格，`actions` stable union。**恰好是 §5.5 的规范示例，语义更正确** |
| `internal/pattern/registry_merge_test.go:97-121`（`NormalizesDuplicatesWithinOneFragment`） | 单 fragment 内去重，不走identity key 分组 |
| `internal/pattern/registry_merge_test.go:21-60`（`crud × lookup`） | `len(got.Endpoints) != 1`——lookup 不发 endpoint，crud 仍只发 1 条，不变|
| `internal/pattern/registry_merge_test.go:123-148`（`UnionsPageFields`） | Page 键是 `path`，不受Endpoint 键影响 |
| `internal/pattern/registry_merge_test.go:150-169`（`DeduplicatesEqualClaims`） | 不含 endpoint |
| `internal/pattern/registry_merge_test.go:322-390` / `430-493`（approval guard 系列） | 均 `crud + lifecycle + approval`；`caps.Endpoints[0]` 断言 guard，单endpoint 不变 |
| `internal/pattern/crud_test.go:35-38`、`:260-267` | 单 pattern `crud`，1 条 endpoint |
| `internal/pattern/registry_test.go:185/229/568`（`len(got.Endpoints) != 1`） | 全部单 pattern 或不含 search 的组合，仍 1 条 |
| `internal/pattern/interaction_test.go:15/59/106` | 构造 `EntityCapabilities` 后直接调 `ApplyInteractions`，**不经merge** |
| `internal/pattern/contract_test.go:27`、`lookup_test.go:48-49`、`crud_behaviors_test.go:402` | 不经 merge identity 分组，或单 endpoint |
| `internal/pattern/registry_test.go:388`（`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`） | **由红转绿**，是本 RFC 的目标用例 |

### 6.4 golden：零改动（已实测）

**实测（方案丁落地后）：`scc conformance` 42/42 通过，exit 0。**

原因：**当前无任何 BIR 引用 `search` 或 `attachment` Pattern**（已核实
`examples/` 与 `conformance/` 下均无 `- search` / `- attachment` 声明）。
因此所有 checked-in golden（`conformance/level-1/quote-to-cash/expected/`、
`conformance/level-2/{quote-to-cash,procurement}/expected/`、
`conformance/extensions/presentation.x6/expected/`、
`examples/quote-to-cash/ir/`）中的每条endpoint 都是单pattern `crud` 的单条产物，
identity 键分组对它们是恒等变换。

> ⚠️ 这也意味着 **golden 无法为本 RFC 提供回归保护**：修复前后golden 逐字节相同。
> 本 RFC 的保护网是 §6.1 的单元测试与 §7 的批次验收，不是 golden。
> 建议实施批次**同时补一条 `crud + search` 的 CapIR golden 快照**
> （断言 3 条 endpoint 按path 分格），否则同类回归会再次静默通过。

---

## 7. 实施任务拆分（属S3b 范畴）

本变更归**S3b**（[tasks/S3b-target-vocabulary-on-jet.md](../planning/integrate-sc-mini/tasks/S3b-target-vocabulary-on-jet.md)）的Pattern 重落点前置。分三批，每批可独立验收。

### 批次 1 — 规范变更（本 RFC 转 `accepted` 后的第一批）

| 项 | 内容 |
|---|---|
| 范围 | 仅 `spec/03-pattern-composition.md` §3.2 表格行 + §3.2 表下说明段+ §5 新增 §5.6 诊断格式示例 |
| 不含 | 任何 Go 代码；§4.2 不变量（明示保留） |
| 验收 | 规范文本自洽：§3.2 的键与 §4.1 诊断要求、§4.2 不变量三者无矛盾；`spec/` 其余章节无残留「Endpoint identity key = resource」的表述（`theory/mda/08-transformation-composition.md:121` 表述为「不同 identity key → 并存」，与新规则**相容**，无需改） |
| 回退 | revert 单个 commit |

### 批次 2 — 实现 + 配套测试

| 项 | 内容 |
|---|---|
| 范围 | `internal/pattern/merge.go:67` 索引键改 `(Resource, Path)`；`:70` 形状面去掉 `Path` 比较；`internal/pattern/registry_merge_test.go:178-187` fixture 与键文本修正 |
| 不含 | `resource` 不变量（`merge.go:553` 不动）；`search.go` / `crud.go` / `attachment.go` **一律不动**（尤其**不动斜杠**，见 §8.3） |
| 验收 | ①`go build ./...` 绿；②`scc conformance` 42/42、exit 0；③`go test ./...` **恰好 2 处失败**（`TestPositiveSamplesValidate`、`TestDefaultRegistryHasExpectedPatterns`），比基线少 1 处且**失败原因不变**；④`TestCapabilityMergeRejectsConflictingClaims` 全部 7 个子用例通过；⑤**新增**一条 `crud + search` CapIR golden 快照（§6.4 的建议） |
| 回退 | revert；因无 BIR 引用 search/attachment，revert 后 conformance仍42/42 |

### 批次 3 — 路径映射规则归 target 词汇表（**不属于本 RFC**，由 S3b 承接）

方案丁落地后，同一实体会有 `invoices` 与 `/invoices` **两条并存的 list 端点**
（实测输出，见 §8.1）。这在 CapIR 层合法，但会产生重复的 Laravel `index` 路由。

**这属于 target 的实现约定，不属于编译器。** 正确修法**不是**在 Pattern 里把裸 path
改成带斜杠（那会把 Laravel 的约定固化进业务层），而是：

- **CapIR 存规范化的逻辑路径**（无前导斜杠，作为 identity key 的稳定基准）；
- **target 在 `target.yaml` 声明如何映射到自己的 HTTP 形态**（前缀、成员路径拼写）。

详见 §8.6。归属 **S3b**（target 词汇表），与 D-target 已裁决的「target 机制替换硬编码」
同批。若按此实施，F2 的根因（Pattern 制造形态差异）消失，无需额外归一。

---

## 8. 风险与回退

### 8.1 风险 R1 — 合并代数变更影响所有多 Pattern 组合

`merge.go` 是全部 Pattern 组合的唯一入口。identity 键变更对**任一**多 Pattern 组合
都可能有语义影响（此前被判为冲突的两个 fragment 可能变成共存）。

**必须重点回归的场景：**

| # | 场景 | 回归理由 |
|---|---|---|
| 1 | `crud × lookup` 两种声明顺序 | §6 conformance 第 1 项与第 8 项（`comp.permutation.semantic_equivalence`）；断言 `len(Endpoints) == 1` |
| 2 | `crud + crud-behaviors` | `crud_behaviors` 不发 endpoint，但需确认它对 endpoint 的字段增强不被新分组拆开 |
| 3 | `crud + lifecycle + approval` | `Endpoints[0].Guards` 断言依赖「只有一条 endpoint」；guard 由 interaction phase 挂载，不经 merge，但需确认新分组未改变 endpoint 顺序 |
| 4 | `master-detail` 组合 | 发Relation（键 `(name, kind)`），不受Endpoint 键影响，但需确认同批次 endpoint 不受影响 |
| 5 | **多 Pattern 组合的顺序无关性** | §4.3 禁止「依赖声明顺序消解冲突」；新键下两条不同 path 的 endpoint **并存且顺序由声明顺序决定**，序列化顺序需保持稳定（`conformance` 的 `determinism` / `normalize_idempotence` 两项已覆盖，但需显式确认） |
| 6 | `permission-propagation` / `rbac` 的 `actionVocabulary` | `merge.go:558-565` 从**全部** endpoint 的 actions 汇入 `actionVocabulary`，再校验 `PAT-003`。多 endpoint 会让词表变大（放宽），需确认不会掩盖 `PAT-003` |
| 7 | `attachment`（若将来被 BIR 引用） | 它仍违反 §4.2（`resource = "attachments"`），新键**不修复**这一点（`merge.go:553` 不在本 RFC 范围）。仍会 `PAT-INV-001` |

### 8.2 风险 R2 — Path 从 shape 面移出后，冲突检测面收窄

新规则下，唯一触发Endpoint 冲突的条件是 `style` 或 `parameter` 不同。
**如果某个 target 的 `Style` 只有单一取值、`Parameter` 也恒定，则冲突检测对该target
退化为恒真。** 这是可接受的：`Style`/`Parameter` 不同才是真正的形状分歧，
而两字段都相同时合并 actions 本来就是正确的（`stable union`）。

**回退触发条件：** 若任一 target 的 `Style`/`Parameter` 实为自由文本且允许同一路径
出现两种写法，则该target 需要把区分维度也并入 identity key。
届时按 §8.2的判据处理（把该维度加入键），**而不是回退本 RFC**。

### 8.3 已否证方案记录（避免后人重复试错）

> **判据补充（2026-10-04 owner 裁决）**：本节列出的「统一斜杠」之所以**不是正确的修法**，
> 根因不是「会破坏 golden」这种偶然后果，而是**它在错误的地方修**。
> 路径拼写属于 **target 的实现约定**，不属于编译器。见 §8.6。

以下均已实测，**不要再试**：

| 方案 | 实测结论 |
|---|---|
| **甲：仅改索引为 `Resource+Path`，不补形状检测** | 消除冲突，但使 `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape` **由绿转红**（`registry_merge_test.go:233: expected conflict for endpoints[Quote], got <nil>`）。用「放弃不变量」换「允许多 endpoint」。**必须与丁（补回检测）合用，不可单独采用。** |
| **丙：删掉 search 的 `listEndpoint`** | **实测仍红**。删掉后 search 仍发 `Resource:Invoice, Path:/invoices/search`，与 crud 的 `Resource:Invoice, Path:invoices` 依然同 `Resource` 撞格。只要 search 需要一条独立路径的端点，冲突就无法避免。 |
| **统一斜杠（把 `crud.go:37` 改为 `"/"+path`）** | **实测破坏 conformance。** `scc conformance` 报 `CONF-001 golden mismatch for conformance/level-1/quote-to-cash/expected/capability.ir.yaml`。**裸 `invoices` 才是自洽形态**——`templates/laravel/overlays/scc_api.php.jet:17` 的 `Route::apiResource('{{ .Path }}', ...)` 要求不带前导斜杠；带斜杠会生成 `Route::apiResource('/invoices', …)` + `parameters(['/invoices' => …])`，Laravel 路由错乱。涉及 **52 处裸 path、12 个 golden 文件**（含 `examples/` 下的 checked-in 产物）。**斜杠统一与模板修复必须捆绑，不能只做前者。** |
| **「根因是 `list` action 重复声明」** | **否证。** 重复的 `list` 被 `merge.go:73` 的 `appendUnique` 自动去重，是唯一被自动消解的部分。统一斜杠后 `listEndpoint` 与 crud 的 5-action endpoint **合并成功**，冲突后移到 `/invoices/search`。 |
| **乙：索引改 `'search/'+Resource+Path`** | 推测可行未实测；语义上是「给 search 开后门」，等于引入 `spec:171` 禁止的「改写 identity key 以假装两个构造是同一对象」的变体。**否决**（无生产 Pattern 匹配该前缀，等于把 search 挪到私有命名空间）。 |

### 8.4 回退

| 批次 | 回退方式 | 回退后状态 |
|---|---|---|
| 1（规范） | revert commit | 回到 `draft` 前状态，无副作用 |
| 2（实现） | revert commit | `go test ./...` 回到 3 处基线失败；conformance 仍 42/42（因无 BIR 引用 search/attachment） |
| 3（S3b） | 由 S3b 自行决定 | 与本 RFC 无耦合 |

**批次 2 可安全回退的关键**：当前无任何 BIR 引用 `search` 或 `attachment`，
故 identity 键变更对全部 checked-in golden 与 conformance 断言**零影响**（已实测）。
修复窗口充裕，无生产样例依赖新行为。

### 8.5 关键决策点

| 决策 | 状态 |
|---|---|
| 采纳方案丁（identity key = `(resource, path)`，形状面收窄为 `{style, parameter}`） | 待人审（§12） |
| §4.2 的 `resource` 不变量**保留不变**（区分「取值约束」与「分组规则」） | 待人审（§12） |
| 批次 3 归 S3b，并由 §8.6 重述为「路径映射规则归 target 词汇表」 | 待人审（§12） |

### 8.6 路径形态归 target：编译器不固化 target 的实现约定

> **本节为 2026-10-04 owner 裁决补充**，它把 §7 批次 3 与 F2 从「修一个缺陷」重新表述为
> 「**把一个放错层的决定移交回它该在的地方**」。

#### 问题的真实性质

§7 批次 3 写「路径形态归一」，读起来像是要把 `crud.go:37` 的裸 `invoices`
改成 `"/" + invoices`。**那是错的修法**——它把一个 target 实现约定固化进编译器。

实测事实链：

| 事实 | 位置 | 含义 |
|---|---|---|
| `ExpandPass(doc, reg)` **不接收 target** | `internal/pass/expand.go:14` | 业务层**不可能**知道 target 形态——硬编码是必然结果，不是疏忽 |
| `EndpointCap` 自称 "**portable** backend access surface" | `internal/capir/types.go:653` | `Path` 语义是目标无关的**逻辑路径**，不是某目标的 HTTP 字面量 |
| `crud.go` 内部形态不一致 | `:37` 裸 / `:48` `:56` 带斜杠 / `:44` `/api/` 前缀 | 同一 Pattern 内四处各自拼装，前缀与斜杠都是 Laravel 约定 |
| 渲染期逐字搬运 | `internal/render/pipeline/crud_backend.go:98`（`Path: ep.Path`） | 形态决策的位置**正好在 target 边界上** |

`resourcePath()`（`internal/pattern/naming.go:44`）只返回
`pluralize(toSnake(name))` = `invoices`（无斜杠）。斜杠与 `/api/` 全部是 Pattern 叠加上去的。

#### 建议：CapIR 存规范化逻辑路径，target 声明映射规则

```yaml
# templates/laravel/target.yaml（示意，具体词汇表设计属 S3b）
route:
  prefix: /api                  # Laravel 的 API 前缀
  resource_path: "{resource}"    # apiResource 要求不带前导斜杠
  member_path: "{resource}/{id}"
```

配套：模板侧 `Route::apiResource('{{ .ResourcePath }}', …)`，去掉 Go 里的 `"/"+path`
与 `"/api/"+path`。

**这不是把决策推给 target，而是把「映射规则」从 Pattern 挪到 target**——
Pattern 本就不该知道 HTTP 长什么样。

#### 收益：F2 自动消失

§9 的 F2 记录「方案丁落地后同一实体会有 `invoices` 与 `/invoices` 两条 list 端点，
产生重复路由」。若形态差异改由 target 词汇表消解，**F2 的根因（Pattern 制造形态差异）
不再存在**，无需单独归一。

#### 但 CapIR 内的规范化形态必须固定

identity key 依赖 `Path` 在 CapIR 里是**同一套拼写**。因此：

- **CapIR 存规范化逻辑路径**（如 `invoices`、`invoices/search`，一律无前导斜杠）——
  这是 identity key 的稳定基准；
- **target 声明如何把它映射到自己的 HTTP 形态**。

若允许 Pattern 自由产出形态，identity key 就没有稳定基准，RFC 的整个论证失效。

#### 归属

属 **S3b**（target 词汇表），与 D-target 已裁决的「target 机制替换硬编码」同批。
本 RFC 的 identity key 变更**不依赖它**——批次 1、2 可独立完成，批次 3 由 S3b 承接。

### 8.7 设计原则（owner 裁决，适用于后续所有任务）

> **编译器不认识业务，也不认识 target。**
> 任何涉及「具体业务语义」或「某个 target 的具体实现」的决定，
> 都不应在编译器里决定或固化。编译器以**多种 target 与多种业务类型**为目标。

**判据**（决策前必问）：

| 问题 | 若答案… |
|---|---|
| 这个决定**换个 target 会变**吗？ | 会 → 归 target 词汇表（`target.yaml` / overlay 注册表） |
| 这个决定**换个业务类型会变**吗？ | 会 → 归 BIR 声明或 Pattern 参数 |
| 它是**机制**还是**约定**？ | 约定（路径怎么拼、键叫什么）→ 归 target；机制（如何合并、如何校验）→ 归编译器 |

**为什么**：一旦编译器固化了某个 target 的做法，这个决定就同时成为其他 target 的错误
默认值，并把业务语义泄漏进技术层——换业务就得改编译器，改编译器就得回归所有业务。

**与既有决策的关系**：`00-decisions.md` §1 的 **D-target**（target 机制替换硬编码）与
**D-bir**（薄 BIR，语义由 Pattern 展开）已裁定此方向。本节是这两条在日常决策中的
**判据化**，不新增决策，是它们的执行标准。

**已登记的违反点**（见项目记忆 `.workbuddy/memory/MEMORY.md` 的违反点表）：
Laravel `/api/` 前缀与斜杠形态写死在 Pattern（`crud.go:37/44/48/56`、`search.go:135-149`）、
Laravel 文件种类与路径写死在 `crud_backend.go`、PHP 字面量在 Go 里拼装
（`crud_backend_vm.go:176-191`）、i18n 实际存储方式（待 S6b 查实）。

---

## 9. Findings（范围外，仅记录）

| # | 发现 | 位置 | 归属建议 |
|---|---|---|---|
| **F1** | **修好合并冲突后，`search` 仍跑不通。** `searchEndpoint` 的 6 个 action（`search_list` / `list_saved_views` / `create_saved_view` / `update_saved_view` / `delete_saved_view` / `run_saved_view`，`search.go:151-153`）**未在 `templates/laravel/overlays/registry.yaml` 的 `actions:` 注册**（该处只注册了 list/create/get/update/delete 5 个）。调用链 `internal/render/pipeline/crud_backend.go:93` `reg.MapActionMethods(ep.Actions)` → `internal/render/overlay_registry.go:192` `Preflight("actions", …)` → `Resolve` 失败 → **render 阶段硬失败**。 | `search.go:151-153` vs `templates/laravel{,-cap}/overlays/registry.yaml` | **S3b**（target 词汇表与overlay 注册表正是该任务职责）。**与本 RFC 批次 2 同期但不阻塞**：批次 2 只保证 CapIR 层可合并，F1 属渲染层词汇表缺口。**在F1 修好前，不得声称「search 已可用」。** |
| **F2** | 方案丁落地后同一实体会有 `invoices` 与 `/invoices` **两条并存的 list 端点**（实测输出见下）。CapIR 层合法，但 `Route::apiResource` 会对两条各生成一次 `index`，产生重复路由。 | 本 RFC 批次 2 实测 | **S3b 批次 3**（路径形态归一，见 §7） |
| **F3** | `PAT-SRCH-002` 是**死代码**：`search.go:18` 的 `Requires() ["crud"]` 使 `registry.go:207-217` 在任何 `Expand` 之前就报`PAT-004`，`search.go:91-95` 的 `hasCrudPattern` 分支永不可达。实测 search 单独声明得 `PAT-004`。该码在 `codes.go:113` 与 `search.yaml:259/422` 三处登记为Active，却**零 conformance 覆盖**。 | `search.go:91-95`；`codes.go:113` | S2a（诊断码表清理）或 S3-0 后续。**不在本 RFC 范围。** |
| **F4** | `PageCap` 合并键为 `path`，但 `samePageShape`（`merge.go:513-517`）只清空 `ListColumns`/`FormFields`，**不清空 `Search`/`SearchFields`**；而 `spec:72` 规定 Page 冲突条件含 `search` 不同。crud 与 search 的 list page 同为 `path: /invoices`，`Search` 同值，但 **`SearchFields` 可能分叉**（crud 用 `crudSearchFields`，search 用 `searchFieldNames(resolveSearchFields(...))`）。这是与 F2 平行的**潜在**缺陷，当前 fixture 恰好未触发。 | `merge.go:109-117, 513-517`；`spec:72` | 独立短任务（Page shape 面是否补 `search`/`search_fields`）。**不在本 RFC 范围**（属 Page 身份键，非 Endpoint）。 |
| **F5** | `attachment`（`attachment.go:91-113`）用伪资源名 `attachments`/`attachment`/`attachment_preview` 作为区分手段，实测违反 §4.2 不变量（`PAT-INV-001`）。本 RFC **不修复**这一点（`resource` 仍MUST = 宿主 Entity），`attachment` 仍需自行改名或另立 RFC。 | `attachment.go:91-113` | 随 attachment 被实际引用时另议（当前无 BIR 引用） |

**F2 的实测输出**（方案丁 + `crud + search`，临时探针，已删除）：

```
ep[0] resource="Invoice" path="invoices"         actions=[list create get update delete]
ep[1] resource="Invoice" path="/invoices"        actions=[list]
ep[2] resource="Invoice" path="/invoices/search" actions=[search_list list_saved_views
          create_saved_view update_saved_view delete_saved_view run_saved_view]
patterns=[crud search] queryIntents=5
```

这同时验证了方案丁的**预期收益**（`/invoices/search` 与 `invoices` 正确分格）
与其**遗留问题**（`invoices` 与 `/invoices` 因斜杠不同而分格，产生两条 list 端点 → F2）。

---

## 10. Test Plan

见 §7各批次的「验收」列。汇总：

| 阶段 | 测试 | 命令/文件 |
|---|---|---|
| 规范 | §3.2 / §4.1 / §4.2 / §5.6 三者自洽 | 人工评审 `spec/03-pattern-composition.md` diff |
| 单元（改前红） | `crud + search` 合并 | `internal/pattern/registry_test.go:388` `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` |
| 单元（改后仍绿） | Endpoint 形状冲突 | `internal/pattern/registry_merge_test.go:171` `TestCapabilityMergeRejectsConflictingClaims`（7 子用例全绿） |
| 单元（改后仍绿） | Endpoint actions单调并 | `registry_merge_test.go:70` `TestCapabilityMergeAllowsMonotoneEndpointActions` |
| 单元（改后仍绿） | 正交组合与顺序无关 | `registry_merge_test.go:21` `TestRegistryMergesCrudAndLookupInEitherOrder` |
| 单元（改后仍绿） | guard 交互 | `registry_merge_test.go:322/430` approval guard 系列 |
| golden（新增） | `crud + search` CapIR 快照 | 批次 2 新增，**当前 golden 无法为本 RFC 提供保护**（§6.4） |
| 端到端 | conformance 全绿 | `scc conformance` → 42/42、exit 0 |
| 端到端 | 无新增失败 | `go test ./...` → 恰好 2 处失败，原因与基线一致 |

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|---|---|---|
| — | Endpoint 身份键改为二元组后，`resource` 是否应从「MUST = 宿主 Entity」放宽为「MUST = 宿主 Entity 或其受控子资源名」 | 需 Kernel 决策；放宽会使 `attachment` 的伪资源名合法化，属**新语义**，本 RFC **不提议** |
| — | 端点 path 形态（前导斜杠）应在 Pattern 侧还是 target 词汇表侧归一 | **S3b**（F2） |
| — | `search` 的 6 个 action 的overlay 碎片与路由方言 | **S3b**（F1） |
| — | Page 身份键是否补`search` / `search_fields` | 独立短任务（F4） |
| — | `PAT-SRCH-002` 死代码清理 | S2a（F3） |
| — | `attachment` 伪资源名的合规改法 | 随 attachment 被引用时另议（F5） |

---

## 12. Decision Record

**待裁决（本 RFC 状态 `draft`，§5 全部为提议，尚未写入规范）。**

人审需裁决的三个点：

1. **是否采纳方案丁**（identity key = `(resource, path)` + 形状面收窄为
   `{style, parameter}`）——§4.1 给出三情形互斥且穷尽的论证；
2. **§4.2 的 `resource` 不变量保留不变**——§5.3 区分了「取值约束」与「分组规则」
   两个概念，这是本 RFC 最容易被误读之处；
3. **批次 3 的路径映射规则归 target 词汇表**（§8.6）——本 RFC 只解决 CapIR 层的
   identity key，不解决 target 层的路径拼写。

**已由 owner 裁决、不再待议的部分**（2026-10-04）：

- **§8.7 的设计原则**——「编译器不认识业务，也不认识 target；任何涉及具体业务语义或
  target 具体实现的决定都不应在编译器里固化」。这不是本 RFC 的新增决策，而是
  `00-decisions.md` §1 的 **D-target**（target 机制替换硬编码）与 **D-bir**（薄 BIR）
  在日常决策中的判据化，RFC 只是它的一个应用实例。
- **由此，§8.3 的「统一斜杠」被重新归类**：它被否证不只是因为会破坏 golden（偶然后果），
  更因为它**在错误的层修**——把 Laravel 的路由约定固化进业务层 Pattern。
  正确方向见 §8.6：**CapIR 存规范化逻辑路径，target 声明映射规则**。

**理由摘要：** 缺陷根因是规范把「身份键」与「宿主归属」压进同一个字段，
使「一个实体最多一个endpoint」成为**结构性**约束；方案丁通过把`path` 从形状面移入
身份键，使「不等价」与「等价但冲突」两个判定恰好互补，同时保住形状冲突检测。
当前无任何 BIR 引用 `search` / `attachment`，故变更对全部 checked-in golden 与
conformance 断言零影响（已实测 42/42），回退成本极低，修复窗口充裕。
---

## 13. 实施后遗留

### 13.1 未实施项

| 项 | 原因 | 归属 |
|---|---|---|
| **批次 3**（路径映射规则归 target 词汇表） | 依赖 `target.yaml` 词汇表设计 | **S3b**（见 §8.6） |
| **`appendix-b` 新增 X10 登记** | ✅ **已实施**（owner 批准 2026-10-04）。X10 已占用前 9 条（X1–X9），登记为 P0 跨切裁决 | 已处理 |
| **§9 F1**（`search` 的 6 个 action 未在 overlay registry 注册 → render 硬失败） | 与本 RFC 无关的渲染层词汇表缺口 | **S3b**。**在 F1 修好前不得声称「search 已可用」** |
| **§9 F2**（`invoices` 与 `/invoices` 两条 list 端点 → 重复 Laravel 路由） | 根因是 Pattern 制造形态差异，随批次 3 一并消解 | **S3b** |
| **§9 F3**（`PAT-SRCH-002` 死代码） | 已由提交 `6fa589dd` 转 `reserved` | 已处理 |
| **§9 F4**（Page `SearchFields` 可能分叉） | 属 Page 身份键，非 Endpoint | 独立短任务 |
| **§9 F5**（`attachment` 伪资源名） | 当前无 BIR 引用 | 随其被引用时另议 |

### 13.2 新增 golden 的保护力（已实测）

批次 2 新增 `conformance/level-2/crud-search/`，登记检查名 `level2.endpoint_identity_key`。

**为什么必须有它**：§6.4 指出修复前后所有 checked-in golden 逐字节相同，
**同类回归会再次静默通过**。lead 已独立验证保护力：

```
临时回退 merge.go 索引键 → CONF-001 level2.endpoint_identity_key: golden mismatch
还原                       → 43/43 全绿
```

该 golden **只断言 CapIR**（含 `len(Diagnostics)==0`），不补 backend/frontend golden——
因为 `scc compile` 该输入在 render 阶段因 F1 硬失败，补产物快照会把缺口固化为期望行为、
反而阻碍 F1 修复。

### 13.3 检查数变化

| 套件 | 变更 | 现值 |
|---|---|---|
| Level 1 | 不变 | 25 |
| Level 2 | 42 → **43**（新增 `level2.endpoint_identity_key`） | 43 |
| presentation.x6 | 60 → **61**（含新增的核心检查） | 61 |
