# R13 — API 来源分析：PS 驱动 vs 第三方驱动

**日期**: 2026-10-12
**基线 SHA**: `a2cc974`（`integrate-sc-mini`）
**性质**: 只读取证。本报告未修改任何代码 / 配置 / 计划文件。
**隔离路径**: `/tmp/api-origin`（`git worktree add --detach`，实验后已 `git worktree remove`）

---

## 结论一句话

🔴 **当前 v2 里根本不存在「第三方驱动的 API」这个类别。**
所有进入 `backend.ir.v2.yaml` 的端点都出自 **Pattern 能力展开**（crud / search / attachment），
**没有一个由 PS 派生，也没有一个为第三方系统预留**。owner 问题里假设存在的两类，在代码中只有第一类
（而第一类实际是 Pattern 驱动，不是 PS 驱动）。

⚠️ 但"预留给第三方系统"的概念在**理论层**是明确写下的（`theory/DATA-PROJECTION.md:198-229`
的 Integration Contract），且**已有一个实现载体：Declared Service** —— 只是它**明确不生成路由**。
所以真正的事实是：**这个类别在本项目里不是"存在但没区分"，而是"设计层有、实现层被显式排除在端点之外"。**

---

## Q1 — 当前 v2 生成了哪些端点？逐个列出并说明来源

### 1.1 数据流（已验证的完整链路）

```
BIR ──pass/pattern 展开──> CapIR EntityCapabilities.Endpoints
                              │
                              ├─ Pages ──────────> tir2.Frontend.Pages  （前端页面壳）
                              │                        ↓ lower/frontend.go:29-31
                              │
                              └─ Endpoints ───────> tir2.Backend.Endpoints（后端端点）
                                                       ↓ lower/endpoint.go:25-44
                                                       ↓ projection/wire/wire.go:542 → 渲染成 Laravel 路由
```

**关键结构事实**：`Pages` 与 `Endpoints` 是 CapIR `EntityCapabilities` 上**两个并列**的字段
（`internal/capir/types.go:808` `EndpointCap` / `:843` `PageCap`）。
`lowerEndpoint` 以 `ec.Endpoints` 为主循环（`internal/lower/endpoint.go:27`），
`lowerFrontend` 以 `ec.Pages` 为主循环（`internal/lower/frontend.go:29`）。
**端点存不存在、取哪些动作，完全由 `ec.Endpoints` 决定，与 `ec.Pages` 无关。**

⚠️ **一处例外（已在 §未完成项 #5 记录）**：`listSearch`（`internal/lower/endpoint.go:325-332`）
会从 `ec.Pages` 里取 list 页的 `Search`/`SearchFields`，填进端点的 `search` 字段。
但这**只影响端点的 search 字段值，不影响端点是否存在、路径或动作集**；
而那些 Pages 本身又是 crud pattern 从端点动作派生出来的（见 1.4），所以这条边不引入 PS 依赖。

### 1.2 唯一产出端点的三处代码（全仓穷举）

非测试代码中设置 `Endpoints:` 的位置只有 4 处，其中 1 处是 webhook（不同字段）：

| # | 来源文件:行号 | Pattern | 产出端点 | 是否产出 Pages |
|---|---|---|---|---|
| 1 | `internal/pattern/crud.go:144` | `crud` | 1 个 `rest_resource`，路径=实体资源名，5 个动作 `list/create/get/update/delete` | ✅ 是（`crud.go:104-138`） |
| 2 | `internal/pattern/search.go:160` | `search` | 2 个：① `{path}` 仅 `list`；② `{path}/search` 带 `search_list`（+ 开启 saved views 时 6 个 saved-view 动作） | ✅ 是（`search.go:171`） |
| 3 | `internal/pattern/attachment.go:150` | `attachment` | 3 个：`{p}/attachments`(create)、`{p}/attachments/:id`(get 下载)、`{p}/attachments/:id/preview`(get 预览) | ❌ **否（零页面）** |
| — | `internal/pattern/webhook.go:172` | `webhook` | 写入 `WebhookEndpoints`（`types.go:129`），**不是** `Endpoints` | ❌ 否 |

### 1.3 逐端点来源判定

| 端点形态 | 来源 | 判定依据 |
|---|---|---|
| `{resource}` + CRUD5 | **Pattern 驱动**（crud） | `crud.go:144` 直接由实体名经 `naming.ResourcePath` 派生，与任何 PS 无关 |
| `{resource}/search` + `search_list` | **Pattern 驱动**（search） | `search.go:144-154` 由 pattern 自身配置决定 |
| `{p}/attachments` 三件套 | **Pattern 驱动**（attachment） | `attachment.go:105-119`，**无任何对应页面** |
| `{path}/export` | **Pattern 驱动**（import-export） | 挂在实体的 resource endpoint 上作 `Endpoint.Export` 字段（`tir2/endpoint.go:108`、`lower/endpoint.go:34-40`），不是独立端点条目 |
| `{path}/stats` | **Pattern 驱动**（reporting） | `lower/reporting.go:88-97` `reportingStatsPath`，由端点存在与否派生，非独立端点条目 |
| `POST {path}/{param}/transitions/{action}` | **Pattern 驱动**（lifecycle） | `tir2/endpoint.go:68` 的 `Transitions` 布尔标记，由 `lower/endpoint.go:142-153` 置位 |
| **PS 派生的端点** | — | ❌ **一个都没有。PS 从不参与端点派生** |

### 1.4 页面是从端点派生的，方向与 owner 假设相反

`internal/pattern/crud.go:116-138` 的注释写得很明确：

> The page surface converges with the verb subset (RFC-0020 §5): the create form exists only
> when create is exposed, the edit form only when update is.

即 **Page 的有无由 Endpoint 的动作集决定**（`hasAction("create")` → 才有 create 表单页）。
依赖方向是 **Endpoint → Page**，不是 owner 假设的 **Page(PS) → Endpoint**。

`tir2/frontend.go:16-21` 亦印证：Page.Kind 的活集当前只有 `list | form`，
`detail/dashboard` **无产出者**，因为 "no producer until DP L1 detail views exist"。

---

## Q2 — 「预留给第三方系统的 API」在代码里有痕迹吗？🔴 核心问题

### 2.1 检索方法（两路独立复验，含有效性对照）

| 方法 | 命令 | 结果 |
|---|---|---|
| **A. Grep 工具** | pattern: `third.?party\|external system\|public API\|open API\|openapi\|integration endpoint\|consumer-facing\|outbound API`，`--glob *.go`，path=`internal/` | **0 命中** |
| **B. shell `grep -E`** | `grep -rEin 'third.?party\|external system\|public[ _-]api\|open[ _-]api\|integration endpoint\|consumer.?facing\|outbound api' --include='*.go' internal/` | **0 命中** |
| **C. shell `grep -E`（patterns 目录）** | `grep -rEin 'third.?party\|external (system\|consumer\|party)\|public api\|open api\|openapi\|partner\|merchant api\|b2b' --include='*.yaml' patterns/` | **1 命中**（见 2.3） |
| ✅ **有效性对照** | 同法搜 `webhook`（`internal/`） | **57 命中** ⇒ 证明 grep 有效，0 命中是真 0，不是工具静默失败 |
| ✅ **有效性对照** | 同法搜 `callback\|integration`（`internal/`） | 7 命中，逐条判读**全部无关**（见下） |

**`callback`/`integration` 的 7 条命中逐条判读**（无一与「第三方 API」有关）：

| 位置 | 实际语义 |
|---|---|
| `internal/render/v2/context_actions.go:7` | 注释：context 把 ring 1-5 "left as integration hooks"（指渲染扩展点） |
| `internal/compile/compile.go:263` | 注释：bir validate 期间的空回调 |
| `internal/pattern/assignment_test.go:150,152` | 测试函数名 `TestAssignmentRegistryIntegration` |
| `internal/pattern/approval_test.go:628,856` | 测试注释 "Full integration" |
| `internal/projection/projection.go:452` | TODO：待接真实 BIR |

### 2.2 逐项判读（回答 team-lead 指定的四个方向）

| 方向 | 结论 | 实证 |
|---|---|---|
| 是否有端点**不对应任何 PS 视图**？ | ⚠️ **全部端点都不对应 PS 视图**——因为**没有任何端点由 PS 派生**（Q1.3）。且确实存在连**前端页面**都没有的端点：attachment 的 3 个（1.2 第 3 行），已实测渲染成真实 Laravel 路由（见 3.3） |
| 是否有 Pattern/capability 声明的端点，其唯一消费者不是前端页面？ | ✅ **有**：attachment 3 端点（实测：`v2cap` 编译出 6 端点 / 9 页面，多出的 3 个正是 attachment）；webhook（但它连 `Endpoints` 都不进，见 2.3） |
| 注释里有无 integration/external/third-party/public API/webhook/callback/open API 标注？ | ⚠️ **Go 代码里几乎没有**（0 命中）。唯一相关的在 `patterns/registry/webhook.yaml:10`，但语义是**出站** |
| `patterns/registry/` 里有无面向外部系统的 pattern？ | ⚠️ **有一个候选，但方向相反**（见 2.3） |

### 2.3 🔴 关键发现：唯一带"第三方"字样的 pattern 是**出站**，不是入站 API

`patterns/registry/webhook.yaml:6-11`：

> Data pattern providing **outbound** webhook delivery — event dispatch to **external HTTP endpoints**
> ... Composes with the notification pattern by extending its in-bound push capability to
> **outbound third-party receivers**

**实证它的端点进不了 v2 backend IR**（两路检索均 0 命中）：

```
$ grep -rn 'WebhookEndpoints' --include='*.go' internal/ | grep -v _test
internal/capir/types.go:129      ← 定义
internal/pattern/webhook.go:172  ← 写入
internal/pattern/merge.go:529-530← 合并

$ grep -rn 'Webhook' --include='*.go' internal/tir2/ internal/lower/ | grep -v _test
（0 命中）
```

⇒ `WebhookCap` **止步于 CapIR**，`tir2.Backend` 里没有任何 webhook 字段，
`lowerEndpoint` 也从不读它。**它不生成入站端点**。

### 2.4 🔴 关键发现：Declared Service（唯一实现的对接载体）被**显式排除**在路由之外

这是最接近 owner 所问「第三方 API」的东西，且**代码里写明了它不生成端点**。

`tir2/service.go:23-28`（`Service.UsableIn` 的字段注释）：

> UsableIn is the closed set {action_effect}; the only consumer this round is the S5b Action
> effect reference, so **the backend lowering generates no route, no endpoint, and no caller for
> a service** (L4 does not route services — RFC-0019 §6). The contract and the once
> implementation are the only products.

`lower/service.go:15-18` 复述同一裁决：

> Nothing is generated per entity, and **the wire's L4 generates no route for a service**
> (RFC-0019 §6: this round's only consumer is the S5b Action effect reference).

**实测验证**（用 `conformance/extensions/service.x6/input`，含一个真名为 ERP 同步的服务）：

```
$ scc compile conformance/extensions/service.x6/input --pipeline v2
  endpoints: 2 (v2)         ← 只有 2 个 CRUD 端点
  services:                 ← backend.ir.v2.yaml:312
    - name: sync_erp_order
      title: 同步 ERP 订单
      usable_in: [action_effect]
      inputs: [...]
      errors: [{code: ERP_UNAVAILABLE, retryable: true}]
```

渲染出的路由（`service.x6/backend/routes/scc_api.php`）：

```php
Route::get('visits/stats', ...);       // reporting 派生
Route::get('visits/export', ...);      // import-export 派生
Route::apiResource('visits', ...);
Route::apiResource('customers', ...);
// grep -Ein 'sync_erp|erp|service' → 只有 'service_x6'（应用名），无任何服务路由
```

⇒ **一个名字里带 `erp` 的 Declared Service，在产物里没有产生任何 HTTP 路由。**
这是"第三方集成在代码里存在，但不作为 API 端点存在"的最强实证。

### 2.5 理论层确有此概念（但无实现）

`theory/DATA-PROJECTION.md:198-229` 用整节定义「Integration Contract」，并给出与 DP 的对照表：

| | Data Projection | Integration Contract |
|--|--|--|
| 驱动者 | 产品页要看什么 | 集成方要交换什么 |
| 半衰期 | 常随 UI 改版抖动 | 常需稳定、版本化、契约冻结 |
| 消费者 | 本系统 Frontend | **外部系统、MQ、BFF、Partner** |
| 授权模型 | 终端用户权限裁剪 | **服务账号、签名、幂等、重试** |
| 主要载体 | PS → DP（派生） | **Declared Service / 未来 Integration Spec** |

同文件 `:223-227` 明确禁止把对接 API 写进 PS/DP，理由是「呈现迭代会牵动对外 SLA 与契约版本」。

⚠️ **但这是 theory 文档，不是可执行约束。** 代码里没有任何一处读它。

### 2.6 Q2 结论

| 问题 | 答案 |
|---|---|
| 代码里有「为第三方系统预留的 API 端点」吗？ | **没有。** 零证据，双路检索 + 对照检索确认 |
| 端点集合被区分成两类了吗？ | **没有区分。** `tir2.Endpoint`（`tir2/endpoint.go:5-109`）**无任何面向/受众/visibility 字段** |
| 那 owner 的直觉从哪来？ | 大概率来自 **theory 层的 Integration Contract 概念**（`DATA-PROJECTION.md:198`）与 **Declared Service 的存在**。但这个概念在实现层被**显式挡在端点之外**（`tir2/service.go:24-27`、`lower/service.go:15-18`） |

---

## Q3 — 实测：删掉 PS 后端点会怎样？

### 3.1 实验设置（隔离纪律）

- 隔离路径：`/tmp/api-origin`，`git worktree add --detach /tmp/api-origin HEAD`
- 检出 SHA：**`a2cc97419f5141dd27bc4208730c1a483574dd70`**
- ⚠️ 我接手时记录的主 worktree HEAD 是 `d096fce`，实验开始时已是 `a2cc974`。
  已核实二者差异**纯为文档提交**：`git diff --stat d096fce a2cc974 -- '*.go' 'patterns/' 'internal/'` **输出为空** ⇒ Go 源码完全一致，实验有效。
- 二进制：`/tmp/scc-regress/integrate-sc-mini-501/scc`（`regress.sh build`，未用 `--level 2`）
- 收尾：`git worktree remove /tmp/api-origin --force` 已执行；`ls -d /tmp/api-origin` ⇒ `No such file or directory`
- 主 worktree 复核：`git status --short` 仅剩进入前既有的 3 条 `?? .workbuddy/...` + 一条队友新增的 `R13-plan-consistency-audit.md`，**无我的任何改动**；`examples/crm/presentation.yaml` 完好。

### 3.2 实验 A：删除 PS 前后端点集合对比（`examples/crm`，带 PS）

| 项 | 带 PS | 删 PS 后 |
|---|---|---|
| `endpoints (v2)` 计数 | **3** | **3** |
| `pages (v2)` 计数 | **9** | **9** |
| 端点集合 | Customer/contacts/visits，各 `[list, create, get, update, delete]` | **完全相同** |
| **`endpoints:` 段字节比对** | — | ✅ **BYTE-IDENTICAL**（254 行全等） |
| `frontend.ir.v2.yaml` md5 | `10399eea4f6c2ce05b98ea319f742499` | **同 md5**（字节一致） |
| `backend.ir.v2.yaml` md5 | `69269973e6bcf94395133eeddf93f1ed` | `28d717ebf7ac0659a8911231c24ab872`（**不同**） |
| `data.projection.yaml` md5 | `b4f3bb5949bfb2bed1d683c30ad65675` | `bc5d60e5bbeae7c87b93293eb3909567`（**不同**） |

**backend IR 的差异全部是什么？**（`diff` 共 46 行，逐条判读）

差异**只是 read_shape 里字段的排列顺序**：`level` 字段位移、`customer`/`email` 顺序对调、
`customer`/`name` 顺序对调。已验证**字段集合完全相同**：

```python
sorted(re.findall(r'- name: (\w+)\n\s+column:', txt))  # 两侧排序后元组相等 → True
```

⇒ **删掉 PS 不删任何端点、不删任何动作、不增删任何字段；只改变字段的输出顺序。**

这与 `lower/lower.go:197-206` 的既有记录完全一致：R12-L2 接线后，两个带 PS 的输入
（`examples/crm` 与 `conformance/extensions/presentation.x6/input`）的 frontend IR 与接线前 golden **字节一致**，
七个 `ps:*` pending 一个都没被摘掉。本次实验从 backend 侧补上了另一半证据：
PS 影响 L2 键集与 read shape 的**顺序**，不影响端点。

### 3.3 实验 B：无 PS 输入的端点（`examples/quote-to-cash`）

`ls examples/quote-to-cash/` ⇒ **无 `presentation.yaml`**

```
$ scc compile examples/quote-to-cash --pipeline v2
  entities: 7 (v2 lowered)
  endpoints: 7 (v2)
  pages:    21 (v2)
```

| 端点 | 路径 | 动作 |
|---|---|---|
| Customer | customers | list, create, get, update, delete |
| Contact | contacts | list, create, get, update, delete |
| Product | products | list, create, get, update, delete |
| Quote | quotes | list, create, get, update, delete |
| QuoteLine | quote_lines | list, create, get, update, delete |
| SalesOrder | sales_orders | list, create, get, update, delete |
| OrderLine | order_lines | list, create, get, update, delete |

`capability.ir.yaml` 显示 7 个实体的 `patterns` **全部只有 `crud`**。
⇒ 这 7 个端点**必然不是 PS 驱动的**，且与 3.2 的 3 个端点形态完全同构。

### 3.4 实验 C：pattern 产生的「无页面端点」（`internal/compile/testdata/v2capabilities`）

```
$ scc compile internal/compile/testdata/v2capabilities --pipeline v2
  endpoints: 6 (v2)      ← 3 实体，却有 6 个端点
  pages:     9 (v2)      ← 9 个页面
  warning KERN-017 ... attachment file configuration ... is declared and carried,
          but the v2 pipeline implements no file behavior
```

| 端点 | 路径 | 动作 | 有对应页面吗 |
|---|---|---|---|
| Dept | depts | CRUD5 | ✅ list + 2 forms |
| Probe | probes | CRUD5 | ✅ list + 2 forms |
| **Probe** | **/probes/attachments** | **create** | ❌ **无** |
| **Probe** | **/probes/attachments/:id** | **get** | ❌ **无** |
| **Probe** | **/probes/attachments/:id/preview** | **get** | ❌ **无** |
| Plain | plains | CRUD5 | ✅ list + 2 forms |

这 3 个端点**确实被渲染成了真实的 Laravel 路由**（`v2cap/backend/routes/scc_api.php`）：

```php
Route::apiResource('/probes/attachments', ProbeController::class)
Route::apiResource('/probes/attachments/:id', ProbeController::class)
Route::apiResource('/probes/attachments/:id/preview', ProbeController::class)
```

⚠️ 附带发现（**非本次调查重点，仅作记录**）：这三条路由的渲染形态可疑 ——
用了 `apiResource` 且路径里留着未替换的 `:id` 占位符，还各自跟了一条
`Route::post('/probes/attachments/:id/{id}/transitions/{action}')`（`{id}` 出现两次）。
这看起来是 attachment 端点未实现（KERN-017 已声明）时模板退化的产物，**建议单独开 issue 核实**，
不要在本报告里下结论。

### 3.5 ⚠️ 解读陷阱与它的排除（plan-audit 指出后补做）

**陷阱**：3.2 的"删 PS 后 `endpoints:` 段字节一致"**容易被读成两个都不对的结论**：
「① R12 接线白做了」或「② R12 接线已验证」。两者都不成立。

原因是 `examples/crm/presentation.yaml` 与 `conformance/extensions/presentation.x6/input`
**都给全部字段授权**（crm 的 Customer PS 授予 name/phone/level 全部 3 个），
所以「PS 授予全集」与「PS 不存在」的 L2 键集**恰好相同**——
`PROGRESS.md:1154-1164` 已登记此点为「两个既有 PS 输入都无法证伪接线」。

**补做实验：自建一个只授予子集的 PS，让窄化规则产生可观测差异。**
隔离路径 `/tmp/api-narrow`（`git worktree add --detach`，SHA `a2cc974`，已 remove），
复用同一 `scc` 二进制，只改 `examples/crm/presentation.yaml`，BIR 未动。

Customer 有 3 个字段 `name / phone / level`。四组对照：

| # | PS 对 Customer 的授予 | 编译结果 |
|---|---|---|
| 1 | 原样（name+phone+level 全集） | ✅ 成功，`endpoints: 3 / pages: 9` |
| 2 | list 列**去掉 `phone`** | ❌ `compile failed: wire: page /customers reads key "phone" which the entity "Customer" list row does not carry` |
| 3 | compose parts 改为**去掉 `level`**（保留 phone） | ❌ `... reads key "level" which the entity "Customer" list row does not carry` |
| 4 | list/form 都只授予 `name` | ❌ `... reads key "phone" ...` |

**判别力**：报错键**随 PS 声明而变**（#2 指 phone、#3 指 level），
而 BIR 全程未改。这排除了"报错与 PS 无关"的解释。

⇒ **PS 确实在裁剪 L2 键集，R12 接线确实生效。**
成功臂 #1 的 DP 产物显示 `Customer.list_keys` 与 `get_keys` 均为
`[id, level, name, phone, created_at, updated_at]`（全集，含审计列），
与窄化臂的裁剪行为互为对照。

⚠️ **本实验的边界（不可读成「窄规则已可用」）**：
本实验证明的是**「PS 确实在裁剪 L2 键集」**，
**不是**「任意收窄都能编译通过」——恰恰相反，收窄即触发失败。
§3.5 的四组对照里，只有 PS 授予全集的那一组能编译成功。

🔴 **编译失败这件事本身不是新发现（plan-audit 纠正后已核实）**：
我在初稿里把它写成「此前未被登记的问题」，**这是错的**。它已被登记两处：
- `docs/planning/integrate-sc-mini/reports/R12-l2-wiring.md:184-193`
  —— 标题即「🔴 窄 L2 与 BIR 驱动的页面列会相撞（实测撞到，已绕开并登记）」，
  报错原文同型（键名 `tier`），根因与失败点均已写明，并预告
  「否则任何收窄的 PS 都会编译失败」
- `docs/planning/integrate-sc-mini/PROGRESS.md:1173-1185` §30.6 + `:1190` 未完成项 1
  —— 标为「⚠️⏳ 接线暴露的**既有耦合缺陷**（agent 发现，未修，已如实登记）」，
  并在未完成项标「🔴 **应优先**」

⇒ **本报告不把它作为新裁决项上会**（避免 owner 重复裁决）。
我在初稿提出的「根因精化」（指 `crud.go:113` 而非 `frontend.go:56-67`）经复核**不成立**：
`crud.go:113` 的 `ListColumns: e.ListCols` 与 `frontend.go:57` 的 `page.ListColumns`
是**同一事实的上游一跳**（BIR 的 `list_columns` 一路传到页面列），并非第二个独立根因。

**本实验相对 R12 的实际增量只有一个**：R12 当轮只撞到 `tier` 一个键并选择**绕开**
（让测试对准 L2 规则），我撞到 `phone` 与 `level` **两个不同的键**并证明报错键与 PS 声明联动
⇒ 属于**覆盖度更强的独立复现**，不是新问题。

### 3.6 Q3 结论

| 问题 | 实测答案 |
|---|---|
| 删掉 PS，端点还在吗？ | ✅ **全部还在，且 `endpoints:` 段字节完全一致** |
| PS 会影响端点的什么？ | 只影响 **read_shape 字段的排列顺序**（字段集合不变） |
| 无 PS 输入的端点从哪来？ | **全部来自 Pattern**（quote-to-cash 的 7 个端点，patterns 全为 `crud`） |
| 有「不是为页面而生成」的端点吗？ | ✅ **有**：attachment 3 个（无页面、无 PS，确为路由）；reporting `/stats`、import-export `/export` 同理 |

---

## Q4 — 对 owner 问题的建议

### 4.1 问题的前提需要修正

owner 问题假设存在两类 API。**代码事实是：只有一类，且这一类也不是 PS 驱动的。**

| owner 假设 | 代码事实 |
|---|---|
| 「有些 API 是由于 PS 需求引起的」 | ❌ **零个端点由 PS 派生**。PS 只影响 read shape 的字段顺序（3.2 实测）。方向甚至相反：crud pattern 是**从端点动作派生页面**（`crud.go:116-138`） |
| 「有些 API 是预留给第三方系统的」 | ❌ **零个端点为第三方预留**。`tir2.Endpoint` 无受众/可见性字段（`tir2/endpoint.go:5-109`）。最接近的 Declared Service 被**代码显式禁止**生成路由（`tir2/service.go:24-27`） |

### 4.2 能给的部分结论

**结论 1：就现有端点而言，不存在"取舍"问题 —— 没有需要判断去留的第三方 API。**
7 个（qtc）/ 3 个（crm）/ 6 个（v2cap）端点全部是 Pattern 的产物，
消费者是前端页面（attachment 3 个除外，它们当前无页面但仍是 HTTP 端点）。
**"两者是否都应该保留"这个问题，在当前代码上没有可操作的对象。**

**结论 2：真正需要 owner 决策的，是「第三方对接要不要成为端点」这个尚未实现的问题。**

代码已经给出了明确的设计倾向，且倾向是**「不是端点」**：

- `theory/DATA-PROJECTION.md:198-229`：Integration Contract 是 DP 的**兄弟而非子类**，
  消费者是"外部系统、MQ、BFF、Partner"，授权模型是"服务账号、签名、幂等、重试"
- `tir2/service.go:24-27` + `lower/service.go:15-18`：这一轮**明确不生成路由**
- `internal/tir2/endpoint.go:5-109`：`Endpoint` 结构里**没有任何**能表达
  「这个端点给外部用 / 需要签名 / 需要版本化」的字段

⇒ 若 owner 想让第三方对接**将来**成为一等端点，那是一个**尚未开工的 feature**，
而不是"现有 API 要不要删"。

**结论 3：如果 owner 关心的是「未被任何页面消费的端点」，那 attachment 3 端点是唯一的现存实例，
且它的文件行为本身已被 KERN-017 声明为未实现。** 这条线索独立于第三方议题。

### 4.3 ⛔ 事实不足以判断的部分 —— 需要 owner 回答的具体问题

以下四问，**代码无法回答**，我不做推断：

| # | 问题 | 为什么代码答不了 |
|---|---|---|
| **Q-a** | owner 说的「预留给第三方系统的 API」，指的是**当前产物里已经存在的某类东西**，还是**设想中要建的 Integration Contract**？ | 代码里只有后者（theory 文档），且被显式排除在端点外。若 owner 指的是已存在的某类东西，请指名是哪几条 —— 我的穷举检索没找到 |
| **Q-b** | 如果是指 Integration Contract：owner 希望它**将来走端点**（有自己的 path/version/auth），还是**保持现在的 Declared Service 形态**（内部契约 + 一次性实现，不暴露路由）？ | `tir2/service.go:24-27` 只裁决了"这一轮"，没说长期意图；RFC-0019 §6 被引用但我未逐字核对其是否留了后续 batch 的口子 |
| **Q-c** | attachment 的 3 个端点（无页面、无 PS、确为路由，且 KERN-017 已声明文件行为未实现）—— owner 认为它们属于"该保留"还是"该清理"？ | 它们是唯一"不被任何页面消费"的现存端点，归类完全取决于产品意图 |
| **Q-d** | 3.4 附带的路由渲染异常（attachment 路由用 `apiResource` + 残留 `:id` + 双 `{id}`）是否需要单独立 issue？ | 这是我顺带观察到的，不在本次调查授权范围内，不应由本报告代 owner 定性 |

⚠️ **已撤回：初稿的 Q-e（PS 窄化致编译失败）不作为待裁决项上会。**
经核实该问题已由 `R12-l2-wiring.md:184-193` 与 `PROGRESS.md:1173-1185`（§30.6）登记并定性为
「既有耦合缺陷 · 🔴 应优先」。详见 §3.5 的纠正节。

**在 owner 回答 Q-a 之前，不建议对任何现有端点做保留/删除决策** ——
因为现有端点里没有一类是"第三方 API"，删任何一条都是在删 Pattern 能力，不是删"预留接口"。

⚠️ **另需 lead 注意**：§3.5 观察到的「窄化 PS 触发编译失败」**不是新问题**，
已由 `R12-l2-wiring.md:184-193` 与 `PROGRESS.md` §30.6 登记为「既有耦合缺陷 · 🔴 应优先」，
本报告不重复上会。但它对**本批及后续 fixture 工作**有直接影响：
任何收窄的 PS 都会编译失败，所以在页面列接 PS（PROGRESS.md:1190 未完成项 1）落地之前，
**不要新建授予字段子集的 PS fixture** —— 会直接让编译中断。

---

## 未完成项（如实列出）

| # | 未做的事 | 原因 |
|---|---|---|
| 1 | 未逐字核对 `docs/rfcs/RFC-0019` §6 全文 | Q4-Q-b 需要确认它是否为 Integration Contract 留了后续 batch 的口子。本轮时间预算优先给了 Q3 实测 |
| 2 | ~~未验证 `presentation.x6/input` 的 PS 删除对照~~ → **已由 3.5 的自建窄化 fixture 取代并更强** | plan-audit 指出 crm/x6 都授予全字段、无法证伪接线，故改做**自建子集授权 PS**，用报错键随声明变化做判别。结论见 3.5 |
| 3 | attachment 路由渲染异常（3.4 末尾）未深挖 | 超出本次调查授权范围，已列为 Q-d 请 owner 定性 |
| 4 | 未跑完整 conformance | 依任务约束（`targets.x6` 单跑曾达 46 分钟）；本批只需端点集合，单输入编译已足够 |
| 5 | 端点侧确实从 Pages 读过一次（`listSearch`，`lower/endpoint.go:326`），影响端点的 search 字段 | 我已核实：它只填 search/search_fields，**不影响端点存在性、路径、动作集**，且被读的 Pages 本身由 crud 从端点动作派生，不引入 PS 依赖。已并入 §1.1 的例外说明 |
| 6 | Q1.1 原本写「Pages 与 Endpoints 两侧互不引用」，已发现 `listSearch` 是反例 | 已在 §1.1 就地更正为「以各自为主循环 + 一处 search 例外」，避免把过强断言留在报告里 |

---

## 附：证据可追溯性

- 本报告全部结论可由上述命令在 `a2cc974` 上复现
- 主 worktree 未被修改（`git status --short` 与进入前一致）
- 两个隔离 worktree 均已移除：`/tmp/api-origin`、`/tmp/api-narrow`（`ls -d` 均返回 `No such file or directory`）
- 产物输出保留在：
  - `/tmp/api-origin-out/`（crm-with-ps、crm-no-ps、qtc、service.x6、reporting.x6、actions.x6、v2cap）
  - `/tmp/api-narrow-out/`（ok、v2、v3、v4、v5 —— §3.5 四组对照的产物）
