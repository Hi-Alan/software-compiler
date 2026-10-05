# 补 golden 后接线：procurement/ 失效夹具报告

> 处置人：general-purpose-18　分支：`integrate/sc-mini`
> 工作树：`WT`（`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`）
> 前置报告：`dead-fixture-remediation.md`（general-purpose-16，其 §1.3 停止点由 owner 裁决解除）
> 提交：**`84660b7`**（golden + 接线）· **`24c0c52`**（文档标注）
> 基线：conformance 49/49 · x6 76/76 · `go test ./...` 0 失败 · `go vet` 干净

---

## 0. 结论摘要

| 项 | 结果 |
|----|------|
| 补 golden | **+27 行 / −0 行 / 改 0 行**，3 文件各 `9 0`（`git diff --numstat`） |
| 补齐后 golden vs 实际产物 | **4 个 YAML 全部字节级一致**，`diagnostics.json` 一致（`[]`） |
| 接线 | `runProcurementGolden` 照`runUnitConversionGolden` 形状接入 `runLevel2` |
| 检查数 | conformance **49 → 50**；x6 **76 → 77**（两处均已更新） |
| 按名钉住 | **只钉新 case 不够**（实测漏网）⇒ 钉全部4 条 golden 检查 |
| 逐文件塞垃圾 | **5/5 全部变红**，且 3 个主文件用**语义级**canary（`golden mismatch`） |
| `address` 覆盖恢复 | **已证明**：专项canary 命中 backend 的 address 列与 frontend 的 address 卫星 |
| 硬闸门 | 全绿：50/50 · 77/77 · 0 失败 · vet 干净 · gofmt 干净 |

⚠️ **本次未新增任何诊断码，未放宽任何既有断言。** 唯一的测试改动是把两个
计数常量更新到新事实，并**新增**按名钉住（比原先更严）。

---

## 1. 补 golden 的 diff 证明

### 1.1 核验方法（不是"重新生成"）

关键区分：
- **重新生成 golden** = 把实际产物整份写进去 → 掩盖未来差异，**禁止**
- **补 golden** = 只加那 27 行，**其余逐字节保持** → 本次做法

方法：临时探针（`internal/conformance/zz_probe18_test.go`，**已删除**）调用与 runner
**完全相同的三个入口** `compile.Normalize` / `compile.Check` / `compile.LowerOnly`，
产物导出到 `/tmp/proc18`，与 `expected/` 逐文件 diff。**先测量差异，再决定写什么**——
不是先接线再看报什么错。

### 1.2 补之前的差异（实测）

| 文件 | `<`（golden 独有） | `>`（实际独有） |
|------|------|------|
| `business.ir.normalized.yaml` | 0 | 0（**字节级一致**） |
| `capability.ir.yaml` | **0** | **9** |
| `backend.ir.yaml` | **0** | **9** |
| `frontend.ir.yaml` | **0** | **9** |
| `diagnostics.json` | — | 一致（`[]`，实际 0 条 diagnostics） |

**纯新增，0 删除 0 修改。** 唯一缺失键是 `search_fields`。

### 1.3 写入后的 diff 证明（`git diff --numstat`，对 HEAD）

```
9	0	conformance/level-2/procurement/expected/backend.ir.yaml
9	0	conformance/level-2/procurement/expected/capability.ir.yaml
9	0	conformance/level-2/procurement/expected/frontend.ir.yaml
```

```
deletions(-)=0
additions(+)=27
```

**`9 0` × 3 = 27 新增 / 0 删除 / 0 修改。** 写入方式为 9 次 `Edit`（每次带**唯一锚点**
的 `old_string`，如 `element: Entity.Supplier.Field.name`），**非整份覆盖**——
若为整份覆盖，numstat 不会是 `9 0`。

### 1.4 语义核验：编译器是对的，golden 是旧的

`search_fields` 由 `internal/pattern/crud.go:96` 的 `crudSearchFields(entity HostEntity)` 产出，
规则是「取 `list_columns` 里的 `string`/`enum` 字段」（`crud.go:96` 起的 `collect` 闭包）。

| 实体 | `list_columns` | 补入的 `search_fields` | 符合规则 |
|------|---------------|---------------------|---------|
| Supplier | name, contact, credit_limit | `[name, contact]` | ✅ `credit_limit` 是 money，被排除 |
| Product | name, sku, list_price, stock_level | `[name, sku]` | ✅ 两个 money/quantity 被排除 |
| PurchaseOrder | order_number, supplier, order_total, state | `[order_number, state]` | ✅ `state` 是 enum 被纳入 |

且`search_fields` 已被**现役 golden 独立固定**（`grep -c search_fields`，逐目录实测）：

| 现役 golden | 出现次数 |
|------------|---------|
| `conformance/level-1/quote-to-cash/expected/`（capability/backend/frontend 各） | **7** |
| `conformance/level-2/quote-to-cash/expected/`（三个文件各） | **6** |
| `conformance/level-2/lifecycle/expected/`（三个文件各） | **1** |
| `conformance/level-2/crud-search/expected/capability.ir.yaml` | 1 |

⇒ `search_fields` 的**键名、位置与取值的形状**已被 4 套独立 golden 固定
⇒ 这是「过期期望追赶现状」，不是「用错误的期望换绿」。

### 1.5 补齐后的等价性

```
business.ir.normalized.yaml      IDENTICAL
capability.ir.yaml               IDENTICAL
backend.ir.yaml                  IDENTICAL
frontend.ir.yaml                 IDENTICAL
diagnostics.json                 []
```

---

## 2. 接线与检查数

### 2.1 形状

`runProcurementGolden`（`internal/conformance/runner.go:262`）**照 `runUnitConversionGolden`
的形状写**，未自创结构：Normalize → 比`business.ir.normalized.yaml` → Check →
断言 0 diagnostics → 比 `capability` → LowerOnly → 比 `backend` / `frontend` →
比 `diagnostics` → 单次 `recordPass`。
调用点紧跟 `runUnitConversionGolden` 之后（`runner.go:231`）。

>为何能断言 backend/frontend：这 4 个实体的 pattern 全部注册在 Laravel overlay
> registry，Lower/Render 成功，两个 golden 编码真实行为而非已知缺口
>（对比 `runEndpointIdentityKeyGolden` 只断言 CapIR 的原因）。

### 2.2 检查数（**两处**，非一处）

| 位置 | 49/76 → | 理由 |
|------|--------|------|
| `runner_test.go` `TestLevel2CumulativeSuite` | 49 → **50** | 新增 1 条 core check |
| `runner_test.go` `TestPresentationExtensionSuite` | 76 → **77** | 同一套 core check 也在 x6 套件里，+1 传导 |

⚠️ 只改第一处会让 `TestPresentationExtensionSuite` 失败（实测 76≠77）。
注释同步改为 `50 core + 27 extension`。

实测：conformance `EXIT=0 checks=50`；x6 `EXIT=0 checks=77`。

---

## 3. 按名钉住的证据（含一个实测的漏网）

### 3.1 变异1：改检查名（数量不变）

把 `recordPass("level2.procurement")` 改为 `..._RENAMED`（数量仍 50）：

```
--- FAIL: TestLevel2CumulativeSuite
    runner_test.go:54: field type system case "level2.procurement" did not run
```
✅ 捕获。

### 3.2 变异 2：数量不变，但**顶掉另一条golden**（← 这里漏网了）

把 `runLifecycleGolden` 调用替换成第二次 `runProcurementGolden`：
**数量仍是 50，且 `report.Checks` 仍含 `"level2.procurement"`** ⇒ **只钉新 case 时测试通过**。

```
ok  github.com/Alan/SoftwareCompiler/internal/conformance
```

**这正是任务书警告的「换几条凑够数字也能过」，实测确实能过。**
原因：`slices.Contains` 只检查「存在」，重复登记 `procurement` 满足存在性，
而 `level2.lifecycle` 消失无人察觉。

### 3.3 修正：钉全部 4 条 golden 检查

改为 `procurement` / `lifecycle` / `unit_conversion` / `endpoint_identity_key` 四名齐钉，
注释写明「实测只钉新名不足」的理由。重跑变异 2：

```
--- FAIL: TestLevel2CumulativeSuite
    runner_test.go:62: level-2 golden case "level2.lifecycle" did not run
```
✅捕获。**没有放宽任何断言——是加严。**

---

## 4. 逐文件塞垃圾验证（一次只塞一个）

⚠️ `compareYAMLFile` **首个不匹配即返回** ⇒ 混着塞无法证明每个文件都被读到。

⚠️ **方法学修正**：最初用「追加一行垃圾文本」，结果是 **YAML 解析错误**
（`could not find expected ':'`）——那只证明文件**被读取**，不证明**值被比较**。
故对 3 个主文件改用**语义级 canary：合法 YAML + 错误值** ⇒ 必须在 `DeepEqual` 上失败。

| # | 文件 | canary | 结果 |
|---|------|--------|------|
| 1 | `capability.ir.yaml` | `- name` → `- GARBAGE_CANARY_18` | ✅ `golden mismatch for .../capability.ir.yaml` |
| 2 | `backend.ir.yaml` | `- name` → `- GARBAGE_CANARY_18` | ✅ `golden mismatch for .../backend.ir.yaml` |
| 3 | `frontend.ir.yaml` | `- name` → `- GARBAGE_CANARY_18` | ✅ `golden mismatch for .../frontend.ir.yaml` |
| 4 | `business.ir.normalized.yaml` | 追加文本行 | ✅ 解析错误（该文件仅被读取，非语义比较目标） |
| 5 | `diagnostics.json` | 追加文本行 | ✅ `invalid character 'G' after top-level value` |

**5/5 全部变红，无一亮绿。**

### 4.1 填补上一份报告的自认未完成项

general-purpose-16 报告 §5.2 明确写道：

> 首次变红是 `capability.ir.yaml` 先中招，`backend.ir.yaml` 里的垃圾尚未读到
> ——这正说明补齐 27 行后仍需**再塞一次垃圾**确认 `backend.ir.yaml` 也真的被比对。

**本次已完成**：`backend.ir.yaml`（#2）与 `frontend.ir.yaml`（#3）各自独立变红。

⚠️期间我自己犯过一次无效验证并纠正：第一次测 `diagnostics.json` 时，备份循环
复用了同一个文件名 `/tmp/x18.bak`，导致 `business` 被错误内容覆盖，
那次「变红」实际来自 `business` 而非 `diagnostics.json`。已用独立备份重测（#5），
并对每处 canary 都用 `assert` 校验锚点唯一性——该`assert` 两次真的拦下了错误
（backend 中 `address_postal_code` 出现 2 次、frontend 中 0 次，**避免了改错位置**）。

---

## 5. `address` 覆盖恢复的证明

### 5.1 覆盖现状复核

```
$ grep -rln "address_line1" conformance/ --include="*.yaml"
conformance/level-2/procurement/expected/frontend.ir.yaml
conformance/level-2/procurement/expected/backend.ir.yaml
```

**仅 2 个文件命中，全在 `procurement/`。** 其它四种类型的现役覆盖：
`money`（unit-conversion 3 · lifecycle 1 · 3 negative）·
`quantity`（unit-conversion 2 · 3 negative）· `decimal`（unit-conversion 1）
⇒ **`address` 确实无任何其它现役覆盖**，退役 = 永久失去唯一保护。

### 5.2 接线后 address 专项 canary（命中address 相关内容）

| canary 位置 | 语义 | 结果 |
|------------|------|------|
| `backend.ir.yaml:406` `columns`块的 `address_postal_code` | address 展开出的**数据库列** | ✅ `golden mismatch for .../backend.ir.yaml` |
| `frontend.ir.yaml:89` `satelites` 块的 `address_postal_code` | address 展开出的**前端卫星字段** | ✅ `golden mismatch for .../frontend.ir.yaml` |

⇒ **六卫星展开（`address_{line1,line2,city,region,country,postal_code}`）现在被真实强制执行**，
不再只是躺在磁盘上的字节。这是「覆盖恢复」而非「覆盖存在」。

---

## 6. `02-kernel.md:353` 的最终措辞

**表格行**（由「已知未接线」改为正常引用）：

```
| 字段类型扩展 | inventory §1 | [RFC-0015](...) accepted | business.ir.schema.yaml |
  `conformance/level-2/procurement`（`level2.procurement` 检查）——
  `address` 六卫星展开的唯一覆盖 |
```

**并在其下新增可追溯性注记**（关键：接线后原措辞已不准确，但**不能只是删掉警告**，
否则后人会再次误判）：

> **「字段类型扩展」行的接线史（勿再误判）**：该行曾长期指向一个**从未被比较**的目录
> …… 已在 `84660b7` 接线为 `level2.procurement` 检查（补齐 golden 缺失的 27 行
> `search_fields`，0 删除 0 修改）。记录此节的原因：本文档此行曾经是**假声明**，
> 而它现在是否成立**只能由 runner 代码证明**，不能由本表断言。
> 若日后有人删除该检查或改动 golden，`address` 的六卫星展开会立即失去唯一的回归保护。

---

## 7. RFC-0015 §8 失效行的标注

**保留失效行、划删除线 + 标❌ 失效**（不删——删了会让人以为从未规划过）。
新增「状态」列。逐行实测：`grep -rl "func <TestName>" internal/` + 文件存在性。

| 阶段 | 声称证据 | 实测 | 标注 |
|------|---------|------|------|
| Bir 正例 | `TestFieldTypeSystemPositive` | ✅ `internal/bir/field_types_test.go` | ✅ 存活 |
| Bir 负例 ×3 | `VersionGate`/`InvalidParams`/`ComputedRejected` | ✅ 同文件 | ✅ 存活 |
| Bir 负例 | `TestCompositeSatelliteNameCollision` | ✅ 同文件 | ✅ 存活 |
| **Lower 展开** | `internal/pass/field_expand_test.go`（新增） | ❌ **文件不存在**（`field_expand.go` 存在但无同名测试） | ❌ **失效**（行为现由 `level2.procurement` golden 覆盖） |
| **渲染** | `internal/render/pipeline/crud_backend_vm_test.go`（新增） | ❌ **文件不存在**（`crud_backend_vm.go` 存在；全仓库无测试引用 `crudBackendVM`） | ❌ **失效**，且**该行为目前无自动化覆盖** |
| Golden | `conformance/level-2/procurement/expected/` | ✅ 现已接线（`84660b7`） | ✅ 存活 + 接线史注记 |
| 端到端 | `GeneratedProcurementTest.php` | ⚠️ 文件存在，**无 CI 引用**（仓库无 `.github/workflows/`） | ⚠️ 可执行性未验证 |

**§8 实为存活 5 行 / 失效 2 行。**

### 7.1 `docs/field-type-system.md:51` 的「conformance 全绿」

原句在**同一条 bullet 里**既承诺「新增 procurement golden」又声称「全绿」——
而当时那个 golden 一次都没被执行。**这句为真，但掩盖了未比较的事实。**
已在该条下加注记（不删原句），并记录可复用的教训：

> **教训**：验收里写「全绿」时，若同时声称新增了 golden，必须另行确认那个 golden 被读到；
> 「全绿」只能证明**被执行过的检查**是绿的，不能证明**没被执行的检查**背后是绿的。

---

## 8. 登记（本次**不处理**，按owner 裁决仅登记）

### 8.1 5 个从未被读取的 `manifest.yaml` —— **判定为「文档」**

核实方法：`grep -rn "manifest.yaml" --include='*.go' .`（全仓库，排除 `_test.go`）
**只有 2 处命中**，均在 `runner.go:526/538`，且两处的 `root` 都是
`runPresentationX6` 的 `extensions/presentation.x6` ⇒ **x6 的 manifest 是唯一被读的**。

| manifest | 被 runner 引用 | 分类 |
|----------|---------------|------|
| `conformance/extensions/presentation.x6/manifest.yaml` | ✅ `runner.go:526`/`:538` | 夹具（活） |
| `conformance/level-2/quote-to-cash/manifest.yaml` | ❌ | **文档** |
| `conformance/level-2/lifecycle/manifest.yaml` | ❌ | **文档** |
| `conformance/level-2/procurement/manifest.yaml` | ❌ | **文档** |
| `conformance/level-2/negative/procurement-version-mismatch/manifest.yaml` | ❌ | **文档** |
| `conformance/level-3/quote-to-cash/manifest.yaml` | ❌ | **文档** |

**明确判定为「文档」而非留作未决**，依据：
1. 它们**不声称 golden 比对**（只列 `test id` / `type` / `status`）⇒ 不满足
   「让人误以为有回归保护」的失效条件；
2. 其**golden 是活的**（quote-to-cash、lifecycle）或**已在本报告 §1 接线**（procurement）
   ⇒ 与 §1 的`procurement/` 是**两种不同的病**（那三个是「golden 活、manifest 死」）；
3. 已确认**无非 Go 消费者**（无 `.sh`/`.yml`/Makefile 引用这些路径）；
   `negativepatch_test.go:216/245` 只用 `t.TempDir()` 造临时 manifest，不读真实文件。

⚠️ **`procurement/manifest.yaml` 需注意**：它记录 5 条 `status: pass` 的 test id
（`kernel.field_types.{decimal,money,quantity,address,procurement_golden}`）。
接线后这些 id **依然无人读取**⇒「status: pass」仍是**被记录**的事实而非**被执行**的事实。
（RFC-0015 §8 的 Golden 行已注明接线史，此处不重复改manifest。）

### 8.2 `conformance/level-3/` —— **纯声明目录**

- 全目录**仅 1 个文件**：`conformance/level-3/quote-to-cash/manifest.yaml`
- `grep -rn "level-3" --include='*.go' .` ⇒ **零命中**
- `Run()` 的 level 参数只接受 1 或 2（`runner.go:47`）⇒ level-3 **在代码里不可达**

一个声称存在却无任何执行的 level。**本次不处理，仅登记。**

---

## 9. 硬闸门

```console
$ go build -o /tmp/scc-wf ./cmd/scc                # 通过
$ /tmp/scc-wf conformance                           # EXIT=0  checks=50
$ /tmp/scc-wf conformance --extension presentation.x6   # EXIT=0  checks=77
$ go test ./...                # 0 失败（FAIL 计数 = 0）
$ go vet ./internal/...                            # 无输出
$ gofmt -l internal/conformance/runner.go internal/conformance/runner_test.go  # 无输出
```

| 闸门 | 基线 | 本次 | 结论 |
|------|------|------|------|
| conformance | 49/49 exit 0 | **50/50 exit 0** | ✅ +1（接线） |
| x6 | 76/76 exit 0 | **77/77 exit 0** | ✅ +1（传导） |
| `go test ./...` | 0 失败 | 0 失败 | ✅ 未新增失败 |
| `go vet ./internal/...` | 干净 | 干净 | ✅ |
| gofmt | runner.go HEAD 干净 | 干净 | ✅ 未触碰 `projection.go` 等不干净文件 |
| 新增诊断码 | — | **0** | ✅ |
| 放宽既有断言 | — | **0** | ✅ 测试改动为「加严」 |

⚠️ **未触碰** `internal/pass/` · `internal/render/` · `internal/pattern/`
⇒ 未触发「需改 pass/render」「需改 pattern」两条停止条件。

---

## 10. 发现（范围外，仅报告）

1. **「只钉新 case」实测不足**（见 §3.2）。若 S1-P3 的按名钉住判据被后续 agent
   照抄为「只钉新增那一条」，会出现与本次相同的漏网。已在代码注释中留证据。
2. **`runEndpointIdentityKeyGolden` 之后不存在类似的「重复登记」防护**——
   当前 4 条 golden 检查**全靠本报告加的 4 名齐钉**保护。若有人再加一条 golden
   检查，**必须同步加进那个列表**，否则计数会漂。
3. **`diagnostics.json` 的比较是弱比较**：`compareDiagnosticsFile` 只在
   `expected[i].Message != ""` / `Location != ""` 时才比对应字段，且不比 `Message`
   以外的任何附加信息。当前 `[]` 无内容故无碍，但 `[]` 之外的 golden 若省略字段，
   断言强度会显著下降。
4. **`procurement/manifest.yaml` 的 5 个 `status: pass` 仍无执行者**（§8.1）。
   本次未改（属「文档」判定），但它与 RFC-0015 §8 的 Golden 行是同一类问题的残留。
5. **`examples/procurement/acceptance/GeneratedProcurementTest.php` 无 CI 引用**
   （仓库无 `.github/workflows/`），RFC §8「端到端」行可执行性仍未验证。

---

## 11. 未完成项

| 项 | 状态 | 说明 |
|----|------|------|
| 补 golden | ✅ 完成 | +27 / −0 / 改 0，numstat `9 0`×3 |
| 接线 `runLevel2` | ✅ 完成 | `level2.procurement` |
| 检查数两处更新 | ✅ 完成 | 49→50、76→77 |
| 按名钉住 | ✅ 完成 | 4 名齐钉，两个变异均被捕获 |
| `02-kernel.md:353` | ✅ 完成 | 正常引用 + 接线史注记 |
| RFC-0015 §8 标注 | ✅ 完成 | 2 行标失效，存活 5 / 失效 2 |
| `field-type-system.md:51` | ✅ 完成 | 加注记 + 教训 |
| 逐文件塞垃圾 | ✅ 完成 | 5/5 变红（3 个语义级） |
| `address` 覆盖恢复 | ✅ 完成 | 专项 canary 命中 backend + frontend |
| 5 个死 `manifest.yaml` | **按 owner 裁决不处理** | 已判定为**文档**并登记（§8.1），非未决 |
| `conformance/level-3/` | **按 owner 裁决不处理** | 已登记为纯声明目录（§8.2） |

**提交**：
- `84660b7` `fix(conformance): wire level-2/procurement golden, the only address coverage`
  —— 5 文件（3 golden + `runner.go` + `runner_test.go`）
- `24c0c52` `docs(spec): mark procurement coverage live, annotate the two dead RFC-0015 rows`
  —— 3 文件（`spec/02-kernel.md` · `docs/rfcs/RFC-0015-field-type-system.md` · `docs/field-type-system.md`）
- `e61f61d` 本报告

⚠️ 两次提交均**逐个列出 pathspec**，未用目录或 `-A`，未 `--amend`。
其他 agent 的在途改动（`AGENTS.md` · `docs/patterns/i18n.md` · `AGENTS-01.md` ·
`spec/03-rfc/` · `packages/sra-laravel/**`）**均未卷入**——`git status` 可见它们仍为未暂存。
