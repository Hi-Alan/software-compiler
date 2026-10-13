# R31-TG — negative_patch 的 absent_codes（闸门补一条缺失的断言能力）

- 批次：T-G
- 分支：`integrate/sc-mini`
- 结论：**已落地**，两个目标 case 的 co-fire 现被保护；三个必做实验 (a)(b)(c) 全部符合预期。
- ⚠️ **一处与任务前提的实质分歧**（见 §1）：`analytics.x6` 的负例**不走** `runNegativePatchCase`，而是走独立的 `RunAnalyticsNegativeCases`。本批因此把断言的**唯一实现**（helper）同时接到两个 runner 上，否则目标 case 仍然不被保护。

---

## 0. 环境与隔离说明（重要）

本批与 T-H（`t-h-param-layout`）**共用同一个 worktree**（`integrate/sc-mini`）。执行期间 T-H 正在编辑 `internal/analytics/compile.go`、`internal/analytics/sqlgen.go`（其域内）。中途 `go build ./cmd/scc` 一度因 T-H 的在途半成品失败：

```
internal/analytics/compile.go:306:22: undefined: dateFieldKind
internal/analytics/compile.go:483:2: declared and not used: reqEnt
```

我**未触碰** `internal/analytics/**`。为保证可复现与不被 T-H 在途编辑污染，验证在一个隔离副本上进行：

```
git archive HEAD | tar -x -C /tmp/scc-tg-src        # 干净 HEAD + 仅叠加本批改动的 4 个文件
```

隔离副本与共享树在本批涉及的 4 个文件上字节一致（manifest 哈希见 §3）。最终验收在**两处都跑过**：
- 隔离副本 = `/tmp/scc-tg-src`，二进制 `/tmp/scc-tg/scc`
- 共享树 = worktree 根，二进制 `/tmp/scc-tg/scc-shared`（含 T-H 并行改动）

结论一致。

---

## 1. 关键发现：analytics.x6 有独立 runner（与前提分歧）

任务前提：「把 `absent_codes` 接到 `negative_patch` 的 `runNegativePatchCase`（`:925-965`）」。

事实：`internal/conformance/negativepatch.go:871` 的 `RunNegativePatchCases` 只服务 reporting / service / wire / actions / presentation 五个扩展。`analytics.x6` 由**另一个 runner**执行：

- `internal/conformance/analytics.go:43` `RunAnalyticsNegativeCases`
- 它复用 `loadNegativePatchCases`（`:45`）与 `materializePatchedSample`，但**只做 `expectCodes` 包含检查**（`:58-63`），**从不读 `tc.absentCodes`**。
- 原因见 `analytics.go:15-30` 与 `conformance/extensions/analytics.x6/manifest.yaml:9`：`compile.Run` 不读 `analysis.yaml`，分析轨单独跑。

**接线自检实测（证伪了「只改共享 runner 即可」）**：在我只改了共享 runner 时，把 `neg.pres-045` 的 `absent_codes` 从 `[PRES-044]` 改成它自己 expect 的 `[PRES-045]`（必然在场的码），该 case **仍绿** ⇒ 该断言对 analytics 完全不可达。

处理：把新断言的**单一实现**抽成 helper `assertDiagnosticCodesAbsent`（`negativepatch.go`），接到**两个 runner**：
1. `runNegativePatchCase`（任务显式要求的接线；供其它扩展未来使用）
2. `RunAnalyticsNegativeCases`（**目标 case 实际执行处**，本批真正生效的接线）

这样既满足显式指令，又真正覆盖目标 case，且两个 runner 共用一份经过单测的实现（避免「接线了但不可达」的死路径）。

---

## 2. 逐文件 diff 摘要

### 2.1 `internal/conformance/negativepatch.go`
- `:155` `negativePatchCase` 新增 `absentCodes []string` 字段。
- `:919` `loadNegativePatchCases` 构造点接线：`absentCodes: entry.AbsentCodes`。
  - 注：`manifestTest.AbsentCodes`（`:53`，`yaml:"absent_codes"`）**本批之前就已存在**，只服务正例。本批**未新增 YAML 字段**，只是首次从 `negative_patch` 条目读取它。
- `:961-965` `runNegativePatchCase` 在 `expectCodes` 循环**之后**调用 `assertDiagnosticCodesAbsent(diagnostics, tc.absentCodes)`。
- `:1008-1037` 新增 helper `assertDiagnosticCodesAbsent`；注释写明**谓词选择 = `hasDiagnosticCode`（error 级）**及理由（见 §2.4）。
- `:910-912`「`negative_patch` 必须声明 `expect_codes`」校验**保持不变**（本批为纯增性，不引入「只有 absent_codes」的 case）。

### 2.2 `internal/conformance/analytics.go`
- `:64-72` `RunAnalyticsNegativeCases` 在 `expectCodes` 循环之后新增同一 helper 的调用，`fmt.Errorf("case %s: %w", ...)` 包装，走 `confError(idPrefix+"."+tc.id, ...)` 与既有失败同形。

### 2.3 `conformance/extensions/analytics.x6/manifest.yaml`
- `:464` `neg.pres-045-bucket-no-window` 新增 `absent_codes: [PRES-044]`（紧跟其 `expect_codes: [PRES-045]`）。
- `:586` `neg.pres-046-compare-bucket` 新增 `absent_codes: [PRES-044]`（紧跟其 `expect_codes: [PRES-046]`）。
- `neg.pres-044-bad-bucket` **未加**（它自己 `expect_codes: [PRES-044]`，加了自相矛盾）。

### 2.4 `internal/conformance/negativepatch_test.go`
- 新增 `TestAssertDiagnosticCodesAbsent`：直接单测 helper，覆盖「码不存在→过」「error 级码在场→失败」「在场于其它码之间→失败」「**warning 级同码→不算在场**」。最后一条是谓词选择的分水岭。该单测存在的理由：共享 runner 的这条路径**当前无任何语料经过**（见 §5 未达成项），单测是避免死断言的最小手段。

### 2.5 谓词选择（任务要求写明）
**选 `hasDiagnosticCode`（`runner.go:921`，要求 `Severity==error`），不照搬正例的 `hasDiagnostic`（`runner.go:934`，任意 severinity）。** 理由是对称性：同一负例的 `expectCodes` 用 `hasDiagnosticCode` 判定（正例的 `absentCodes` 用 `hasDiagnostic` 是因为正例的期望本身就是 warning）。若负例的 `absentCodes` 用 `hasDiagnostic`，两半就不在同一码空间：会出现「`expect_codes:[X]` 与 `absent_codes:[X]` 同时成立」——只要那个 X 是 warning。该理由已逐字写入 helper 的注释。

---

## 3. 三个必做实验（逐字输出）

三个实验都在隔离副本 `/tmp/scc-tg-src` 上跑，单跑一律 `conformance --extension analytics.x6`（不带 `--level`）。交付态 manifest 哈希：

```
96f075bb098ffd33ebc183ce512a45259a8447775a0a3406a90df43955b5413d  manifest.yaml
```

（共享树同一文件哈希 **完全一致**，两者字节相同。）

### (a) 变红 — 删掉 `neg.pres-045` 的 `field → visited_on` replace patch（恢复 co-fire）

探针源码（`diff -u manifest.yaml.bak manifest.yaml`，其中 `.bak` 为交付态）：

```diff
--- manifest.yaml.bak
+++ manifest.yaml
@@ -449,10 +449,6 @@
     description: a bucket dimension on an unbounded query; ...
     base: input
     patches:
-      - file: analysis.yaml
-        op: replace
-        path: /queries/0/dimensions/0/field
-        value: visited_on
       - file: analysis.yaml
         op: add
         path: /queries/0/dimensions/0/bucket
```

此处 bucket 因而落在 base 的 enum `status` 上 ⇒ PRES-045 + PRES-044 同发（co-fire）。

**逐字输出（隔离二进制）：**
```
$ /tmp/scc-tg/scc conformance --extension analytics.x6
conformance failed: CONF-001 analytics.x6.negative_patch.neg.pres-045-bucket-no-window: case neg.pres-045-bucket-no-window: expected no PRES-044, got PRES-045, PRES-044
EXIT=1
```

**交叉验证（共享二进制，含 T-H 并行改动，cwd=隔离副本读同一 manifest）：**
```
$ /tmp/scc-tg/scc-shared conformance --extension analytics.x6
conformance failed: CONF-001 analytics.x6.negative_patch.neg.pres-045-bucket-no-window: case neg.pres-045-bucket-no-window: expected no PRES-044, got PRES-045, PRES-044
EXIT=1
```

### (b) 回绿 — 精确还原

```bash
$ cp manifest.yaml.bak manifest.yaml
=== shasum after restore ===
96f075bb098ffd33ebc183ce512a45259a8447775a0a3406a90df43955b5413d  manifest.yaml
=== pre-experiment hash (recorded) ===
96f075bb098ffd33ebc183ce512a45259a8447775a0a3406a90df43955b5413d  manifest.yaml
=== rerun ===
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
EXIT=0
```

还原后哈希与实验前**逐位一致**（`96f075bb…`），复跑 111/0 全绿。

### (c) 无假阳性 — 注入不可能出现的码 `PRES-999`

探针源码：
```diff
--- manifest.yaml.bak
+++ manifest.yaml
@@ -461,7 +461,7 @@
         op: remove
         path: /queries/0/window
     expect_codes: [PRES-045]
-    absent_codes: [PRES-044]
+    absent_codes: [PRES-999]
```

**逐字输出：**
```
$ /tmp/scc-tg/scc conformance --extension analytics.x6
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
EXIT=0
```

注入后保持绿 ⇒ 断言**不会**因为「码不存在」误报。随后已 `cp` 还原（哈希回到 `96f075bb…`）。

### (附加) pres-046-compare-bucket 断言可红性
任务只要求对 pres-045 做 (a)(b)(c)。但两条 `absent_codes` 都应可红，故额外跑一次同样探针（删 pres-046 的 `field → visited_on`）：

```
$ /tmp/scc-tg/scc conformance --extension analytics.x6
conformance failed: CONF-001 analytics.x6.negative_patch.neg.pres-046-compare-bucket: case neg.pres-046-compare-bucket: expected no PRES-044, got PRES-044, PRES-046
EXIT=1
```
⇒ 两条新增断言都**可红**，均非死断言。

---

## 4. 验收原始输出

### 4.1 `go test -count=1 ./...`
隔离副本（`/tmp/scc-tg-src`，仅本批改动）：
```
ok  github.com/Alan/SoftwareCompiler/internal/conformance   11.868s
...（全部 ok）...
EXIT=0
```
共享树（含 T-H 并行改动）：
```
ok  github.com/Alan/SoftwareCompiler/internal/analytics    0.467s
ok  github.com/Alan/SoftwareCompiler/internal/conformance   7.869s
...（全部 ok）...
EXIT=0
```

### 4.2 单跑 `conformance --extension analytics.x6`
隔离副本与共享二进制均为：
```
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
EXIT=0
```
**案例数未变（111），符合「加 absent_codes 不改变案例数」。**

### 4.3 裸跑 `conformance`
隔离副本与共享二进制均为：
```
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
EXIT=0
```

### 4.4 向后兼容：其余扩展
`conformance/extensions/` 下**实为 6 个**扩展（任务写 7，实测 6，见 §5）。逐个单跑（共享二进制）：
```
presentation.x6   T0 compiler: 77 passed, 0 skipped
service.x6        T0 compiler: 67 passed, 0 skipped
reporting.x6      T0 compiler: 79 passed, 0 skipped
wire.x6           T0 compiler: 51 passed, 0 skipped
analytics.x6      T0 compiler: 111 passed, 0 skipped
actions.x6        T0 compiler: 83 passed, 0 skipped | T1 target static: 3 | T2 behavior: 13 | exit=0
```
（actions.x6 单跑约 12m42s——它带 T1/T2 behavior，本就很慢；其 manifest 无 absent_codes，与本改动无交互面。6 个扩展全部 exit=0、0 skipped。）

**严格 known-fields 说明**：manifest 加载走 `yaml.Unmarshal`（`negativepatch.go:222`、`:892`），**非严格模式**（未设 `KnownFields(true)`；仓库内 `derived.go:72`、`scenario.go:151` 才用严格模式，且那些不是扩展 manifest）。且 `absent_codes` 字段**本批之前就在 `manifestTest` 上**，故对既有 manifest 的解码**零变化**——向后兼容是结构性保证，实测亦无回归。

---

## 5. 未达成项 / 需 owner 关注

1. **pres-044 的「恰好一条 PRES-044」仍无保护。** `absent_codes` 只表达「不得出现」，无法表达「恰好出现一次」。`neg.pres-044-bad-bucket` 自身 expect `PRES-044`，其「只发一条（而非越界臂 + 非时态臂两条）」的属性需要**计数型断言**（如 `exactly_codes` / `count_codes`），**本批不做**，⛔ 不得记为已保护。（实测事实：`status`+`bucket: decade` 发 2 条 PRES-044，`visited_on`+`bucket: decade` 发 1 条——本批只锁住了「其它两个 case 不得发 PRES-044」，没有锁住「pres-044 自己发几条」。）
2. **共享 runner 的 `absent_codes` 路径当前无语料经过。** `runNegativePatchCase` 的新检查已接线，但 reporting/service/wire/actions/presentation 五个扩展的 manifest 均未声明 `absent_codes`，故该路径**只由 `TestAssertDiagnosticCodesAbsent` 单测覆盖**。若 owner 要求「凡接线必可红」，需后续给某个共享-runner 扩展补一条带 `absent_codes` 的负例（本批禁改域不含这些扩展的 manifest，无法在本批完成）。
3. **前提分歧（已在 §1 记明）：** `analytics.x6` 负例的实际执行点不是 `runNegativePatchCase` 而是 `RunAnalyticsNegativeCases`。若只按任务字面改共享 runner，本批目标（保护两个 analytics case）**不会达成**。
4. **扩展计数**：任务称「`conformance/extensions/` 下 7 个扩展」，实测为 **6 个**（actions/presentation/service/analytics/reporting/wire）。
5. **worktree 共享风险**：T-H 在途编辑曾令共享构建短暂失败。本批通过隔离副本规避；建议 owner 评估是否给并发 agent 分配独立 worktree。

---

## 6. 改动文件清单

| 文件 | 变更 |
| --- | --- |
| `internal/conformance/negativepatch.go` | +`absentCodes` 字段、构造接线、`runNegativePatchCase` 调用、helper `assertDiagnosticCodesAbsent` |
| `internal/conformance/analytics.go` | `RunAnalyticsNegativeCases` 增 absent_codes 检查（**目标 case 实际生效点**） |
| `internal/conformance/negativepatch_test.go` | +`TestAssertDiagnosticCodesAbsent` 单测 |
| `conformance/extensions/analytics.x6/manifest.yaml` | pres-045、pres-046-compare-bucket 各 +`absent_codes: [PRES-044]` |

（改动留在工作区，未 `git add`/`commit`，由 lead 代提。）
