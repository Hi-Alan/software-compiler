# R10 — conformance 5 处 v1 断言切到 v2 断言

> 提交 `6d28077`（1 文件：`internal/conformance/runner.go`，+189 / −24）。
> 分支 `integrate/sc-mini`，基线 `4286088`（已含 B-1 的 `3640b40`）。
> 2026-10-11。

## 0. TL;DR

5 处全部切走，v1 依赖在这 5 处归零；断言点名一字未改，conformance 计数口径
不动（单跑 50 / x6 聚合 77）；6/6 反向证全部变红且报对检查名。

⚠️ **任务书给 `:297` 的 golden 映射是错的**，实测推翻后改用 `quote-to-cash`。
这是本批唯一的实质性纠错，详见 §2。

---

## 1. 逐处改法

新增三个内部构件（`runner.go:1059-1170`）：

| 构件 | 位置 | 职责 |
|---|---|---|
| `v2Artifacts` | `runner.go:1059` | 三产物清单：`backend.ir.v2.yaml` / `frontend.ir.v2.yaml` / `data.projection.yaml` |
| `v2GoldenDir` | `runner.go:1094` | 由 `opts.SuiteDir` 的父目录（仓库根，与 `Run` 找 `conformance.yaml` 同一锚点）解析 golden 绝对路径 |
| `runV2Sample` | `runner.go:1123` | 跑**两遍** v2 pipeline，先验确定性，再逐字节比 golden |
| `(*v2Sample).compare` | `runner.go:1161` | 字节级比对，失败信息同时点名产物与 golden 路径 |

5 处切法：

| 原行号 | 所属函数 | 断言点名（**未改**） | 用的 golden | 改后行号 |
|---|---|---|---|---|
| `:162` | `Run` | `positive.backend_projection` / `positive.frontend_projection` | `conformance-level1-quote-to-cash` | `:171-186` |
| `:297` | `runLevel2` | `level2.backend_projection` / `level2.frontend_projection` | **`quote-to-cash`**（非任务书所派） | `:318-328` |
| `:397` | `runProcurementGolden` | `level2.procurement` | `procurement` | `:429-435` |
| `:461` | `runUnitConversionGolden` | `level2.unit_conversion` | `conformance-level2-unit-conversion` | `:499-505` |
| `:522` | `runLifecycleGolden` | `level2.lifecycle` | `conformance-level2-lifecycle` | `:569-575` |

**绝对没碰的 3 处**（`presentation.x6`，等 γ 裁决）：`runner.go:712`
（`LowerOnly`）、`:725`（`ProjectionOnly`）、`:805`（`LowerOnly`）。
`compile.LowerOnly` / `ProjectionOnly` 的函数定义原样保留 —— 它们仍被这 3 处调用。

### 两个设计决定

**(a) `data.projection.yaml` 折进 backend 检查，不新增 recordPass。**
v2 每个样例写 3 个产物，v1 只比 2 个 IR。多出来的 DP 若不比对就是「绿而空的
闸门」；但新增一个 `recordPass` 会让 conformance 计数从 50 变 51，下游会误判为
回归。故折进 `*_backend_projection` —— 依据是 DP 的 `wire` 段（L4）本就与 backend
路由面交叉校验（`WIRE-001`）。已用反向证 R6 证明这一半有牙。

**(b) 每个样例跑两遍 v2 pipeline。**
字节 golden 只有在「同一输入每次序列化结果相同」时才是断言；非确定性 lowering
必须让断言失败，而不是被 golden 偶然捕获的那份固化下来。两次全量跑（6 个样例
输入 × 2）开销可接受，`scc conformance --level all` 实测无明显劣化。

---

## 2. 🔴 纠错：任务书给 `:297` 的映射是错的

任务书 §表格 派 `:297`（`runLevel2`）用 `conformance-level1-quote-to-cash`。
**实测该映射不成立。**

`runLevel2` 读的是 `conformance/level-2/quote-to-cash/input`，而 PROGRESS §23.2
已登记「`v2ir/quote-to-cash` 与 `conformance/level-1` 是不同文档」。本批把这条
从「已知风险」升级为「已实测确认」：

```
$ diff examples/quote-to-cash/business.ir.yaml conformance/level-2/quote-to-cash/input/business.ir.yaml
IDENTICAL          # 196 行，逐字节相同

$ wc -l conformance/level-1/quote-to-cash/input/business.ir.yaml
108                 # level-1 MVP，与上面那份不同
```

即：`conformance/level-2/quote-to-cash/input/business.ir.yaml` **就是**
`examples/quote-to-cash/business.ir.yaml`，而 `v2ir/quote-to-cash` 这个 golden
正是从 `examples/quote-to-cash` 建的（`internal/compile/v2_ir_test.go:41,45`）。

实测跑 v2 pipeline 后逐产物比对：

| 输入 | 候选 golden | backend | frontend | data.projection |
|---|---|---|---|---|
| `level-1/quote-to-cash` | `conformance-level1-quote-to-cash` | MATCH | MATCH | MATCH |
| `level-2/quote-to-cash` | `conformance-level1-quote-to-cash` | **DIFFER** | **DIFFER** | **DIFFER** |
| `level-2/quote-to-cash` | `quote-to-cash` | MATCH | MATCH | MATCH |

⇒ 按任务书原样实现会**立刻变红**。改用 `quote-to-cash`，理由与取证过程已写进
`runner.go:1063-1073` 的常量注释，避免下一个 agent 再踩。

同样的核对对其余 4 处也做了（都是 MATCH），故 `:162/:397/:461/:522` 沿用任务书
映射。`procurement` 与 `conformance-level2-procurement` 的关系同理：
`conformance/level-2/procurement/input/business.ir.yaml` 与
`examples/procurement/business.ir.yaml` 逐字节相同，`diff` 无差异。

---

## 3. 验收判据 4 条 · 证据

### 判据 1：`go build ./...` 绿 ✅

```
$ go build ./... ; echo "build exit=$?"
build exit=0
$ go vet ./internal/conformance/
（无输出，exit 0）
```

### 判据 2：`regress.sh test ./internal/conformance ./internal/compile` 双包 PASS ✅

```
$ ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/conformance ./internal/compile
  [test] running 2 package(s) with -count=1 ...
  PASS  ./internal/conformance
  PASS  ./internal/compile
```

### 判据 3：conformance 计数口径不变 ✅

⚠️ **口径必须写明是单跑还是聚合** —— 两个数字不同，混用会造出假回归。

| 口径 | 命令 | 改动前基线 | 改动后 | 结论 |
|---|---|---|---|---|
| **单跑**（无扩展） | `scc conformance --level all` | T0 **50** passed | T0 **50** passed | ✅ 不变 |
| **聚合**（+presentation.x6） | `scc conformance --level all --extension presentation.x6` | T0 **77** passed | T0 **77** passed | ✅ 不变 |

改动前基线是本 agent 在**动代码前**亲自跑 `4286088` 所建，非引用 PROGRESS 文字。
两个口径的 `checks:` 总数同为 50 / 77，T1/T2 均为 0 passed / 0 skipped。

⚠️ **「数字不变」在此处是正确信号，不是伪装**：本提交把 5 处断言的**实现**从 v1
换成 v2，但**断言点数量与名称一字未动**，故计数理应不动。若计数变了，反而说明
我不小心增删了 `recordPass`。

> 口径注记：`regress.sh conformance` 内部写死 `--level all`，故「单跑 50」这一档
> 是直接调 `scc` 二进制测的，不是走 regress.sh。

### 判据 4：🔴 反向证 6/6 变红 ✅

改坏 golden 的**一行**，跑 `scc conformance --level all`，看是否变红**且报对检查名**。

| # | 被改坏的 golden | 改法 | exit | 报出的检查名 |
|---|---|---|---|---|
| R1 | `conformance-level1-quote-to-cash/backend.ir.v2.yaml:610` | `rest_resource` → `rest_resource_TAMPERED` | 1 | `positive.backend_projection` ✅ |
| R2 | `quote-to-cash/frontend.ir.v2.yaml:5` | `kind: list` → `kind: list_TAMPERED` | 1 | `level2.frontend_projection` ✅ |
| R3 | `procurement/backend.ir.v2.yaml:53` | `address_postal_code` → `..._TAMPERED` | 1 | `level2.procurement` ✅ |
| R4 | `conformance-level2-unit-conversion/backend.ir.v2.yaml:46` | `unit_scale: 3` → `4` | 1 | `level2.unit_conversion` ✅ |
| R5 | `conformance-level2-lifecycle/backend.ir.v2.yaml:193` | `terminal_state_deny` → `..._TAMPERED` | 1 | `level2.lifecycle` ✅ |
| R6 | `conformance-level2-lifecycle/data.projection.yaml:47` | `wire:` → `wire_TAMPERED:` | 1 | `level2.lifecycle` ✅（DP 那一半，见 §1(a)） |

每次改的都是该样例**特有语义**的字段（address 卫星列 / unit_scale / 终态守卫），
不是随便一个缩进，因此「变红」证明的是断言真的在读这些语义。

**污染清理已验证**：R1–R6 全部还原后，逐文件 md5 对比备份 ⇒ **15/15 一致**；
`git status -- internal/compile/testdata/` **空**。还原后再跑 conformance ⇒ 回到
50 / 77。

### ⚠️ `-run` 正则假绿陷阱：本批复现并规避

任务书要求一律带 `-v` 核对实际 RUN 的测试数。本批**先复现了陷阱**再规避：

```
$ go test -count=1 -run 'TestV2ConformanceSampleGoldens/conformance-level2-lifecycle' ./internal/conformance
ok  github.com/Alan/SoftwareCompiler/internal/conformance  0.299s
```

无 `-v`，看不出跑了什么 ⇒ 这就是「一条没跑也报 ok」的假绿形态。

```
$ go test -count=1 -v -run 'TestConformanceRunnerV2Cutover' ./internal/conformance
testing: warning: no tests to run
PASS
ok  ... [no tests to run]
```

⇒ `-v` 让「零测试」显式暴露。

**本批的反向证因此不依赖 `go test -run`**，而是直接跑 `scc conformance` 真实入口：
它没有正则切分问题，且跑的正是被改的那 5 处调用点。`exit=1` + 检查名是硬证据。
代价是每轮全量跑，故用 `/tmp` 日志只看摘要行。

---

## 4. 口径与已知边界（如实登记）

1. **v1 golden 未删，且仍然活着 —— 不是死文件。**
   ⚠️ 本报告初稿曾据「runner.go 里已无引用」推断这 5 个样例的 10 个 v1 golden
   成了死文件，**该推断错误，已自我推翻**：`internal/compile` 侧的两个测试仍在读它们。
   用 Grep 工具（`output_mode: content`）复核，实际引用点为：

   | 引用方 | 读哪些 v1 golden |
   |---|---|
   | `internal/compile/compile_test.go:52-55` | `level-1/quote-to-cash/expected/` 的 normalized / capability / **backend** / **frontend** |
   | `internal/compile/compile_test.go:325` | `level-1/quote-to-cash/expected/diagnostics.json` |
   | `internal/compile/masterdetail_test.go:16,48-54` | `level-2/quote-to-cash/expected/` 的同 4 个（且 `UPDATE_GOLDEN=1` 时**回写**它们） |

   ⇒ 精确表述是：**conformance runner 不再读那 10 个文件，但 `internal/compile`
   的 v1 测试仍在读、且其中一个还能写回它们。** 所以本批删它们会**直接打断
   `regress.sh test ./internal/compile`**，不是「顺手清理」而是越界。

   **B-3 的连带项**（不在本批）：删 v1 时必须同时处置这两个测试文件，否则
   `./internal/compile` 会红。此处登记为具名待办。

   ⇒ 方法论登记：这是本项目「**没采到 ≠ 不存在**」的又一次同型 —— 我只查了
   `runner.go` 就下了「死文件」的结论，漏了跨包引用。否定性结论必须跨包复验。

2. **`source:` 追溯缺口延续**（§23.4 已登记，本批不重复计）。
   v1 backend golden 有 198 处 `source:`，v2 IR 为 0 处。5 处切走后，
   「逐元素可追溯性」在 v2 下仍无等价物。

3. **`presentation.x6` 的 3 处 + 10 个 `PRES-*` 负例仍未切**。
   按任务书等 γ 裁决（compose / emphasis / blocks 在 `tir2.PageCol`/`Page` 无载体
   字段）。本批**未触碰**，B-3 判据 3「每个被摘断言点在 PROGRESS 有具名缺口条目」
   对这 3 处仍然成立。

4. **未新建 golden 文件**。5 处全部复用既有 golden（4 个 `conformance-*` 来自
   `3640b40`，`quote-to-cash` / `procurement` 来自 `v2_ir_test.go` 的
   `examples/` 源）。本提交只改 1 个 `.go` 文件，无数据文件变更。

5. **口径提醒**：`regress.sh conformance` 写死 `--level all`；「单跑 50」是直接
   调 `scc` 二进制测的。后续 agent 复现本报告数字时须用同一口径。

---

## 5. 未完成项

**无。** 任务书的 5 处切走 + 4 条验收判据全部完成并留证。

唯二超出任务书范围的判断，已在上文标明并给出依据：
- §2 推翻任务书的 `:297` 映射（不改则立即变红）；
- §1(a) 把 `data.projection.yaml` 折进 backend 检查而非新增断言点（不改则计数会动）。
