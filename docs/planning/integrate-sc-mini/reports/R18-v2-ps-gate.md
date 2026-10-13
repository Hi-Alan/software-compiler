# R18 — v2 管线接上 Presentation Spec 校验诊断

**批次**：R18 主批 · **分支**：`integrate/sc-mini` · **范围**：`internal/compile/compile.go`、`cmd/scc/main.go`、2 个 PS 夹具

---

## 1. 一句话结论

v2 现在接住 PS 校验诊断并在有 error 时 fail-fast（`compile.go:303-310`），
**实测证明原注释「会改动 conformance 已记录的 exit code」的理由不成立**：
x6 单跑与聚合裸跑两条口径的**计数与 exit code 均逐字节未变**。

---

## 2. 🔴 那条 exit code 理由是否成立（���重要）

### 结论：**不成立**（实测）

`internal/compile/compile.go` 原注释声称：

> *"turning them fatal under v2 would change exit codes the conformance suite
> records as measured"*

**实测数据**（二进制均为 `regress.sh build` 产出的
`/tmp/scc-regress/integrate-sc-mini-501/scc`，⛔ 未用仓库根的 `./scc`）：

| 口径 | 基线（改动前） | 门控后 | exit code |
|---|---|---|---|
| `scc conformance --extension presentation.x6`（**不带 `--level`**） | `T0 compiler: 77 passed, 0 skipped` | `T0 compiler: 77 passed, 0 skipped` | 0 → 0 |
| `scc conformance`（聚合裸跑） | `T0 compiler: 50 passed, 0 skipped` | `T0 compiler: 50 passed, 0 skipped` | 0 → 0 |

补充核实（防止「未跑伪装成跑过」）：

- `diff` 前后 T0/T1/T2 三行 → **IDENTICAL**。
- 聚合跑的 `✓` 计数：before 50 / after 50。
- **skipped 数前后均为 0** ⇒ 没有用例被跳过。
- x6 的 **12 条 `✓ x6.negative*`** 前后逐行 `diff` **IDENTICAL**
  ⇒ 负例确实**被执行且通过**，不是被静默丢弃。

### 为什么不变（机制说明）

1. **那批负例根本不走 v2。**
   `internal/conformance/runner.go:950-965` 的 `runInvalidInputNoPublish`
   显式钉 `Pipeline: compile.PipelineV1`，因此这 12 条断言**从不经过 `runV2`**，
   v2 的门控对它们的 exit code 在物理上不可能有影响。
2. **两条口径统计的都是 v1 路径的结果**，计数口径与 v2 门控正交。
3. **v2 门控只影响本批修好的那 2 个夹具**（见 §4），
   它们都是**合法 PS**，补声明后仍在 v2 下正常编译 ⇒ 也不改变计数。

⚠️ **结论强度**：以上是**本次实测覆盖到的口径**下的结论
（x6 单跑 + 聚合裸跑，未跑 `--level 2`——本项目已登记 4 次 npm/tdesign 间歇故障）。
**不声称**「任何 conformance 配置下 exit code 都不变」：
若将来有负例改走 v2（例如 B batch 摘掉 `runner.go` 的 v1 钉子），
计数会变，这是**预期**的，因为那批负例届时才真正开始依赖 v2 门控。

---

## 3. 改动清单

### 3.1 `internal/compile/compile.go`（核心）

`runV2` 接住 PS 校验诊断，模式对齐 v1（`runPasses`）：

```go
spec, found, psDiags, perr := presentation.LoadFromDir(opts.InputDir)
if perr != nil { ... }                                    // 加载错误，仍单独处理
check.Diagnostics = append(check.Diagnostics, psDiags...)  // 校验诊断并入
if diagnostic.HasErrors(check.Diagnostics) {               // 有 error 则 fail-fast
    return &Result{Diagnostics: check.Diagnostics}, &diagnostic.Error{...}
}
```

⚠️ **命名冲突已规避**：本处用 `psDiags`；`:312` 的 `pdiags` 是
`projection.DeriveV2FromPS/DeriveV2` 的返回，**未被复用、未被覆盖**（diff 可证）。

⚠️ **`perr` 与 `diags` 分工保持分离**：
`perr` 仍是加载错误（文件不存在走 `found=false` + `perr==nil`，不算错）；
`psDiags` 才是校验诊断。二者未合并进同一个判断。

同时**重写原注释**：原「Two things this wiring deliberately does NOT do」中的
「不做 PS 门控」一条已被 owner 裁决推翻，注释若留着会与代码直接矛盾。
保留「不填充 DP 的 L1 `views:`」那条（该条依然成立）。

### 3.2 `cmd/scc/main.go`

`--pipeline` help 文本原写 `v1 (default, full compile + render)`，
与 `main.go:33` 的 `pipeline := compile.PipelineV2` **矛盾** ⇒ 已改为以 v2 为默认。

**其它默认值表述已逐条核对，无漂移**（故未改）：

| help 声明 | 代码 | 结论 |
|---|---|---|
| `--backend (default: laravel)` | `main.go:31` `backend := "laravel"` | ✅ 一致 |
| `--frontend (default: vue-tdesign)` | `main.go:32` `frontend := "vue-tdesign"` | ✅ 一致 |
| `--pipeline (v1 default…)` | `main.go:33` `PipelineV2` | ❌ **已修** |

---

## 4. 受影响夹具清单与 `mode` 取值依据

接上门控后**实测**报错 2 处（同一根因：form 视图缺 `mode`）。

> 全仓 `presentation.yaml` 共 **3** 个（`conformance/extensions/presentation.x6/input/`、
> `examples/crm/`、`internal/lower/testdata/ps-narrow-list-columns/input/`）。
> 后两个中 `examples/crm` 与 `x6` 夹具的 form 视图**本来就声明了 `mode: edit`**，
> 故只有 1 个文件需要改。

| # | 夹具 | 视图 | 取值 | 依据 |
|---|---|---|---|---|
| 1 | `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` | `order.form.default` | **`edit`** | 夹具**自身注释**（第 35-38 行）写明「The **edit** form grants `channel` … the entity read carries `channel` while the list read does not」。语义上只有 edit form 会 prefills 实体读（`prespec.PrefillsEntity`，`types.go:69-70`：`Kind=="form" && EffectiveMode()==ModeEdit`）。若取 `create` 则 `channel` 会从 `get_keys` 消失，**夹具失去区分力**。 |
| 2 | `internal/conformance/presentation_x6_ps_independence_test.go`（`stageNarrowingInput` 内联 PS） | `customer.form.default` | **`edit`** | 测试自身断言 `wantGet = "[id name created_at updated_at]"` 且注释写「the fixture's form view consumes only [name]」——**form 的 grants 必须进入 `get_keys`**，这只有 edit 成立；取 `create` 会让断言失败。 |

### 关键点：两处都是「声明既有行为」，不是新语义

`prespec.EffectiveMode()`（`types.go:57-62`）对**缺失**的 mode 已返回 `ModeEdit`。
两处夹具此前都在这个默认值下运行 ⇒ **显式写 `mode: edit` 与原行为完全等价**，
这也是为什么**没有一个 golden 发生变化**（§5）。

⇒ 未触发「补 `mode` 会改变 golden ⇒ 停下报告」的停止条件。

---

## 5. golden 归因

**`git diff --stat -- '**/testdata/**' '**/golden*' '**/expected/**'` 的结果：**

```
 .../lower/testdata/ps-narrow-list-columns/input/presentation.yaml | 8 ++++++++
```

- 唯一改动文件是 **PS 输入夹具**（声明），**不是任何 golden**。
- 逐行归因：**7 行注释 + 1 行 `mode: edit`**，无其它内容。
- `internal/lower/testdata/ps-narrow-list-columns/golden/` 下 3 个文件
  （`data.projection.yaml` / `backend.ir.v2.yaml` / `frontend.ir.v2.yaml`）**零改动**。
- **夹具区分力完好**（人工核对 `golden/data.projection.yaml`）：
  - `list_keys: [id code note created_at updated_at]` ← **不含 `channel`**
  - `get_keys:  [id channel code note created_at updated_at]` ← **含 `channel`**
  ⇒ GetKeys ≠ ListKeys 的切分，正是该夹具存在的理由，**未被削弱**。

---

## 6. 验证证据

### 6.1 判别力注入（必须做）—— 已做

把门控改成不 fail（`if false && diagnostic.HasErrors(...)`），
跑 `go test -count=1 ./...`：

```
--- FAIL: TestV2NarrowsToTheDeclaredKeys
    presentation_x6_ps_independence_test.go:180: v2 compile …: PRES-001 at …views[1].mode: form view requires mode (create|edit)
--- FAIL: TestPSNarrowListColumnsGolden
--- FAIL: TestPSNarrowListColumnsAreDerivedFromL2
--- FAIL: TestPSNarrowFixtureStaysDiscriminating
    ps_narrow_list_columns_golden_test.go:71/187/213: v2 compile of testdata/ps-narrow-list-columns: PRES-001 at …views[1].mode
```
（exit 1；17 包 ok）⇒ **4 个测试变红，且红在预期行（都是 PS 校验）**。
随后已还原，`grep INJECTION-DELETE` 确认标记不存在（exit 1）。

### 6.2 塞垃圾（端到端，CLI 默认管线）—— 已做

用 `/tmp/v2gate-probe` 三态验证 `scc compile`（默认即 v2）：

| 输入 | 期望 | 实测 |
|---|---|---|
| 合法 PS（补 `mode` 后） | exit 0 | **exit 0**，`endpoints: 2 (v2)` / `pages: 6 (v2)` |
| 塞垃圾：删掉 `mode: edit` | 闸门变红 | **exit 1**：`compile failed: PRES-001 at …views[1].mode: form view requires mode (create|edit)`，且**输出目录未被创建**（不发布） |
| 删掉整个 `presentation.yaml` | **仍不算错** | **exit 0**，`entities: 2 (v2 lowered)` |

⇒ 三条行为均按预期，其中「无 PS 不算错」这条**明确未被本批破坏**。

### 6.3 零回归硬证据

```
go build ./...                 → exit 0
go test -count=1 ./...         → exit 0
  ok 包数        : 19
  no test files  : 7
  FAIL           : 0
```
⚠️ **未执行数交代**：全仓 **26** 个包 = **19 ok + 7 no-test-files**，
**0 个 FAIL，0 个未执行**（`no test files` 是仓库里本就无测试文件的包，非跳过）。
`-count=1` 已带（关缓存，防假绿）。

### 6.4 conformance（口径写全）

见 §2 表格。⚛️ 两条口径**均未使用 `--level 2`**。

### 6.5 调用点复核（否定性结论，两种独立手段）

`presentation.LoadFromDir` 的**非测试**调用点恰好 2 处：

1. **Grep 工具**：`compile.go:303`（v2，本次改）+ `compile.go:605`（v1）
2. **`/usr/bin/grep -rn --include='*.go' "presentation\.LoadFromDir" . | grep -v _test.go`**：同样 2 处

⇒ 一致，确认无第三处 v2 路径漏接。

---

## 7. 踩坑记录（供后续批次参考）

在 conformance 内联 PS 里写注释时用了 **反引号** ``` `mode: edit` ```，
而该 PS 是 **Go 反引号原始字符串**（raw string literal）⇒ 反引号提前终止字符串，
报 `missing ',' in argument list`。已改用双引号修复。
⚠️ 该错误一度伪装成「门控引入了新失败」（`internal/diagnostic` 的
`TestEveryCodeLiteralIsRegistered` 等连带变红）——
按纪律「测试红先问是**被测物**的错还是**测试**的错」，定位为**测试侧编辑错误**。

---

## 8. 未完成项 / 未做的事（如实交代）

1. **未跑 `--level 2` conformance**：按 lead 指示回避（本项目已登记 4 次
   npm/tdesign 间歇故障）。故本报告的 conformance 结论仅覆盖
   `T0` 层（compiler），**不含 T1/T2**。
2. **未处理 `internal/conformance/runner.go` 里 `runV2 consumes no presentation.yaml
   at all` 的过期注释**（`runner.go:956-963`）：该注释说「runV2 完全不消费
   presentation.yaml」，接上门控后这句话**字面上已不准确**。
   ⛔ 但 `runner.go` 在本批**禁改文件域**内 ⇒ **留待 owner 裁决**，未擅自改动。
3. **`prespec.EffectiveMode()` 的缺省分支（`types.go:57-62`）现在已成死路径**：
   form 视图的 mode 经 `validateStructure` 后必非空。但该函数属
   `internal/prespec/types.go`，**在本批禁改文件域**内 ⇒ 未动。
   （它同时被 v1 的 DP 派生等路径使用，删除需另行评估。）
4. **未验证 T1/T2 层**是否含任何走 v2 的负例（与 §2 的口径限制同源）。

---

## 9. 停止条件核对

| 停止条件 | 是否触发 |
|---|---|
| conformance 的 exit code / 计数确实会变 | ❌ **未触发**（实测未变） |
| 某夹具补 `mode` 会改变 golden | ❌ **未触发**（零 golden 改动） |
| 需改 `runner.go` / `wire.go` / `pattern/crud.go` | ❌ **未触发**（均未改） |
| 同一命令连续失败 3 次 | ❌ **未触发** |

⛔ 未为了保住基线而弱化门控 —— 门控按 owner 裁决**原样生效**。