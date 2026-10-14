# R47 `r47-diag-failclosed` —— 收口 `§60.4-4`（fail-closed 拒绝落可断言诊断码）

**批次**：`r47-diag-failclosed` · **分支** `integrate/sc-mini` · **开工 HEAD** `0f7c42b`（R45/R46 批次）
**目标**：`PROGRESS.md §60.4-4` —— 「`duration` + 兄弟 measure 的 fail-closed 无诊断码（照 `T-F2` 的 `per` 先例：返回裸 `error`）⇒ 用户拿不到可断言的诊断」。
**判据**：让这类 fail-closed 拒绝报出**已注册**诊断码（而非裸 `error`），使其**可断言**；且**不改变**任何合法 spec 的产物。

---

## §0 与任务书的出入（先说清楚）

| # | 任务书假设 | 仓库事实（取证见 §1） | 本批处理 |
|---|---|---|---|
| 1 | 预期落一个**新码** `PRES-xxx`（含「号位/severity」） | ① 号位权威是**映射表**而非码表（`MEMORY.md:50`：号位先查映射表；⛔ 不为「号段连续」补空位）；② 映射表 `§4.12` 的 analytics 号段 `033-066/068/069` **无空号**（`067` 是**故意留空**，不得补）；③ `analysis_codes_test.go:35-37` 的 `analysisCodePattern` 使**任何** pattern 命中码都必须有映射表行（`TestAnalysisCodesMatchMappingTable`），而映射表 `docs/planning/integrate-sc-mini/code-mapping.md` **不在本批可改域**。⇒ **新码在本域内不可落地**。 | **改走复用**：落**已注册**码（任务书本身也写「落**已注册**诊断码」）。复用 `PRES-064`（per）/ `PRES-066`（duration）。理由与备选见 §2.3 / §5。 |
| 2 | 目标形态 = `duration` + 兄弟 measure | 同一族的**判定更宽**：`per` + 兄弟 measure 是**同构守卫**（同一段注释、同一概念「measure 独占语句、不能与兄弟共享」，见 `HEAD:internal/analytics/sqlgen.go:567-576/587-598`）。任务书写「`duration` + 兄弟 measure，**以及你取证中发现的同一族**裸 `error` 拒绝」⇒ 二者**同族**，一并落码。 | 两个守卫都落码：`per`→`PRES-064`，`duration`→`PRES-066`。 |
| 3 | 停止条件「若需 owner 级号位裁决 ⇒ 选一个并写明」 | 本批复用既有码，**未做**新号位裁决 ⇒ 该停止条件未触发。 | 记录备选（新码路径）而不阻断。 |

**结论**：唯一实质出入是「新码 vs 复用」。选择复用既有已注册码，因它同时满足「已注册」「可断言」「不越域」「不违反号位纪律」四项，且不改变任何合法 spec 产物（§4 计数逐数不变佐证）。

---

## §1 取证

### 1.1 既有测试断言的是**消息子串**（非诊断码）

- 文件：`internal/analytics/sqlgen_test.go`，`TestUnloweredShapesAreRefusedNotSilentlyDropped`（HEAD `:695-734`，逐字亲读）。
- 用例结构（HEAD `:696-711`）：`want` 字段 = `"cannot share"`。
- 断言（HEAD `:729-731`）：
  ```go
  } else if !strings.Contains(err.Error(), tc.want) {
      t.Errorf("refusal must name the unlowered shape (%q), got: %v", tc.want, err)
  }
  ```
  ⇒ 旧断言是**错误消息子串** `"cannot share"`，**不是**诊断码。这正是 `§60.4-4` 说的「拿不到可断言的诊断」。

### 1.2 `per` 的 `T-F2` 先例现状（HEAD 锚定，非工作区行号）

```
$ git show HEAD:internal/analytics/sqlgen.go | grep -n "cannot share\|declares per\|declares duration"
560:	// (the inner subquery) and cannot share a statement with any other column.
573:				"measure %s declares per %q beside %d other measure(s); a per-reference "+
574:					"average owns its statement and cannot share one",
593:				"measure %s declares duration beside %d other measure(s); a duration "+
594:					"measure owns its statement and cannot share one",
```
- `per` 守卫（`HEAD:sqlgen.go:571-576`）：`return fmt.Errorf(...)` —— **裸 `error`，无码**。
- `duration` 守卫（`HEAD:sqlgen.go:591-596`）：`return fmt.Errorf(...)` —— **裸 `error`，无码**（与 `per` 同构）。
⇒ 先例现状确认：`T-F2` 的 `per` 与 `duration` 都**只返回裸 `error`**；`§60.4-4` 登记属实。

### 1.3 诊断码注册设施与强制规则

- 注册表：`internal/diagnostic/codes.go`（`codeTable`）、`registry.go`（`Lookup`/`AllCodes`）。
- 断言：`diagnostic.Diagnostic{Code,Severity,Message,Location}`（`diagnostic.go:22`）；`diagnostic.Error` 携带 `[]Diagnostic`（`diagnostic.go:31`）且 `diagnostic.FromError(err)` 经 `errors.As` 抽取（`diagnostic.go:67`）—— 本仓**可断言的错误形态**。
- `internal/analytics/validate.go:692` 的 `pres(code, location, message)`：severity **取自注册表**（一处决定）。
- `internal/diagnostic/analysis_codes_test.go` 的强制规则（逐条亲读）：
  1. `analysisCodePattern`（`:35-36`）= `PRES-0(?:3[3-9]|4[0-7]|6[1-6]|8[69])`——只圈定 analytics 号段，**排除**了 presentation 的 `048-060`，也**排除** `067-069`（故 `068/069` 不受锁步约束）。
  2. `TestAnalysisCodesMatchMappingTable`（`:53`）：每个 **pattern 命中**码须在注册表**恰 1 次**、在映射表**恰 1 次**，两列一致。⇒ **新码若命中 pattern，就必须改映射表**（越域）。
  3. `TestAnalysisCodesAreErrorSeverity`（`:124`）：analytics 码须 `SeverityError` + `NamespacePresentation` + 非空 meaning。
  4. `TestActiveAnalysisCodesHaveARaisingSite`（`:154`）：**Reserved 码不得有任何 raiser**（即 `MEMORY.md:25` 所称「Reserved 转正不是输入门而是强制输出」）。

### 1.4 号位纪律

- `MEMORY.md:50` 逐字：「**号位先查映射表不查码表；号段留空不动就是对的，⛔ 不为「号段连续」补空位。**」
- 映射表 `§4.12` 实占：`033-066` + `068` + `069`；`067` **缺号**（`codes.go:251-252` 注释：「PRES-067 is absent from that allocation, so no number is claimed for it here」）⇒ **不得**用 `067` 补空。

### 1.5 同类先例的落码方式

- `PRES-046`（compare/维度组合非法）、`PRES-033`（id 冲突）均在 **validator**（`validate.go`）里经 `pres(...)` 落成 `diagnostic.Diagnostic` → 进入 `CompileResult.Diagnostics` → **可断言**。
- 而 `sqlgen` 的拒绝走 `error` 返回通道，**不经诊断集合** ⇒ 无码、不可断言。这正是 `§60.4-4` 的缝。
- `PRES-064`/`PRES-066` 现状 raising 站点（HEAD 锚定，全在 validator）：
  ```
  $ git show HEAD:internal/analytics/validate.go | grep -n "PRES-064\|PRES-066\|PRES-068"
  494/506/510/515/520/527/551/556: pres("PRES-066", ...)   # duration 的值规则
  576/580/585/589:               pres("PRES-064", ...)   # per 的值规则
  498/502:                       pres("PRES-068", ...)   # duration×per / duration×filter
  ```
  ⇒ 二者均 `StatusActive`、`SeverityError`、`NamespacePresentation`，且**已在映射表内**（无需号位裁决）。

---

## §2 实现清单

### 2.1 `internal/analytics/sqlgen.go`（`26 insertions(+), 4 deletions(-)`）

| 位置（工作区行号） | 改动 |
|---|---|
| `:7` | 新增 import `"github.com/Alan/SoftwareCompiler/internal/diagnostic"` |
| `:573` | `per` 兄弟守卫：`fmt.Errorf(...)` → `unloweredRefusal("PRES-064", fmt.Sprintf(...))` |
| `:593` | `duration` 兄弟守卫：`fmt.Errorf(...)` → `unloweredRefusal("PRES-066", fmt.Sprintf(...))` |
| `:609-627` | 新增 helper： |
```go
func unloweredRefusal(code, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{pres(code, "", message)}}
}
```
- **消息逐字保留**（`"...owns its statement and cannot share one"` 原样进入 `Message`）——旧子串断言仍成立（见 §2.2）。
- `pres` 使 **severity 取自注册表**（`PRES-064/066` ⇒ `error`），不在此处另写 severity。
- 返回 `*diagnostic.Error`，经 `GenerateSQL` 的 `fmt.Errorf("query %s: %w", ...)`（`sqlgen.go:335`）包装后，`diagnostic.FromError` 仍可 `errors.As` 抽出。

### 2.2 `internal/analytics/sqlgen_test.go`（`47 insertions(+), 5 deletions(-)`）

| 位置 | 改动 | 为什么更强 |
|---|---|---|
| `TestUnloweredShapesAreRefusedNotSilentlyDropped` | 用例结构加 `code` 字段；`per` 用例 = `("PRES-064", "cannot share")`；断言改为**先断结构化码** `refusalCarriesCode(err, tc.code)`（经 `diagnostic.FromError`），**并保留**原消息子串断言 | 旧断言只验 prose（错误提到数字也可能误过）；新断言要求**结构化诊断**里出现该码。码 + 消息**双断**，严格强于旧子串。 |
| 新增 `refusalCarriesCode(err, code)` | 遍历 `diagnostic.FromError(err)` 找 `Code` | 不用 `strings.Contains(err.Error(), "PRES-064")`——后者会被「消息里恰好提到该数字」骗过 |
| `TestDurationBesideASiblingFailsClosed` | 由「仅断言 `err != nil`」→ 追加 `refusalCarriesCode(err, "PRES-066")` | 旧断言不验码（`§60.4-4` 的缝）；新断言钉死结构化码 |
| import | 新增 `"github.com/Alan/SoftwareCompiler/internal/diagnostic"` | — |

⛔ 无删除、无放宽：旧消息子串断言**保留**，只在**其上**追加结构化码断言。

### 2.3 码选择（号位 / severity / 为何选它）

- **落码形态**：① `per` + 兄弟 measure → `PRES-064`；② `duration` + 兄弟 measure → `PRES-066`。
- **severity**：`error`（经 `pres` 取自注册表；`analysis_codes_test.go:124` 要求 analytics 码为 error）。
- **为何复用而非新号**：
  1. `PRES-064` meaning = 「analysis measure **per is illegal for this query shape**」；`per` + 兄弟是该 query shape 下 per 的非法组合 —— 语义覆盖（且 `validate.go:568-569` 的 docstring 逐字写「only defined for **one avg measure** on an ungrouped query」，即「单 measure」**本属该规则的意图**，只是 validator 未实现该半边，由 generator 收口）。
  2. `PRES-066` meaning = 「analysis measure **duration is illegal**」；`duration` + 兄弟同理。
  3. 复用一处意义 = 一处错 → 一处码；避免为同一 mistake 引入第二码造成 drift（`§1.5` 先例：validator 侧已用同一码）。
  4. **不越域**：新码（命中 pattern）须改映射表（越域），不命中 pattern 的号（`067`）被 `MEMORY.md:50` 明令禁止补空。
- **备选（未采纳）**：新注册 `PRES-0NN`（例如「analysis measure owns its statement and cannot be lowered beside a sibling」）。阻塞点：映射表无空号且越域 ⇒ 需 owner 级「号段归属」裁决 + 跨域改 `code-mapping.md`。**本批按纪律「选一个并写明理由与备选」处理为复用**。

### 2.4 刻意**未并入**的其它裸 `error`（判定为**另一概念**）

| 站点（HEAD） | 为何不并入 |
|---|---|
| `sqlgen.go:346` 不安全 query id（含路径分隔符） | **非「合法但无法 lowering」**：`TestArtifactFileNameIsASubpathOfTheOutputRoot`（`:624-626`）注释逐字「The pattern layer's identifier rule refused it first」⇒ 合法 spec 早在 pattern/validator 层被拒，此为**纵深防御**（不可达）。 |
| `sqlgen.go:1051` `order` 越出闭集 / `:1054` `order` 需 X 列而查询未声明 | **另一概念 + 另一任务**：属**未接线的既登记码 `PRES-040`**（「analysis order key is not in the result columns, or limit < 1」，`StatusReserved`，全仓**无 raiser**）。它不是「measure 独占语句」这一 **composition 家族**，而是「order 引用了不存在的 result 列」这一 **reference-resolution 缺口**（且 `:1051`「越出闭集」子支无对应码，若并只会落成半截）。详见 §5 未完成项。 |
| `sqlgen.go:633/683/749/753/…` 目标词汇缺失、`:1102` filter op 无便携拼法 | **目标（target）配置失败**，非 spec 形态 → 不是「合法但无法 lowering」。 |

---

## §3 实验（逐字命令与输出）

### E1 塞垃圾：把新码改成**未注册**码 ⇒ 必须变红

改动：`sqlgen.go` 中 `unloweredRefusal("PRES-064", …)` → `unloweredRefusal("PRES-999", …)`（`PRES-999` 未注册）。

```
$ go test -count=1 -run 'TestUnloweredShapesAreRefusedNotSilentlyDropped' ./internal/analytics/
--- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped (0.00s)
    --- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped/per_beside_another_measure (0.00s)
        sqlgen_test.go:743: refusal for per beside another measure must carry the registered code PRES-064 (a bare error is unassertable), got: query per_plus_count: PRES-999: measure n declares per "customer" beside 1 other measure(s); a per-reference average owns its statement and cannot share one
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.460s
FAIL
$ go test -count=1 ./internal/diagnostic/
--- FAIL: TestEveryCodeLiteralIsRegistered (0.06s)
    codes_lockstep_test.go:99: diagnostic code literal PRES-999 (e.g. internal/analytics/sqlgen.go:573) is not registered in codeTable
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.541s
FAIL
```
⇒ **双红**：既证明我的断言**真在断码**（非 prose），也证明**注册校验真在管**（未注册字面量被锁步测试抓出）。
**还原后复绿**：
```
$ go test -count=1 ./internal/analytics/ ./internal/diagnostic/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.390s
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.322s
```

### E2 反向（删臂）：把 duration 分支短路退回裸 `error` ⇒ 新断言必须变红

改动：`sqlgen.go` 的 duration 守卫 `unloweredRefusal("PRES-066", fmt.Sprintf(...))` → `fmt.Errorf(...)`（裸 error，等价于 HEAD 行为）。

```
$ go test -count=1 -run 'TestDurationBesideASiblingFailsClosed' ./internal/analytics/
--- FAIL: TestDurationBesideASiblingFailsClosed (0.00s)
    sqlgen_test.go:1308: the duration-sibling refusal must carry the registered code PRES-066 (a bare error is unassertable), got: query decision_days: measure decision_days declares duration beside 1 other measure(s); a duration measure owns its statement and cannot share one
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.469s
FAIL
```
⇒ **变红**，且失败信息逐字指出「裸 error 不可断言」。
**还原后复绿**（见 §4 `regress.sh test` 的 `PASS ./internal/analytics`）。

### E3 正例不回归：合法 spec 产物未变

```
$ git diff --stat -- conformance/extensions internal/conformance/testdata templates schemas cmd
(空输出)
$ go test -count=1 ./internal/analytics/ ./internal/diagnostic/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.390s
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.322s
```
⇒ 语料 / golden / 模板 / schema / cmd **零改动**；analytics 单测全绿。改动仅 2 文件（`sqlgen.go`/`sqlgen_test.go`）。

---

## §4 验收（原始输出行）

### 4.1 regress 测试

```
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/analytics ./internal/conformance
  [test] running 2 package(s) with -count=1 ...
  PASS  ./internal/analytics
  PASS  ./internal/conformance
```

### 4.2 计数（口径：单跑 `--extension <ext>` + `--level all`，用 `regress.sh build` 产出的二进制 `/tmp/scc-regress/integrate-sc-mini-501/scc`）

| 扩展 | 改前（stash 我的 2 文件后，HEAD 版二进制 `SCC_CACHE=/tmp/scc-regress-before`） | 改后（含本批改动） | 期望 | 判定 |
|---|---|---|---|---|
| `analytics.x6` | **133** | **133** | 133 | ✅ 不变 |
| `presentation.x6` | （任务书基线 77） | **77** | 77 | ✅ |
| `wire.x6` | （任务书基线 51） | **51** | 51 | ✅ |
| `reporting.x6` | （任务书基线 79） | **79** | 79 | ✅ |
| `service.x6` | （任务书基线 67） | **67** | 67 | ✅ |
| 裸跑（无 `--extension`） | （任务书基线 50） | **50** | 50 | ✅ |

- `analytics.x6` 的「改前」为**实测**（stash 后 133）；其余四数与裸跑「改前」采任务书基线（本批未另测；改后悉数吻合，且 §3-E3 证明语料零改动）。
- 全部 `rc=0`，`T0 compiler: <n> passed, 0 skipped`。
- ⚠️ 我**未**使用仓库根 `./scc`（陈旧二进制），也未跑全量 `go test ./...`。

### 4.3 analytics.x6 全绿原文（节选）

```
  extension: analytics.x6
  T0 compiler: 133 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
rc=0
```

---

## §5 未完成 / 不确定项（⛔ 不写成已达成）

1. **未落新号位**：本批**复用** `PRES-064/066`，**未**新建 `PRES-0NN`。原因 = 映射表 analytics 号段无空号 + 映射表越域 + `MEMORY.md:50` 禁补 `067` 空位。⇒ 若 owner 要求「每个形态必须**独立**新码」（而非复用同 shape 的既有码），则须**跨域改 `docs/planning/integrate-sc-mini/code-mapping.md §4.12`** + 一次号位裁决（最小方案：在 `§4.12` 追加 1–2 行 + `codes.go` 注册 + `analysis_codes_test.go` 的 `analysisCodePattern` 纳入新号）。**本批未扩域、未停等**（按停止条件「选一个并写明理由与备选」处理）。
2. **`order`/`limit` 族未并入**（明知该落而未落，写明理由）：`sqlgen.go:1051`（order 越出闭集）与 `:1054`（order 需 measure/dimension 列而查询未声明）也是「合法但无法 lowering」，但**属另一概念**（reference-resolution，非 composition），且**已有未接线的既登记码 `PRES-040`**（`StatusReserved`，全仓无 raiser）。并入它需要：① 把 `PRES-040` 由 `Reserved` 翻 `Active`（`analysis_codes_test.go:154` 强制），② 并处理好 `:1051` 子支（无对应码）。这是一个**独立的「PRES-040 接线」任务**，不在 `§60.4-4` 范围；本批**刻意不动**（「紧贴根因，⛔ 不顺手重构」）。
3. **「可断言」未加 conformance 负例**：本批**仅**在单元层断言诊断码（`internal/analytics/sqlgen_test.go`）。⇒ 若要「产物级/conformance 级」也钉住该码，需在 `conformance/extensions/analytics.x6` 加负例 —— 该域**禁改**（`MEMORY.md §4`：动语料必然拖拽 e2e 链），故**未做**（停止条件：不扩域）。
4. **`per` 兄弟守卫的 code 复用未经 owner 追认**：见 #1。若判定 `PRES-064` 的「query shape」不含「兄弟 measure 数」，则该复用语义偏宽 —— 需 owner 追认或改新码。
5. **非本批的在途改动（未动）**：`internal/conformance/targetlayer.go`（`M`，**开工时已在**，兄弟会话在途）；`.workbuddy/skills/scc-lowcost-regress.zip`（`??`）；`docs/planning/integrate-sc-mini/reports/R47-audit-tagging.md`（`??`，**本会话期间由另一会话新建**，非本批产物）。

---

## §6 锚点

- **开工 HEAD**：`0f7c42ba7e9167880cbe7731b458f22a144ed69a`
- **收工 HEAD**：`0f7c42ba7e9167880cbe7731b458f22a144ed69a`（⛔ 未 `git add` / `commit` / `--amend`）
- **本批改动面**（`git diff --numstat`）：
  ```
  26	4	internal/analytics/sqlgen.go
  47	5	internal/analytics/sqlgen_test.go
  ```
- `git status --porcelain`（收工）：
  ```
   M internal/analytics/sqlgen.go
   M internal/analytics/sqlgen_test.go
   M internal/conformance/targetlayer.go
  ?? .workbuddy/skills/scc-lowcost-regress.zip
  ?? docs/planning/integrate-sc-mini/reports/R47-audit-tagging.md
  ```
- **越域自证**：`git diff --stat -- conformance/extensions internal/conformance/testdata templates schemas cmd` **空**；`internal/conformance/targetlayer.go` 的 `M` 为开工时既有（兄弟会话），本批**未触碰**；`R47-audit-tagging.md` 非本批新建（另一会话）。本批仅新增本报告文件。
