# R9-B1：为 3 个 conformance 样例补 v2 等价断言

> **提交**：`3640b40`（10 文件 / +5521 行，无他人内容）
> **交付范围**：方案 B 的「无卡点部分」—— 3 个样例的 v2 等价断言。
> **结论**：3 个断言点**全部覆盖**；另**如实登记 1 处无 v2 等价物的覆盖缺口**（未造断言）。

---

## 1. 为什么需要这个批次

`compile.LowerOnly` / `ProjectionOnly` 是 `internal/conformance/runner.go` 的活依赖（8 处调用），
支撑 **20 个 `recordPass` 断言点**、比对 **13 个 v1 golden**（R8 §19.1 实测）。
本批次负责的 3 个断言点此前在 v2 侧 **0 断言**。

关键事实（实测，非推断）：**已有的 v2 golden 全部来自 `examples/` 输入**
（`internal/compile/v2_ir_test.go` 的 `TestV2IRGolden` 锁 6 个 `examples/` 目录），
**从未覆盖 `conformance/` 下的任何样例**。

⚠️ **`quote-to-cash` 存在同名陷阱**：已存在的 `testdata/v2ir/quote-to-cash/` 来自
`examples/quote-to-cash`（196 行 L2，含 master-detail / ownership / rbac / lifecycle），
而本批的 `conformance/level-1/quote-to-cash` 是 **108 行 L1 MVP schema**（仅 crud）。
**两者是不同文档，互不覆盖。** 故本批 golden 一律加 `conformance-` 前缀。

---

## 2. 覆盖状态逐点裁决

| v1 断言点 | 位置 | 覆盖状态 | v2 承载物（实测） |
|---|---|---|---|
| `level2.unit_conversion` | `runner.go:441`（`runUnitConversionGolden`） | ✅ **已覆盖** | `tir2.Field.Numeric{ToBase,UnitScale}`、`StorageType`、`ConstValue`；`Endpoint.Validation.{Create,Update}` 的 `FieldConstraints.Numeric` |
| `level2.lifecycle` | `runner.go:495`（`runLifecycleGolden`） | ✅ **已覆盖** | `Backend.Transitions`（状态机本体）、`Endpoint.Guards`（终态 deny 强制侧）、`Frontend.Page.Lifecycle`（客户端侧） |
| `positive.backend_projection` | `runner.go:167` | ✅ **已覆盖**（除 §4 缺口） | `Backend.Entities` / `.Endpoints` / `.Relations` |
| `positive.frontend_projection` | `runner.go:171` | ✅ **已覆盖**（除 §4 缺口） | `Frontend.Pages` / `.Menus` / `.APIs` |

**无「无法覆盖」的点**——3 个样例在 v2 下均编译成功（实测 exit 0），且都有实质载体。
这与 lead 任务书里预判的卡点（「卡在 v2 不读 `presentation.yaml`」）**不符**：
实测这 3 个样例目录下**没有任何 `presentation.yaml`**（`find` 结果为空），
`runUnitConversionGolden` / `runLifecycleGolden` / level-1 q2c 也都不读它。
该卡点属于 `presentation.x6` 扩展，不属于本批 3 个断言点。

### 交付的断言（`internal/conformance/v2_conformance_golden_test.go`，4 个测试）

1. **`TestV2ConformanceSampleGoldens`** —— 3 样例 × 3 产物的**字节级 golden** + 两次运行确定性。
   v1 三个点原本就是纯字节比对，只降级为结构断言会静默削弱它们，故保留字节层。
2. **`TestV2ConformanceSamplesDeclarePending`** —— 4 项 pending 显式声明；
   并**反向断言 backend 不得凭空带上 PS overlay**（`ps:*` 是前端侧事实）。
3. **`TestV2UnitConversionSample`** —— 币种/单位表值必须到达 `NumericSpec`（5 个字段，
   3 种 scale + 2 种 to_base，使「读表」与「硬编码默认」可区分）；同一事实必须也到达
   **写契约**（只断言存储形状会让「端点丢掉 numeric 约束」的回归通过全部断言）；
   `decimal` 必须不受整数化影响；卫星列 `const_value` 逐字回显。
4. **`TestV2LifecycleSample`** —— 8 态枚举（**保序**）、3 终态、11 条边（逐条比对）、
   终态 deny 守卫（守卫**动作集** update/delete，缺一即红）、`(from, action)` 唯一性、
   同一 action 多源计数（reject=2 / cancel=3）、前端 lifecycle 镜像 + 宿主字段 readonly。
5. **`TestV2QuoteToCashLevel1Sample`** —— 7 实体 → `rest_resource` 端点 + **CRUD 动作集逐项**、
   page 分页、每实体 1 list + 2 form 页、菜单、API、**15 条关系边且强度全为 `lookup`**；
   并断言该样例**不得**凭空出现 lifecycle / `terminal_state_deny`。

---

## 3. 塞垃圾反向验证（6/6 全部变红）

> 纪律：**只有能变红的东西才算接活**。绿而空的闸门比不交付更坏。

| # | 塞入的垃圾 | 变红的断言 | 实际报错（截取） |
|---|---|---|---|
| **G1** | golden 里删掉 `escalate` 边（模拟 lowering 丢边后误刷新 golden） | `TestV2ConformanceSampleGoldens/conformance-level2-lifecycle` | `v2 IR golden drifted`（其余 2 样例仍 PASS ⇒ 定位精确） |
| **G2b** | 输入 `currencies[CNY].scale: 2 → 1` | `TestV2UnitConversionSample` | `price: numeric spec drifted… want unit_scale=2 to_base=100, got unit_scale=1 to_base=10` **且写契约同报** |
| **G3** | 输入删掉 `terminal: [...]` 声明 | `TestV2LifecycleSample` | `terminal: want [received rejected cancelled], got []` |
| **G4** | 输入删掉一条 `cancel` 边（cancel 从 3 源变 2 源） | `TestV2LifecycleSample` | `rules: want 11 edges, got 10` |
| **G5d** | 输入 `Customer.list_columns` 去掉 `level` | `TestV2ConformanceSampleGoldens/conformance-level1-quote-to-cash` | `golden drifted` |
| **G6** | 断言期望值 `dp:l4 → dp:l9`（管线从不发出） | `TestV2ConformanceSamplesDeclarePending` | 3 个样例全部 `must declare pending "dp:l9"; got [dp:l1 dp:l4 …]` |

### 验证过程中发现的两件有价值的事（如实记录）

**① 一次「假绿」差点交付。** 首次跑 G1 时用了
`-run 'TestV2(ConformanceSampleGoldens/conformance-level2-lifecycle|LifecycleSample)'`，
Go 会用 `/` 切分 `-run` 正则 ⇒ **一条测试都没跑**，`ok` 是空跑的绿灯。
补 `-v` 数 `=== RUN` 行数才发现。**后续每次验证都带 `-v` 并核对 RUN 行数**。

**② G1b 揭示了两层断言的分工，不是冗余。** G1 的垃圾 golden 下，
`TestV2LifecycleSample` **仍 PASS**——因为它读的是**实时编译产物**，不是 golden。
这正是设计意图：结构断言防「改了 lowering 再刷新 golden」这条无声路径（G2b/G3/G4 走这条），
字节 golden 防一切漂移（G1/G5d 走那条）。**两层缺一，闸门都有可钻的空子。**

### 垃圾清理核验

3 个输入文件恢复后 md5 与原始值逐一相符
（`910991478fb5a185378ab716b63116de` / `cf6f6f7a293b19f110c58f748f4d5c56` / `8b9d921271c182e4a664acb34c2a8618`），
`git status --short conformance/` 为空 ⇒ **未污染任何 conformance 输入**。

---

## 4. ⛔ 已登记的覆盖缺口（如实登记，未造断言）

**v1 golden 的逐元素 `source:` 追溯在 v2 中无等价物。**

| 产物 | v1 `source:` 处数 | v2 `.v2.yaml` 处数 |
|---|---|---|
| backend | **191** | **0** |
| frontend | **119** | **0** |

- 两种独立手段复验：① 锚定 shell `grep -cE '^[[:space:]]+source:'`；
  ② Grep 工具（`pattern: source:`，frontend 返回 `No matches found`）。
- ⚠️ **第一次用未锚定的 `grep -cE 'source:'` 时 v2 backend 报 7 处命中——那是 `resource:` 的
  子串误报**。锚定后归零。**这正是「否定性结论必须两种独立手段复验」的必要性所在。**
- 语义：`source: {element: Entity.Customer.Field.name}` 是 v1 的元素级 provenance。
  v2 IR 有意保持 spelling-free，**不带元素级来源标注**。
- 结论：`positive.{backend,frontend}_projection` 两点的**追溯半边在 v2 中无等价物**。
  **没有**用更弱的替代物（如「存在 endpoints 即可」）去假装覆盖它。
  若将来 DP L1 落地带 provenance，B 批可据此重新评估。

**次要形态差异（非缺口，登记备查）**：v2 `capability.ir.yaml` 比 v1 golden 多出
`input_contract` 段（v2 管线独有，实测三样例均如此）；`business.ir.normalized.yaml`
与 `diagnostics.json` 实测与 v1 golden **逐字节相同**（三样例全部 IDENTICAL），
即共享前半段（Normalize/Check）行为未漂移。

---

## 5. 回归摘要（口径已注明）

| 项 | 口径 | 结果 |
|---|---|---|
| `go build ./...` | 全量（删除/改动清单的判据） | ✅ 绿 |
| `regress.sh test ./internal/conformance ./internal/compile` | 双包 | ✅ 双包 PASS |
| `regress.sh conformance`（`--level all`，**单跑**，不含 extensions） | **单跑** | ✅ PASS，**T0 50 passed / 0 skipped** |
| `regress.sh conformance presentation.x6`（**聚合**） | **聚合** | ✅ PASS，**T0 77 passed / 0 skipped** |

⚠️ **口径差**：50 与 77 均与 R8 §19.3 基线**完全一致**（50 单跑 / 77 聚合）。
本提交**纯增量**（只新增 `go test` 与 testdata，不改任何被 v1 管线读取的文件），
故 conformance 数字不变是预期结果，**不是「没跑」的伪装**。

⚠️ 按纪律**未使用** `--level 2`（会触发前端 typecheck，本项目已登记 4 次 npm/tdesign 间歇故障）。

---

## 6. 文件域合规

| 约束 | 遵守情况 |
|---|---|
| ⛔ 未碰 `internal/compile/compile.go` v1 路径 | ✅ 未碰 |
| ⛔ 未碰 `internal/pass/`、`templates/`、`internal/lower/` | ✅ 未碰 |
| ⛔ 只写 `internal/conformance/` + 3 样例目录 + `testdata/v2ir/` | ✅ 实际写入 `internal/conformance/`（1 文件）与 `testdata/v2ir/`（9 golden） |
| ⛔ 未 `git add -A` | ✅ 显式 4 路径 `git add` + `git diff --cached --name-only` 核对 |
| ⛔ 未 `git commit --amend`，用 `-m ... -- <路径>` | ✅ 并行 agent 的 `R9-b2-*.md` / `R9-zero-*.md` 未被带走 |

---

## 7. 未完成项 / 建议后续

1. **`source:` 追溯缺口未闭环**（§4）——需等 DP L1 落地，不在本批可解范围。
2. **未测「删 v1 后本断言仍绿」**——B-3 摘除 `runner.go` 8 处后，本测试不依赖任何 v1 符号
   （只调 `compile.Run{Pipeline: v2}` + 读 `.v2.yaml`），但**该性质未实测**，
   建议 B-3 执行删除后重跑本文件的 4 个测试作为验收。
3. **本批只覆盖 3 个样例**；`runLevel2` 另有 `level-2/quote-to-cash`、`level-2/procurement`、
   `level-2/crud-search`、`level-2/negative/*` 等断言点，以及 `level-1/negative| warnings`、
   6 个 `.x6` 扩展的 v2 等价物**均未覆盖**，留给后续批次。
4. `regress.sh regen v2ir` 只认 `S3A3_REGEN_V2IR` + 6 个 `examples/`；本批用独立的
   `R9B1_REGEN_V2CONF=1`，**若后续批次希望统一，应合并两个 regen 入口**（本次未做，避免越界改
   `internal/compile/v2_ir_test.go`）。