# R6-1 · `authz-prohibited-guard` — `prohibited` 在所有 v2 backend target 上的覆盖核验

> 派发依据：`docs/planning/integrate-sc-mini/R6-dispatch.md` §3 R6-1
> 基线：`integrate/sc-mini` @ `6badef2`（lead 已提交的 prohibited 移植）
> 独占文件域：`internal/render/v2/**_test.go`、本报告

## 0. 结论摘要（先说结果）

| 判据 | 状态 | 结论 |
|---|---|---|
| 1. 每个 backend target 都注册 `constraints.prohibited` | ❌ **未通过** | **`gin.v2` 未注册**，该target 无法渲染任何含字段级授权裁剪的应用 |
| 2. laravel.v2 / laravel-cap.v2 产物行恰为 `'ssn' => ['prohibited'],` | ✅ 通过 | 两个 target 的Store/Update Request 均逐字命中，不含 `nullable` |
| 3. 反向证有牙 | ✅ 通过 | 删 `laravel.v2` 的键 ⇒ 两个测试的 laravel 子测试同时变红；已还原 |
| 4. `gin.v2` / `vue*.v2` 是否需要处理 | ✅ 已判定 | `gin.v2` **需要且缺失**（阻塞）；`vue*.v2` 不需要（依据见 §4） |

**本批最重要的一条发现：`prohibited` 移植不完整。** lead 在 `6badef2` 只覆盖了
`laravel.v2` 与 `laravel-cap.v2`，**漏掉了 `gin.v2`** —— 而 gin 是第四套官方 backend
target（`conformance/targets.yaml` 的 `crm-gin` 条目，`required: true`）。

⇒ **`6badef2` 引入了一处回归**：在它之前，被裁字段走 `continue`（静默跳过），
gin 能编译（行为错但不崩）；在它之后，lowering 对被裁字段发 `prohibited`，
gin 的 `constraints:` 表里没有这个键 ⇒ **整个编译直接失败**。
这不是「能力缺失」，是「目标 target 从能编译变成不能编译」。

> **本批未修复该缺口**：`templates/gin.v2/overlays/registry.yaml` 与
> `templates/gin.v2/overlays/constraints/prohibited.rule.jet` 均在 R6-1 的
> ⛔ hard 禁止之外（禁止改任何 `registry.yaml` / `.jet`）。已在 §5 给出确切修法，
> 交由持有该文件域的批次执行。

## 1. 交付物

**唯一新增文件**：`internal/render/v2/prohibited_target_test.go`（3 个测试）

| 测试 | 判据 | 作用 |
|---|---|---|
| `TestEveryBackendTargetRegistersProhibited` | 1 | 遍历所有官方 backend v2 target，断言 `constraints.prohibited` 已注册且所指文件存在 |
| `TestProhibitedFieldCarriesNoNullableRule` | 1+2 | 对所有 backend target 渲染产物，断言被裁字段行**恰为** `'ssn' => ['prohibited'],` |
| `TestFrontendTargetsNeedNoConstraintTable` | 4 | 记录 frontend target 不需要该片段的**可检事实**，使豁免不是沉默略过 |

未改任何生产代码、`.jet`、`registry.yaml`（判据 3 的临时改动已还原，见 §3.3）。

### 1.1 为什么用 `Discover`/`DiscoverBackends` 而不是 `filepath.Glob`

派发单判据 1 写的是 `filepath.Glob(root/*/overlays/registry.yaml)`（v1 侧的做法）。
v2 侧改用 `DiscoverBackends`（`internal/render/v2/discover.go:46`），理由：

- `Discover` 就是**编译器自己的 target 发现入口**（`internal/compile` 调它），
  断言与生产路径同源，不会出现「测试枚举的 target 集 ≠ 编译器实际用的集」；
- v2 的 target 目录名带 `.v2` 后缀、manifest 名是 `target.v2.yaml`（`target.go:59`
  注释说明这是为了与 v1 发现隔离）。`Glob` 需要在测试里重复实现这套「只认`.v2`
  且 kind==backend」的规则 —— 那是把生产逻辑抄一份，抄错了测试还会绿；
- `DiscoverBackends` 顺带按 manifest 的 `kind` 过滤，不需要测试自己判backend。

覆盖面等价且更严：实测枚举出 **3 个 backend**（`gin` / `laravel` / `laravel-cap`）
与 **2 个 frontend**（`vue-tdesign` / `vue-cap`），合计 5 个 v2 target，与派发单
所列一致。

## 2. 判据 1 — 每个 backend target 都注册 `constraints.prohibited`

### 2.1 证据

```
--- FAIL: TestEveryBackendTargetRegistersProhibited (0.00s)
    --- FAIL: TestEveryBackendTargetRegistersProhibited/gin (0.00s)
        backend target gin registers no constraints.prohibited fragment
        (constraints: [conditional_required enum exists integer numeric
         required string unique]). The lowering emits a `prohibited`
        constraint for every authorization-cropped field, so this target
        cannot render such an application.
    --- PASS: TestEveryBackendTargetRegistersProhibited/laravel (0.00s)
    --- PASS: TestEveryBackendTargetRegistersProhibited/laravel-cap (0.00s)
```

独立取证（不走测试，直接看文件）：

- `templates/gin.v2/overlays/registry.yaml:66-74` — `constraints:` 段共 8 个键
  （`numeric` / `required` / `string` / `enum` / `integer` / `exists` / `unique` /
  `conditional_required`），**无 `prohibited`**；
- `templates/laravel.v2/overlays/registry.yaml:78` 与
  `templates/laravel-cap.v2/overlays/registry.yaml:86` — 有 `prohibited: constraints/prohibited.rule.jet`。

全仓 `Grep prohibited` 复核（命中仅 4 处registry/片段文件，全在 laravel系）：
`templates/{laravel,laravel-cap}{,.v2}/overlays/registry.yaml` +
各自的 `constraints/prohibited.rule.jet`。**`gin.v2` 零命中。**

### 2.2 端到端复现（编译级，非测试级）

```
$ go run ./cmd/scc compile conformance/extensions/presentation.x6/input \
    --pipeline v2 -o /tmp/r6-1-gin -templates templates --backend gin --frontend vue-tdesign
compile failed: entity Customer: field ssn: overlays/registry.yaml:
  constraints.prohibited is not registered; add a constraints.prohibited entry
  (registered: conditional_required, enum, exists, integer, numeric, required, string, unique)
exit status 1
```

同一个输入换成 laravel 后端即成功（§3.2 产物取证），故这是 **target 专属缺口**，
不是输入或lowering 的问题。

### 2.3 为什么既有闸门没抓到（这是最值得记的一条）

lead 在 `6badef2` 跑的五包回归全 `PASS`，`conformance` 包也绿。原因：

- `internal/render/v2/pipeline_test.go:254` 的
  `TestBuildFieldRulesRejectsUnhandledConstraintKind` 用的是 **fixture target**
  （`writeFixtureTarget` 造的临时目录），它断言的是「未注册会报错」——
  这是**负向**断言，**恰好**是 gin 的现状，所以它对 gin 永远是绿的。
  缺的正是 v1 那条**正向遍历**断言：`每个官方 target 都注册了`。
- `conformance` 包绿是因为 `conformance/targets.yaml` 里gin 配的样例是
  `examples/crm`，而 **`examples/crm` 不声明任何字段级授权**：
  - 方法1：`grep -rn "readable_by" examples/crm/` → **零命中**；
  - 方法2：`grep -rniE "authz|visible_fields|field_authoriz" examples/crm/`
    → 仅命中 `examples/crm` 之外的路径，crm 自身零命中；
  - 对照：`conformance/extensions/presentation.x6/input/business.ir.yaml:18`
    有 `- { field: ssn, readable_by: [finance] }` —— 这才是产生 `prohibited` 的输入。

⇒ **`crm-gin` 这条 `required: true` 的条目，其样例永远走不到被裁字段那条分支。**
这是典型的「闸门是绿的，但它是瞎的」（与 `gap.md` GAP-006 / GAP-008 同型）。

> 与 GAP-008 的区别要说清：GAP-008 登记的是 gin **T2 行为层不执行**。
> 本条是 gin **T1 编译层对一类输入直接失败**，GAP-008 里**没有**覆盖它
> （已 `Grep "prohibited\|gin" gap.md` 复核，GAP-008 全篇不含 `prohibited`）。

## 3. 判据 2 + 判据 3 — laravel 系的产物断言与反向证

### 3.1 判据 2 证据（两个 target × 两个 Request）

```
    --- PASS: TestProhibitedFieldCarriesNoNullableRule/laravel (0.02s)
    --- PASS: TestProhibitedFieldCarriesNoNullableRule/laravel-cap (0.02s)
    --- FAIL: TestProhibitedFieldCarriesNoNullableRule/gin (0.01s)
```

断言读的是**渲染出的文件行**（`ssnRuleLine` 逐行提取 `'ssn' =>` 那一行并
`TrimSpace`），要求**逐字等于** `'ssn' => ['prohibited'],`。
不是子串匹配 —— `'ssn' => ['nullable', 'prohibited'],` 会红。

实跑产出的 `laravel.v2` `StoreCustomerRequest.php` 片段（test 内实渲染）：

```php
    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:255'],
            'ssn' => ['prohibited'],
        ];
    }
```

对照组`name` 行可见 `'nullable'` 只在该有的地方出现，被裁字段行没有它。

> lead 在派发单 §2 给的实跑证据用的是 `conformance/extensions/presentation.x6/input`
> 走完整 compile；我这条测试走的是**渲染器直接入口**（`New` + `RenderBackend`），
> 两者都覆盖 `laravel.v2` 与 `laravel-cap.v2`，互为独立通道。

### 3.2 判据 3 反向证（做完已还原）

**做法**：用 Edit 工具把 `templates/laravel.v2/overlays/registry.yaml:74-78`
（含注释的 4 行 + `prohibited:` 键）整段替换为注释掉的形式。

**结果**：

```
--- FAIL: TestEveryBackendTargetRegistersProhibited (0.00s)
    --- FAIL: TestEveryBackendTargetRegistersProhibited/laravel (0.00s)   ← 新红
    --- PASS: TestEveryBackendTargetRegistersProhibited/laravel-cap (0.00s)
--- FAIL: TestProhibitedFieldCarriesNoNullableRule (0.05s)
    --- FAIL: TestProhibitedFieldCarriesNoNullableRule/laravel (0.02s)     ← 新红
    --- PASS: TestProhibitedFieldCarriesNoNullableRule/laravel-cap (0.02s)
```

**有牙，且是两个测试各自独立地红**：
- 判据 1 的测试红在「键不存在」（`registers no constraints.prohibited fragment`）；
- 判据 2 的测试红在「渲染失败」（`constraints.prohibited is not registered`）。

`laravel-cap` 保持绿，说明红的确实是被我改的那一个 target，不是环境问题。

**还原**（用 Edit 工具，未用 `sed -i`，按派发单 §4.4 的 macOS 陷阱要求）：

```
$ git diff --stat -- templates/
（空）
$ git status --short -- templates/
（空）
```

⇒ `templates/` 与 `6badef2` **逐字节一致**，临时改动无残留。

### 3.3 回归（还原后）

```
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test \
    ./internal/render/v2 ./internal/lower ./internal/compile ./internal/conformance
  FAIL  ./internal/render/v2   ← 仅本批新增的 2 条 gin 断言，见下
  PASS  ./internal/lower
  PASS  ./internal/compile
  PASS  ./internal/conformance
```

`render/v2` 的失败面已用 `go test -v ... | grep '^--- FAIL'` 逐条核过，
**只有 2 条**，全是本批新增测试的 gin 子测试：

```
--- FAIL: TestEveryBackendTargetRegistersProhibited
--- FAIL: TestProhibitedFieldCarriesNoNullableRule
```

既有的 `pipeline_test.go` / `composite_test.go` 等测试**无一失败**
（`TestFrontendTargetsNeedNoConstraintTable` 通过）。
⇒ 这不是「我把包跑红了」，是「闸门如实报出了 `6badef2` 引入的缺口」。

## 4. 判据 4 — `gin.v2` / `vue*.v2` 是否需要对应处理

### 4.1 `gin.v2`：需要，且当前缺失（阻塞 A 批）

**三条依据**：

1. **它消费同一个视图**。`templates/gin.v2/overlays/validation.go.jet` 的
   `{{- range .StoreRules }}` / `{{- range .UpdateRules }}` 读的就是
   `buildFieldRules` 的产物，而 `internal/render/v2/context.go:450-455` 对
   **每个** endpoint 无条件调用 `buildFieldRules`（无 target 分支、无 kind 判断）。
2. **它已注册其它 8 个 kind**。`registry.yaml:66-74` 的 `constraints:` 表是完整的
   闭集（8 个 kind），唯独少 `prohibited` —— 这不是「gin 不做校验」的设计选择，
   是**一张已经建好的表漏了一个成员**。gin 的校验能力与 laravel 完全对等。
3. **实测编译失败**（§2.2），且失败信息点名 `constraints.prohibited`。

**语义对照**（为什么 gin 不能照抄 laravel 的片段）：laravel 的片段体是
`'prohibited'` —— 一个 Laravel 框架自带的校验规则名。而 gin's 片段体是**自己拼的Go 表达式**
（`required.rule.jet` = `scc.Checks(scc.Required)`，
`string.rule.jet` = `scc.Checks(scc.StringVal({{ .Max }}))`），
需要一个 `templates/gin.v2/skeleton/scc/validate.go` 里的检查函数。
已核：gin skeleton 现有导出检查为 `Required` / `StringVal` / `IntegerVal` /
`NumericVal` / `EnumVal` / `ExistsVal` / `UniqueVal` / `RequiredWhen`
（`validate.go:129-241`），**没有 `Prohibited`**。

⇒ 修 gin 需要**两个文件**（registry 键 + Go 侧检查函数），不是一行。
详见 §5。

### 4.2 `vue*.v2` / `vue-cap.v2`：不需要，依据如下（非沉默略过）

三条**互相独立**的依据：

1. **代码路径**。`constraints` 是 backend 词汇表的唯一读者是 `buildFieldRules`
   （`context_fragments.go:174`），它的唯一调用点是 `buildEntityContexts`
   （`context.go:450,453`）。而 `RenderFrontend`（`pipeline.go:242`）走的是
   `buildFrontendAppContext` / `buildFrontendAPIContexts` / `buildFrontendPageContexts`
   —— **从不调用 `buildEntityContexts`**。前端渲染根本不经过约束解析。
2. **文件事实**。`Grep "^[a-z_]+:"` 扫两个 frontend registry 的顶层段：
   `vue.v2` = `version` / `overlays` / `widgets` / `field_init` / `field_setup` /
   `field_mount` / `icons` / `labels` / `action_mounts`；`vue-cap.v2` 同型。
   **两个都没有 `constraints:` 段**。
3. **测试把它钉住**。`TestFrontendTargetsNeedNoConstraintTable` 断言
   `len(reg.Constraints) == 0`，并给出理由：frontend registry 声明的任何
   `constraints` 条目都是**死值**（没有任何 frontend 模板能消费它）。
   ⇒ 这条测试会在「有人给 frontend 加了 constraints 表却没人用」时变红。

⇒豁免是**被断言保护的事实**，不是「懒得管」。

## 5. 建议修法（交出文件域，未执行）

修 `gin.v2` 需要两个文件，都在 R6-1 的 ⛔ 禁止清单上，故本批不动：

1. `templates/gin.v2/overlays/registry.yaml` — `constraints:` 段加
   `prohibited: constraints/prohibited.rule.jet`
2. 两个新文件/改动：
   - `templates/gin.v2/overlays/constraints/prohibited.rule.jet` — 片段体，
     按 gin 的 Go 拼写，形如 `scc.Checks(scc.Prohibited)`
   - `templates/gin.v2/skeleton/scc/validate.go` — 导出 `Prohibited` 检查，
     语义为「该键必须不存在」（对齐 `Required` 的
     `func Check` 签名 `func(_ *sql.DB, _ map[string]any, field string, value any) error`）

**修完后本批的两条测试会自动转绿**（无需改测试）——
这正是判据 1/2 的设计意图：它们断言的是 target 的注册事实，不是当前状态。

⚠️ 按派发单 §2 的教训：`.jet` 改动**必须实跑一次渲染验证**，
不能只看测试绿（Go template 无 `and` 函数，嵌套 if 写法是唯一正确写法）。

## 6. 对 A 批（R6-2）的影响

- **A 批（`--pipeline` 默认翻 v2）本身不引入新风险**：它只是改默认值，
  gin 的编译失败在 `6badef2` 就已经存在，翻默认只是让它更早被撞见。
- 但 **`crm-gin` 条目（`required: true`）在 v2 默认下会因样例变更而变红**的风险存在：
  一旦有样例给 gin 配了字段级授权，编译即失败。
- 建议 lead 在放行 A 批前，先处置 gin 缺口（或明确登记为新 GAP）。

## 7. 纪律自查

| 项 | 状态 |
|---|---|
| 改生产 `.go` / `.jet` / `registry.yaml` | ❌ 未改（判据 3 临时改动已还原，`git diff -- templates/` 为空） |
| 改 `internal/pass` / `internal/tir` / `internal/render/pipeline` | ❌ 未碰 |
| 改 `conformance/targets.yaml` / `targetlayer.go` | ❌ 未碰 |
| 跑容器 | ❌ 未跑 |
| `git add -A` / `--amend` / `git checkout --` 对照实验 | ❌ 均未使用 |
| 回归方式 | ✅ 只用 `regress.sh test`，只读一行摘要 |
| 提交方式 | 逐个 `git add <file>`，提交前核 `git status --short` |

**未完成项（如实声明）**：
- **判据 1 未通过**，原因是 `gin.v2` 缺注册，修复需改本批禁止触碰的文件。
- 除此之外，四条判据均已取证。