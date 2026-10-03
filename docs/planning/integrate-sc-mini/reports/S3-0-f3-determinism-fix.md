# S3-0 · F3 确定性缺陷修复（document-flow 线复制顺序抖动）

- **缺陷**：Go map 迭代顺序直达产物，`LineFieldColumns` 顺序不稳定
- **修复点**：`internal/pass/documentflow_lower.go:94-112`（产生点，未在下游掩盖）
- **分支 / worktree**：`integrate/sc-mini` @ `integrate-sc-mini` worktree
- **改动文件**：3 个源文件 + 本报告
- **新增诊断码**：无
- **触碰 SC / PARENT**：无

---

## 1. 根因

### 1.1 产生点

`internal/pass/documentflow_lower.go` 的 `buildDeriveAction` 中，`lineFieldMap` 返回
`map[string]string`（源字段名 → 目标字段名），原代码直接 `for ... range` 该 map 追加到
`out.LineFieldColumns`（`[]tir.LineFieldCopy`）：

```go
fieldMap := lineFieldMap(entityByName[srcLine], entityByName[tgtLine])
out.LineFieldMap = fieldMap
for src, dst := range fieldMap {          // ← Go 故意随机化 map 迭代顺序
    out.LineFieldColumns = append(out.LineFieldColumns, tir.LineFieldCopy{
        SourceColumn: enr.ColumnFor(srcLine, src),
        TargetColumn: enr.ColumnFor(tgtLine, dst),
    })
}
```

Go 运行时对 map 的 range 顺序做随机化（起点 + 桶内方向），因此同一输入每次编译得到的
`LineFieldColumns` 元素顺序可能不同。

### 1.2 受害链路（已逐段复核）

| # | 位置 | 作用 |
|---|---|---|
| 1 | `internal/pass/documentflow_lower.go:94`（修复前） | map 顺序进入 `LineFieldColumns` |
| 2 | `internal/render/pipeline/crud_backend_vm.go:420-424` | 逐元素 append 进 VM 的 `[]lineFieldMapVM`，原样保序 |
| 3 | `templates/laravel-cap/overlays/controller.php.jet:199` | **唯一**消费 `LineFieldMap` 的模板，`range` 逐行输出 |

`templates/laravel/overlays/` 下的 controller 模板不消费该字段——**但这只影响 PHP 产物，
不影响 IR 产物**，见 §1.3。

### 1.3 受害面比原盘点更广（重要修正）

原盘点结论「只有 `laravel-cap` 复现」是**采样偏差**导致的。两个原因叠加：

1. 原盘点只对 `SalesOrderController.php` 取哈希，而该文件仅 `laravel-cap` 会渲染出行复制；
2. **`ir/backend.ir.yaml` 与 `ir/frontend.ir.yaml` 对两个 target 都会输出**，
   `line_field_columns` 是 YAML 序列，`DeriveAction` 经 `attachFrontendDerives` 复制到
   `frontend.Pages[].Derives`，因此 **`laravel` target 的 IR 产物同样抖动**。

实测（修复前，`examples/led-erp-full --backend laravel`，整树 215 文件 sha256 指纹，12 次采样）：

```
   5 0570201913b45bc7f513715bf332c62322c9073934678372b353cb7cd751e1a6
   2 420ca4456b939c318129f1a603e49c92b1655ff9269d8d3b25fe8e5b55da030a
   4 5d563e3127bc951a922a61c44f027f1d0490a411da54242680c92a1387a7e4b9
   1 681d2860b8dc31135a7701c0e7392e6251b84e513e4d17eb953ff0dba18763ff
```

即 `laravel` target 修复前也是 **4 种哈希**，并非稳定。单独看 `backend.ir.yaml` 同样抖动
（12 次 → 2 种）。修复后 `laravel` 整树 12 次采样归一为 1 种。

> 结论修正：受害面是「所有 target 的 IR 产物」+「`laravel-cap` 的 PHP 产物」，
> 而非仅 `laravel-cap` 的 PHP 产物。修复落在 pass 层，恰好一次性覆盖全部受害面。

另注：`line_field_map`（map 类型）序列化到 YAML 时由 `yaml.v3` 按 key 排序，**始终稳定**；
抖动的只有 `line_field_columns` 这个序列。

---

## 2. 复现与复验证据

### 2.1 原盘点给的证据（复现成立）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
go build -o /tmp/scc-f3 ./cmd/scc
for i in $(seq 1 12); do
  O=$(mktemp -d)
  /tmp/scc-f3 compile examples/led-erp-full --backend laravel-cap -o "$O/out" >/dev/null 2>&1
  find "$O/out" -name "SalesOrderController.php" -exec md5 -q {} \;
  rm -rf "$O"
done | sort | uniq -c
```

修复前实测（我的独立采样，与原盘点的哈希分布略有不同——因顺序本身随机，但「多种哈希」结论一致）：

```
   9 41c342f62cdffc1c26ee74125c393c92
   1 b9cf7cf32a11a1406ed893a0f4b00860
   2 db96ea81e69a0e5fe839890ea1f5dcd2
```

### 2.2 两个变体的实际差异（证明是行序而非内容）

```bash
diff /tmp/f3a/out/backend/app/Http/Controllers/Api/SalesOrderController.php \
     /tmp/f3b/out/backend/app/Http/Controllers/Api/SalesOrderController.php
```

```diff
121d120
<                         $row['seq'] = $line->seq;
124a124
>                         $row['seq'] = $line->seq;
```

仅 `seq` 一行在 `product_id` / `shipped_qty` / `tenant_id` 之间移动——集合相同、顺序不同，
确认是纯粹的迭代顺序问题，不涉及逻辑错误。

---

## 3. 修复方案与排序键选择理由

### 3.1 改动

```go
fieldMap := lineFieldMap(entityByName[srcLine], entityByName[tgtLine])
out.LineFieldMap = fieldMap
// Iterate the map's source-field names in sorted order: ranging over
// fieldMap directly would leak Go's randomized map iteration order into
// LineFieldColumns, and that slice reaches both the emitted IR and the
// laravel-cap controller template, so the artifact would differ between
// otherwise identical compiles. Map keys are unique by construction, so
// sorting them yields a total order with no tie-break needed.
srcFields := make([]string, 0, len(fieldMap))
for src := range fieldMap {
    srcFields = append(srcFields, src)
}
sort.Strings(srcFields)
for _, src := range srcFields {
    out.LineFieldColumns = append(out.LineFieldColumns, tir.LineFieldCopy{
        SourceColumn: enr.ColumnFor(srcLine, src),
        TargetColumn: enr.ColumnFor(tgtLine, fieldMap[src]),
    })
}
```

新增 import：`sort`。

### 3.2 排序键：源字段名（`lineFieldMap` 的 key）优于 `SourceColumn`/`TargetColumn` 字典序

任务给出两个候选：(a) 按 `SourceColumn` 再 `TargetColumn` 字典序；(b) 按 `lineFieldMap`
的 key（源字段名）排序后再映射。**选择 (b)**，理由：

1. **唯一性由构造保证，无需 tie-break。** `lineFieldMap` 是 map，key 天然唯一，排序后是全序。
   选 (a) 则需依赖「`SourceColumn` 唯一」这一**未被类型系统或构造过程保证**的性质——
   `Enrichment.ColumnFor`（`internal/pass/normalize.go:18`）在 `FieldColumn` 缺项时回退返回
   field 名，多个 field 映射到同一列并非不可能。选 (b) 彻底回避这个问题。
2. **语义更贴近根因。** 顺序不确定性来自「遍历 map」这个动作，key 就是被遍历的对象；
   按 key 排序是把「无序集合 → 有序序列」这一步显式化，读者一眼能看出修复针对的是什么。
3. **与列名解耦。** 列名是 `Enrichment` 策略的产物（可能随命名约定演进）；源字段名是
   BIR 层的领域事实。以后若调整列命名策略，源字段名排序的语义仍然稳定。
4. **对 `lineFieldMap` 的两条特殊分支友好。** `qty → shipped_qty`（`:262`）与空 map 兜底
   （`:267`）插入的 key 同样是源字段名，按 key 排序后它们自然落到正确位置，无需特判。

### 3.3 为什么不在 `crud_backend_vm.go` 或模板层排序

按任务要求，修复落在产生点。补充论证：**双侧防御在此不成立，且有害**——

- `crud_backend_vm.go:420-424` 是**无差别保序复制**（`for _, lf := range d.LineFieldColumns`
  只是把上游切片搬到 VM），它没有引入任何不确定性。在此处排序等于对上游契约撒谎
  （把可能无序的输入当作有序），掩盖真实的不变量违反；若将来 `LineFieldColumns` 有了别的
  产生者，VM 层的排序会静默兜住而让缺陷继续潜伏。
- 模板层（`.jet`）排序需要引入模板函数或改渲染语义，把一个数据结构问题升级成渲染层问题，
  违反「产物顺序应由 IR 决定」的分层。

因此**只改产生点一处**。这也符合 KISS / DRY：全仓库只有 1 处 `range` 该 map。

### 3.4 附带效果：修复了 `laravel` target 的 IR 抖动

见 §1.3。这是修复的意外收获——不需要额外改动，因为受害面共用同一个产生点。

---

## 4. 改动的文件

| 文件 | 性质 | 说明 |
|---|---|---|
| `internal/pass/documentflow_lower.go` | 修复 | 收集 map key → `sort.Strings` → 按序 append（+11/-3）；另含 1 处**既存** gofmt 对齐修正（见 §6.2） |
| `internal/pass/documentflow_lower_test.go` | 测试 | +2 个测试（sorted 断言 + 200 次稳定性） |
| `internal/compile/compile_test.go` | 测试 | +1 个端到端产物级确定性测试 |
| `docs/planning/integrate-sc-mini/reports/S3-0-f3-determinism-fix.md` | 报告 | 本文件 |

**未改动**：`internal/render/pipeline/crud_backend_vm.go`、任何 `.jet` 模板、
任何 conformance 样例 / golden、`internal/pattern/`、任何计划文档（除新增本报告）。

---

## 5. 回归测试（含红/绿验证）

### 5.1 为什么需要新测试

既有 `internal/conformance/runner.go` 的 `runDeterminism`（`:543`）跑的是
`quote-to-cash` 的 input dir（调用点 `:149` / `:217` / `:276`），而
`conformance/level-2/quote-to-cash/input/business.ir.yaml` 与 level-1 版本
**都不含 `document-flow` pattern**：

```bash
for f in conformance/level-1/*/input/business.ir.yaml conformance/level-2/*/input/business.ir.yaml; do
  printf "%s: " "$f"; grep -c "document-flow" "$f" || true
done
# conformance/level-1/quote-to-cash/input/business.ir.yaml: 0
# conformance/level-2/procurement/input/business.ir.yaml: 0
# conformance/level-2/quote-to-cash/input/business.ir.yaml: 0
```

`internal/compile` 里既有的 `TestCompileIsDeterministic`（`compile_test.go:260`）编的是
`examples/crm`——该样例既无 document-flow，target 也是 `laravel`，同样覆盖不到。
**结论：这条路径此前零覆盖，闸门是绿的但存在盲区。**

### 5.2 新增测试

**（a）`internal/pass/documentflow_lower_test.go`**

- `TestDocumentFlowLineFieldColumnsAreSorted`——断言 `LineFieldColumns` 精确等于按源字段名
  排序的期望序列。自建 4 个共有线字段（product / qty / seq / tenant）的 fixture，
  **刻意取 4 个而非 1~2 个**：字段少时随机迭代有较大概率偶然落在排序序上，会掩盖回归。
- `TestDocumentFlowLineFieldColumnsAreStableAcrossRuns`——同一输入连续 lower 200 次，
  断言每次结果逐元素相同。Go 每次 range 都重新随机化，200 次全同不可能靠巧合发生。

**（b）`internal/compile/compile_test.go`**

- `TestDocumentFlowCompileIsDeterministic`——用 `examples/led-erp-full` +
  `laravel-cap` / `vue-cap` 编译两次（输出目录分离），断言
  ① 渲染出的行复制顺序即期望顺序（**确定性断言**），② 两棵输出树逐字节相同。

> **设计要点（踩过的坑）**：我最初只写「两棵树逐字节相同」的断言。实测在**无修复**状态下
> 跑 20 次只有 12 次失败——因为只有 4 个复制字段时，两次编译偶然同序的概率约 1/3，
> 是个**flaky red**，无法作为回归闸门。故补上第 ① 项**顺序直接断言**，使测试在无修复时
> **100% 失败**（见 §5.3）。

### 5.3 红/绿验证（亲自执行）

方法：临时把排序代码回退成 `for src, dst := range fieldMap`（并移除 `sort` import），
运行测试，再恢复。

**修复移除后（预期 FAIL）——pass 层：**

```
$ go test ./internal/pass/ -run "TestDocumentFlow" -count=5
--- FAIL: TestDocumentFlowLineFieldColumnsAreSorted (0.00s)
    documentflow_lower_test.go:204: LineFieldColumns[0] = {SourceColumn:tenant_id TargetColumn:tenant_id},
        want {SourceColumn:product_id TargetColumn:product_id}
        (full: [{SourceColumn:tenant_id TargetColumn:tenant_id} {SourceColumn:qty TargetColumn:shipped_qty}
                {SourceColumn:product_id TargetColumn:product_id} {SourceColumn:seq TargetColumn:seq}])
--- FAIL: TestDocumentFlowLineFieldColumnsAreStableAcrossRuns (0.00s)
    documentflow_lower_test.go:224: run 0: LineFieldColumns = [{qty shipped_qty} {product_id product_id}
        {seq seq} {tenant_id tenant_id}], want [{product_id product_id} {seq seq} {tenant_id tenant_id} {qty shipped_qty}]
...（5 次全部失败，两条测试各 5/5 FAIL）
FAIL	github.com/Alan/SoftwareCompiler/internal/pass
```

**修复移除后——compile 层 e2e，连续 20 次采样：**

```
FAILED 20 / 20          ← 确定性失败，非 flaky

$ go test ./internal/compile/ -run "TestDocumentFlowCompileIsDeterministic" -count=1
--- FAIL: TestDocumentFlowCompileIsDeterministic (0.16s)
    compile_test.go:331: .../first: line copy 0 = "shipped_qty", want "product_id" (full: [shipped_qty tenant_id product_id seq])
FAIL
```

**修复加回后（预期 PASS）：**

```
$ go test ./internal/pass/ -run "TestDocumentFlow" -count=10
ok  	github.com/Alan/SoftwareCompiler/internal/pass	0.342s        （10/10 通过）

$ fails=0; for i in $(seq 1 20); do
    go test ./internal/compile/ -run "TestDocumentFlowCompileIsDeterministic" -count=1 >/dev/null 2>&1 || fails=$((fails+1))
  done; echo "FAILED $fails / 20"
FAILED 0 / 20                                                        （20/20 通过）
```

---

## 6. 验收结果

### 6.1 验收标准逐条核对

| # | 标准 | 结果 |
|---|---|---|
| 1 | `laravel-cap` 从「多种哈希」变为 1 种（采样 ≥12） | ✅ 30/30 单一哈希 `2f1db6f5…`；**整树 215 文件指纹 12/12 归一** |
| 2 | `laravel` 产物仍稳定，除本缺陷相关部分外逐字节不变 | ⚠️ 见下 |
| 3 | 6 样例 + level-1/2 可编译，conformance 42/42 全绿 | ✅ 12/12 编译 OK；42/42 ✓，exit 0 |
| 4 | 新增测试移除修复后失败、加回后通过 | ✅ 20/20 + 5/5 失败 → 0/20 + 0/5 失败 |
| 5 | `go test ./...` 仍是 5 处既存失败 | ✅ 见 §6.3 |
| 6 | 改动文件 `gofmt -l` 无输出 | ✅ 3 个文件均无输出 |

**关于标准 2 的补充说明（需要主 agent 知悉）**：`laravel` target 的
`SalesOrderController.php` **哈希完全不变**（修复前后同为 `e6738212e…`，20 次采样稳定），
PHP 产物逐字节不变。但 `laravel` 的 `ir/backend.ir.yaml`、`ir/frontend.ir.yaml`
**确实变了**——因为修复前它们在抖动（§1.3），修复后固定为唯一顺序。变化内容严格限于
`line_field_columns` 的元素重排（同一集合、同一内容，仅顺序固定化）：

```diff
-            - source_column: tenant_id        +            - source_column: product_id
-              target_column: tenant_id        +              target_column: product_id
-            - source_column: seq              +            - source_column: seq
-              target_column: seq              +              target_column: seq
+            - source_column: tenant_id
+              target_column: tenant_id
```

`.scc-manifest.json` 中的 sha256 随之变化（它是产物内容的派生哈希）。**这属于「本缺陷相关
部分」**，符合标准 2 的例外条款。`laravel-cap` 侧变化文件清单：
`SalesOrderController.php`、`ir/backend.ir.yaml`、`ir/frontend.ir.yaml`、`.scc-manifest.json`
——除此之外全树无差异。

### 6.2 关于 gofmt 的一处既存问题

`internal/pass/documentflow_lower.go` 在 **HEAD 上原本就不满足 `gofmt`**（`buildDeriveAction`
里 `tir.DeriveAction{...}` 字面量的 key 对齐错位，与我的改动无关）：

```bash
$ git show HEAD:internal/pass/documentflow_lower.go > /tmp/dfhead.go && gofmt -l /tmp/dfhead.go
/tmp/dfhead.go        ← HEAD 版本即被标记
```

因为验收标准 6 要求「你改过的文件 `gofmt -l` 无输出」，我对该文件跑了 `gofmt -w`。
实际改动仅一处既存字面量对齐（`Action:`/`TargetEntity:` 等 8 行缩进），无语义变化。
未对全仓库做任何格式化（仓库另有 ~42 个文件既存 gofmt 问题，属他人范围，未动）。

### 6.3 `go test ./...` 基线核对（按测试名称）

```bash
$ go test ./... 2>&1 | grep -E "^(FAIL|--- FAIL)"
--- FAIL: TestPositiveSamplesValidate (0.01s)
FAIL	github.com/Alan/SoftwareCompiler/internal/bir	0.550s
--- FAIL: TestDefaultRegistryHasExpectedPatterns (0.00s)
--- FAIL: TestExpandEntity_DuplicatePattern (0.00s)
--- FAIL: TestExpandEntity_MultiPatternMerge (0.00s)
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/pattern	1.189s
FAIL
```

**恰好 5 处，与已知基线完全一致，无新增。** 失败原因亦未变化：

- `TestPositiveSamplesValidate`：`field resources not found in type bir.Document`（PROC-004）
- `TestDefaultRegistryHasExpectedPatterns`：`KnownNames() count = 28, want 30`
- `TestExpandEntity_DuplicatePattern`：`expected PAT-002 in error, got: ... (PAT-003)`
- `TestExpandEntity_MultiPatternMerge`：`lifecycle field "name" must be an enum (PAT-003)`
- `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`：同上（PAT-003 族）

均为 S3a（`internal/pattern/` Pattern 语义）范围，与本缺陷无关。已用
`git stash` 剥离我的三个文件后复跑，确认这 5 处在 HEAD 上同样失败——**非本改动引入**。

### 6.4 6 样例 × 2 target 编译矩阵

```bash
for s in crm led-erp led-erp-full lookup-demo procurement quote-to-cash; do
  for be in laravel laravel-cap; do ... done
done
```

| 样例 | laravel | laravel-cap |
|---|---|---|
| crm | OK | OK |
| led-erp | OK | OK |
| led-erp-full | OK | OK |
| lookup-demo | OK | OK |
| procurement | OK | OK |
| quote-to-cash | OK | OK |

conformance level-1 / level-2 已由 `/tmp/scc-f3 conformance` 42/42 覆盖，全绿。

### 6.5 最终确定性采样

```bash
# laravel-cap SalesOrderController × 30
  30 2f1db6f52c3c523fe9bd0c6966b42692

# laravel-cap 整树 215 文件 sha256 指纹 × 12
  12 e9c37f5e7701f41cc754bc11b1c17de80e30596fa55a63878885696bc19abbcb

# laravel 整树 215 文件 sha256 指纹 × 12（修复后）
  12 b4027d884adc934d4d20e5400bfffc3cb3baf36124c0ef648786baf292eb8974
```

---

## 7. 闸门盲区评估（登记为待议项，**未改动任何 conformance 样例**）

### 7.1 盲区性质

`level2.determinism` 绿灯但覆盖不到本路径，原因是**样例与能力不匹配**而非闸门逻辑缺陷：
determinism 闸门只跑 `quote-to-cash`，而该样例的 `business.ir.yaml` 不含 `document-flow`
pattern（§5.1 已实测 `grep -c` 全为 0）。闸门逻辑本身没问题——给定含 document-flow 的
输入，它一定能抓到本缺陷。

### 7.2 是否应让 determinism 样例包含 document-flow

**我的判断：应该，但不在本次修复范围内，且牵动 golden，归属 S3a / T12a。**

支持理由：

1. `examples/led-erp-full` 是当前**唯一**含 document-flow 线复制的样例，而它不在
   conformance 套件内——闸门与样例之间存在覆盖空洞。
2. determinism 是**产物级不变量**，与具体 pattern 无关；让 determinism 样例覆盖
   「map 迭代顺序」这类最容易漏的路径，是闸门设计的通用价值。
3. 本次修复已经证明：只要样例含 document-flow，闸门立刻就能抓到（我的 e2e 测试
   20/20 失败即是证据）。

反对/成本理由：

1. 改 `quote-to-cash` 的 `business.ir.yaml` 加 document-flow 会连带改动
   `expected/` 下**全部** golden（`backend.ir.yaml`、`frontend.ir.yaml`、各 target 产物），
   且该样例同时被 `runDeterminism`（3 处调用点）与 `level2.normalize` / `level2.expand` /
   `level2.backend_projection` / `level2.frontend_projection` / `level2.diagnostics` 共用，
   改输入会一次性冲击 6+ 条 conformance 断言——**风险面远大于本缺陷本身**。
2. 代价更高的替代方案：把 `examples/led-erp-full` 整体纳入 conformance 套件（新增而非修改
   现有样例，不动既有 golden），但这会新增样例、新增期望产物，属于 S3a 的 conformance
   扩容范畴。

**建议登记为待议项**，交由 S3a / T12a 决策：是否新增一个**最小的、只含 document-flow 线复制
的** conformance 样例（而非改 `quote-to-cash`），并让 `runDeterminism` 覆盖它。本次修复已
通过 `internal/compile` 的 e2e 测试提供**兜底防线**——即使 conformance 样例暂不调整，
该路径也有产物级确定性测试守护，不再裸奔。

### 7.3 本次修复对该盲区的实际缓解

- **即时**：新增 2 个测试（`internal/pass` × 2、`internal/compile` × 1），把这条路径从
  「零覆盖」提升为「有产物级断言且确定性红/绿已验证」。
- **仍缺**：conformance 二进制自身的 `level2.determinism` 依旧不覆盖该路径。若将来有人
  重构掉 `internal/compile` 的测试而没同步 conformance，盲区会重新打开。这属于 §7.2 待议项。

---

## 8. 范围外发现（仅记录，未处理）

1. **`laravel` target 的 IR 产物也在抖动**（§1.3）——原判定「只有 `laravel-cap` 复现」不准确。
   已随本次修复一并解决，无需额外动作。
2. **`internal/pattern/` 与 `internal/bir/` 共 5 处既存测试失败**——`KnownNames()` 28 vs 30、
   PAT-002/PAT-003 断言错配、`bir.Document` 缺 `resources` 字段。属 S3a 范围，未动。
3. **约 42 个文件不满足 `gofmt`**（集中在 `internal/pattern/`、`internal/tir/types.go`、
   `internal/render/`）——他人范围，未做格式化。
4. **`LineFieldMap`（map 字段）与 `LineFieldColumns`（序列）并存**表达同一份语义，
   前者仅供 YAML 序列化、后者供模板消费，存在表达冗余。属重构议题（YAGNI，本次不动）。
5. **本机无 `rg`、无 `PHP`**——本报告未使用 `php -l`；PHP 侧结论均基于字节级 diff 与哈希
   比对，未做 PHP 语法级验证（如实声明）。
6. **BSD grep 的 `\|` 与 `\b` 静默错误**：实测确认本仓库存在（`grep -rn "a\|b"` 静默返回空，
   改用 `grep -E` 后才查到 `LineFieldCopy` 等命中）。本报告所有检索均已改用 `grep -E`
   或 Grep 工具，「应为空」的校验均以第二种手段二次确认。

---

## 9. 未完成项

- **无**。任务范围内全部完成：核心修复、回归测试（含红/绿验证）、闸门盲区评估、报告、提交。
- §7.2 的 conformance 样例扩容**有意未做**，按指令登记为待议项（S3a / T12a）。
- §8 的 6 项发现有意未处理。

---

## 10. 验收命令汇总（可复现）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# 闸门
go build -o /tmp/scc-f3 ./cmd/scc
/tmp/scc-f3 conformance                       # 42/42 ✓, exit 0
go test ./...                                # 5 处既存失败，名称与原因均未变
gofmt -l internal/pass/documentflow_lower.go \
        internal/pass/documentflow_lower_test.go \
        internal/compile/compile_test.go       # 无输出

# 验收 1：laravel-cap 确定性
for i in $(seq 1 30); do
  O=$(mktemp -d)
  /tmp/scc-f3 compile examples/led-erp-full --backend laravel-cap -o "$O/out" >/dev/null 2>&1
  find "$O/out" -name "SalesOrderController.php" -exec md5 -q {} \;
  rm -rf "$O"
done | sort | uniq -c                        # 30 单一哈希

# 新增测试
go test ./internal/pass/ -run TestDocumentFlow -count=10        # ok
go test ./internal/compile/ -run TestDocumentFlowCompileIsDeterministic -count=10  # ok
```

> ⚠️ 复现命令的输出目录必须与输入目录分离，否则 `validateOutputDir`
> （`internal/compile/output_test.go` 覆盖）会先行失败。
