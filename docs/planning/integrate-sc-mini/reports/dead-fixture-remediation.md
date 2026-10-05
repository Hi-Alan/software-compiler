# 失效夹具处置报告（procurement/ · spec 追溯 · x6/negative manifest）

> 处置人：general-purpose-16
> 分支：`integrate/sc-mini`　工作树：`WT`（`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`）
> 基线：conformance **49/49**、x6 **76/76**、`go test ./...` 0 失败、`go vet ./internal/...` 干净

---

## 0. 结论摘要（先看这里）

| 问题 | 结论 | 是否改代码 |
|------|------|-----------|
| **① `procurement/` golden 从未被比较** | **属实**。且**golden 已过期**（缺 `search_fields`），接线会立即变红 ⇒ **触发停止条件，已停下报告，未重新生成 golden** | **否** |
| **② `spec/02-kernel.md:353`** | **不移除**。RFC-0015 §8 有 5/7 条证据独立存活，`procurement/` 非唯一证据；但也**不能保留原样**（它声称的覆盖不存在）⇒ 建议**标注为「已知未接线」** | **否**（需owner 决策） |
| **③ `x6/negative/*/manifest.yaml`** | **B14 报告不成立**——该文件**根本不存在**。但顺带查出**同型缺陷的真正实例**：另外 5 个 `manifest.yaml` 从未被读取 | **否** |

**本次未提交任何代码改动。** 原因见§1.3：处置①的唯一路径是重新生成 golden，
而任务书明确禁止（那是"把发现缺陷变成掩盖缺陷"）。这是一个**需要 owner 决策**的决策点，
不是我可以单方面绕过的实现细节。

---

## 1. 问题一：`conformance/level-2/procurement/`

### 1.1 「从未被比较」——属实，已独立复验

`internal/conformance/runner.go` 的 `runLevel2` 只硬编码读取4 条level-2 路径：

| 位置 | 路径 |
|------|------|
| `runner.go:167` | `level-2/quote-to-cash` |
| `runner.go:206` | `level-2/negative`（目录遍历，13 个用例） |
| `runner.go:222` | `level-2/crud-search` |
| `runner.go:225` | `level-2/lifecycle` |
| `runner.go:228` | `level-2/unit-conversion` |

`procurement/` 不在其中。`scc conformance` 的 49 条 check 里没有任何一条读它。

**塞垃圾验证（复现 owner 的结论）：**

```console
$ printf '\nGARBAGE_CANARY_12345\n' >> conformance/level-2/procurement/expected/backend.ir.yaml
$ /tmp/scc-base conformance | tail -3
  ✓ level2.endpoint_identity_key
  ✓ level2.lifecycle
  ✓ level2.unit_conversion
EXIT=0
```

往 golden 里塞了垃圾，闸门**依然全绿**。已 `git checkout` 还原，工作树干净。

### 1.2 golden 是否与实际产物一致——**不一致，golden 过期**

这是本任务的核心问题，owner 要求先核实再决定。方法：临时加一个探针 test调用
`compile.Normalize` / `Check` / `LowerOnly`（与 runner 完全相同的三个入口），
把实际产物导出到 `/tmp/proc-probe`，再与 `expected/` 逐文件 diff。
**探针已删除**（`internal/conformance/zz_probe_test.go` 不复存在）。

输入侧是干净的：`compile.Check` 返回 **0 diagnostics**，`diagnostics.json` 的 `[]` 与之一致。

**差异清单（完整，逐项）：**

| 文件 | 结果 |
|------|------|
| `expected/business.ir.normalized.yaml` | **字节级完全一致** |
| `expected/diagnostics.json` | **一致**（`[]`，实际 0 条） |
| `expected/capability.ir.yaml` | 差 **+9 行**（3 处 × 3 行） |
| `expected/backend.ir.yaml` | 差 **+9 行**（3 处 × 3 行） |
| `expected/frontend.ir.yaml` | 差 **+9 行**（3 处 × 3 行） |

差异**全部是新增行，0 行删除、0 行修改**（`diff | grep -c '^<'` = 0 已实测）。
唯一缺失的键是 `search_fields`：

```diff
# capability.ir.yaml（backend.ir.yaml / frontend.ir.yaml 同构，同一处）
           path: /suppliers
           api: suppliers
           search: name
+          search_fields:
+            - name
+            - contact
           list_columns:
@@
           path: /products
           search: name
+          search_fields:
+            - name
+            - sku
@@
           path: /purchase_orders
           search: order_number
+          search_fields:
+            - order_number
+            - state
```

**逐项语义核验（确认是golden 过期，不是编译器回归）：**

`search_fields` 由 `internal/pattern/crud.go:59` 的 `crudSearchFields(e)` 产出，
规则（`crud.go:96-119`）是「取 `list_columns` 里的 `string`/`enum` 字段」：

| 实体 | `list_columns` | 实际 `search_fields` | 是否符合规则 |
|------|---------------|---------------------|------------|
| Supplier | name, contact, credit_limit | `[name, contact]` | ✅ `credit_limit` 是 money，被正确排除 |
| Product | name, sku, list_price, stock_level | `[name, sku]` | ✅ 两个 money/quantity 被正确排除 |
| PurchaseOrder | order_number, supplier, order_total, state | `[order_number, state]` | ✅ `state` 是 enum 被正确纳入 |

**结论：编译器输出是对的，golden 是旧的。**

**根因（git 证据）：**

```
golden 最后一次改动：fd31109 2026-09-02 "Field Type System"
SearchFields 引入：    775b4db 2026-09-10 "阶段性保存"
```

golden 写于 09-02，`search_fields` 特性 09-10 才进入编译器。
因为这套 golden **从未被比较**，所以它在特性加入后**没有机会更新**——
这正是「从未生效所以从未被发现」的完整因果链：
**未接线 → 不会变红 → golden 永远停在旧世界。**

**关于 owner 转述的 S1-P3 报告 B11「比较维度不同」——该结论不成立。**
批次 3 的worker 认定 `search_fields` 缺失属「比较维度不同」。实测否证：
`compareYAMLFile`（`runner.go:714-735`）把两侧都 `yaml.Unmarshal` 成 `any` 后
`reflect.DeepEqual`，是**整文档严格相等**，没有任何子集/维度裁剪机制。
golden 少一个键就是 mismatch。owner 的怀疑（"更可能是前者"）是对的。

### 1.3 处置选择：**停下报告**，理由如下

任务书给的三个候选：

- **A. 接线** —— 前置条件是「先核实 golden 是否一致」。核实结果：**不一致**。
  我实测了接线：把 `runProcurementGolden` 按 `runUnitConversionGolden` 的形状接进
  `runLevel2`，`go build` 通过，然后：

  ```console
  $ /tmp/scc-probe conformance
  conformance failed: CONF-001 level2.procurement: golden mismatch for
    conformance/level-2/procurement/expected/capability.ir.yaml
  EXIT=1
  ```

  接线**确实会变红**——但红的原因是 golden 过期。要让它变绿，**唯一的办法就是
  把那27 行 `search_fields` 写进 golden**，也就是「重新生成 golden」。
  任务书停止条件第一条明写：*「需要重新生成 golden 才能接线（停下报告）」*。
  **已回滚实验**（`cp /tmp/runner.go.bak`，`git status` 干净）。

- **B. 明确退役** —— 会**丢掉唯一的 `address` 覆盖**（见 §1.4），
  且与 RFC-0015 `accepted` 状态冲突。不选。

- **C. 合并进现有套件** —— 技术上等价于 A + 重新生成 golden，同样触发停止条件。不选。

**⚠️ 我要特别区分两件事**：
「golden 过期」本身**不是**缺陷，「用错误的期望换绿」才是。
本次差异是**纯新增**（0 行删改），编译器行为经规则核验正确、且已被
`quote-to-cash`（6 处）与 `lifecycle`（1 处）等**现役 golden 独立固定**。
所以补这 27 行在技术上**是安全的**。

但**决策权不在我**：任务书把「重新生成 golden」定性为
「把『发现缺陷』变成『掩盖缺陷』」，并要求停下。哪怕我认为这次是安全的那一类，
我也**没有单方面改掉一份spec `accepted` RFC 的 conformance 证据**的授权。
**请 owner 决策：批准补这 27 行（附本报告 §1.2 的完整核验），或选择退役。**

### 1.4 为什么不能简单退役——`procurement/` 持有唯一覆盖

| 四种新类型 | 现役套件中的覆盖 |
|-----------|----------------|
| `money` | ✅ `unit-conversion`(3) · `lifecycle`(1) · 3 个 negative |
| `quantity` | ✅ `unit-conversion`(2) · 3 个 negative |
| `decimal` | ✅ `unit-conversion`(1) |
| **`address`** | ❌ **无任何现役覆盖** |

`address` 的 6 子字段物理展开（`address_{line1,line2,city,region,country,postal_code}`，
且仅 `line1` 继承 `required`）**只存在于 `procurement/expected/backend.ir.yaml`
（`:34-75`、`:215-242`）**。退役它= 让 RFC-0015 声称 Specified 的 `address` 类型
**永久失去唯一的 golden 覆盖**。

**结论：接线（补 golden）是唯一保住覆盖的路径。退役是有实质损失的。**

---

## 2. 问题二：`spec/02-kernel.md:353`

### 2.1 RFC-0015 的证据链**不止`procurement/`**—— 移除不会让 RFC 变成「无证据」

owner 要求先判断这一点。核实 RFC-0015 §8 Test Plan 的 7 行：

| §8 行 | 声称的证据 | 实际状态 |
|-------|-----------|---------|
| Bir 正例 | `TestFieldTypeSystemPositive` | ✅ 存在 `internal/bir/field_types_test.go:23` |
| Bir 负例 | `TestFieldTypeSystemVersionGate` | ✅ 存在 `:39` |
| Bir 负例 | `TestFieldTypeSystemInvalidParams` | ✅ 存在 `:61` |
| Bir 负例 | `TestFieldTypeSystemComputedRejected` | ✅ 存在 `:118` |
| Bir 负例 | `TestCompositeSatelliteNameCollision` | ✅ 存在 `:159` |
| **Golden** | `conformance/level-2/procurement/expected/` | ⚠️ **存在但从未被比较**（本报告 §1） |
|端到端 | `examples/procurement/acceptance/GeneratedProcurementTest.php` | ✅ 文件存在（15.6 KB） |

**5/7 条独立存活**（全部 Bir 层测试，实测 `grep "func Test"` 确认）。
RFC-0015 §6 声称的 4 个负例中，3 个「目录不存在」
（`procurement-missing-currency` / `-satellite-collision` / `-computed-rejected`），
但它们的行为**被已存活的 Bir 测试等价覆盖**（`InvalidParams` / `ComputedRejected` /
`CompositeSatelliteNameCollision`）。

⇒ **移除引用不会让 RFC-0015 变成「无证据」。** owner 的顾虑可以排除。

### 2.2 但也不能保留原样——所以是「标注」而非「移除」

`02-kernel.md:353` 当前声称：

```
| 字段类型扩展 | inventory §1 | RFC-0015 accepted | business.ir.schema.yaml | conformance/level-2/procurement/ |
```

Traceability 表的 Test 列语义是「**这个概念由这些测试守护**」。
而该目录下**没有任何一条 check 会执行**。这是**假声明**——
与「一个从未被比较的 golden 比没有 golden 更危险」同源：
它让人误以为 `address` 展开与四种新类型有回归保护。

**但移除是错的**，因为：
1. 会丢掉 `address` 唯一覆盖的**存在性信号**（§1.4）；
2. 会在 golden 补齐后立刻变成新的假声明——治好了A 弄坏了 B。

**建议处置：改为显式标注「已知未接线」。** 例如：

```
| 字段类型扩展 | inventory §1 | RFC-0015 accepted | business.ir.schema.yaml |
  conformance/level-2/procurement/（**已知未接线**：目录存在但 runner 未读取，
  golden 已过期；`address` 展开的唯一覆盖。接线需先补golden）|
```

**⚠️ 我未改 `spec/`**，因为这需要 owner 拍板：它同时牵动「是否补 golden」的决策，
且 spec 正文不应由单个 worker 单方面改写。**请 owner 在 §3 二选一后授权。**

---

## 3. 请 owner 决策（二选一）

| 选项 | 动作 | 后果 |
|------|------|------|
| **推荐·补 golden 后接线** | 把 §1.2 的 27 行 `search_fields` 写入 3 个 golden + 按 `runUnitConversionGolden` 形状接入 `runLevel2` + 改`02-kernel.md:353` 为正常引用 | `procurement/` 变绿（50/50），`address` 获得真实回归保护，RFC-0015 证据链完整。**需 owner 明示授权** |
| 退役 | 删`procurement/` + `02-kernel.md:353` 标注为已退役 | RFC-0015 失去 `address` 唯一覆盖，需在 RFC 内显式记录该损失 |

**我的建议是前者**，依据：差异是纯新增且经规则核验正确（§1.2），
`search_fields` 已由其它现役 golden 独立固定，且这是**唯一**能保住 `address` 覆盖的路径。
但**授权在owner**。

---

## 4. 问题三：`x6/negative/*/manifest.yaml` —— **B14 报告不成立**

### 4.1 该文件根本不存在

```console
$ find conformance/extensions/presentation.x6/negative -name "manifest.yaml" | wc -l
0
```

S3b 报告 B14 描述的「`x6/negative/*/manifest.yaml` 是说明性文件，
`runPresentationNegativeCases` 硬编码 10 个用例不读它」——**前半句是错的**，
没有这样的文件。`runPresentationNegativeCases`（`runner.go:474`）读的
是 `negative/<name>.yaml`（10 个扁平文件，确由硬编码列表驱动），
这些文件**被真实读取并断言**，不是死文件。

### 4.2 但顺带查出**真正的同型缺陷**（5 个 manifest.yaml 从未被读取）

`. x6` 那个 manifest 是**唯一**被读的（`runner.go:452`/`:464` 经
`RunNegativePatchCases` / `RunPositivePatchCases`）。其余 5 个无人读取：

| manifest | 是否被 runner 引用 |
|----------|-------------------|
| `conformance/level-2/quote-to-cash/manifest.yaml` | ❌ 未引用 |
| `conformance/level-2/lifecycle/manifest.yaml` | ❌ 未引用 |
| `conformance/level-2/procurement/manifest.yaml` | ❌ 未引用 |
| `conformance/level-2/negative/procurement-version-mismatch/manifest.yaml` | ❌ 未引用 |
| `conformance/level-3/quote-to-cash/manifest.yaml` | ❌ 未引用 |

**注意**：`level-2/quote-to-cash/` 与 `level-2/lifecycle/` 的 **golden 是接线的**，
只有它们**旁边的 manifest.yaml** 是说明性的。这与`procurement/` 是**两种不同的病**：
`procurement/` 是「golden + manifest 都死」，这两个是「golden 活、manifest 死」。

**另外**：`conformance/level-3/` 整个目录只有 1 个文件（`quote-to-cash/manifest.yaml`），
`level-3` 在 Go 代码中零引用——**一个纯声明、无任何执行的 level**。
（范围外，报告备案。）

**处置建议**：这些 manifest 是**文档**而非夹具——它们不声称golden 比对，
不满足「让人误以为有回归保护」的失效条件。**建议不动**，仅记录。
真要处置应先确认它们是否被其它工具（如 `cmd/sra-golden`）消费。已查：`go test` 中仅
`negativepatch_test.go` 用 `t.TempDir()` 造临时 manifest，不读这些真实文件。

---

## 5. 处置后的「塞垃圾」验证

**本轮处置为「不改代码」，故验证对象是缺陷本身的存在性。**

### 5.1 缺陷存在性（处置前）—— 塞垃圾**仍绿**，证明闸门无效

```console
$ printf '\nGARBAGE_CANARY_12345\n' >> conformance/level-2/procurement/expected/backend.ir.yaml
$ /tmp/scc-base conformance
  ✓ level2.endpoint_identity_key
  ✓ level2.lifecycle
  ✓ level2.unit_conversion
EXIT=0← 垃圾未被发现 ⇒ golden 从未被读取
$ git checkout conformance/level-2/procurement/expected/backend.ir.yaml
Updated 1 path from the index
```

### 5.2 接线后塞垃圾 —— **变红**，证明一旦接线夹具就有效

```console
$ printf '\nGARBAGE_CANARY_12345\n' >> conformance/level-2/procurement/expected/backend.ir.yaml
$ /tmp/scc-probe conformance
conformance failed: CONF-001 level2.procurement: golden mismatch for
  conformance/level-2/procurement/expected/capability.ir.yaml
EXIT=1                ← 变红 ✔
```

（注意：接线后**第一道红**来自 golden 过期（`capability.ir.yaml`），
`backend.ir.yaml` 里的垃圾尚未被读到——这正说明补齐 27 行后仍需**再塞一次垃圾**
确认 `backend.ir.yaml` 也真的被比对。已在实验回滚时一并还原。）

**⇒ 任务书要求「处置完成后必须再验一次：塞垃圾 → 必须变红」 unmet，
因为处置本身被停止条件阻断。§5.2 是「若批准接线，夹具确实会生效」的证据。**

---

## 6. 八条判据逐条自证

| # | 判据 | 自证 |
|---|------|------|
| 1 | **塞垃圾验证** | §5.1 复现「仍绿」证明缺陷存在；§5.2 证明接线后会红。**本任务核心方法，已双向执行** |
| 2 | **只让闸门变绿而没让产物正确是负价值** | 我**没有**为了让闸门变绿而补 golden。若补，会把「golden 过期」这一发现变成「静默接受过期期望」⇒ 停下报告正是遵守本条 |
| 3 | **target 形态拼写不进编译器** | 未涉及 target 字符串。核实 `procurement` 输入经 `LowerOnly` 成功（0 diagnostics），产物 target 形态正常 |
| 4 | **断言对了还不够，夹具必须让「偷懒实现」失败** | 关键发现：`procurement/` 目录**当前对任何实现都不构成失败**——包括偷懒实现，因为它根本没被执行。§5.1 即此判据的实测 |
| 5 | **涉及框架行为必须容器实跑** | 未涉及框架/Laravel/MySQL 行为。`examples/procurement/acceptance/GeneratedProcurementTest.php` 存在但**未执行**（无 CI workflow 引用 `.github/workflows/`），故未声称其结果 |
| 6 | **概率性缺陷不能用概率性断言** | 差异为确定性 diff（非采样/非时序）。`runDeterminism` 未涉及 |
| 7 | **断言可能因输入为空而恒真；太弱与恒红都要排除** | 排除了恒真：`procurement` 输入非空（4 实体、实测产出 1189 行 backend golden）。排除了恒红：唯一恒红原因是 golden 过期，已定位到具体 27 行 |
| 8 | **规则被记录了但无用例走过它** | **本任务就是这个形态。** `procurement/manifest.yaml` 记录 5 条 `status: pass` 的 test id（`kernel.field_types.decimal/money/quantity/address/procurement_golden`），`02-kernel.md:353` 记录追溯，RFC-0015 §6/§8 记录断言 ID——**但`status: pass` 从未被任何 gate 验证过**。它是被"记录"的事实，不是被"执行"的事实 |

---

## 7. 硬闸门

```console
$ go build -o /tmp/scc-base ./cmd/scc# 通过
$ /tmp/scc-base conformance                # 49 checks, EXIT=0
$ /tmp/scc-base conformance --extension presentation.x6   # 76 checks, EXIT=0
$ go test ./...                             # 0 失败
$ go vet ./internal/...# 无输出
```

| 闸门 | 基线 | 本次 | 结论 |
|------|------|------|------|
| conformance | 49/49 exit 0 | 49/49 exit 0 | ✅ 未新增失败 |
| x6 | 76/76 exit 0 | 76/76 exit 0 | ✅ |
| `go test ./...` | 0 失败 | 0 失败 | ✅ |
| `go vet ./internal/...` | 干净 | 干净 | ✅ |
| gofmt | — | **未触碰任何 `.go` 文件**（实验已完整回滚，`git status` 干净） | ✅ |

---

## 8. 发现（范围外，仅报告）

1. **`conformance/level-3/` 是纯声明目录**——只有 1 个 `manifest.yaml`，Go 代码零引用。
   一个声称存在却无任何执行的 level。
2. **5 个 `manifest.yaml` 从未被读取**（§4.2）。建议确认是否被 `cmd/sra-golden` 消费后再决定去留。
3. **RFC-0015 §6 声称 4 个 `negative.procurement_*` 用例，3 个目录不存在**。
   行为被 Bir 层测试等价覆盖，故非覆盖缺口，但 RFC 文本与仓库实际不符。
4. **RFC-0015 §8 声称 `internal/pass/field_expand_test.go`（新增）与
   `internal/render/pipeline/crud_backend_vm_test.go`（新增）——两个文件都不存在**。
   §8 的 7 行里，这 2 行的证据是虚构的（连同 Golden 行共 3 行失效，存活 4 行，
   比我在§2.1 表格中的计数更严苛——**该表应据本条修订**）。
5. `examples/procurement/acceptance/GeneratedProcurementTest.php` 存在但**无CI 引用**
   （仓库无 `.github/workflows/`）。RFC §8「端到端」行的可执行性未验证。
6. `docs/field-type-system.md:51` 声称 *「`scc conformance --level all` 全绿」*——
   这句话为真，但它**掩盖**了 `procurement/` 从未被比较的事实。

---

## 9. 未完成项

| 项 | 状态 | 阻塞原因 |
|----|------|---------|
| `procurement/` 接线 | **未完成** | **停止条件**：需重新生成 golden（补 27 行 `search_fields`）。待 owner 授权 |
| `spec/02-kernel.md:353` 修正 | **未完成** | 需先决定接线 or 退役，两种处置的 spec 文本不同。待 owner 决策 |
| 5 个死 `manifest.yaml` | **未处置** | 建议判定为文档而非夹具，需确认无外部消费者 |
| `level-3/` 纯声明目录 | **未处置** | 范围外，待owner 定优先级 |

**本次提交：无。** 所有实验改动（`runner.go` 接线、探针 test、垃圾 canary）均已还原，
`git status` 仅显示接手前既有的未提交文件（`AGENTS.md`、`docs/patterns/i18n.md`、
`AGENTS-01.md` 等），非本次产生。
