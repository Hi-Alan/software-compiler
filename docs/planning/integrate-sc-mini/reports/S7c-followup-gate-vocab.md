# S7c 后续修复批：action gate 的模型类名与 CEL 标量归 target 词汇表

修复「第 6 例架构违规」：`internal/render/v2/context_actions.go` 把 Laravel 的形态固化在 Go 里。

- 提交：`f54b8fd` fix(actiongate): 闸门模型类名与 CEL 标量归 target 词汇表
- 分支：`integrate/sc-mini`

## 1. 判据与结论

本项目最高优先级约束：**编译器不认识业务，也不认识 target**。判据是「这个决定换个 target 会变吗？会 ⇒ 必须归 target 词汇表」。

闸门运行时注册表（RFC-0020 §11）要拼出两个名字：

| 名字 | 旧位置 | 换个 target 会变吗 |
|---|---|---|
| 闸门解析目标行用的类名 | Go 常量 `"App\Models\" + entity` | 会（gin 没有 PHP 命名空间） |
| 每个声明类型的 CEL 强制转换标量 | Go 函数 `celPHPScalar` | 会（Go 的 `int64` ≠ PHP 的 `int`） |

两条都是「会变」，所以都必须进 `target.v2.yaml`。

### 改前 / 改后对照

| 位置 | 改前 | 改后 | 变成哪个 target 键 |
|---|---|---|---|
| `context_actions.go:167` | `Model: "App\\Models\\" + shape.Entity,` | `Model: model,`，model 来自 `r.Target.ActionModelClass(shape.Entity)` | `action.model_class` |
| `context_actions.go:209` | `Value: celPHPScalar(f.Type)` | `Value: scalar`，scalar 来自 `r.Target.CelScalar(f.Type)` | `action.cel_types` |
| `context_actions.go:88`（注释） | `// ... field → PHP scalar map ...` | `// ... field → language scalar map ...`（PHP 字样删除） | — |
| `context_actions.go:388-398` | `func celPHPScalar(...)` 整个函数 | **删除** | — |
| `target.go` | 无 | `ActionDesc{ModelClass, CelTypes}` + `ActionModelClass()` / `CelScalar()` + 加载期校验 | — |
| `context_actions.go:140` | `func buildActionGates(...) []ActionGateView` | 返回 `([]ActionGateView, error)`，调用点 `buildAppContext` 透传 | — |

## 2. 三套 target 各自的声明

### `templates/laravel.v2/target.v2.yaml` 与 `templates/laravel-cap.v2/target.v2.yaml`

两份内容相同（两个 target 是同一门语言）：

```yaml
action:
  model_class: "App\\Models\\{entity}"
  cel_types:
    id: int
    string: string
    enum: string
    reference: string
    integer: int
    boolean: bool
    principal: string
    timestamp: string
    decimal: string
    money: string
    quantity: string
    bigint: int
```

### `templates/gin.v2/target.v2.yaml`

```yaml
action:
  model_class: "{entity}"
  cel_types:
    id: int64
    string: string
    enum: string
    reference: int64
    integer: int64
    boolean: bool
    principal: string
    timestamp: string
    decimal: int64
    money: int64
    quantity: int64
    bigint: int64
```

**gin 为什么必须声明而不是留空**：闸门视图对**每个** backend target 都会构造——gin 的 `routes.go.jet:27-34` 正是遍历 `.ActionGates` 来生成那段 `SCC_UNSUPPORTED` 注释、逐条列出它不服务的契约。所以 gin 的声明**有消费方**，不是死值。留空会让 gin 的视图退回到 PHP 拼写，正是本批要修的缺陷。

选 Go 形态而非「显式声明为空」的理由：`{entity}` 是 gin 的真实拼写（Go 类型在此位置没有命名空间），而空声明会让 `ActionModelClass` 在**有动作的样本**上直接 build failure——那是把「诚实的能力缺口」变成了「连注释都生成不出来」。gin 的能力缺口仍由它自己的 `SCC_UNSUPPORTED` + T1 检查
`action_contract_is_declared_not_silently_dropped` 承认，本批不动那条链。

## 3. 为什么不复用 `language.types`（RFC-0017 批次 2 的裁决要求先查清）

先例裁决是「舍入必须按 target 声明」（`numeric.rounding`），它要求**先查清现有词汇表能否复用，不要造第二份**。查了，结论是**不能复用**，理由是两张表回答的是两个不同问题，且在 laravel 上实测有 2/12 项不一致：

| 声明类型 | `language.types`（模型 cast） | `action.cel_types`（CEL 强制转换） |
|---|---|---|
| `reference` | `int` | `string` |
| `timestamp` | `datetime` | `string` |

`language.types` 的消费方是 `model.php.jet` 的 `$casts`（持久层读回列值）；`action.cel_types` 的消费方是
`CelEvaluator::coerceVars`，而它的 `match` 只认 `int` / `bool` / `string`，其余走 `default => $value`（不转换）。

复用会把 `datetime` 塞进一个不认它的 `match`，**悄悄把带类型的比较变成字符串比较**——是错误答案，不是 build failure。这条差异由
`TestCelScalarsAreNotTheModelCastTable` 钉住。

## 4. 闭集注册

新增两个键走 `dec.KnownFields(true)` 的严格解码（`LoadTarget`），未声明的键在加载期即失败。校验分两半，**刻意不对称**：

| 方向 | 时机 | 理由 |
|---|---|---|
| `model_class` 不带 `{entity}` 占位符 | **加载期** | 不带占位符会让所有实体渲染成同一个类，是与 target 无关的形状错误 |
| `cel_types` 出现 `language.types` 未声明的键 | **加载期** | 没有字段能到达它 = 死值，闭集纪律禁止 |
| 某声明类型缺 coercion 拼写 | **使用期**（`CelScalar`） | 放加载期会迫使**不渲染闸门的前端 target**（`vue.v2` / `vue-cap.v2`，它们都声明了 `language.types`）也声明一份永不消费的后端词汇表——同样是死值 |

使用期失败与先例一致：`TypeOf` / `ColumnType` / `KeyCastExpr` 都是在用到处失败，不在加载期。

**这一条是我实现中的一次自我修正**：第一版把两个方向都放在加载期，导致 25 个既有测试失败（全部是 fixture target 与前端 target 被迫声明后端词汇表）。按「两次同因失败即停」的原则停下重读先例，改为上述不对称切分后转绿。

## 5. 塞垃圾证伪记录

每条断言都必须先证明它会红。**关键教训见 §5.4**。

### 5.1 模型类名来自 target 声明（`TestModelClassComesFromTheTarget`）

- **改什么**：把 `ActionModelClass` 的返回改回 `return "App\\Models\\" + entity, nil`
- **怎么红**：
  ```
  action_vocab_test.go:52: gin.v2 action.model_class = "App\Models\Order", want "Order"
  action_vocab_test.go:197: gin gate Visit.sync_to_erp resolves rows through "App\Models\Visit": a namespaced class name is not this target's spelling
  ```
- **怎么恢复**：还原函数体 → `ok`

### 5.2 gin 视图不承载外部类名（`TestGateViewCarriesNoForeignModelClass`）

同一处篡改即转红（见上第二行），因为它断言的是**视图**而非声明表——覆盖「声明读了但视图没读」的可能。

### 5.3 加载期拒绝无占位符 / 拒绝孤儿 coercion 键

- `TestModelClassRejectsUndeclaredOrPlaceholderlessSpelling`：两条子用例分别剥离整个 `action:` 段、把 `model_class` 改成不带 `{entity}` 的 `App\Models\Order`，均须失败
- `TestCelTypesRejectACoercionNoFieldCanReach`：往 `cel_types` 塞 `ghost_type: string`（`language.types` 未声明）→ 加载失败且错误信息须点名 `ghost_type`

两者的篡改锚点找不到时测试直接 `t.Fatal`（而非静默通过），避免负例退化成第二个正例。

### 5.4 CEL 标量断言的一次**假保护**及修正（重要）

**第一版断言无效。** 我先写的是「laravel 把 integer 强制转成 `int`」，实测把 `CelScalar` 换回 `celPHPScalar` 后**仍然绿**——因为 laravel 的声明与那个被删掉的 Go 常量拼写恰好一致（这也正是 golden 零漂移的原因）。这条断言对刚删除的代码同样成立，属本项目已记录的 9 例假保护同一形状。

**修正为跨 target 差分**：laravel 声明 `int`、gin 声明 `int64`，任何单一硬编码表都无法同时产出两者。

- **改什么**：把 `buildActionGates` 的 CEL 取值改回 `celPHPScalar(f.Type)` 并重新引入该函数
- **怎么红**：
  ```
  action_vocab_test.go:272: gin gate Visit.sync_to_erp coerces id as "int", want "int64" (the view must carry this target's declaration)
  action_vocab_test.go:272: gin gate Visit.confirm coerces id as "int", want "int64"
  ```
- **怎么恢复**：还原循环体并删除 `celPHPScalar` → `ok`
- **保留的不变量**：`TestCelScalarDiffersPerTargetWhereTheTargetsDisagree`（表层差分）+ `TestCelScalarFailsForAnUndeclaredType`（未声明类型必须失败，不得填空白）

### 5.5 conformance 层负例（`internal/conformance/action_vocab.go`）

五条断言。四条负例各自把**templates 树的副本**改坏后要求转红。改副本而非改 Go：断言的主张是「target 的声明到达了产物」，改 Go 只能证明 Go 代码在跑，不能证明声明被读；而本项目已记录的假保护全是「声明了、注册了、没消费方」这一形状。

| 断言 | 篡改 | 期望 | 实测 |
|---|---|---|---|
| `v2.gate_model_class_is_the_targets_declaration` | `model_class` 改 `App\Domain\{entity}` | 产物须跟着变；不变即「没读声明」 | PASS |
| `v2.gate_cel_scalars_are_the_targets_declaration` | `cel_types` 的 `integer` 改 `string` | 产物须出现 `'amount' => 'string'` | PASS |
| `v2.gate_vocab_ungoverned_fails_the_build` | 剥掉整个 `action:` 段 | build failure 且信息点名 `action.model_class` | PASS |
| `v2.gate_go_target_declares_no_foreign_class` | —（正向） | gin 声明无命名空间，且经由编译器同一个 accessor | PASS |
| `v2.gate_go_artifact_carries_no_foreign_class` | —（正向） | gin 全树不得出现 `App\Models` / `Eloquent` | **阻塞，见 5.6** |

CEL 篡改**特意选在表内的死区**（把 `integer` 改成 `string` 而非改成 `datetime`）：本 target 的 CEL 运行时只认 `int|bool|string`，改成 `datetime` 会让字节变了但闸门坏了，从而把「声明是否被读」和「这个拼写对不对」两件事混在一起。保持产物有效的篡改只测前者。

篡改锚点**必须唯一**，这条是被实测教会的：`integer: int` 在同一文件里出现两次（`language.types` 的 cast 与 `action.cel_types` 的 coercion），第一版负例用 `strings.Replace(..., 1)` 改到的是**前者**，`cel_types` 原封不动，负例退化成恒真。现已把 `tamperTargetManifest` 改为要求锚点**恰好命中一次**（`strings.Count != 1` 即拒绝改写），并把 CEL 锚点扩成 `reference: string\n    integer: int\n`——该组合只可能出现在 `cel_types` 里。同理，`model_class` 锚点取整行而非类名片段，因为 `model_class` 也会作为 *paths* slot 出现。

### 5.6 gin 产物层断言：**已注册但被既有缺陷阻塞**（`v2.gate_go_artifact_carries_no_foreign_class`）

「gin 产物不含任何 PHP 类名 / `App\Models\`」这条**已注册进 runner**，但今天无法转绿，因为它需要 gin 成功渲染本样本，而该渲染失败**与本批无关**：

```
v2 gin render: overlay handler: execute handler.go.jet: Jet Runtime Error
("/handler.go.jet":259): can't use Name as field name in struct type tir2.Guard
```

**已取证，非推断**：把工作树回退到本批之前的提交 `922a4ce` 导出独立副本，在该副本上编译同一个 actions.x6 样本到 gin，得到**逐字相同**的报错：

```
PRE-EXISTING gin render failure: v2 gin render: overlay handler: execute
handler.go.jet: Jet Runtime Error ("/handler.go.jet":259): can't use Name as
field name in struct type tir2.Guard
```

`handler.go.jet:259` 遍历 `.Endpoint.Guards` 读 `.Name`，而 `tir2.Guard`（`internal/tir2/endpoint.go:164`）只有 `Kind` / `Actions` / `StateField` / `States` / `Field`，**没有 `Name`**。本批未触碰 `internal/tir2/**`、未触碰 `handler.go.jet`。

**处置：注册，而不是删掉。** 该断言现在会**指名 blocker 并失败**（`unmet, blocked by a pre-existing defect outside this batch: ...`）。不注册它的理由（曾短暂采用）是「别为别人的缺陷留下一个永久红的 actions.x6」——但删掉断言正是本项目定义为**假保护**的形状：主张消失、无人知道它曾经存在、也没人知道它为何消失。注册后 blocker 常驻可见，下一个修 `handler.go.jet` 的人会立刻看到自己解掉的是什么。

同时拆出一条**不受阻塞**的 `v2.gate_go_target_declares_no_foreign_class`：它经由编译器同一个 accessor（`Target.ActionModelClass`）读取 gin 的声明并要求无命名空间，因此把 `ActionModelClass` 改回硬编码 `"App\\Models\\"+entity` 会让它转红——**与渲染无关**。这条已实测 PASS。

该主张在 Go 侧的形态另有覆盖：`internal/render/v2/action_vocab_test.go` 的 `TestGateViewCarriesNoForeignModelClass` 断言 gin 构造出的闸门视图不含 PHP 类名，其负例（恢复硬编码前缀）实测转红。产物层待 blocker 解除后自动生效，登记为 pending（见 §8）。

## 6. 架构自检 grep（实际输出）

```
$ grep -nE '(^|[^a-zA-Z])(php|laravel|App)([^a-zA-Z]|$)' internal/render/v2/context_actions.go
(无输出, exit=1)

$ grep -rnE 'App\\Models' internal/render/v2/ internal/conformance/ --include='*.go' | grep -vE '_test\.go'
internal/conformance/action_vocab.go:63://     so restoring the hardcoded "App\\Models\\" prefix turns it red.
internal/conformance/action_vocab.go:145:	for _, foreign := range []string{"App\\Models", "Eloquent"} {
internal/conformance/action_vocab.go:186:		for _, foreign := range []string{"App\\Models", "Eloquent"} {
internal/conformance/action_vocab.go:311:		`  model_class: "App\\Models\\{entity}"`,
```

`internal/render/v2/` 下**零命中**（本批修复目标）。`internal/conformance/action_vocab.go` 的四处是**断言本身**：一条注释 + 两个「产物里不得出现这些串」的禁词表 + 一处负例锚点（负例必须写出它要改掉的原值）。禁词表里的字面量不参与任何渲染路径，与被修掉的硬编码性质不同——它读不出、也拼不出产物。

`internal/render/v2/` 全目录（排除 `_test.go`）按 `(php|laravel|App)` 检索的剩余命中经逐条核对，全部是**注释**或**IR 字段名**：

- `context_actions.go` / `context.go` / `context_frontend.go` / `context_service.go` 的 `tir2.App` / `AppContext.App`——IR 的 application 字段，与 Laravel 的 `App` 命名空间无关
- `target.go:9,11,18`、`php.go`、`js.go`、`go.go`、`actiongate.go:6,7,159,222`、`context_frontend.go:27`——包文档注释里对语言模块与模板的指称（S3b 起的既有 lexical boundary 说明）

`internal/capir/` 与 `internal/projection/` 的同法扫描：命中项分别是 `capir.AppMeta` / `wire.Contract.App` / `tir2.App`（IR 字段）与 `internal/projection/wire/actions.go:57` 的一行注释（`// laravel unified endpoint consumes them...`）。两处均无可执行代码命中；`wire/actions.go` 的那行注释属**他人文件**，本批不改，仅在此登记为 pending 候选。

## 7. golden diff 归因

```
$ ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh regen all
  [regen all] env: S3A3_REGEN_V2IR=1 S3A0_REGEN_CONTRACT=1 UPDATE_GOLDEN=1
  regenerated goldens (git diff --stat):
```

**零漂移。** 产物字节不变的原因是本批的两条新声明与被删除的 Go 常量在 laravel 上拼写完全相同（这正是 §5.4 那个假保护的成因）。gin 的声明改变了 gin 视图的内容，但 gin 不渲染闸门控制器（只生成 `SCC_UNSUPPORTED` 注释，注释内容不含类名），故无 golden 变化。

regen 后工作树仅余 `internal/analytics/pipeline_test.go`（未跟踪），属**其他 agent 在途改动**，非本批产物。

## 8. 显式 pending（本批**未**修）

1. **`list.vue.jet` 里 `.em-*` 四类已定义无消费** —— 属另一批，按指示不顺手做。
2. **`internal/projection/wire/actions.go:57` 注释里的 "laravel unified endpoint"** —— 措辞把某个 target 写进了 `internal/**`。本批无所有权（`internal/projection/**` 不在授权文件清单），仅登记。若要修，应改为 target 中立的表述（该消费方由 target 模板决定）。
3. **`actiongate.go` 若干注释里的 "laravel endpoint"**（`:6,:7,:159,:222`）—— 同上，纯注释、零行为影响，登记待批。
4. **`internal/render/v2` 其余注释里的 `laravel` / `php`**（`target.go` 包文档等）—— 这些是 S3b 起的 lexical boundary 说明（「语言模块在哪里」的唯一答案就在模板里），属**有意保留**的文档，不建议改。
5. **`templates/gin.v2/overlays/handler.go.jet:259` 的 `.Name` 缺陷本身** —— 不属本批（既非词汇表也非词汇表强制跟改的模板处），但它使 gin 无法渲染任何**声明了 action guards 的样本**。建议单独一批修：`tir2.Guard` 没有 `Name`，注释里想列出的应是 `Kind`（或 `Actions`）。该缺陷是 `v2.gate_go_artifact_carries_no_foreign_class` 唯一的阻塞项，修好即自动转绿（见 §5.6）。
6. **工作区层面的并发干扰** —— 验证期间有另一 agent 在 `internal/conformance/action_vocab.go` 与本报告上叠加过改动（一度把 gin 断言整条删掉）。已按「不删断言」（删掉即假保护）恢复并合并，见 §5.6；提交前已逐文件 `git diff` 确认只含本批内容。

## 9. 与他人未提交改动的关系（共享 worktree）

验证期间遇到两处**他人未提交**的干扰，均**未改动其文件**，且已隔离取证：

1. **`internal/diagnostic/codes.go` 重复定义 `PRES-043`**（第 267 行 `StatusReserved` 与第 326 行 `StatusActive`）→ conformance 启动即 `panic: duplicate code in table: PRES-043`。该文件属禁改清单。取证方式：`git archive HEAD`导出**已提交状态**到 `/tmp/scc-verify`，只叠加我自己的文件，在隔离副本中完成全部 conformance 验证。
2. **`internal/conformance` 的 `PRES-043` panic 使工作树内的 conformance 无法运行** —— 同上，隔离副本绕开，不修改他人文件。

`targets.x6` 曾一次报 `t1.target_verify.crm.vue-tdesign.typecheck_and_build: npm run typecheck exited 1`。取证：把我的文件回退到提交前状态单跑 `targets.x6` → **PASS**（两次一致），故该红**不归因于本批**（vue 前端与本批的后端词汇表无交集）。

另在隔离副本复跑 `actions.x6` 时又见 `t1.action_verify.actions.vue-tdesign.typecheck_and_build: step 2 (npm run build) exited 1`，日志显示根因是本机 npm 依赖解析的网络故障（`connect ECONNREFUSED .../broker.sock`、`Could not load .../tdesign-icons-vue-next/esm/components/doge.js`），**与产物内容无关**。两次 vue 侧红均为环境/网络抖动，非本批回归；本批的三条新断言在同一次运行中已全部通过（见 §10）。

## 10. 验证纪律与已知环境问题

- 一律用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，日志落 `/tmp/scc-regress/*.log`，未把全量日志读回上下文
- `go test ./internal/render/v2 ./internal/conformance ./internal/compile` 全绿（在隔离副本中，见 §9）
- `actions.x6` conformance 在隔离副本中：五条新断言中**四条 PASS**（含 `v2.gate_go_target_declares_no_foreign_class`），第五条按设计**指名 blocker 后失败**（见 §5.6）（`v2.gate_model_class_is_the_targets_declaration`、`v2.gate_cel_scalars_are_the_targets_declaration`、`v2.gate_vocab_unguverned_fails_the_build`）
- 本机无 `rg`；BSD grep 的 `\|` / `\b` 静默返回 0，所有「或」检索均用 `grep -E` 或 Grep 工具
- 本机并发 agent 极重，多条命令遭 SIGTERM(137)、单条 `go build` 耗时 10 分钟以上；全部改后台执行 + 通知驱动，未轮询
- `go build` 曾返回空输出但 `exit=0`，故每条验证都以显式回显标记（`echo ok`）而非依赖退出码
- 容器镜像：未使用（本批断言全在编译产物层，不涉及 Laravel/Gin 运行时行为，故无容器实跑项；**不标「推断」**，因为根本没有运行时主张）