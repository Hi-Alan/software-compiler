# R55 — `PROGRESS.md §3 #6` 取证：PS 引用校验基准（`page.Fields` vs 实体字段集）

**批次**：`r55-pres002-basis`（只读取证；主 worktree 除本报告外零写入、零提交）
**取证锚点（HEAD）**：`07d8d02`（`git log --oneline -1` 自取，取证全程）
**报告落盘时 HEAD**：`071afce`（兄弟提交 `d2a4583` + `071afce` 期间推进；经 `git diff --stat 07d8d02 071afce -- internal/presentation/spec.go internal/presentation/spec_v2.go internal/compile/compile.go` 复核为**空**，且三文件 sha256 在两提交间逐一相等 ⇒ 下文全部 `文件:行号` 锚点在两个 SHA 上均成立）
**性质**：⛔ 本报告**不裁决**「哪个基准为准」——那是 owner 的裁决；本报告只出证据。

---

## 0. 结论先行

1. **两基准确实不同，且分歧严格限于「form 视图的字段校验」**：
   - **v1**（`internal/presentation/spec.go` `Project`）：form 字段校验基准 = **`known[view.Entity]`**，即**该实体全部页面的字段/列名并集**（实体级）。
   - **v2**（`internal/presentation/spec_v2.go` `ProjectV2` → `projectFormV2`）：form 字段校验基准 = **该 form 页自己的 `page.Fields`**（页级）。
   - ⚠️ 纠正 `PROGRESS.md` 的措辞范围：v2 的**compose 列**部分校验同样用 `known[entity]`（与 v1 同基准）；v2 的**普通列**部分**反而比 v1 更松**（v1 报错、v2 静默跳过）。分歧**只**发生在 form 字段一处。

2. **形式「该页不含但实体有」在已提交语料中命中 0 例**（两种独立手段复验，命中总数 0；目录见 §2）。

3. **实测（非推断）两轨行为截然相反**：同一最小输入下
   - v1 `presentation.Project`：**校验通过（0 诊断）**，随后在 `projectForm` 里**把零值 `tir.PageField{}` 注入页 Fields**（实测第三个字段 `name="" label="" type=""`）。
   - v2 `ProjectV2`：报 `PRES-002`（×2）并 **fail-closed**，`FrontendV2 == nil`。

4. **关键反直觉发现（对 owner 裁决有直接影响）**：该形态在 **v1 的完整 CLI 管线里同样构建失败**——伪造的空名字段会被渲染器当成 `field_init.`（空类型）而报错，v1 `exit=1`。即：**不存在「v1 能端到端交付、v2 却拒绝」的输入**；v1 只是在 `Project` 单点"通过"，代价是把空字段塞进 IR 并让下游以**误导性的 render 错误**失败（"报错但报错了地方"）。

5. 故 §3 #6 的表述「v2 报 `PRES-002` 而 v1 会通过（并伪造零值）」在**校验层**成立，但在**端到端层**需修正为：**两轨都不产出该输入**，差别是 v2 在校验层响亮报 `PRES-002`，v1 在校验层静默伪造、在渲染层以 `field_init.` 报错。

---

## 1. 两个基准的精确代码位置与语义

### 1.1 v1 —— 基准 = 实体级并集 `known[view.Entity]`

`internal/presentation/spec.go:354-369`（构造；逐字）：

```go
	known := map[string]map[string]bool{}
	pageKinds := map[string]map[string]bool{}
	for i := range frontend.Pages {
		p := &frontend.Pages[i]
		if known[p.Entity] == nil {
			known[p.Entity] = map[string]bool{}
			pageKinds[p.Entity] = map[string]bool{}
		}
		pageKinds[p.Entity][p.Kind] = true
		for _, f := range p.Fields {
			known[p.Entity][f.Name] = true
		}
		for _, c := range p.Columns {
			known[p.Entity][c.Name] = true
		}
	}
```

`internal/presentation/spec.go:380`（取值）+ `:385-389`（form 字段校验；逐字）：

```go
		fields, ok := known[view.Entity]
```
```go
		for _, field := range EffectiveFormFields(view) {
			if !fields[field] {
				diags = append(diags, diagnostic.Diagnostic{Code: "PRES-002", ..., Message: fmt.Sprintf("form view %q references unknown field %q", view.ID, field), ...})
			}
		}
```

**语义**：`known[E]` = **E 的所有页面**（list + form + …）的 `Fields[].Name` ∪ `Columns[].Name`。因此「一个 form 视图引用了 E 的**另一页**才出现的字段」在 v1 下**合法通过**。

> ⚠️ 锚点漂移：`PROGRESS.md §3 #6 / §70.5 #1` 写的 `spec.go:377 known[view.Entity]`，当前文件 `:377` 实为 `if view.Kind == "api" { continue }`；取值语句在 `:380`。`§70.4` 写的 `spec.go:374-400` 与 `spec.go:387`（消息）与当前一致。

### 1.2 v2 —— 基准 = 页级 `page.Fields`（仅 form 路径）

`internal/presentation/spec_v2.go:172-194`（`projectFormV2`；逐字节选）：

```go
func projectFormV2(page *tir2.Page, view *View) []diagnostic.Diagnostic {
	byName := make(map[string]tir2.PageField, len(page.Fields))
	for _, field := range page.Fields {
		byName[field.Name] = field
	}
	names := EffectiveFormFields(*view)
	var diags []diagnostic.Diagnostic
	ordered := make([]tir2.PageField, 0, len(names))
	for _, name := range names {
		field, ok := byName[name]
		if !ok {
			diags = append(diags, diagnostic.Diagnostic{
				Code: "PRES-002", Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("form view %q references unknown field %q", view.ID, name),
				...
			})
			continue
		}
		ordered = append(ordered, field)
	}
	page.Fields = ordered
```

**语义**：基准 = **本 form 页的 `page.Fields`**（`spec_v2.go:173-176`），非实体级。名字不在本页即 `PRES-002` 并 skip（fail-closed）。

### 1.3 范围纠正：分歧只在 form 字段

| 路径 | v1 基准 | v2 基准 | 是否分歧 |
|---|---|---|---|
| form 字段（`EffectiveFormFields`） | `known[view.Entity]`（实体级）`spec.go:385` | 本页 `page.Fields` `spec_v2.go:173-191` | **是**（v2 更严） |
| compose 列的 parts | `known[view.Entity]`（实体级）`spec.go:390-396` | `known[page.Entity]`（实体级）`spec_v2.go:79` 传入 + `:122` | 否（同基准） |
| 普通列（label/emphasis） | `known[view.Entity]`，未命中即 **报错** `spec.go:397-399` | 本页 `page.Columns`，未命中即 **静默跳过** `spec_v2.go:147` | **是**（v2 更松） |

（普通列的"更松"为**有意设计**，`spec_v2.go:103-111` 逐字注释解释："a perfectly legal entity field may simply not be on the page… Failing closed would turn a legitimate 'column not shown here' into a false error."）

### 1.4 接线点

- v1：`internal/compile/compile.go:672` `diagnostics = append(diagnostics, presentation.Project(frontend, spec)...)`（在 `runPasses` 内，Lower 之后；有错即 `return … &diagnostic.Error{…}`，`:673-675`）。
- v2：`internal/compile/compile.go:355` `check.Diagnostics = append(check.Diagnostics, presentation.ProjectV2(frontend, spec)...)`，紧随 `:356-358` `if diagnostic.HasErrors(...) { return … }`（镜像 R18 门禁）。

---

## 2. 语料枚举：形式「该页不含但实体有」有无真实实例

### 2.1 检索口径（两处来源都扫）

- **来源①** 已提交的 PS 文件：`Glob **/presentation.yaml` ⇒ **3 个**：
  - `examples/crm/presentation.yaml`
  - `conformance/extensions/presentation.x6/input/presentation.yaml`
  - `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml`
- **来源②** 测试文件内联 PS：对 `*_test.go` 检索写入 `presentation.yaml` / 内联 `kind: form` 的 PS 规格（Grep 工具，`kind:\s*form` + `presentation.yaml` 写入点）。命中并逐一读原文：
  - `internal/compile/v2_ps_reference_test.go:32-40`（`psUnknownFormField`，字段 `ghost`）
  - `internal/compile/psapionly_regression_test.go:181-241`（`TestAPIKind*`，仅 api/list）
  - `internal/conformance/presentation_x6_ps_independence_test.go:266-333`（`stageNarrowingInput`，form 仅消费 `[name]`）
  - `internal/conformance/closedset_test.go:32-40`（`plainListView`，仅 list）
  - `internal/presentation/spec_test.go`（`sampleFrontend()` + 各 case，form 页与 list 页字段集相同）
  - 结构体级（非 YAML）`Kind: "form"`：`internal/projection/*_test.go`、`internal/render/v2/*`（DP/渲染单测，不喂 `Project`/`ProjectV2` 页 Fields）
  - `` internal/conformance/negativepatch_test.go:207-217`` 的 `kind: form` 是 patch-op 文档，非编译输入

### 2.2 结果（命中总数 = 0）

**判定手段 A（动态，权威）**：v2 的 `projectFormV2` **当且仅当**「form 字段不在本页 `page.Fields`」时报 `PRES-002`。故「v2 编译干净」⇔「该 form 视图无任何越页字段」⇔ 无本形态。对 3 个已提交 PS 目录逐一实跑 v2（隔离 worktree，`07d8d02`）：

```
examples/crm                                     v2 err=<nil> pres002=0
conformance/extensions/presentation.x6/input     v2 err=<nil> pres002=0
internal/lower/testdata/ps-narrow-list-columns/input  v2 err=<nil> pres002=0
```

**判定手段 B（动态，独立）**：同 3 目录实跑 **v1** `runPasses`，统计 form 页中 `Name==""` 的伪造字段：

```
examples/crm                                     v1 err=<nil> pres002=0 forgedZeroFields=0
conformance/extensions/presentation.x6/input     v1 err=<nil> pres002=0 forgedZeroFields=0
internal/lower/testdata/ps-narrow-list-columns/input  v1 err=<nil> pres002=0 forgedZeroFields=0
```

**手段 C（静态 + 回归兜底）**：v2 相关包测试全绿 ⇒ 无任何**内联** PS 触发 v2 的 form `PRES-002`。在隔离 worktree（`07d8d02`）实跑：

```
ok  internal/compile  internal/presentation  internal/lower  internal/projection  internal/projection/wire
ok  internal/conformance -run 'TestPresentationX6V2ReadsPS|TestV2NarrowsToTheDeclaredKeys|...'
```
（若任一内联 PS 含越页 form 字段，v2 必报 `PRES-002` 而变红。）

**命中性质**：命中 0 ⇒ 无所谓合法实例 / 负例。**唯一**在源码中出现「引用实体存在但页可能不含的字段」的相关形态是**故意写错的负例**：`internal/compile/v2_ps_reference_test.go` 的 `ghost`（**实体级都不含**，非本形态）、`conformance/.../negative/wrong-bir-field.yaml`（`missing`，实体级也不含）与 `.../negative/restricted-field.yaml`（`ssn`，被 field-security 裁剪，v1-only 负例）。

---

## 3. 实测两轨行为（⛔ 实跑，非推断）

**最小输入**（`/tmp/r55-pres002-crm`，由 `examples/crm` 复制后改两处）：
- `business.ir.yaml` — Customer 增 `list_columns: [name, phone, level]`、`form_fields: [name, phone]`（`level` **只在**列表页出现，**不在** form 页）。
- `presentation.yaml` — `customer.form.default` 沿用 groups `[{basic:[name,phone]},{extra:[level]}]` ⇒ `EffectiveFormFields = [name, phone, level]`。

即：`level ∈ known[Customer]`（实体级有）但 `level ∉ Customer form 页 page.Fields`（该页不含）——**正是本形态**。

### 3.1 A 轨：v1（`runPasses`，v1 管线核心，含 `presentation.Project`）

```
v1 runPasses err=<nil>                       # 无任何错误
v1 diag  (none)                              # 0 诊断（无 PRES-002）
v1 Customer form page: 3 fields
  v1 field[0] name="name"  label="名称" type="string"
  v1 field[1] name="phone" label="电话" type="string"
  v1 field[2] name=""      label=""     type=""     # ⟵ 伪造零值 tir.PageField{}
（两种 form 页各一份：create 与 edit 均被注入）
```

⇒ **v1 校验通过 + 向页 Fields 注入零值字段**（`level` 在 `byName` 中不存在，取 map 零值）。

### 3.2 B 轨：v2（`runV2`，默认管线）

```
v2 runV2 err=PRES-002 at customer.form.default: form view "customer.form.default" references unknown field "level"; PRES-002 at customer.form.default: ... (×2)
v2 diag code=PRES-002 sev=error msg=form view "customer.form.default" references unknown field "level"   (×2)
v2 FrontendV2 == nil                         # fail-closed，无产物
```

### 3.3 CLI 端到端（`scc`，`regress.sh build` 出的二进制；工作目录 = 主 repo 根）

| 输入 | 管线 | 退出码 | 诊断/报错 |
|---|---|---|---|
| `/tmp/r55-pres002-crm` | `v2`（默认） | **1** | `compile failed: PRES-002 at customer.form.default: form view "customer.form.default" references unknown field "level"`（×2） |
| `/tmp/r55-pres002-crm` | `v1`（`--pipeline v1`） | **1** | `compile failed: vue-tdesign render: target.yaml: steps[1].id=crud … scc overlay: field_init.: not registered in templates/vue/overlays/registry.yaml …` |
| 对照：`/tmp/r55-crm-ctl`（同 BIR，PS **不**引用 `level`） | `v1` | **0** | — |
| 对照：`examples/crm`（未改） | `v1` | **0** | — |
| 对照：`examples/crm`（未改） | `v2` | **0** | — |

**产物中是否出现伪造零值**：
- v2 无产物（fail-closed）。
- v1 CLI **未能发布 IR**（render 阶段失败，staging 被清理）⇒ 端口层看不到伪造字段；**但伪造字段确实存在于内存 IR 中**，由 §3.1 的直接探测证明，且**正是它**导致 v1 render 报 `field_init.`（空类型）——对照行（PS 去掉 `level`）`exit=0` 证实该报错由伪造字段引起，而非 BIR 改动。

---

## 4. fail-closed 的代价：会拒绝哪些既有合法输入？

**实测结论：在已提交语料中，v2 的 `page.Fields` 基准命中 0 例**（§2，三种手段，命中总数 0），即当前**不拒绝任何既有输入**。

**检索口径与命中总数**（否定性结论的两种独立手段 + 总数）：
- 手段 A：3 个已提交 PS 目录 v2 `PRES-002` 计数 = **0**。
- 手段 B：同 3 目录 v1 `forgedZeroFields` 计数 = **0**。
- 手段 C：v2 相关包测试全绿（内联 PS 全扫）。
- 来源覆盖：① `**/presentation.yaml`（3 个）② `*_test.go` 内联 PS。

**须并入裁决的附带事实（对"代价"的修正）**：本形态下的输入在 **v1 完整 CLI 管线同样无法构建**（§3.3，`field_init.` render 错误 ⇒ `exit=1`）。因此就"端到端能交付的合法输入"而言，v2 的 fail-closed **并未拒绝任何 v1 能成功交付的输入**；v1 的"通过"仅止于 `presentation.Project` 单点。

**代价的**理论**边界**（供 owner 权衡，非实测）：任何「form 视图消费的字段落在 `list_columns \ form_fields`（或落在实体级并集但不在本页）」的 PS，v2 一律 `PRES-002`。这类 PS 的**意图**（"让表单显示一个 BIR 未放进 `form_fields` 的字段"）若被 owner 判为合法，则正确做法应是**扩展 form 页字段**（真正的投影），而非 v1 的**伪造零值**——本报告不裁决此点。

---

## 5. v1 伪造零值的证据点

- **写入点**：`internal/presentation/spec.go:466`（`projectForm` 内；逐字）：

  ```go
  	names := EffectiveFormFields(*view)
  	ordered := make([]tir.PageField, 0, len(names))
  	for _, name := range names {
  		ordered = append(ordered, byName[name])   // :466  ← 未命中即取 map 零值
  	}
  	page.Fields = ordered
  ```
  其中 `byName` 由 `internal/presentation/spec.go:459-462` 从**本页 `page.Fields`** 构建：

  ```go
  	byName := make(map[string]tir.PageField, len(page.Fields))
  	for _, field := range page.Fields {
  		byName[field.Name] = field
  	}
  ```

- **触发条件**：`name ∈ EffectiveFormFields(view)` 且 `name ∉ {f.Name | f ∈ page.Fields}`。
- **放行条件（为何 v1 不报错）**：`internal/presentation/spec.go:385-389` 的校验基准是 `known[view.Entity]`（实体级并集，`:354-369`），故只要该字段在**实体任一页**出现即 `fields[field]==true`，不触发 `PRES-002`，随即进入 `projectForm` 执行 `:466`。
- **零值语义**：`tir.PageField` 为结构体，零值 = `{Name:"", Label:"", Type:"", Required:false, …}`；实测产物见 §3.1。
- **后果**：`internal/pass/lower.go` 之后的下游（渲染）把空 `Type` 当作未注册的 `field_init.`（§3.3）。v2 侧的对应注释已逐字承认此风险（`internal/presentation/spec_v2.go:40-46`："an unknown name would otherwise splice a zero-valued field (empty Name) into the IR with no diagnostic at all: exactly the 'error that does not error' this repo forbids (R24-A precedent)"）。

---

## 6. 待 owner 裁决（⛔ 本报告不裁决）

1. **基准选择**：form 视图字段校验应以 **`page.Fields`（v2，页级/fail-closed）** 还是 **`known[view.Entity]`（v1，实体级）** 为准？
   - 相关证据：页级会拒绝"引用实体存在但本页不含字段"的 PS（§3.2）；实体级会放行并伪造零值（§3.1/§5），且该伪造在 v1 端到端会渲染失败（§3.3）。
2. （副产物，登记供裁决参考）**普通列路径的不对称**：v2 对"列不在本页"静默跳过，v1 报 `PRES-002`（§1.3）。这是 v2 **比 v1 更松**的一处，与 #6 的"v2 更严"方向相反，是否需要统一口径由 owner 定。

---

## 7. 未完成 / 不可判定项

- ⛔ **未裁决基准**（§6，非本批职责）。
- **未穷举"未来/外部"输入**：§2 只覆盖本仓库**已提交**语料 + 测试内联 PS；仓库外输入（如兄弟仓 `sc-mini` 的 PS、用户自建 PS）不在检索面内 ⇒ §4 的"0 例"仅对本仓已提交面成立。
- **未比对兄弟仓 `sc-mini` 的基准**：本批限定本仓 `integrate-sc-mini`；跨仓基准异同未查。
- **未评估 DP 侧基准**（`PRES-PROJ-002` / `PRES-PROJ-001` 对 api/form 的实体级校验）：与 #6 为相邻但不同的校验面，未纳入。
- **v1 CLI 产物中"伪造零值"未能直接落盘观察**：v1 因 render 失败未发布 IR；该断言由 `runPasses` 内存态探测（§3.1）+ 对照实验（§3.3）双证，非静态推断，但**未**从 v1 CLI 的磁盘产物直接读到伪造字段。

---

## 8. 锚点

- **取证 HEAD**：`07d8d02`（`git log --oneline -1` 自取）。
- **报告落盘 HEAD**：`071afce`；`07d8d02..071afce` 间新增 `d2a4583`、`071afce` 两提交，`spec.go` / `spec_v2.go` / `compile.go` 三者**字节不变**（`git diff --stat` 空；sha256 逐一相等，`spec.go=7a0d35e7…`、`spec_v2.go=27204854…`）。
- ⚠️ 兄弟会话在途 `internal/conformance/targetlayer.go` 全程 `M`，**未触碰、未提交**；本次取证仅新增本报告文件。
- 取证手段：`git worktree add --detach /tmp/scc-r55-pres002 HEAD`（用毕 `git worktree remove --force`）；`regress.sh build`（`SCC_CACHE=/tmp/scc-regress/r55-pres002-basis`）；临时输入 `/tmp/r55-pres002-crm`、对照 `/tmp/r55-crm-ctl`。⛔ 未使用仓库根陈旧 `./scc`。

| 锚点 | 内容 |
|---|---|
| `internal/presentation/spec.go:354-369` | v1 `known`（实体级并集）构造 |
| `internal/presentation/spec.go:380` | `fields, ok := known[view.Entity]` |
| `internal/presentation/spec.go:385-389` | v1 form 字段校验（基准 = 实体级） |
| `internal/presentation/spec.go:390-396` / `:397-399` | v1 compose / 普通列校验 |
| `internal/presentation/spec.go:459-462` | v1 `byName` ← 本页 `page.Fields` |
| `internal/presentation/spec.go:466` | **v1 伪造零值写入点** |
| `internal/presentation/spec_v2.go:59-71` | v2 `known`（实体级并集，与 v1 同） |
| `internal/presentation/spec_v2.go:79` | v2 compose 校验传入 `known[page.Entity]` |
| `internal/presentation/spec_v2.go:112-157` | `projectListColumnsV2`（普通列静默跳过语义） |
| `internal/presentation/spec_v2.go:172-194` | **v2 `projectFormV2`（基准 = `page.Fields`，fail-closed）** |
| `internal/compile/compile.go:355-358` | v2 接线 + `HasErrors` fail-closed |
| `internal/compile/compile.go:672-675` | v1 接线（`presentation.Project`） |
| `internal/pass/lower.go:217-231` / `:232-…` | 页 `Columns` ← `ListColumns`；页 `Fields` ← `FormFields`（本形态的来源） |
