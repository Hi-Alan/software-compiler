# R32 —— T-I：负例机制新增计数型断言 `exactly_codes`

- 批次：T-I
- 分支：`integrate/sc-mini`
- 基线：`abb0c64`（T-G，`absent_codes` 接线）之后的 HEAD `ddd4fef`
- 目标：给负例机制加一个**计数型**断言 `exactly_codes: {CODE: 正整数}`，接到两个 negative runner，给 `neg.pres-044-bad-bucket` 补断言，做四个必做实验。
- 二进制：`/tmp/scc-ti/scc`（`mkdir -p /tmp/scc-ti && go build -o /tmp/scc-ti/scc ./cmd/scc`），单跑口径一律**不带** `--level`。

---

## 1. 逐文件 diff 摘要（含行号）

改动 4 个文件，全部为**只增**（`git diff --stat` = 171 insertions(+), 0 deletions）。改动留在工作区，未提交。

### 1.1 `internal/conformance/negativepatch.go`（+65 行）

| 位置 | 内容 |
|---|---|
| `manifestTest`（`AbsentCodes` 之后，现 `:54-59`） | 新增 `ExactlyCodes map[string]int \`yaml:"exactly_codes"\``，附 3 行注释说明「按 error 级计数」与「为何用 map」。 |
| `negativePatchCase`（`:159-165`） | 新增字段 `exactlyCodes map[string]int`（紧跟 `absentCodes`）。 |
| `loadNegativePatchCases`（`:924-930`） | 接线 `exactlyCodes: entry.ExactlyCodes`（紧跟 `absentCodes` 行）。 |
| `runNegativePatchCase`（`:972-978`） | 在既有 `assertDiagnosticCodesAbsent` **之后**接 `assertDiagnosticCodesExact`。**未改动**既有 absent 检查。 |
| `assertDiagnosticCodesExact`（`:1052-1102`） | 新 helper，**紧挨** `assertDiagnosticCodesAbsent`（其结束于 `:1050`）之后。 |

### 1.2 `internal/conformance/analytics.go`（+10 行）

| 位置 | 内容 |
|---|---|
| `RunAnalyticsNegativeCases`（`:70-83`） | 在该 runner 既有的 `assertDiagnosticCodesAbsent`（`:70-72`，T-G 成果）**之后**接 `assertDiagnosticCodesExact`。**未改动**既有 absent 检查。 |

### 1.3 `internal/conformance/negativepatch_test.go`（+95 行）

新增 `TestAssertDiagnosticCodesExact`（插在 `TestAssertDiagnosticCodesAbsent` 与 `TestParsePointerDecodesRFC6901Escapes` 之间）。

### 1.4 `conformance/extensions/analytics.x6/manifest.yaml`（+1 行）

`neg.pres-044-bad-bucket`（起始 `:430`）的 `expect_codes: [PRES-044]`（`:444`）之后加一行 `exactly_codes: {PRES-044: 1}`（`:445`）。既有 `expect_codes` **保留不动**。`neg.pres-045`（`:465`）与 `neg.pres-046-compare-bucket`（`:587`）的 `absent_codes` 行**未碰**。

### 1.5 为何选 map 形状

`exactly_codes: {CODE: 正整数}` 用 **map** 而不是 `[]{code, count}` 列表，理由有三：

1. **与仓库既有 manifest 风格一致**：本 manifest 已大量使用 `map[string]…` 形状表达「按名索引的约束」——`expect_resource_fields`、`absent_resource_fields`、`expect_field_authorizations`、`expect_page_columns`、`expect_entity_read_keys`、`expect_projection_view_modes`、`expect_write_rejected_fields` 等（`negativepatch.go:63-129`）。计数断言本质是「每个码一个约束」，map 是最自然的形状，也复用 `sortedNames()`（`negativepatch.go:731`）产出稳定失败顺序。
2. **码是天然唯一键**：「同一码声明两次」在列表形状下是允许的、需要额外校验去拒绝；map 下 YAML 解析层就禁止了重复键歧义，且值集中在一个地方、便于审阅。
3. **零值语义直接**：`{X: 0}` 是 map 里一个普通条目，可与其它码并列书写（`{PRES-044: 1, PRES-999: 0}`，见实验 iii），无需为「零次」单开语法。

---

## 2. 单元测试用例清单与实测输出

`TestAssertDiagnosticCodesExact`（`internal/conformance/negativepatch_test.go`），10 个子用例：

| 子用例 | 输入 | 期望 |
|---|---|---|
| empty declaration passes | 1 条 PRES-044 error，`want=nil` | 通过 |
| count matches passes | 1 条 PRES-044 error，`{PRES-044:1}` | 通过 |
| count too high fails | **2** 条 PRES-044 error，`{PRES-044:1}` | 失败 |
| count too low fails | 0 条 PRES-044（只有 PRES-045），`{PRES-044:1}` | 失败 |
| zero value present fails | 1 条 PRES-044 error，`{PRES-044:0}` | 失败（≡ absent 语义） |
| zero value absent passes | 0 条 PRES-044，`{PRES-044:0}` | 通过（≡ absent 语义） |
| warning severity is not counted (want 1 fails) | **仅** 1 条 PRES-044 **warning**，`{PRES-044:1}` | 失败（判别性用例） |
| warning severity is not counted (want 0 passes) | **仅** 1 条 PRES-044 **warning**，`{PRES-044:0}` | 通过（判别性用例） |
| multiple codes all matching passes | PRES-044×1 + PRES-045×2，`{PRES-044:1, PRES-045:2}` | 通过 |
| multiple codes one mismatch fails | PRES-044×1 + PRES-045×1，`{PRES-044:1, PRES-045:2}` | 失败（任一不符即失败） |

实测输出（`go test -count=1 -run 'TestAssertDiagnosticCodesExact|TestAssertDiagnosticCodesAbsent' ./internal/conformance/ -v`）：

```
=== RUN   TestAssertDiagnosticCodesExact
=== RUN   TestAssertDiagnosticCodesExact/empty_declaration_passes
=== RUN   TestAssertDiagnosticCodesExact/count_matches_passes
=== RUN   TestAssertDiagnosticCodesExact/count_too_high_fails
=== RUN   TestAssertDiagnosticCodesExact/count_too_low_fails
=== RUN   TestAssertDiagnosticCodesExact/zero_value_present_fails
=== RUN   TestAssertDiagnosticCodesExact/zero_value_absent_passes
=== RUN   TestAssertDiagnosticCodesExact/warning_severity_is_not_counted_(want_1_fails)
=== RUN   TestAssertDiagnosticCodesExact/warning_severity_is_not_counted_(want_0_passes)
=== RUN   TestAssertDiagnosticCodesExact/multiple_codes_all_matching_passes
=== RUN   TestAssertDiagnosticCodesExact/multiple_codes_one_mismatch_fails
--- PASS: TestAssertDiagnosticCodesExact (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/empty_declaration_passes (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/count_matches_passes (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/count_too_high_fails (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/count_too_low_fails (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/zero_value_present_fails (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/zero_value_absent_passes (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/warning_severity_is_not_counted_(want_1_fails) (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/warning_severity_is_not_counted_(want_0_passes) (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/multiple_codes_all_matching_passes (0.00s)
    --- PASS: TestAssertDiagnosticCodesExact/multiple_codes_one_mismatch_fails (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	0.574s
```

（`TestAssertDiagnosticCodesAbsent` 同批仍全绿，未回退。）

---

## 3. 四个必做实验（逐字输出 + 还原 sha256）

### (i) 常态绿

命令：`/tmp/scc-ti/scc conformance --extension analytics.x6 > /tmp/scc-ti/exp-i.log 2>&1; echo "exit=$?"`

逐字输出（尾）：

```
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
exit=0
```

### (ii) 变红（删掉 pres-044 的 `field → visited_on` replace patch）

做法：`cp manifest.yaml /tmp/scc-ti/manifest.yaml.orig` 备份；删除 `neg.pres-044-bad-bucket` 的 `field → visited_on` replace patch（字段落回 base 的 enum `status`），bucket 仍为 `decade` ⇒ PRES-044 由「granularity 出界」与「bucket 需 date/datetime」两条臂各发一次 ⇒ 计数 2。

逐字输出（**全文**）：

```
conformance failed: CONF-001 analytics.x6.negative_patch.neg.pres-044-bad-bucket: case neg.pres-044-bad-bucket: expected PRES-044: want 1, got 2 (all: PRES-044, PRES-044)
exit=1
```

失败信息直接给出**计数** `want 1, got 2`，并列出实际码序列 `PRES-044, PRES-044`。

还原：`cp /tmp/scc-ti/manifest.yaml.orig conformance/extensions/analytics.x6/manifest.yaml`
还原后 `shasum -a 256`：

```
404f4bfb0cba19f943d5289133d5af2cc134f6a832cb6b00f628aaaf5cacf744  conformance/extensions/analytics.x6/manifest.yaml
```

与改前（备份）**逐位一致**。

### (iii) 无假阳性（临时注入 `PRES-999: 0`）

做法：把 `neg.pres-044-bad-bucket` 的 `exactly_codes: {PRES-044: 1}` 临时改成 `exactly_codes: {PRES-044: 1, PRES-999: 0}`（PRES-999 恒不存在 ⇒ 计数 0 == want 0 ⇒ 应通过）。

逐字输出（尾）：

```
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
exit=0
```

保持绿 111/0，无假阳性。之后 `cp` 还原，sha256 仍为 `404f4bfb…f744`。

### (iv) 🔴 决定性 A/B（必做）

做法：把 `analytics.go` 里新加的 `assertDiagnosticCodesExact` 调用**摘掉**，替换为 `_ = tc.exactlyCodes`；**保持 (ii) 的注入**（pres-044 计数仍为 2，`want 1`）；`go build` 后跑。

- 若 `analytics.go` 是生效点，断言消失 ⇒ 计数 2 不再被检查 ⇒ **应变绿**。
- 结论：变绿。

逐字输出（尾）：

```
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
exit=0
```

**证明**：`analytics.x6` 的 negative 由 `RunAnalyticsNegativeCases`（`analytics.go`）执行，**不经过**共享 `RunNegativePatchCases`。若只把 `assertDiagnosticCodesExact` 接进共享 runner 而不接 `analytics.go`，则 (ii) 注入后**仍会绿**——断言静默失效。因此 `analytics.go` 是唯一生效点，两处接线都不可省（与 T-G `absent_codes` 同一失效模式）。

做完**精确还原** `analytics.go`（`cp`），还原后 `shasum -a 256`：

```
c24e14d0a7c0028303128436113fdb6e14e5b120862d4935935fc63f17de36ce  internal/conformance/analytics.go
```

还原 manifest 后 sha256：`404f4bfb0cba19f943d5289133d5af2cc134f6a832cb6b00f628aaaf5cacf744`。
还原后重建二进制并复跑 (i) 口径：`T0 compiler: 111 passed, 0 skipped`，`exit=0`（见 §4）。

---

## 4. `go test` / 单跑 / 裸跑 / 向后兼容 原始输出

### 4.1 `go test -count=1 ./...`（后台通道）

结论：**全绿**。`ok` 行 20 条，`FAIL` 行 0 条，`exit=0`。

```
$ grep -c -E "^(FAIL|--- FAIL)" /tmp/scc-ti/gotest.log
0
$ grep -c "^ok" /tmp/scc-ti/gotest.log
20
$ grep "^exit=" /tmp/scc-ti/gotest.log
exit=0
```

### 4.2 单跑 `analytics.x6`（前台通道）

```
$ /tmp/scc-ti/scc conformance --extension analytics.x6
  extension: analytics.x6
  T0 compiler: 111 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
exit=0
```

案例数 111 与本批前一致（本批**不新增 case**）。

### 4.3 裸跑 `conformance`（前台通道）

```
$ /tmp/scc-ti/scc conformance
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
exit=0
```

### 4.4 其余 5 个扩展向后兼容

| 扩展 | 通道 | T0 | T1 | T2 | exit | 期望 |
|---|---|---|---|---|---|---|
| `presentation.x6` | 前台 | 77 / 0 | 0 / 0 | 0 / 0 | 0 | 77 · ✅ |
| `wire.x6` | 前台 | 51 / 0 | 0 / 0 | 0 / 0 | 0 | 51 · ✅ |
| `reporting.x6` | 前台 | 79 / 0 | 0 / 0 | 0 / 0 | 0 | 79 · ✅ |
| `service.x6` | 前台 | 67 / 0 | 0 / 0 | 0 / 0 | 0 | 67 · ✅ |
| `actions.x6` | **后台** | 83 / 0 | 3 / 0 | 13 / 0 | 0 | 83/3/13 · ✅ |

（数字格式为「passed / skipped」。）

**actions.x6 —— 使用后台通道，结果已取得。** 本机已知环境缺陷：`actions.x6` 在前台通道启动即死（输出空 + exit=137/SIGTERM，与工作量无关）。本批按纪律改用后台通道：`/tmp/scc-ti/scc conformance --extension actions.x6 > /tmp/scc-ti/ext-actions.x6.log 2>&1; echo "actions.x6 exit=$?" >> …` 以 `run_in_background: true` 启动。

逐字输出（`/tmp/scc-ti/ext-actions.x6.log` 汇总行）：

```
  T0 compiler: 83 passed, 0 skipped
  T1 target static: 3 passed, 0 skipped
  T2 behavior: 13 passed, 0 skipped
actions.x6 exit=0
```

与期望 `83/3/13` **逐位一致**。（耗时约 11m46s，与 T-G 记录的约 12m42s 同量级；其 manifest 无 `exactly_codes`，与本改动无交互面。）

> **结论**：6 个扩展（analytics 111、presentation 77、wire 51、reporting 79、service 67、actions 83/3/13）全部 **exit=0、0 skipped**，向后兼容成立。

---

## 5. 探针与命令源码内嵌（可复现）

以下为本批全部改动要点与命令，供后续批次复现。

### 5.1 helper 源码（`internal/conformance/negativepatch.go:1052-1102`）

```go
// assertDiagnosticCodesExact fails unless every named code appears exactly the
// declared number of times. …
func assertDiagnosticCodesExact(diags []diagnostic.Diagnostic, want map[string]int) error {
	if len(want) == 0 {
		return nil
	}
	counts := map[string]int{}
	for _, diag := range diags {
		if diag.Severity == diagnostic.SeverityError {
			counts[diag.Code]++
		}
	}
	for _, code := range sortedNames(want) {
		if got := counts[code]; got != want[code] {
			return fmt.Errorf("expected %s: want %d, got %d (all: %s)",
				code, want[code], got, summarizeCodes(diags))
		}
	}
	return nil
}
```

（完整三节注释见文件：① error 级计数与两个同类断言同一码空间；② `{X:0}` ≡ `absent_codes:[X]`；③ 与 `expect_codes` 的关系——对其声明的码蕴含「存在」，不替代也不冲突。）

### 5.2 接线点

- 共享 runner `runNegativePatchCase`（`negativepatch.go:976-981`）：
  ```go
  if err := assertDiagnosticCodesExact(diagnostics, tc.exactlyCodes); err != nil {
      return err
  }
  ```
- analytics runner `RunAnalyticsNegativeCases`（`analytics.go:80-83`）：
  ```go
  if err := assertDiagnosticCodesExact(diags, tc.exactlyCodes); err != nil {
      return confError(idPrefix+"."+tc.id, fmt.Errorf("case %s: %w", tc.id, err))
  }
  ```

### 5.3 关键命令

```sh
# 构建（本批专用二进制）
mkdir -p /tmp/scc-ti && go build -o /tmp/scc-ti/scc ./cmd/scc

# 单跑 / 裸跑
/tmp/scc-ti/scc conformance --extension analytics.x6
/tmp/scc-ti/scc conformance

# 实验(ii)备份、注入所需算子
cp conformance/extensions/analytics.x6/manifest.yaml /tmp/scc-ti/manifest.yaml.orig
cp internal/conformance/analytics.go /tmp/scc-ti/analytics.go.orig

# 还原 + 校验
cp /tmp/scc-ti/manifest.yaml.orig conformance/extensions/analytics.x6/manifest.yaml
cp /tmp/scc-ti/analytics.go.orig  internal/conformance/analytics.go
shasum -a 256 internal/conformance/analytics.go conformance/extensions/analytics.x6/manifest.yaml
```

### 5.4 本批终态文件哈希（供后续批次比对）

```
09e635f7a97d11caac5f863f44c010e8d0a555238cd6446b4fbe28cfa97ed342  internal/conformance/negativepatch.go
c24e14d0a7c0028303128436113fdb6e14e5b120862d4935935fc63f17de36ce  internal/conformance/analytics.go
6ca0a7a0f77f08a5c202eebd2b66edbeb9f467f5b7b98e959c64ca8f06afa542  internal/conformance/negativepatch_test.go
404f4bfb0cba19f943d5289133d5af2cc134f6a832cb6b00f628aaaf5cacf744  conformance/extensions/analytics.x6/manifest.yaml
```

### 5.5 shell 陷阱规避

- 本机 `grep`/`sed`/`find` 被 toybox shim 劫持，故所有过滤一律用 `/usr/bin/grep` + `-E`，或优先用 Grep 工具。
- 退出码用 `cmd > file 2>&1; echo "exit=$?"` 捕获，**不用** `cmd | head && echo OK`（管道掩盖退出码）。

---

## 6. 未达成项 / 有意为之的取舍

1. **`exactly_codes` 不表达「码之间的顺序/位置」约束**。它只数每个码的**出现次数**，无法表达「PRES-044 必须出现在 PRES-045 之前」或「必须由 query[0] 触发而非 query[1]」。诊断当前不带稳定位置键可被 manifest 断言，故本批不做。
2. **`exactly_codes` 不是全称计数（exact-set）**。`{PRES-044:1}` 通过时，允许同时存在**未声明的**其它码（如 PRES-045）。要断言「恰好只有这些码」需要「全集/缺省即禁」语义，超出本批范围；缺席由 `absent_codes` 显式枚举即可（若真有此需求，是独立的「exact set」第三形状）。
3. **`neg.pres-044-bad-bucket` 的 `expect_codes` 与 `exactly_codes` 冗余，系有意保留**。本批纪律「只增不删」；`expect_codes: [PRES-044]` 与 `exactly_codes: {PRES-044: 1}` 对同一码都成立（二者都按 error 级计数，构造上不可能冲突）。冗余无害且可读性更强，已在 helper 注释中点明。
4. **无其它未达成项**：两个 runner 的 `absent_codes` 检查（T-G 成果）与 `positive_patch` 侧谓词均未改动；`neg.pres-045`/`neg.pres-046` 的既有断言行未碰。

### 逃生门复核（未触发）

- `exactly_codes` 及其它等价名字在本批前**无任何实现**（全仓 Grep：代码与 manifest 中此前零命中）。名字仅出现在**规划/裁决文档**中——`DECISION-JOURNAL.md` D-17（owner 裁决「加 `exactly_codes`」）与 `PROGRESS.md` N12、`R31-TG-negativepatch-absent.md`；即该能力是**被规划、本批首次落地**，与既有实现无命名冲突。
- 加它**不会**使任何既有 case 语义自相矛盾：仅 `neg.pres-044-bad-bucket` 新声明该键；其余 case 的 `exactlyCodes` 为 nil，helper 首行 `len(want)==0` 直接返回。
- map 形状与仓库既有 manifest 风格一致（见 §1.5），无需 owner 决策。

---

## 7. 收口

- 四实验 (i)(ii)(iii)(iv) 全部达成预期：常态绿 111、注入变红（`want 1, got 2`）、无假阳性、决定性 A/B 证明 `analytics.go` 为唯一生效点。
- 验收：`go test -count=1 ./...` 全绿；单跑 analytics.x6 = 111/0；裸跑 = 50/0；6 个扩展向后兼容全部 exit=0。
- 改动均为只增（171 insertions），未提交，`git status` 仅显示本批 4 个文件（+ 一个无关的既有未跟踪 zip）。
