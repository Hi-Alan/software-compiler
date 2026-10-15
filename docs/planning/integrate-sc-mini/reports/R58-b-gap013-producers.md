# R58-b — GAP-013 三例 v2 生产者：施工单 + 影响面（只读取证）

> 批次 `r58-b-gap013-producers` · 只读 · 主 worktree 零改动。
> 前置事实沿用 `reports/R57-neg-v2-probe.md`（实验 A，lead 已复核），不重证。
> 三个目标码：`PRES-003`(wrong-app) / `PRES-002`(wrong-entity) / `PRES-PROJ-001`(restricted-field)。
> 纪律：号位先查映射表再查码表；否定结论双手段 + 命中总数；结论强度不超证据强度。

## 0. 摘要

- 三例都能在**既有 v2 路径**上补生产者，**不需要开新号位**：两码今天已是 `StatusActive` 且各有 v1 raiser。
- 三条插入点全部落在 `runV2`（`compile.go:239`）的既有调用上：`ProjectV2`（`compile.go:355`）承载前两例，`DeriveV2FromPS`（`compile.go:314`）承载第三例。
- **影响面为零**（在"按 v1 触发条件实现"的前提下，静态阅读支持）：三处重生成入口均**无需**触发；presentation.x6 conformance 基线 = **77 checks**，不移动。
- `excluded:` 死键**独立复核成立**（双手段）；manifest **无任何真正生效的显式排除/跳过机制**。

---

## 1. 任务① 三例确切插入点

共同触达链（`internal/compile/compile.go` `runV2`，函数体 `:239`）：
`:303 LoadFromDir` → `:308-310` 致命门（仅校验 PS 自身）→ `:322 lower.Lower` → `:314 DeriveV2FromPS`
→ `:355 presentation.ProjectV2(frontend, spec)`（`if found`）。

⚠️ 关键：app 名与未知实体校验都需要**已 lower 的 `frontend`**（`tir2.Frontend`），而 `:310` 门在 Lower 之前，
故两例**不能**落在 `:308-310` 门里，只能落在 `:355` 的 `ProjectV2`。

### 1.1 `wrong-app` → `PRES-003`

- v1 唯一生产者：`internal/presentation/spec.go:344-352`（`spec.App != frontend.App.Name`，带双非空守卫）。
- v2 落点：`internal/presentation/spec_v2.go` 的 `ProjectV2`，在 `var diags` 之后（`:53` → `:59` 的 `known` 建表之前）插入。
  相邻现有代码（`spec_v2.go:49-59`）：

  ```go
  func ProjectV2(frontend *tir2.Frontend, spec *Spec) []diagnostic.Diagnostic {
      if frontend == nil || spec == nil { return nil }
      var diags []diagnostic.Diagnostic
      // ← 插入点（此处）
      known := map[string]map[string]bool{}
      for i := range frontend.Pages { ... }
  ```
- 数据可用性已核：`tir2.Frontend.App App`（`internal/tir2/frontend.go:7`）+ `App.Name`（`internal/tir2/tir2.go:97`）；
  `prespec.Spec.App`（`internal/prespec/types.go:7`）。实测 v2 golden `frontend.ir.v2.yaml:1-3` 携带 `app: {name: x6demo}`，非空。
- 触达：`compile.go:355` → `ProjectV2`；其返回 diags 已在 `compile.go:356-358` 被 `HasErrors` 致命门消费。

### 1.2 `wrong-entity` → `PRES-002`（未知实体 view）

- v1 唯一生产者：`internal/presentation/spec.go:380-383`（`!ok || !pageKinds[view.Entity][view.Kind]`，`kind=="api"` 在 `:377-379` 先行 `continue`）。
- v2 缺口根因（R57 已证）：`ProjectV2` 只遍历 `frontend.Pages`（`spec_v2.go:60,72`），**无 page 的实体从不被访问**。
- v2 落点：同一 `ProjectV2`，与 1.1 同处；须新增 `pageKinds` 表（镜像 `spec.go:355-362`）并**遍历 `spec.Views`**：
  对每个 `v.Kind != "api"` 的 view，`!pageKinds[v.Entity][v.Kind]` ⇒ 追加 `PRES-002` 错误诊断（仅发诊断、不跳过投影，IR 不变）。
- 触达：同 1.1（`compile.go:355`）。

### 1.3 `restricted-field` → `PRES-PROJ-001`

- v1 唯一生产者：`internal/projection/projection.go:218-229`（`deriveInternal` 内 `croppedSet[field]` ⇒ `PRES-PROJ-001`）。
- v2 落点：`internal/projection/psdriven.go` 的 `DeriveV2FromPS`，Pass 1 循环 `:132-139`（`viewConsumptionSet(v)` 迭代处）。
  该处**已**计算 `trimmed` 并已有 `if trimmed[name] { continue }`（`:137-139`，注释 `:135-136` 自述"拒绝由 Derive 报 PRES-PROJ-001"）。
  相邻现有代码（`psdriven.go:132-139`）：

  ```go
  for _, name := range viewConsumptionSet(v) {
      // A view consuming a field authorization refused ... contributes nothing.
      // The refusal is reported by Derive (PRES-PROJ-001); ...
      if trimmed[name] { continue }
      ...
  ```
- 需要的改动：把 `var diags []diagnostic.Diagnostic`（现于 `:272`）**上提**到 Pass 1 之前；在 `:132` 循环内，用 **`proj.CroppedSet(v.Entity)[name]`**（`entities.go:289`，= D2 角色交集裁剪集）判真 ⇒ 追加 `PRES-PROJ-001`。
  ⚠️ 必须用 `CroppedSet` 而非整体 `trimmed`：`trimmedSet`（`:323-335`）还含可见性层（`write_only`/`sensitive`），那两类**不是** `PRES-PROJ-001` 的触发面（v1 只用 `croppedSet`）。
- key set 不变：被裁字段早已被 `:137` 排除，仅新增诊断，不改变 `ListKeys/GetKeys` ⇒ 产物不变。
- 触达：`compile.go:314` `DeriveV2FromPS(check.Capability, spec)`；返回 diags 在 `compile.go:318-321` 被 `HasErrors` 致命门消费。
- 前置事实引用（`R57-negative-probe`）：唯一生产者 `projection.go:220`；`psdriven.go:135` 注释自述"reported by Derive" —— 与本次读码一致。

---

## 2. 任务② 诊断码号位登记状态

**先映射表，后码表；两者都要报。**

- **映射表**（`docs/planning/integrate-sc-mini/code-mapping.md` §4.12 `:303`）：左列为 **sc-mini 码**、右列为**父项目码**。
  - `:309` 命中 `PRES-003` —— 但那是 **sc-mini 的 PRES-003**（含义 "view.entity is not a declared entity"），映射到父项目 `PRES-002`。**父项目自己的 `PRES-003`（"wrong app / slot ceiling"）在映射表里没有对应行。**
  - `PRES-PROJ-001` 在映射表中**零命中**（§4.12 全表 `PRES-001..` 行内无此码，另有 §4.13 `PRES-WIRE-*`）。它是父项目自有 DP 族码，不经 sc-mini 映射表登记。
  - 复核手段：Grep `PRES-PROJ-00[1-8]` on code-mapping.md = 0 命中（总命中 0）。
- **码表**（`internal/diagnostic/codes.go`）：
  - `:240` `PRES-003` → **StatusActive**，Meaning "bound to the wrong app or a slot ceiling is exceeded"；已有 raiser `spec.go:346`（Grep `"PRES-003"` 非测试生产点 = 1 处）。
  - `:241` `PRES-PROJ-001` → **StatusActive**，Meaning "a restricted field is requested by the presentation"；已有 raiser `projection.go:220`（非测试生产点 = 1 处）。
  - 结论：**两码今天都是 Active 且各有 raiser ⇒ 不需要任何 Reserved→Active 翻转**。
- **`internal/diagnostic/analysis_codes_test.go:154` 的约束力**：
  该测试（`TestActiveAnalysisCodesHaveARaisingSite`）**只作用于 analysis-track 码**，判定模式 `analysisCodePrefix + 0(?:3[3-9]|4[0-7]|6[1-6]|8[69])`（`:34-37`）外加 `WIRE-014`（`:42`）。
  - `PRES-003`（`PRES-0` 后接 `03`）**不匹配**该模式；`PRES-PROJ-001`（`PRES-P` 开头）也**不匹配**。
  - 故该测试的"Reserved 码不得有 raiser"翻转要求，**对这两个码零影响**。派发单所述"Reserved→Active 翻转强制要求"在本例**不成立**（前提偏差，如实登记）。
  - 另一条通用约束 `codes_lockstep_test.go:83`（`TestEveryCodeLiteralIsRegistered`）只要求字面量**已登记**；两码已登记 ⇒ 新增 raiser 合规。
- **"故意留空、禁补"记录**：`codes.go:251-252` —— `PRES-067` 故意不认领号位，⛔ 不得补空。与本案两码无关，但取证命中，列为纪律旁证。

---

## 3. 任务③ 影响面（按"会拖拽谁"清点）

**重生成入口仅有且仅有三类**（`S3A3_REGEN_V2IR` / `R9B1_REGEN_V2CONF` / `R17_REGEN_PS_NARROW`，见 `internal/compile/v2_ir_test.go:62`、`internal/conformance/v2_conformance_golden_test.go:44`、`internal/lower/ps_narrow_list_columns_golden_test.go:70`）。

**结论：三者均无需重生成；conformance 计数不移动。** 依据（静态阅读 + 一次基线实测）：

1. **全树只有 3 个 `presentation.yaml`**（`/usr/bin/find . -name presentation.yaml`，排除 `docs/`）：
   `conformance/extensions/presentation.x6/input/`、`examples/crm/`、`internal/lower/testdata/ps-narrow-list-columns/input/`。
   - x6 input：PS `app: x6demo` == BIR `app.name: x6demo`（`input/business.ir.yaml:3`）；views 只引用 `Customer`（有 page）；**不消费 `ssn`**（`ssn` 受限但无 view 消费，`input/presentation.yaml:9-34`）⇒ 三码全不触发。
   - `examples/crm`：PS `app: crm` == BIR `app.name: crm`；**无 `field-security`/`readable_by`**（Grep = 0 命中）⇒ 无裁剪集，`PRES-PROJ-001` 不触发。
   - ps-narrow：PS `app: psnarrow` == BIR `app.name: psnarrow`；**无 field-security**（Grep = 0 命中）⇒ 同上。
2. **诊断不进 golden 产物**：三处 golden 只逐字节比较 `backend.ir.v2.yaml` / `frontend.ir.v2.yaml` / `data.projection.yaml`
   （`v2_ir_test.go:86`、`ps_narrow...:35`、`v2_conformance_golden_test.go:65`）。三生产者只发诊断、不改 IR（1.3 已证 key set 不变），
   且不改变任何候选样本的 compile 成败 ⇒ 三 golden 逐字节不变。
3. r9b1 的 3 例（level-1/quote-to-cash、level-2/lifecycle、level-2/unit-conversion）**无 presentation.yaml** ⇒ 生产者在 v2 下不可达。
4. **conformance 计数**：`internal/conformance/runner.go` 的 `runPresentationNegativeCases` 是对**字面量切片**（`:879-890`，10 条）循环，
   每例一次 `recordPass("x6.negative."+name)`（`:923`）；且断言对象是 `compile.LowerOnly`（`:912`，**v1 路径**）。
   ⇒ 新增 v2 生产者**不触及**这 10 例的路径与该切片长度，`recordPass` 计数**恒为 10 不变**。
5. 其余 `pipeline: v2` 的 manifest 用例（wire.x6 / service.x6 / reporting.x6）**均无 PS 输入**（第 1 点）⇒ 三码在 v2 conformance 中不可达。
6. **presentation.x6 全部 `negative_patch`/`positive_patch` 已显式 `pipeline: v1`**（`manifest.yaml:9-17` 及每例；`:65,96,136,173,203,251,289,318,355,390`）⇒ 不受 v2 生产者影响。

**基线实测（一次）**：`regress.sh conformance presentation.x6` → PASS，`checks: 77`，T0 `77 passed, 0 skipped`
（日志 `/tmp/scc-regress/r58b/log-74488/conformance.log:2,81`）。这是"当前计数"，作为改动后对比锚点。

⛔ 结论强度声明：「无需重生成」是在**"生产者按 v1 触发条件实现"**前提下由静态阅读支持的（非全量复跑证明）；
若实现越界（如用整体 `trimmed` 发 `PRES-PROJ-001`，把 `write_only`/`sensitive` 也算进去），则可能误伤，须以 §5 施工单的精确条件为准。

---

## 4. 任务④ `excluded:` 死键复核（独立）

**结构体定义**：`internal/conformance/negativepatch.go:138-141`

```go
type extensionManifest struct {
    Extension string         `yaml:"extension"`
    Tests     []manifestTest `yaml:"tests"`
}
```
**仅两个键。** 加载走 `yaml.Unmarshal(body, &manifest)`（`:229-232`，另 `:899`），**非严格**（无 `KnownFields(true)`）
⇒ 未知顶层键 `excluded:` **被静默忽略**，既不报错也不生效。

**双手段否定复核**：
1. 结构体字段读（上）：无 `Excluded` 字段。
2. Grep `yaml:"excluded"` 全树 Go 源码 = **0 命中**（手段二）。
3. 补充：`manifestTest.Status`（`:45`）在 `negativepatch.go` 内**仅出现于该行声明**（Grep `Status|status` = 1 命中，即声明本身）⇒ 逐测试 `status:` **也无读者**。
   顶部 `presentation.x6/manifest.yaml:5 status: executable` 同属未解析键。
4. `loadNegativePatchCases`（`:894`）只按 `entry.Type != testTypeNegativePatch`（`:906`）路由；`testTypeNegative`（`:26`）全树**无使用**。

**是否存在其他"真正生效"的显式排除/跳过机制？——否（对本案 x6.negative 而言）。**
- 现存 `excluded: []` 实测：`presentation.x6/manifest.yaml:424`。它已在树中、套件照跑 77 checks ⇒ 键存在且零效果。
- 唯一真正改变"跑不跑"的杠杆是 **runner.go 的 Go 内联切片**（`:879-890`）/ `:912` 的 `LowerOnly` 调用，属**代码改动**，不是 manifest 机制。
- target-layer 的 `required: false` + `recordSkip`（`targetlayer.go`）是"工具缺失则跳过"的**第三态**，与"逐案显式豁免"不同面，且不覆盖 x6.negative。

**可运行验证**（证明非空 `excluded:` 也不生效）：
在隔离副本内把 `presentation.x6/manifest.yaml:424` 改成 `excluded: [presentation.compose_column]`，重跑
`regress.sh conformance presentation.x6` —— 预期仍 `checks: 77`（该 id 仍被 `generated_target` 路径执行），即键被完全忽略。
（本次为只读取证，未在副本执行；方法为可直接照跑的指令。）

---

## 5. 任务⑤ 两条可执行施工单

### 路线 A — 补生产者（≤10 行）

1. `internal/presentation/spec_v2.go` `ProjectV2`：在 `var diags`（`:53`）后加 app 比对，镜像 `spec.go:344-352`（守卫 `spec.App != "" && frontend.App.Name != ""`），产 `PRES-003`。
2. 同函数：新增 `pageKinds`（遍历 `frontend.Pages`，镜像 `spec.go:355-362`）；遍历 `spec.Views`，`Kind=="api"` 跳过，`!pageKinds[v.Entity][v.Kind]` 产 `PRES-002`（镜像 `spec.go:380-383`）。
3. `internal/projection/psdriven.go` `DeriveV2FromPS`：把 `diags` 声明（`:272`）上提到 Pass 1 前；在 `:132` 循环内，`proj.CroppedSet(v.Entity)[name]` 判真 ⇒ 产 `PRES-PROJ-001`（镜像 `projection.go:218-229`）。
4. ⛔ 三码全部复用既有 Active 号位，**不开新号位**（§2）；诊断仅追加、不改 IR 与 key set。
5. 验证：`regress.sh test ./internal/presentation ./internal/projection ./internal/compile ./internal/conformance`，再 `regress.sh conformance presentation.x6`（应仍 77）。
6. 若本批同时关闭 GAP-013：把 `runner.go:912` 的 `compile.LowerOnly(caseDir)` 改指 v2 入口，仅对 x6.negative 10 例；此时 3 例应从"静默/异码"转为期望码。

### 路线 B — 显式排除（≤10 行）

1. 事实：直接写 `excluded:` 无效（§4）——`extensionManifest` 无字段 + 非严格 Unmarshal。
2. 有效替代须**同时**做两件事，否则是"只给人看的登记"（`runner.go:865-871` 已明令禁止）：
   (a) 让机制真生效：`negativepatch.go:138` 加 `Excluded []string \`yaml:"excluded"\``，并在 `runPresentationNegativeCases` 前按 id 过滤；
   (b) 补一条测试断言"被排除 id 不在 `recordPass` 集合"（防"变绿但变空"）。
3. 代价：会**减少** `recordPass` 计数（x6.negative 由 10 降为 10−N），须同步更新任何计数基线并登记豁免理由。
4. ⛔ 仅改 YAML 不改 Go（路线 B 的快捷版）= 无效，等同于路线 A 的不作为。
5. 若选 B，建议在 `gap.md` GAP-013 与 `PROGRESS.md` 登记"哪些 id 被显式排除 + 理由"，并保留 `runner.go:857-877` 的"删 v1 必变红"事实陈述。

---

## 6. 未完成 / 不确定项

- **未做全量复跑验证**：§3 的"无需重生成"是**静态阅读**结论（枚举 3 个 PS 文件 + 诊断不进 golden + 切片固定），未在隔离副本里"先加生产者再 regen 对比"。若要闭合到"必然"，需在 `/tmp/r58b` 副本实施路线 A 并逐 golden `git diff`（本次受只读/预算约束未做）。
- **未在副本执行 §4 的可运行验证**：`excluded: [<非空>]` 的 77→77 实测未跑，仅给出可照跑指令；结论由结构定义 + 0 命中标签支撑。
- **`examples/crm` 与 ps-narrow 是否触发 `PRES-PROJ-001` 仅按"无 field-security"推断**：两文件 Grep `field-security|readable_by|writable_by|sensitive|write_only` 均 0 命中（已核），故无裁剪集；未逐字节读全文件另证。
- **派发单前提偏差**：§2 所述"`analysis_codes_test.go:154` 的 Reserved→Active 翻转强制要求"实际**不作用于**这两码（模式不匹配 + 已是 Active）；已如实登记，未按该前提给结论。
- **映射表命名碰撞**：§4.12 左列 `PRES-003` 是 sc-mini 码（父项 `PRES-002`），与父项目自有 `PRES-003`（wrong-app）**同号不同义**；本报告已在 §2 显式区分，供 owner 决策时避免误读。

（取证手段：Read + Grep 工具 + `/usr/bin/grep -E`；一次 `regress.sh conformance presentation.x6`，日志只读摘要行。）
