# DF-02 诊断：document-flow 派生发货单「partner 引用丢失」

- **日期**：2026-10-10
- **执行人**：df-diag（只读诊断，未改任何产品代码）
- **对象**：`shared/acceptance/led-erp-otc.yaml:74-89`（DF-02）
- **复现取证**：`scc compile examples/led-erp-full --pipeline v2 --backend laravel --frontend vue-tdesign -o /tmp/scc-df02/laravel`（本机实跑，仅写 `/tmp`）
- **性质**：只读定位 + 最小修法建议。**未修改** `templates/**`、`internal/**`、`conformance/**`、`shared/acceptance/**`

---

## 0. 一句话结论

**partner 引用没有丢。** 派生写入链路完全正确（`partner_id` 被正确写进 DB）；
失败的是**读取侧的键名**——DF-02 断言的 `path: partner_id` 是**存储列名**，
而 v2 的 L4 读契约（DP L4 `list_keys`/`get_keys`）规定参考字段在响应里的键是**逻辑字段名**
`partner`。断言在 `GET /api/delivery-orders/{id}` 的响应里找 `partner_id`，
v2 产物里根本没有这个键（值在 `partner` 下），于是 `data_get` 返回 NULL。

⇒ 这**不是**模板 bug，**不是** lower/投影漏字段，**也不是** BIR 声明缺失。
这是一条**为 v1 手写基线（裸 Eloquent 序列化）写就的断言**，与 v2 的线上契约拼写不兼容。

---

## 1. 证据链

### 1.1 写入侧：partner 被完整搬运（排除「模板没渲染」与「lower 漏投影」）

| # | 证据 | 位置 |
|---|---|---|
| E1 | BIR 声明了 `partner` 在 preserve 列表里 | `examples/led-erp-full/business.ir.yaml:351-357`（`preserve: [partner, lines, tenant]`） |
| E2 | pattern 展开把 `preserve` 原样投影成 `CopyRefs` | `internal/pattern/documentflow.go:96` |
| E3 | lower 遍历 `CopyRefs`，`partner` 在 source/target 两侧都解析成功，产出 `FieldCopy` | `internal/lower/documentflow.go:57-68` |
| E4 | 参考字段的存储列名由 `columnFor` → `naming.FKName` 决定，即 `partner` → `partner_id` | `internal/lower/lower.go:447-452`、`internal/naming/naming.go:64-66` |
| E5 | 模板把 `CopyScalarColumns` 逐条渲染成 `$header['<TargetColumn>'] = $source-><SourceColumn>` | `templates/laravel.v2/overlays/methods/derive.php.jet:29-32` |
| E6 | v2 渲染器把 `tir2.DeriveAction` 整体透传进模板上下文（`CopyScalarColumns` 未被裁剪） | `internal/render/v2/context_documentflow.go:32-56` |

**实跑产物（`/tmp/scc-df02/laravel/backend/app/Http/Controllers/Api/SalesOrderController.php:146-152`）：**

```php
$header = ['sales_order_id' => $source->getKey()];
$header['partner_id'] = $source->partner_id;   // ← partner 确实被搬过来了
$header['tenant_id']  = $source->tenant_id;
$header['state']      = 'pending';
$header['owner']      = $this->subject->id();
$target = \App\Models\DeliveryOrder::create($header);
```

`DeliveryOrder.php` 的 `$fillable` 含 `partner_id`（实跑产物已确认），
迁移 `20000101000000_10_create_delivery_orders_table.php:20` 有 `foreignId('partner_id')`。
源单侧同样正确：`StoreSalesOrderRequest.php:26` 校验 `partner`，
`SalesOrderController::store`（实跑产物 `:186-189`）把它映射成 `partner_id` 再 insert。

⇒ **DB 里的 `delivery_orders.partner_id` = 5。断言读不到它，只是因为响应里没有这个键。**

### 1.2 读取侧：v2 产物里不存在任何 `*_id` 键（这才是失败点）

| # | 证据 | 位置 |
|---|---|---|
| E7 | 资源模板的键名取 `.Name`（线上契约键），值取 `$this->{{ .Column }}`（存储列）——**键与列是刻意分离的两套拼写** | `templates/laravel.v2/overlays/resource.php.jet:27-33`（注释原文：“the target spells the storage access, the wire owns what is carried”） |
| E8 | 线上契约把参考字段声明为逻辑名 | `internal/compile/testdata/v2ir/led-erp/data.projection.yaml:3-27`（DeliveryOrder 的 `list_keys`/`get_keys` 含 `partner`，无 `partner_id`） |
| E9 | 实跑 `data.projection.yaml` 同形：DeliveryOrder `list_keys` = `id, delivery_no, sales_order, partner, carrier, tracking_no, tenant, owner, state, created_at, updated_at` | `/tmp/scc-df02/laravel/ir/data.projection.yaml:3-27` |
| E10 | 实跑 `DeliveryOrderResource::toArray()` 输出 `'partner' => $this->partner_id`，**没有 `partner_id` 键** | `/tmp/scc-df02/laravel/backend/app/Http/Resources/DeliveryOrderResource.php` |
| E11 | 全量 11 个 Resource 中，**没有任何一个** 输出以 `_id` 结尾的键（`id` 除外） | 实跑产物 `backend/app/Http/Resources/*.php` 全量 grep |

### 1.3 断言机制：value assert 打的是 GET，不是 derive 的响应体

| # | 证据 | 位置 |
|---|---|---|
| E12 | value 断言先 `specFetchLatest($on)`，即对目标资源再发一次 `get`；只有 `contains_id`/`not_contains_id`/`http_error` 才用动作响应 | `shared/acceptance/RunnerEngine.php:278` |
| E13 | 取值 = `data_get($payload, 'data.'.$path, data_get($payload, $path))` | `shared/acceptance/RunnerEngine.php:388-391` |
| E14 | 实跑 `DeliveryOrderController::show` 返回 `new DeliveryOrderResource(...)`（→ `{"data":{…}}`） | `/tmp/scc-df02/laravel/backend/app/Http/Controllers/Api/DeliveryOrderController.php:156-160` |

**自洽性验证**：同一场景的上一条断言 `path: state, eq: pending` **通过**了。
`state` 在 v2 响应里存在 → 说明 `specValueAt` 的 `data.*` 查找正常工作；
换成 `partner_id` 落空，唯一差异就是**键名**。这与实测报文
`derive.partner_id expected 5 got NULL` 完全吻合。

---

## 2. v1 vs v2 机制差异

| 维度 | v1（`baselines/led-erp-handwritten`，手写基线） | v2（`laravel` / `laravel.v2` 编译产物） |
|---|---|---|
| show 端点返回体 | `'data' => $deliveryOrder`（**裸 Eloquent 模型**，见 `baselines/led-erp-handwritten/app/Http/Controllers/DeliveryOrderController.php:67-76`） | `new DeliveryOrderResource($m)`（**L4 线上契约闭集**） |
| 响应键的来源 | 数据库列名，`partner` 字段天然序列化为 `partner_id` | DP L4 `get_keys`，参考字段用逻辑名 `partner` |
| derive 的 partner 搬运 | 手写死代码 `DeliveryOrderController.php:229`（`'partner_id' => $source->partner_id`） | `preserve` 声明 → `CopyRefs` → `CopyScalarColumns` → 模板渲染（E1–E6） |
| `path: partner_id` 能否命中 | ✅ 能 | ❌ 不能 |

**要点**：v1 之所以「过」，**不是因为 v1 的 derive 做得更好**，而是因为 v1 基线的
show 端点直接吐模型属性，把**存储拼写泄漏成了线上拼写**。这条断言实际上度量的是
「序列化形状」，而不是「document-flow 是否搬运了 partner」。

**与 brief 中线索的偏差说明**：brief 提示 v1 的机制在
`internal/pass/documentflow_lower.go`。核查结论：该文件 `:114-122` 走的也是
`CopyRefs → CopyScalarColumns`（与 v2 `internal/lower/documentflow.go:57-68` 同构），
**不是** v1 通过 DF-02 的原因。真正的差异 100% 在序列化层，不在 lower 层。
`attachReceiptTransitionHooks`（同文件 `:126-164`）是 RC-02 的根因，与 DF-02 无关。

---

## 3. 修法建议：应修正 spec 断言的键名

> **方向已由 team-lead 于 2026-10-10 复核裁定**（见 §6）。原先把「在 dialect 加键名回退」
> 列为方案 A 的排序**作废**：逻辑名/存储列的分离是 L4 契约的刻意设计，不是缺陷，
> 因此正确的修法是**修正 spec 断言的键名**，让断言匹配正确的产品行为。

### 3.1 采纳方向：改 spec 断言 `path: partner_id` → `path: partner`

**理由**：v2 的行为才是正确的那个。

- `templates/laravel.v2/overlays/resource.php.jet:27-33` 的注释原文：
  > `// The response key set is the wire contract's ListKeys (DP L4): the`
  > `// target spells the storage access, the wire owns what is carried.`

  即「**target 负责存储访问方式，wire 负责携带什么**」——键名与列名的分离是**刻意设计**。
- v1 之所以「过」，是因为 `baselines/led-erp-handwritten/app/Http/Controllers/DeliveryOrderController.php:67-76`
  的 show 直接 `'data' => $deliveryOrder` 吐裸 Eloquent 模型，**把存储拼写泄漏成了线上拼写**。
  泄漏形态不是契约，不应被 v2 复制。

**执行清单（由 team-lead 另派执行者，本报告不落地）**：

| # | 文件:行 | 改动 | 不改的后果 |
|---|---|---|---|
| 1 | `shared/acceptance/led-erp-otc.yaml:88` | `path: partner_id` → `path: partner` | DF-02 继续红 |
| 2 | `baselines/led-erp-handwritten/tests/Acceptance/led-erp-otc.yaml:78` | 同步同上 | **v1 对照轨变红，双轨对照失效**（最易漏、后果最严重） |
| 3 | `shared/acceptance/led-erp-tenant.yaml:15` 与 `:56` | `path: tenant_id` → `path: tenant` | 该 spec 目前不在运行集内；一旦纳入运行会以完全相同方式红 |
| 4 | — | 判断第 2 项是否需要**同时**核对 baseline 的 `led-erp-tenant.yaml`（若该 spec 也进对照轨） | 同上 |

**风险**：中。① `shared/acceptance/**` 在本次任务禁改清单内，需 owner 裁决；
② 这是改验收契约以匹配实现，属 owner 裁决范畴（将随 RB-02 诊断一并提交）；
③ 改动**必须双侧同步**，否则「v1 全绿 ⇒ v2 回归」这条推理链的前提就被破坏。

### 3.2 已否决：在 dialect 层做「存储列名 → 线上键」回退（原方案 A）

**否决理由**（team-lead 复核）：该做法等于让 spec 继续用**存储拼写**断言**线上响应**，
用 dialect 回退掩盖一次「spec 断言写错了」，并让 v2 去匹配 v1 的泄漏形态——
与本项目「不得改断言掩盖产物缺陷」的纪律同型，只是方向相反。

原提案（**已否决，不得实施**）：在 `shared/acceptance/CompilerDialect.php` 覆写
`specValueAt`，对 `_id` 结尾的 path 先试去掉后缀的逻辑名，并在
`shared/acceptance/AcceptanceRunner.php:17-18` 用 `insteadof` 解 trait 冲突。
（原提案援引的 `RunnerEngine.php:352-355` 注释「logical-to-physical FIELD renaming
is the dialect's job」只覆盖**写入方向**的 `partner → partner_id` 改名，
**不构成在读取方向给存储拼写开后门的依据**——此处原提案引用过宽，已作废。）

### 方案 C（**不建议**）：让 v2 读契约额外输出 `partner_id`

- 即在 `list_keys`/`get_keys` 里给每个参考字段补一个 `_id` 物理键。
- **风险极高**：① 直接违反 DP L4「线上闭集」的定位（`theory/DATA-PROJECTION.md:140-146`）；
  ② 会让 `conformance/extensions/wire.x6` 的 keyset 场景与
  `conformance/goldens/targets/*.once-abi.json` 全部变红；③ 前端 `api.ts` / 列表列读的是
  `partner`，双键等于给每个实体引入一个**永久的**双拼写债务；④ 治标——`tenant_id`、
  `sales_order_id`、`product_id` 会连带来同一问题。

### 关于「是否 BIR/契约声明缺失」的明确回答

**不是。** BIR（`business.ir.yaml:331` 声明 `partner`）→ 投影（`list_keys: partner`）→
产物（`'partner' => $this->partner_id`）三层一致且自洽；缺的只是 spec 里那条断言用了
存储拼写。**v2 的 derive 能力本身没有缺失，不需要新建归属批次**——
`S3d-decision-1-acceptance-gate.md:97` 把 DF-02 列为「document-flow 派生整单拷贝行」无主缺口，
这一条**应当撤销**。

---

## 4. 已排除的可能性（不要重查）

| # | 假设 | 排除证据 |
|---|---|---|
| 1 | 模板没渲染 partner 字段 | `derive.php.jet:29-32` 的 `range .CopyScalarColumns` 会渲染；实跑产物 `SalesOrderController.php:147` 确有 `$header['partner_id'] = $source->partner_id;` |
| 2 | lower/投影层没把 partner 放进 CapIR/TIR | `internal/lower/documentflow.go:57-68` 正常产出 `FieldCopy`；实跑产物证明 CopyScalarColumns 已含 partner |
| 3 | `preserve` 列表漏了 `partner` | `business.ir.yaml:355` = `[partner, lines, tenant]` |
| 4 | pattern 展开丢了 `preserve` | `internal/pattern/documentflow.go:96` `CopyRefs: cfg.Preserve` 原样赋值；且丢了会在 `documentflow.go:61` 报「preserve field missing on target」而编译失败——但编译成功（13 entities / 13 endpoints） |
| 5 | `Model::create` 因 `$fillable` 吞掉 `partner_id` | 实跑 `DeliveryOrder.php` 的 `$fillable` 含 `partner_id` |
| 6 | `AllowRederive=once` 的存在性检查把 derive 挡掉 | 不会：断言报错是「expected 5 got NULL」而非 4xx；且 `state=pending` 断言已通过，证明行已建 |
| 7 | `SourceGate(state=approved)` 挡住 derive | 同上，derive 成功 |
| 8 | 行拷贝（lines）失败导致整单回滚 | 同行——DB 事务已提交（state 断言通过） |
| 9 | derive 返回体与 GET 返回体形状不同 | 同一 `DeliveryOrderResource`；且断言走的是 GET（`RunnerEngine.php:278`），与 derive 响应体无关 |
| 10 | 需要改 `laravel-cap.v2` | 同一模板形状（`templates/laravel-cap.v2/overlays/resource.php.jet:27`），两个 target 失败原因相同；**修 spec 一处即同时覆盖两个 target** |
| 11 | `attachReceiptTransitionHooks` 是根因 | 那是 RC-02（`received_cents` 累加）的根因，与 DF-02 无关 |

**遗留的不确定点（低风险，供下一个人知悉）**：
`examples/led-erp-full/business.ir.yaml` 的 `preserve` 用的是**旧词汇**
（`from`/`action`/`preserve`/`trace_field`），而
`patterns/registry/document-flow.yaml:39` 已改名为 `copy_refs`/`derive_action`/`source_entity`。
Go 侧 `internal/pattern/documentflow.go:26-31` 仍是旧词汇 JSON tag。
**这条词汇漂移与 DF-02 无关**（旧词汇当前工作正常），但已登记在
`docs/patterns/pattern-implementation.md:103`，属另一条待办，别误并进本次修复。

---

## 5. 复现命令（供复查）

```bash
go build -o /tmp/scc-df02/scc ./cmd/scc
/tmp/scc-df02/scc compile examples/led-erp-full --pipeline v2 \
    --backend laravel --frontend vue-tdesign -o /tmp/scc-df02/laravel

# 写入侧正确
grep -n "partner_id" /tmp/scc-df02/laravel/backend/app/Http/Controllers/Api/SalesOrderController.php
# 读取侧无 _id 键
cat /tmp/scc-df02/laravel/backend/app/Http/Resources/DeliveryOrderResource.php
grep -n "partner" /tmp/scc-df02/laravel/ir/data.projection.yaml
```

本次未跑 `go test ./...`、未跑 `scc conformance`、未起 docker（遵守任务约束）。
未修改任何仓库文件（除本报告）。

---

## 6. lead 复核结论（2026-10-10，team-lead）

### 6.1 复核结论：诊断成立，方案 A 被否决

team-lead 独立复核后确认本报告 §1–§2 的证据链成立（写入侧完整、读取侧键名不同、
v1 因 show 直吐裸 Eloquent 模型而把存储拼写泄漏成线上拼写），并认可 §4 的排除清单价值。

**但否决原方案 A**（在 `CompilerDialect` 加 `specValueAt` 键名回退 + `insteadof`），
任务到此结束，不改任何代码。

**否决理由**：该做法等于让 spec 继续用**存储拼写**断言**线上响应**——
用 dialect 回退掩盖一次「spec 断言写错了」，并让 v2 去匹配 v1 的泄漏形态。
这与本项目「不得改断言掩盖产物缺陷」的纪律同型，只是方向相反。

**决定性证据（v2 的行为才是正确的那个）**：

1. `templates/laravel.v2/overlays/resource.php.jet:27-33` 注释原文：
   ```php
   // The response key set is the wire contract's ListKeys (DP L4): the
   // target spells the storage access, the wire owns what is carried.
   $data = [
   {{- range .WireListKeys }}
       '{{ .Name }}' => …$this->{{ .Column }}…,
   ```
   → 「**target 负责存储访问方式，wire 负责携带什么**」。
   逻辑名与存储列的分离是**刻意设计**，不是缺陷。

2. `baselines/led-erp-handwritten/app/Http/Controllers/DeliveryOrderController.php:67-76`：
   ```php
   return $this->responseDataSuccess([
       'status' => 0, 'message' => '', 'data' => $deliveryOrder,
       'abilities' => $abilities, 'error' => null,
   ]);
   ```
   → show 直接吐裸 Eloquent 模型，**把存储拼写泄漏成了线上拼写**。
   泄漏形态不是契约，v2 不应复制。

### 6.2 采纳方向（由 team-lead 另派执行者，本报告不落地）

**修正 spec 断言的键名**，理由即 6.1 的两条：逻辑名/存储列分离是 L4 契约的刻意设计，
因此应让断言匹配正确的产品行为，而非让产物迁就写错的断言。

执行清单见 **§3.1**（4 行，含 v1 对照轨同步项）。

### 6.3 给后续执行者的提醒

1. **`shared/acceptance/led-erp-tenant.yaml:15` 与 `:56` 的 `path: tenant_id` 是同一类问题**
   ——同样用了存储列名去断言线上响应。该 spec 目前不在 M1/OTC 运行集内，
   但一旦纳入运行会以完全相同的方式变红，须与 DF-02 同批处理。
   处理前先确认 baseline 侧是否也需同步（若 tenant spec 进对照轨）。
2. **`baselines/led-erp-handwritten/tests/Acceptance/led-erp-otc.yaml:78` 必须同步改**——
   这是全清单里最容易漏、后果最严重的一行：漏了会让 v1 对照轨变红，
   而「v1 全绿 ⇒ v2 回归」正是本次全部推理的前提。
3. **不要在 v2 侧补 `partner_id` 键**（§3 方案 C），会撞 `conformance/extensions/wire.x6`
   与 once-ABI golden。
4. **顺带撤销一条挂账**：`S3d-decision-1-acceptance-gate.md:64` 与 `:97` 把 DF-02 记为
   「document-flow 派生整单拷贝行 / 无归属缺口」。按本次证据，**v2 的 derive 能力没有缺失**，
   该挂账应撤销，不必为 DF-02 新建归属批次。
5. 本报告 §3.2 已标注原方案 A **不得实施**，避免后续执行者从旧版本报告里误取该建议。
