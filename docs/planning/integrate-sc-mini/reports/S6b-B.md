# S6b-B 交付报告：i18n 阶段 B（代码落地）

- **日期**：2026-10-16（收尾记录 2026-10-17 03:3x，同一工作会话）
- **工作区**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（未提交、未 `git add`、未 `--amend`）
- **依据**：`docs/rfcs/RFC-0007-i18n-localization.md` §11（status `accepted`，D-35）、`tasks/S6b-i18n.md`「阶段 B：代码」+「验收」、`reports/S6b-A.md` §4/§5
- **owner 裁定（2026-10-16）**：BIR 版本位 **`0.6`**（不是 0.5；0.5 已被 RFC-0023 的 `date`/`datetime` 占用）
- **四相结论**：**相 0 / 相 1 / 相 2 / 相 4 完成；相 3 编译器侧完成，target 存储侧无实现（需 owner 裁，见 §9）**

---

## 1. 总览：四相状态

| 相 | 内容 | 状态 | 判定依据 |
|---|---|---|---|
| 0 | BIR 版本位 `0.6` + `locales:` 顶层段 | **完成** | 四处同步（§2），0.5 拒绝 / 0.6 通过，drift guard 绿 |
| 1 | 静态轨：key 派生闭集 + 语料读入/校验 + 缺失报告 | **完成** | §11.1 #1–#7、#9 全产出；#8/#10/#11 不产出；chrome 前缀显式排除 |
| 2 | 两个 target 产物（vue-cap / laravel-cap）+ skeleton 共存 | **完成** | 目录、group 闭集、`t(key)` 切换、`Lang::get` 约束消息、`flatJson` 合并 |
| 3 | 动态轨 `localized_string`（C1–C11 / `storage.i18n`） | **编译器侧完成，运行时侧阻塞** | C1/C3/C7/C9 + I18N-008/009/010/011 落地；C2/C4/C5/C6/C8/C10/C11 无 target 承载（§9 第 1 条） |
| 4 | `scc i18n scaffold`（once，永不覆盖已翻译内容） | **完成** | `WriteOnce` + `TestWriteI18NScaffoldOncePreservesTamperedFile` |

**收尾命令与退出码**

| 命令 | 退出码 |
|---|---|
| `regress.sh build` | `0` |
| `regress.sh conformance presentation.x6 wire.x6 interact.x6 layout.x6 reporting.x6 service.x6 analytics.x6` | 第一次 `1`（负例期望消息漂移，见 §10），改期望后 `0` |
| `regress.sh test ./...` | `0`（22 packages ok, 0 FAIL）|

---

## 2. 相 0：版本位 `0.6` 的四处同步

| # | 位置 | 改动 |
|---|---|---|
| 1 | `internal/bir/validate.go:59-62` | `supportedVersions` 增 `"0.6"`，注释写明「0.5 已被 RFC-0023 的 temporal types 占用，这一位是 0.6」；`0.5` 的原有注释**逐字未动** |
| 2 | `internal/bir/validate.go:105` | `PROC-001` 消息的 supported 列表 → `0.1, 0.2, 0.3, 0.4, 0.5, 0.6` |
| 3 | `schemas/business.ir.schema.yaml` | `version` 枚举增 `"0.6"`；0.6 归属段落写在 RFC-0023 注记之后 |
| 4 | `internal/bir/schema_consistency_test.go` | drift guard 的顶层段双向检查循环扩为 `{"units", "currencies", "locales"}` |
| 5 | RFC（记录式修订，不删原文） | §11.3 末段、§11.10 #2、§11.11 行 1 各追加「修订注记」（§8）|

**版本门控**：`locales:` 出现在 `version < 0.6` 时以 **`PROC-001`**（族码，不新开号）拒绝——`internal/bir/locales.go` `validateLocales`，消息 `locales requires Business IR version 0.6`。`0.1`–`0.5` 不带 `locales:` 仍然合法（additive MINOR）。

**测试**：`TestLocalesPositive` / `TestLocalesVersionGate`（0.1–0.5 逐版拒绝）/ `TestLocalesRejectsInvalidDeclarations`（空表、重复、非法 tag → `I18N-012`）/ `TestEarlierVersionsStillLegal`（0.1–0.6 无 `locales:` 全绿）。

**偏差记录**：RFC §11.3 引的 `internal/bir/validate.go:41` 已漂移（现为 `memberNamePattern`），`supportedVersions` 实际在 `validate.go:47-62`；已在 §11.3 注记里写明，不改正文。

---

## 3. 相 1：静态轨（key 派生 + 语料 + 诊断）

### 3.1 key 闭集（`internal/i18n/i18n.go` `Derive`）

产出 #1 `app.title`、#2 `<Entity>.label`、#3 `<Entity>.fields.<f>.label`（源文案缺省回退字段名，同 sc-mini `EffectiveLabel`）、#4 `<Entity>.fields.<f>.values.<v>`（源文案 = 取值 token，D6）、#5 `<Entity>.constraints.<name>.message`、#6 `<viewID>.label`（源文案 = `Page.Label`）、#7 `<viewID>.columns.<col>.label`、#9 `menu.<path>`（D5）。

**不产出** #8 / #10 / #11（D6 / D7：无稳定坐标就不造 key）。**#12 chrome**（`ui.*` / `err.*` / `locale.*`）归 target，并且**在未知 key 分类器里显式排除**（`chromePrefixes`，`internal/i18n/i18n.go:42, 387-394`；§11.1 第 267 行的强制要求）。

### 3.2 语料读入（`Load`）

- 位置 `<inputDir>/i18n/<locale>.yaml`；**文件名即 locale**，文件内 `locale:` 是可选冗余断言，不一致 → `I18N-003`（§11.4 反转优先级）。
- 源语言不得有语料 → `I18N-004`。
- 声明的目标语言缺语料 / 缺 key → `I18N-002`（warning）+ 缺失报告。
- **空串等价于缺 key**（C3）：`strings.TrimSpace(text) == ""` 即视为缺失，scaffold 的空占位不会被当成译文渲染出空白。
- 未知 key：父坐标在 IR 中 → `I18N-005`（error）；顶层坐标不在 IR 中 → `I18N-006`（warning）；chrome 前缀一律跳过。
- **不写输入目录**：`Load` 只读；`TestLoadDoesNotWriteInputDir` 固定。
- 输入语料目录**不可能落在产物树内**：`internal/compile/output.go:52` 的 `pathsOverlap`（双向包含检查）在更早的 `validateOutputDir` 就拒绝 input/output 互相嵌套；`scc i18n scaffold` 另行拒绝 `-o`（`cmd/scc/i18n.go:30-34`）。

### 3.3 缺失键报告

`<out>/ir/i18n.missing.json`（`internal/compile/compile.go:383`），字段 `source` / `missing_corpora` / `missing_keys`；只要 i18n 在用就写（空报告也写，消费者不必猜「文件不存在」的含义）。`TestI18NCompilerOutput` 断言它是 manifest 里的 `generated` 记录。

### 3.4 诊断码登记（`internal/diagnostic/codes.go:523-542`）

`NamespaceI18N` 新增；`I18N-001` / `I18N-007` 为 `StatusReserved`（号位保留，条件已被构造掉）；`I18N-002`…`006`、`008`…`012` 为 `StatusActive`。`codes_lockstep_test.go` 的 `namespaces` 列表加入 `"I18N"`。未注册 `KERN-023/024/025`，未新增表外号位。

---

## 4. 相 2：两个 target 的产物形态

### 4.1 vue-cap

| 项 | 落地 |
|---|---|
| 产物语料 | `paths.i18n_catalog: "src/i18n/{{ .Locale }}.json"`（`templates/vue-cap/target.yaml`），扁平 key → 译文 |
| 引导文件 | `paths.i18n_index: "src/i18n/index.ts"`（generated：`locales` / `fallbackLocale` / `messages`） |
| 插件 | `paths.i18n_plugin: "src/plugins/i18n.ts"`（generated，替换 skeleton 同名文件）：合并 `src/lang/*.json`（chrome，归 target）与 `src/i18n/*.json`（IR 派生），**`flatJson: true`**——扁平点号 key 不这样的话解析器会按层级找不到 |
| 模板切 key | 列标题（#7）、字段标签（#3）、枚举值标签（#4）、页面标题（#6）、按钮 `common.*`；无 `locales:` 时保留字面量（`{{ if .LabelKey }}` 分支） |
| skeleton 共存 | skeleton 语料留在 `src/lang/`，编译器只写 `src/i18n/`；合并由模板（generated plugin）完成，不进编译器 |

### 4.2 laravel-cap

| 项 | 落地 |
|---|---|
| 产物语料 | `paths.i18n_catalog: "lang/{{ .Locale }}/{{ .Group }}.php"` |
| group 闭集 | `{app, entities, views, menu, ui, errors}` → 实际渲染只走 `app/entities/views/menu`；**无 key 的 group 不产出文件**（`TestI18NCompilerOutput` 断言 `lang/en/ui.php` 不存在） |
| 约束消息 | 控制器 CEL 断言改为 `Lang::get('entities.<Entity>.constraints.<name>.message')`（`templates/laravel-cap/overlays/controller.php.jet:97`）；BIR 约束的 `name` 经 `capir.ExpressionRule.Name` → `tir.ExpressionRule.Name` → `ExprView.MessageKey` 一路带下来（无 name 的约束保留字面量，不造不稳定坐标） |
| locale 协商 | `skeleton/app/Http/Middleware/SetLocale.php`：`Accept-Language` q 值解析 → 精确匹配 → 主标签匹配 → 源语言；同时 `setFallbackLocale(source)`，让 C2 的逐值回退落在源语言而不是框架默认 |
| 写语义 | 全部 generated，进 manifest |

**与「FormRequest `messages()`」的偏差（§9 第 5 条）**：字段规则（`required`/`string`/`max`）在 §11.1 的闭集里**没有**推导出 key（#5 只覆盖作者写的 `<Entity>.constraints.<name>.message`），所以把 `messages()` 硬绑到一个不存在的 key 会造出「声明了但没人产出」的假象。落地方式改为：作者写的约束消息走 `Lang::get`（同一机制、真实 key），框架内置规则的文案仍归 target chrome。

---

## 5. 相 3：动态轨 `localized_string`

### 5.1 BIR 声明（只声明语义）

- 顶层 `locales:`；字段类型 `localized_string`；字段级 `locales` / `fallback`（schema 与 `internal/bir/locales.go` 同步）。
- **BIR 不含列名、不含存储策略**：`schemas/business.ir.schema.yaml` 的字段属性里只有 `locales` / `fallback`，描述里明写「names NO storage shape」。存储选择只在 target 的 `storage.i18n`。
- 校验：非 `localized_string` 字段带 `locales`/`fallback` → `KERN-009`；`version < 0.6` → `PROC-001`；字段 locale 越出应用级 → `I18N-008`；`fallback ∉ 字段 locales` → `I18N-009`。

### 5.2 target 词汇（`internal/render/v2/target.go`）

`StorageDesc.I18N`（`strategy` / `column` / `column_type` / `searchable`）。策略闭集 `entity_json | per_field_json | translation_table | locale_columns`；两个 JSON 策略必须同时声明 `column` 与 `column_type`。

### 5.3 显式拒绝（`internal/compile/i18n_target.go`）

| 码 | 条件 |
|---|---|
| `I18N-010` | 应用声明了 `localized_string` 但 target 未声明策略 / 策略不在闭集 / JSON 策略缺列词汇 → 构建失败，绝不落成 string 列 |
| `I18N-011` | 字段出现在 endpoint 的查询面（`search`、`search_fields`、`requests.sortable`、`requests.search_keys`）而所选策略 `searchable: false` → 构建失败，**禁止静默改按源语言排序** |

`I18N-011` 覆盖的是「已声明参与」而不是「locale 一律不许进 SQL」（D1）：字段没声明参与就什么都不报。

### 5.4 C9：字段被裁 → 译文一并裁（DP + SRA）

- **DP 侧**：`i18n.Derive(doc, fe, cropped)` 接收 `projection.CroppedSet`（`internal/compile/compile.go:302-311`），被裁字段**不产出 #3/#4 key**，因此任何语言的目录里都不会出现它的译文；实体标签与约束消息是实体级事实，不随字段裁掉。
- **SRA 侧**：授权以字段为单位（C9 原文），响应形状按字段键过滤，字段被运行时过滤时其全部 locale 一并消失；`localized_string` 在 JSON 列策略下的投影键是字段名，所以 `array_intersect_key` 的裁剪粒度与 C9 同粒度。
- **存量译文不会被静默丢弃**：字段被裁后语料里残留的 `<Entity>.fields.<f>.label` 变成未知 key（父坐标 `Customer` 在 IR 中）→ `I18N-005` 构建失败并点名该 key，译者知道这个单元没了。

---

## 6. 相 4：`scc i18n scaffold`

- CLI：`scc i18n scaffold [input-dir] [--locale tag]`（`cmd/scc/main.go:177`）。
- 语义：跑一次真实编译（临时输出目录，结束后删除）拿到 `tir.I18N.Keys`，对每个**目标语言**（`locales[1:]`，源语言不产语料）`WriteOnce(<input>/i18n/<locale>.yaml)`。已存在的文件**逐字节保留**（`TestWriteI18NScaffoldOncePreservesTamperedFile` 用「被篡改过」的文件证明不是内容比对，而是不写）。
- 种子内容：`locale: <tag>` + 每条 key 的空串占位；空串按 C3 视为缺失，所以种子文件不可能渲染出空白文案。
- compile / validate **从不**写输入目录；sc-mini 的 `i18n/.source` 源语言锁不照搬。

---

## 7. 承载性变异（红/绿 + 退出码）

| 相 | 变异 | 期望变红 | 结果 | 退出码 |
|---|---|---|---|---|
| 1 | 清空 `chromePrefixes` | `TestLoadClassifiesUnknownKeys`（`err.not_found` 被当成 `I18N-006`） | 红 | `1` |
| 2 | `i18nGroups` 只返回 `app` | `TestI18NCompilerOutput`（缺 `lang/en/entities.php` 等） | 红 | `1` |
| 3 | `if !strategy.Searchable` → `if false && ...` | `TestCheckI18NTargetRefusesUnsupportedSearch`（`expected I18N-011, got []`） | 红 | `1` |
| 3 | `Derive(..., cropped)` → `Derive(..., nil)` | `TestI18NCropsAuthorizedFieldTranslations`（`zh_CN.json carries the cropped field's key`）+ `TestI18NRefusesTranslationOfCroppedField` | 红 | `1` |
| 4 | `WriteOnce` → `Write` | `TestWriteI18NScaffoldOncePreservesTamperedFile` | 红 | `1` |

每次变异后立即恢复并复跑，均 `PASS` / 退出码 `0`；变异都是**行为改动**（不是改断言），且都不是构建失败路径。

---

## 8. RFC 记录式修订（原文保留，追加注记）

| 位置 | 原文（保留） | 追加注记 |
|---|---|---|
| §11.3 末段「代价」 | 「新增顶层段 = BIR 版本位推进到 **0.5**……三处要同步」 | 版本位改为 `0.6`；`0.5` 已被 RFC-0023 占用（引 `internal/bir/validate.go:52-54`、`schemas/business.ir.schema.yaml:26`）；门控用 `PROC-001`；并注明 `validate.go:41` 引用已漂移 |
| §11.10 #2 | 「**BIR 版本位推进到 0.5**（……`validate.go:41`……三处同步）」 | 同上理由，取 `0.6`，三处同步已落地 |
| §11.11 行 1 | 「……（BIR 0.5）」 | 行内追加「**修订：实际落地为 0.6**，见 §11.3 / §11.10 #2 注记」 |

§11 正文未重写；`§11.10` 的注记已移到表格之后，避免打断 markdown 表格。

---

## 9. 未完成 / 需 owner 裁（含 `file:line`）

1. **没有任何 target 声明 `storage.i18n`**（`templates/laravel-cap/target.yaml` 的 `language.types` / `storage.column_types` 均无 `localized_string`，`storage:` 段无 `i18n:`）。后果：声明了 `localized_string` 的应用目前只能得到 `I18N-010`——这是设计要求的显式拒绝，但 C2/C4/C5/C6/C8/C10/C11 因此**没有可验证的运行时**。需要 owner 裁：是否在本批之外为 example 选 A（每实体 JSON 列）并补 model cast / migration / Resource 展平 / 写合并语义。
2. **T2 语言切换验收未在本机执行**：宿主无 `php`（`php: not found`）；验收镜像 `scc-acceptance-php:8.4` 存在，但 `regress.sh` 没有 i18n 场景，`composer install` 依赖网络与 `packages/sra-laravel` 路径仓库。可执行的证据链已就位（`SetLocale` 中间件 + `config/scc_i18n.php` + `Lang::get('entities.…')`），但没有「真的发一次请求」的绿。建议后续按 `scripts/field-authz-acceptance.sh` 的形状加一个 i18n 验收脚本（需要新授权）。
3. **未声明 locale 的语料文件没有诊断码**：`internal/i18n/i18n.go:269-275` 直接跳过（其消息永不进入渲染目录，因为渲染按声明清单迭代）。§11.9 没有对应号位，本批**不得新开号**，故留作缺口。建议 owner 决定是复用 `I18N-006` 还是新登记。
4. **`localized_string` 在 vue 表单控件层没有 fragment**：`templates/vue-cap/overlays/fields/*` 只覆盖 11 个既有类型；一个把 `localized_string` 放进 `form_fields` 的应用会在 fragment 解析处失败（无输出），而不是给出 i18n 诊断。与第 1 条同源（没有存储就没有控件）。
5. **FormRequest `messages()` 未按字面实现**：改为控制器侧 `Lang::get`（§4.2 偏差说明）。若 owner 坚持字面形态，需要先为字段规则定义 key——那会超出 §11.1 的闭集。
6. **非 cap 的 `laravel` / `vue` target 未声明 i18n 路径**：`templates/laravel/target.yaml`、`templates/vue/target.yaml` 无 `i18n_*`。用它们编译一个声明了 `locales:` 的应用会**静默地不产任何语料**（没有 `i18n` 作用域 overlay）。本批范围限定 vue-cap / laravel-cap，故未改；建议后续要么补齐，要么给「应用声明 locales 而 target 无 i18n 产物」一个显式诊断（需新号位授权）。
7. **语料目录 CLI 覆盖参数未做**：§11.2 提到「可用 CLI 的语料目录参数覆盖」，本批固定 `<inputDir>/i18n/`（`CorpusDir`）。当前只有一个消费者，参数化没有实际收益，留作后续。

---

## 10. 命令与退出码（完整）

| # | 命令 | 退出码 | 备注 |
|---|---|---|---|
| 1 | `regress.sh build` | `0` | 末次构建 |
| 2 | `regress.sh test ./internal/bir` | `0` | 相 0 |
| 3 | `regress.sh test ./internal/diagnostic` | `0` | 码表 lockstep |
| 4 | `regress.sh test ./internal/i18n ./internal/compile` | `0` | 相 1/相 3 |
| 5 | `regress.sh test ./internal/i18n ./internal/tir ./internal/lower ./internal/pass ./internal/capir ./internal/render/v2 ./cmd/scc` | `0` | `capir` 无测试文件（SKIP） |
| 6 | `regress.sh conformance presentation.x6 wire.x6 interact.x6 layout.x6 reporting.x6 service.x6 analytics.x6` | `1` → `0` | 首次失败：`conformance/level-1/negative/invalid-kernel/expected/diagnostics.json` 的 `PROC-001` 期望消息仍是 `…0.4, 0.5)`；版本清单合法变更后更新期望为 `…0.4, 0.5, 0.6)`，重跑 `0` |
| 7 | `regress.sh test ./...` | `0` | `PASS ./... (22 packages ok, 0 FAIL)` |

**未触碰声明**：未改 `internal/projection/projection.go`、`internal/conformance/targetlayer.go`、`AGENTS.md`、`packages/analytics-laravel/**`、`PROGRESS.md`；未注册 `KERN-023/024/025`；未新增 `I18N-012` 之外的号；未提交任何 commit。S6a 相关产物（`interact.x6`、`layout.x6`、`internal/presentation/**`）未由本批修改。

---

## 11. 改动文件清单（本批新增 / 修改）

**新增**：`internal/bir/locales.go`、`internal/bir/locales_test.go`、`internal/i18n/i18n.go`、`internal/i18n/i18n_test.go`、`internal/tir/i18n.go`、`internal/compile/i18n_target.go`、`internal/compile/i18n_target_test.go`、`internal/compile/i18n_test.go`、`internal/render/v2/context_i18n.go`、`cmd/scc/i18n.go`、`cmd/scc/i18n_test.go`、`templates/vue-cap/overlays/{i18n_catalog.json.jet,i18n_index.ts.jet,i18n_plugin.ts.jet}`、`templates/laravel-cap/overlays/{lang.php.jet,i18n_config.php.jet}`、`templates/laravel-cap/skeleton/app/Http/Middleware/SetLocale.php`。

**修改**：RFC-0007、`internal/bir/{types.go,validate.go,schema_consistency_test.go}`、`schemas/business.ir.schema.yaml`、`internal/diagnostic/{codes.go,codes_lockstep_test.go}`、`internal/tir/{frontend.go,tir.go,endpoint.go}`、`internal/capir/{input_contract.go,types.go}`、`internal/pass/{input_contract.go,expand.go}`、`internal/lower/{fields.go,endpoint.go}`、`internal/compile/compile.go`、`internal/render/v2/{pipeline.go,registry.go,js.go,context.go,context_frontend.go,target.go}`、`templates/vue-cap/{target.yaml,overlays/registry.yaml,overlays/list.vue.jet,overlays/form.vue.jet,overlays/fields/*/form_item.vue.jet}`、`templates/laravel-cap/{target.yaml,overlays/registry.yaml,overlays/controller.php.jet,skeleton/bootstrap/app.php}`、`cmd/scc/main.go`、`conformance/level-1/negative/invalid-kernel/expected/diagnostics.json`。
