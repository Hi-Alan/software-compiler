# RFC-0007: Internationalization / Localization（拆分落点裁决）

| Field | Value |
|-------|-------|
| **Status** | `accepted`（owner 2026-10-15。D1–D7、locale 拼写、JSON 形状已写入 §11。**§11 阶段 B 已交付**（S6b-B，BIR 0.6）。） |
| **Created** | 2026-07-27 |
| **Updated** | 2026-10-15（owner 批准 §11 裁定）。2026-10-09：S6b-A 新增 §11，报告 `docs/planning/integrate-sc-mini/reports/S6b-A.md` |
| **Closes** | `lookup.yaml` `unspecified.localization: [display_i18n, code_plus_name]`（"No cross-system normative shape yet"） |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.4（新增 `localized_string` 字段类型）；[03-patterns.md](../../spec/03-patterns.md)（i18n 非 Pattern 裁决 + 协调说明）；[patterns/registry/lookup.yaml](../../patterns/registry/lookup.yaml)（`display_i18n` / `code_field` 出 unspecified）；Presentation Spec（结构标签 i18n）。**§11 追加**：BIR 应用级 `locales:`（需 BIR 0.5）、I18N 诊断码族、target 词汇表 `storage.i18n` / `paths.i18n_*` |
| **Conformance** | Level 2（Kernel `localized_string`）+ Presentation 层（结构标签）；i18n **非独立 Pattern** |
| **Reference case** | [patterns/registry/lookup.yaml](../../patterns/registry/lookup.yaml) `unspecified.localization`；[docs/patterns/lookup.md](../../docs/patterns/lookup.md) §未确定语义；EP-13 code+name；OD-07 enum 判据 |

---

## 1. Summary

i18n / localization **不是业务 Pattern**，而是横切关注点：它无业务不变量、不展开动作/页面、不产生记录级语义。本 RFC 裁决其**拆分落点**：

- **内容 i18n（content i18n）**——目录 display 值、code+name 拆分——进 **Kernel**：新增 `localized_string` 字段类型（参数 `locales` / `fallback`），作为 `lookup` 目录的 `display_field`；`lookup` 新增 proposed `display_i18n` / `code_field` 参数落实 code（稳定 Kernel key）+ name（本地化）拆分。
- **结构标签 i18n（structural-label i18n）**——实体/字段/枚举的 `label`——进 **Presentation / Target 层**消息目录，**不进 BIR**；与 [02-kernel.md §3.3-3.4](../../spec/02-kernel.md) 将 `list_columns` / `form_fields` deprecated-toward-PS、禁止 Target 污染的轨迹一致。

并给出 `enum` / `lookup` / `reference` 与 i18n 的**协调矩阵**（§6）。

§11（S6b-A，2026-10-09）追加「与 sc-mini 实现的整合」：静态轨 key 体系、语料位置、`locales` 落点；动态轨 `localized_string` 的**语义契约**与**物理实现选型**；两个 target（vue-cap / laravel-cap）的产物形态。**其中 §11.0 的归属裁决是本 RFC 的先决结论**：i18n 数据怎么存、叫什么文件名、落在哪个目录是 target 词汇表；有哪些 key、如何发现/合并/校验/回退是编译器机制；应用支持哪些语言是 BIR 顶层的一条应用级清单。

---

## 2. Motivation

当前 `lookup.yaml` 把 `localization` 列在 `unspecified`，理由「No cross-system normative shape yet」。但 i18n 需求真实存在（国家/币种/付款条件等字典表需多语 display，code 与 name 分工），且必须与现有构造协调，否则各 Target 对「display 是否多语」「label 是否翻译」口径漂移。

需裁决三件事：

1. i18n 是否该成为独立 Pattern？——否（无业务不变量）。
2. 内容 i18n 该进 Kernel 还是各 Pattern 重复参数？——进 Kernel（横切所有 label-bearing 构造，单一类型优于重复参数，满足 02-kernel §1 准入论证的反向约束：需证明为何是 Kernel 而非纯 Pattern 参数，见 §5）。
3. 结构标签 i18n 该放哪？——Presentation / Target 层，不污染 BIR（对齐 Target 污染检查 §3.4）。

---

## 3. Corpus Evidence

| 样本 | 语料 | 形态 | 简述 |
|------|------|------|------|
| **code + name 拆分** | **EP-13** | strong | Company/Site 等既有稳定 code（Kernel key）+ 本地化 name |
| **多语言 display** | lookup 候选集 | convergent | 国家/币种/付款条件等字典需按 locale 展示 |
| **enum 封闭值** | OD-07 | strong | 取值封闭→`enum`；i18n 仅翻译选项 label，values 不变 |
| **结构标签** | 全体 | universal | 实体/字段 `label` 是呈现概念，与业务语义无关 |

证据强度：code+name 与字典多语为收敛级；结构标签 i18n 属呈现层，由 Presentation Spec 承载。

**不得声称语料完备。** 本 RFC 以 ERP 字典多语、枚举标签翻译为第一适用域；RTL、复数/性别形态、日期/数字格式本地化另议（属 Presentation / Formatting 层）。

---

## 4. Design

### A. 拆分落点（采纳）

```
# Kernel：内容 i18n 载体
FieldType += localized_string
  params: { locales: Locale+, fallback: Locale }

# Pattern lookup：内容 i18n 主载体
lookup.params += {
  display_i18n: Boolean,     # display_field 是否 localized_string
  code_field:   FieldName,   # 稳定 Kernel key（如 code），与 name 拆分
}

# Presentation / Target 层：结构标签 i18n
entity.label / field.label / enum.value.label → 消息目录（locale → 文本）
```

| 优点 | 缺点 |
|------|------|
| Kernel 单一 `localized_string` 覆盖所有内容 display，避免各 Pattern 重复参数 | 需扩展 BIR / CapIR schema |
| code+name 拆分清晰（code 稳定、name 本地化），对齐 EP-13 | `display_i18n` 与既有 `reveal_field`/`sentinel`/`sort_field` 需保证正交 |
| 结构标签归 PS，不污染 BIR（对齐 Target 污染检查） | 结构标签的多语需 PS 工具链落地，非本 RFC 范围 |

### B. 独立 i18n Pattern（否决）

把 i18n 做成业务 Pattern（带 Expansion 产出动作/页面）。

| 优点 | 缺点 |
|------|------|
| 概念独立成库 | 无业务不变量、不展开动作/页面——违反 [03-patterns.md §1](../../spec/03-patterns.md) Pattern 定义 |
| — | 与「i18n 横切所有 label/display」的本质冲突；Pattern 是宿主级声明，无法优雅 adorn 全局标签 |

**否决 B。**

### C. 纯 Presentation 层（不引入 Kernel 类型）（否决为默认）

内容 i18n 也全部由 Target/PS 承载，BIR/Kernel 不动。

| 优点 | 缺点 |
|------|------|
| Kernel 概念数不增 | `lookup` 字典的 display 多语是**编译期可分析的 IR 构造**（CapIR 已有 `display_field` / `catalog_role`），推给 Target 会丢失确定性展开契约 |
| — | code+name 拆分是元模型级事实（code 是稳定 Kernel key），不应只在运行时解决 |

**否决 C 为默认**；但结构标签 i18n 确走 Presentation 层（与 C 在标签侧一致）。

---

## 5. Kernel vs Pattern（localized_string 准入论证）

`localized_string` 作为 Kernel 字段类型，须满足 [02-kernel.md §1](../../spec/02-kernel.md) 的反向约束——证明它**无法纯作既有 Pattern 参数**表达：

| 问题 | 为何进 Kernel 而非纯 Pattern 参数 |
|------|----------------------------------|
| 「display 值是否多语？」 | 横切**所有** label-bearing 构造（lookup 目录 display、`reference` 目标 display、任意 `localized_string` 字段）；若作 `lookup` 私有参数，则非 lookup 实体的 localized 字段无处承载 |
| code+name 拆分 | `code`（稳定 Kernel key）与 `name`（本地化）是字段级事实，属元模型类型层，非某 Pattern 参数 |
| 与 `reference` 投影耦合 | `reference` 的展示值来自目标 `display` 字段；若目标是 `localized_string`，引用投影自动继承——该继承由 Kernel 类型解析，非 lookup 参数能覆盖 |

**为何不是新 Pattern：** i18n 无业务不变量、不展开动作/页面；它 adorn 既有 Kernel 构造（字段类型）与 Pattern 输出（lookup display），本身不构成独立可展开单元。

**Escape 影响：** 本 RFC 不增加 Escape 面。RTL、复数/性别、日期数字格式本地化等继续走 Presentation / Formatting 层或 Target 扩展。

---

## 6. 协调矩阵：enum / lookup / reference × i18n

| 构造 | 层 | i18n 角色 | 机制 |
|------|----|----------|------|
| `enum`（Kernel 字段类型） | Kernel | 仅翻译选项 label | label 映射 / 消息目录（**Presentation 层**）；`values` 保持封闭稳定（OD-07） |
| `reference`（Kernel 字段类型/关系） | Kernel | 继承目标 display | 解析目标实体 `display` 字段；目标是带 `localized_string` 的 `lookup` 目录时自动继承多语 display |
| `lookup`（Pattern） | Pattern | **内容 i18n 主载体** | `display_i18n` 参数 + `code_field` 拆分（code=稳定 Kernel key，name=本地化）；`localized_string` 作 `display_field` |
| Kernel 标签（entity/field `label`、enum 值 label） | Presentation | 结构标签 i18n | 消息目录（locale→文本），**不进 BIR** |

**关键不变量：**

- `enum.values` 永不被 i18n 改变——i18n 只动 label，不动值（OD-07 封闭集判据）。
- `reference` 不感知 i18n——多语 display 由目标 `display` 字段的 `localized_string` 类型决定，引用投影透明继承。
- `lookup.display_i18n` 与 `reveal_field` / `sentinel_field` / `sort_field` **正交**：哨兵/排序/条件联动基于 code 与结构字段，不受 name 本地化影响。
- 结构标签 i18n 经 Presentation Spec 承载，BIR 源文本不含 locale 表（对齐 02-kernel §3.4 Target 污染检查）。

---

## 7. Normative Text（已落地，informative）

> **已落地**：`localized_string` 的 Kernel 规范文本已写入
> [spec/02-kernel.md §2.4](../../spec/02-kernel.md)（Level 2，`locales` / `fallback`）。
> 本节保留为**决策档案**与形状说明；符合性判定以 spec 正文为准，本节不得作为第二份 MUST。
> `lookup` 参数侧仍以 registry 的现行 schema 为准。

### 7.0 Kernel 字段类型（归档形状）

```
FieldType ::= string | enum | reference | localized_string | ...
localized_string ::= {
  locales: Locale+,     # 支持的 locale 集合
  fallback: Locale      # 缺失时的回退 locale
}
```

`localized_string` 仅用于**内容 display**（如 lookup 目录的 `name`）；结构 `label` 不进 BIR。

### 7.1 lookup 参数（归档形状）

| 参数 | 类型 | 必填 | 默认 | 语义 |
|------|------|------|------|------|
| `display_i18n` | Boolean | 否 | `false` | `display_field` 是否为 `localized_string`（多语 display） |
| `code_field` | FieldName | 否 | — | 稳定 Kernel key 字段（如 `code`），与本地化 `name` 拆分；必须存在于宿主 |

`display_i18n=true` 时 `display_field` 必须解析为 `localized_string` 类型，否则 `PAT-002`。`code_field` 必须存在于宿主字段，否则 `KERN-009`。

---

## 8. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-002` | error | `display_i18n=true` 但 `display_field` 非 `localized_string` |
| `KERN-009` | error | `code_field` 不存在；`localized_string` 缺 `locales`/`fallback` |
| `PAT-CONFLICT-001` | error | `display_i18n` 与既有 display 决议冲突 |
| `I18N-001`…`I18N-007` | error/warning | 语料与锁文件校验，见 §11.9（沿用 S2a 映射表已登记号位） |
| `I18N-008`…`I18N-012` | error | §11.9 新增：应用级 `locales` 与字段级 `locales`/`fallback` 的一致性、target `storage.i18n` 覆盖契约、locale 查询能力越界 |

---

## 9. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| `localized_string` 字段类型 | — | **Specified（本 RFC）** | MUST |
| `lookup.display_i18n` / `code_field` | — | MAY（proposed） | MAY |
| 结构标签 i18n（Presentation） | — | MAY | MAY |

---

## 10. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| localization 未定项 | lookup.yaml `unspecified` | 本 RFC `draft` | pending | — |
| code + name | EP-13 | 本 RFC | pending | — |
| enum 封闭值 | OD-07 | — | 02-kernel §2.4 | — |
| 呈现层轨迹 | 02-kernel §3.3-3.4 | 本 RFC（标签归 PS） | — | — |

详见 [appendix-a-traceability.md](../../spec/appendix-a-traceability.md)。

---

## 11. 与 sc-mini 实现的整合（S6b-A，2026-10-09）

> **本节只做裁决与设计，不含代码。** 任务文件 `tasks/S6b-i18n.md`「阶段 A：修订 RFC」末尾写明**写完停下等人审**；阶段 B 须待本节获批后由 lead 派发。
>
> **事实基础（逐条可核）**：sc-mini `internal/pass/i18n_*.go`（12 个文件）、`internal/tir/i18n.go`、`docs/i18n.md`；父项目 `spec/02-kernel.md` §2.4 / §3.3 / §3.4 / §4、`schemas/business.ir.schema.yaml`、`internal/bir/validate.go:41`（`supportedVersions`）、`internal/prespec/types.go`（`View` / `ColSpec`）、`internal/tir2/frontend.go`（`Page` / `PageCol` / `PageField` / `Menu`）、`templates/vue-cap.v2/target.v2.yaml`、`templates/laravel-cap.v2/target.v2.yaml`、`templates/vue-cap.v2/skeleton/src/lang/`。
>
> **本节沿用 §1 的裁决不动**：i18n 不是 Pattern；内容 i18n 进 Kernel（`localized_string`）；结构标签 i18n 进 Presentation / Target 层，不进 BIR 的语料表。

### 11.0 归属裁决（先决问题）：i18n 数据的存储方式属于哪一层

**判据**（`00-decisions.md` §1 D-bir / D-target，以及本项目最高优先级约束「编译器不认识业务，也不认识 target」）：

| 问题 | 若答案 |
|---|---|
| 这个决定换个 target 会变吗？ | 会 → 归 **target 词汇表**（`target.yaml` / overlay 注册表） |
| 这个决定换个业务类型会变吗？ | 会 → 归 **BIR 声明或 Pattern 参数** |
| 它是机制还是约定？ | 约定（路径怎么拼、键叫什么）→ 归 **target**；机制（如何合并、如何校验）→ 归 **编译器** |

**逐项裁决：**

| # | i18n 里的决定 | 换 target 变？ | 换业务变？ | 机制 / 约定 | **归属** |
|---|---|---|---|---|---|
| 1 | 动态轨的**物理存储形态**（每实体集中 JSON / 每字段 JSON / 翻译表 / 每 locale 真列） | **会**（引擎能力决定） | 不会 | 约定 | **target 词汇表 `storage.i18n`**；机制（类型解析、契约校验、DP/SRA 传播、能力诊断）留编译器 |
| 2 | **产物语料**的落盘位置与文件格式（`src/i18n/<locale>.json` / `lang/<locale>/<group>.php`） | **会**（路径与语言拼写） | 不会 | 约定 | **target 词汇表 `paths.i18n_*`** |
| 3 | **输入语料**目录与文件命名（`<输入目录>/i18n/<locale>.yaml`） | 不会（同一份语料同时喂前后端） | 不会 | 约定（编译器固定） | **编译器输入契约**，target 不得声明 |
| 4 | **key 体系**（`Entity.label`、`Entity.fields.<f>.label`…） | **不会**（同一 key 必须同时出现在前端与后端） | **会**（由 IR 坐标派生） | **机制** | **编译器**；target 只决定载体格式，**不得重命名 key** |
| 5 | **locale 集合与源语言** | 不会（前后端共享） | 不会（应用级事实） | 应用级声明 | **BIR 顶层应用级声明**（与 `app` / `units` / `currencies` 同级，需 BIR 0.5） |
| 6 | 语料的**写语义**（scaffold once / 产物 generated / 缺失报告 / 源语言锁） | — | — | 机制 | **编译器**（S2b once writer + manifest） |

**结论（一句话）：**

> **「怎么存、叫什么文件名、落在哪个目录」是 target 词汇表；「有哪些 key、这些 key 的语义坐标是什么、语料如何被发现/合并/校验/回退」是编译器机制；「这个应用支持哪些语言」是 BIR 顶层的一条应用级清单。**

三者的边界一旦混写，会直接破坏既有约束：

- **存储形态若进编译器或 BIR**：换引擎（JSON 列 → 无 JSON 支持的引擎）就得改规范或静默降级，违反「目标无法满足已声明语义时须显式诊断，不得静默降级」（`docs/patterns/i18n.md` §3.2）。
- **key 体系若进 target**：同一个字段标签在前端 JSON 与后端 PHP 里会是两个不同的 key，缺失语料的诊断（I18N-002 / 005 / 006）失去统一判据，跨 target 一致性无从校验。
- **locale 集合若进 target**：前后端各自声明，同一应用的语言集可能分裂，而语料是单一输入、无法按 target 分裂——违反「同一事实只应有一处权威声明」（RFC-0017 §4.1.3 同一条判据）。
- **BIR 承载存储策略**：已由 `docs/patterns/i18n.md` §3.2 明确否决（不声明 JSON 列名或存储策略）；本节不再重开。

### 11.1 静态轨：key 体系（编译器机制，闭集生产者）

key **不是**一张可配置的拼写表，而是 IR 坐标的函数：编译器从 BIR / PS / TIR 的既存 label-bearing 坐标**派生** key 集，target 只决定把它写成 JSON 还是 PHP。因此 key 体系是机制，且生产者必须是**闭集**（新增生产者 = 新增一类 IR 坐标，须同步本表）。

sc-mini 实测的生产者在 `internal/pass/i18n_keys.go` 与 `internal/pass/lower_i18n.go:collectMessageSet`。下表逐条给出父项目的对应坐标与本批落地状态：

| # | key 形态 | sc-mini 生产者 | 父项目的对应坐标（实测） | 本批状态 |
|---|---|---|---|---|
| 1 | `app.title` | `doc.App.Title` | BIR `app.title`（`app` 段 required `[name, title]`，空为 `KERN-007`） | 可落地 |
| 2 | `<Entity>.label` | `entity.Label` | BIR `entity.label`（`internal/bir/types.go:123`） | 可落地 |
| 3 | `<Entity>.fields.<field>.label` | `field.EffectiveLabel()` | BIR `field.label`（`types.go:139`） | 可落地 |
| 4 | `<Entity>.fields.<field>.values.<value>` | enum 值本身，PS 枚举标签优先 | BIR `field.values`；`ColSpec` 无逐值标签 | **已裁 D6**：源文案 = 枚举 token。key 用 token。日后 PS 若有逐值标签，只替换源文案，不改 key |
| 5 | `<Entity>.constraints.<name>.message` | `constraint.Message` | BIR constraint message（非空由 `PAT-VAL-013` 保证） | 可落地 |
| 6 | `<viewID>.label` | PS `view.Label` | **PS `View` 无 label 字段**（`prespec/types.go:12-21`）；源在 `tir2.Page.Label` | 可落地（源在 TIR，不在 PS） |
| 7 | `<viewID>.columns.<col>.label` | PS column label | PS `ColSpec.Label`（`prespec/types.go:61`）+ `tir2.PageCol.Label` | 可落地 |
| 8 | `<viewID>.columns.<col>.values.<val>` | PS column 枚举标签 | **PS `ColSpec` 无 `Labels` 字段** | **不产出**（D6：不发明逐值标签字段） |
| 9 | `menu.<path>` | `fe.Menu[].Title` | `MenuCap` 只有 `Title` 与 `Path`（`capir/types.go`），无 `name` | **已裁 D5**：key = `menu.` + 去掉首 `/`、把 `/` 换成 `.` 的 path（`/customers` → `menu.customers`）。Title 是源文案，不作 key。本 RFC 不新增 name |
| 10 | `<viewID>.actions.<id>.label` | page action label | `Page` 无 actions 字段 | **不产出**（D7：无稳定坐标则不造 key，不预留号位） |
| 11 | `<viewID>.related.<id>.label` | related list label | `Page` 无 related 字段 | **不产出**（D7，同上） |
| 12 | `ui.*` / `err.*` / `locale.label` | **22 条固定 chrome 写死在 Go 里，且源文本是中文**（`lower_i18n.go:21-48`） | — | **改归 target**（见下） |

**第 12 行的处置（本节的一条独立裁决）**：固定 chrome（`ui.action.save`、`err.not_found`、`locale.label`…）的 **key 与源文本都不属于编译器**。理由：

1. 它们是**骨架/外壳的文案**，没有任何 IR 坐标支撑——编译器无法判定某个应用是否需要「上一页」这个按钮；
2. sc-mini 把它们连同**中文源文本**写进 Go，等于编译器认识了 target 的语言与 UI 词汇，直接违反 D-target；
3. 父项目**已经有**承载它的地方：`templates/vue-cap.v2/skeleton/src/lang/{zh_CN,en}.json` 里的 `app.` / `auth.` / `common.` / `list.` 前缀，就是 shell 自有词汇，且 `list.vue.jet` 已在调用 `t('common.actions')`、`t('common.confirm_delete')`、`t('list.keywords_placeholder')`。

→ **裁决**：chrome key 与其源文本由 **target 的 skeleton / 词汇表**承载；编译器只派生上表 **#1–#7 与 #9** 这些**有 IR 坐标**的 key。#8、#10、#11 本轮不产出（D6、D7）。I18N-005 / I18N-006 的「未知 key」判定对 chrome 前缀不适用（它们不是 IR 坐标），这一点阶段 B 实现时必须在分类器里显式排除，否则 skeleton 语料会被当成孤儿 key 报警。

**表单字段不引入视图级副本**：sc-mini 的表单字段复用实体级 key（`i18n_stamp.go:41-45` 只在 `LabelKey` 为空时填 `keyEntityFieldLabel`），本 RFC 沿用——页面级字段标签若要覆盖，走 PS 的列/字段 label，不新增 `<viewID>.fields.<f>.label` 这一族 key。

#### 11.1.1 坐标代数（ViewID 与未知键判定）

**ViewID（#6 / #7 的 `<viewID>`）** MUST 由页面路径唯一派生，与参考实现一致：

1. 去掉 leading `/`；
2. 将 `/` 替换为 `.`；
3. 去掉路由参数前的 `:`（例：`/customers/:id/edit` → `customers.id.edit`）；
4. 空路径 → `root`。

**MenuKey（#9）** MUST 为 `menu.` + path 去掉首 `/` 并将 `/` 换为 `.`。

**I18N-005 / I18N-006 的坐标比较** MUST 只比较 key 的**第一个点段**（top-level coordinate）是否在 IR 派生闭集内；chrome 前缀 `{ui., err., locale.}` MUST 显式排除（见 §11.1 第 12 行）。

### 11.2 静态轨：语料文件位置

**输入语料（编译器输入契约，非 target 词汇）：**

```
<输入目录>/                       # 与 business.ir.yaml、presentation.yaml 同级
  business.ir.yaml
  presentation.yaml
  i18n/
    <locale>.yaml                 # 每个目标语言一个文件；源语言不写语料
```

- 目录定位沿用 `presentation.LoadFromDir(inputDir)` 的既有形状：**固定**为 `<输入目录>/i18n/`（D-45 #28-⑦；**不提供** CLI 语料目录覆盖参数）。
- 文件名 locale **不在**应用级 `locales:` 清单中的语料文件 MUST NOT 被静默丢弃；实现 MUST 发出可见 warning（R6），编译仍 MAY 继续。
- **文件名即 locale**，`locale:` 的可选冗余断言见 §11.4。
- 输入语料 **不是产物**：不进 staging、不进 `.scc-manifest.json`，因此不受「不在 manifest 里、也不是 once 的文件在发布时被清掉」（D-output）的约束。**阶段 B 必须保证输入语料目录不在产物树内**，否则会被发布逻辑清掉（`reports/S3-0-estimate.md` §7.6 已登记同类风险）。

**产物语料（target 词汇表 `paths.i18n_*`）：** 见 §11.8。

**三类写的语义（沿用 S2b 机制，不由 target 声明）：**

| 产物 / 文件 | 写语义 | 进 manifest |
|---|---|---|
| 输入语料 `i18n/<locale>.yaml` | **不是产物**；`scc i18n scaffold` 用 **once**（存在即不动，已翻译的内容不被覆盖） | 否 |
| 产物语料（`src/i18n/*.json`、`lang/<locale>/*.php`） | **generated**，每次重编重写 | 是 |
| 缺失键报告 | **generated**，写进**产物树**（不写回输入目录） | 是 |
| 源语言锁（sc-mini `i18n/.source`） | **不照搬**：移到显式的 `scc i18n` 初始化/scaffold；compile / validate **不隐式写输入目录** | 否 |

最后一行采纳 `reports/S2b.md` §131 的移交结论：sc-mini 的 `internal/pass/i18n_source_lock.go` 会在编译期往输入目录写 `.source`，父项目的编译与校验路径不得有输入侧写副作用。

### 11.3 静态轨：`locales` 放在哪里

三候选：**BIR 顶层** / 独立应用配置文件 / target 配置。

**采纳：BIR 顶层应用级声明**（与 `app` / `units` / `currencies` 同级），形态对齐 RFC-0017 的 `units` / `currencies` 先例：

```yaml
version: "0.5"
app: { name: crm, title: 客户管理 }

locales: [zh_CN, en]       # 应用级；首项 = 源语言（= 回退语言）
entities: [...]
```

- **可选**：不使用 i18n 的应用 MUST 省略 `locales:`，MUST NOT 声明空表（同 `units` 的规则）。
- **首项 = 源语言**：与 `units.<dimension>.standard`（该量纲唯一的标准单位）同构——源语言是「回退的唯一落点」，不允许两处声明。
- **标签拼写（owner 2026-10-15）**：语言集是 BIR 事实。拼写形态由 **target 选定**，同一 target 内只允许一种。example 取 `zh_CN`。产物文件名、skeleton 语料与本清单使用这一种。编译器不另造第二套（不得清单写 `zh-CN`、产物写 `zh_CN`）。

**否决「target 配置」**：前后端两个 target 各自声明语言集，同一应用的 key 集会分裂；而语料是单一输入，无法按 target 分裂。违反「同一事实只应有一处权威声明」（RFC-0017 §4.1.3）。

**否决「独立应用配置文件」（`locales.yaml` / `app.yaml`）**：RFC-0017 §4.1.4 的三条理由逐条适用——

| # | 理由 | 对 `locales` 同样成立 |
|---|---|---|
| 1 | 版本门控、诊断定位、`schemas/` 与 `internal/bir/` 的一致性测试**只对 `business.ir.yaml` 生效**；新增文件 = 全部机制要扩一遍，收益为零 | `schema_consistency_test.go` 的 drift guard 与 `validate.go` 的 `supportedVersions` 同样只覆盖 BIR |
| 2 | 跨文件时诊断只能给出一个位置 | 「字段级 locales 越出应用级 locales」（I18N-008）需要同时指认字段位置与语言清单位置 |
| 3 | 单一来源 | sc-mini 的 `locales:` 与 `i18n/locales.yaml` **二选一**（I18N-001）本身就是这条理由的反例；父项目直接取消第二个位置，I18N-001 转为 reserved（见 §11.9） |

**关于「薄 BIR」的正面论证**：薄 BIR 约束的是**业务语义不进 BIR**（D-bir：sc-mini 放在 BIR 里的 Actions / Services / Metrics / Scopes 改由 Pattern 参数、`capabilities` 注册表或 CEL 表达）。`locales:` 不是任何实体的业务语义，而是**应用级事实**，与已在 BIR 顶层的 `app:`（name/title）、`units:`、`currencies:` 同类。进 BIR 的只有**一行语言清单**；**语料表与每条文案都不进 BIR**（源语言文案的唯一权威位置仍是 BIR/PS 的 `label`，见 §11.4）。

**字段级与应用级的关系（必须写清，否则两套 locales 会打架）：**

| 声明 | 位置 | 约束 |
|---|---|---|
| `locales:` | BIR 顶层 | 应用支持的语言集；首项 = 源语言 |
| `localized_string.locales` | Kernel 字段类型参数（§7.0） | **MUST 是应用级 `locales` 的子集**，否则 `I18N-008` |
| `localized_string.fallback` | Kernel 字段类型参数 | MUST ∈ 该字段的 `locales`；**缺省取应用级源语言**，否则 `I18N-009` |

**代价（设计已批准，阶段 B 未派）**：新增顶层段 = BIR 版本位推进到 **0.5**——`schemas/business.ir.schema.yaml` 的 `version` 枚举、`internal/bir/validate.go:41` 的 `supportedVersions`、`schema_consistency_test.go` 的 drift guard 三处要同步。这一位只服务 `locales:`。RFC-0022 不给 `Entity` 加 `Scopes`，不与本段争版本位。

> **修订注记（owner 2026-10-16 裁定，S6b-B 落地）**：上段原句保留作沿革。**版本位改为 `0.6`，不是 `0.5`**——`0.5` 已被 RFC-0023 占用：`internal/bir/validate.go:52-54` 逐字写明 `0.5 (RFC-0023) adds the 'date' / 'datetime' field types`，`schemas/business.ir.schema.yaml:26` 同样归于 RFC-0023（该 RFC 于 2026-10-15 转 `accepted`，D-30）。三处同步照原计划执行，只是版本号取 `0.6`；`locales:` 出现在 `version < 0.6` 时以 `PROC-001` 拒绝（族码，不新开号）。另：本节两处引的 `internal/bir/validate.go:41` 已漂移（现为 `memberNamePattern`），`supportedVersions` 实际在 `validate.go:47-58`。

### 11.4 静态轨：两条 sc-mini 规则的处置

**规则一「源语言没有语料文件」（sc-mini 1a，`I18N-004`）——保留。**

理由不是沿用 sc-mini 的偏好，而是父项目的既有事实：`spec/02-kernel.md` §4 规定 `label` 无缺省、缺失或空值为 `KERN-007`，即**源语言文案的唯一权威位置是 BIR / PS 的 `label`**。若允许源语言语料文件，则同一条文案有两处权威，且语料里的源文案不受任何校验约束其与 BIR 一致。**保留 `I18N-004`（error）是把「单一权威」变成可执行的**。

推论（作者可见）：**源语言文案的编辑入口是 BIR / PS，不是语料目录**；语料目录只承载目标语言。

**规则二「文件内的 `locale:` 才是权威」（sc-mini 1a，`I18N-003`）——不保留，反转优先级。**

- sc-mini 的实测行为是 inline 优先：`tag := inlineLocale; if tag == "" { tag = base }`（`i18n_manifest.go:120-123`），文件名的 locale 只在 inline 缺省时兜底。
- 父项目改为 **文件名是权威**，`locale:` 降级为**可选的冗余断言**；两者都在且不一致 → `I18N-003`（error，语义与已登记码一致，只是优先级反转）。

理由：locale tag 出现在**路径**里，「哪个文件对应哪个 locale」才在文件系统层面唯一——`scc i18n scaffold <locale>` 只需一个参数，缺失键报告的命名、产物语料的命名、诊断给出的位置全部按文件名走；把权威放在文件内，会让「同一目录两个文件声明同一 locale」退化成运行期才发现的错误。

### 11.5 动态轨：`localized_string` 的语义契约（先契约，后实现）

**顺序是本节的方法论核心**：先定义与存储无关的语义契约，**再**独立评估物理实现。D1–D7 已裁，不由存储方式反向决定（任务文件第 2 条）。

| # | 维度 | 契约（target 无关） | 状态 |
|---|---|---|---|
| C1 | 语言集合 | 字段级 `locales` ⊆ 应用级 `locales`；`fallback` ∈ 字段级 `locales`，缺省 = 应用级源语言 | 定 |
| C2 | 读·回退 | 读 locale L：`v(L)`；L 缺失或空 → `v(fallback)`；fallback 亦缺失或空 → 空值（**不是报错**）。**逐值回退**，不构造 locale 链 | 定 |
| C3 | 读·缺失 vs 空值 | 「该 locale 的键不存在」与「键存在但为空串」**等价**，都触发 C2 的回退 | 定 |
| C4 | 写·部分更新 | **MUST 支持**部分 locale 更新。载荷中未出现的 locale **保留原值**，不得清空 | 定 |
| C5 | 写·删除 | 删除某个 locale 的译文 MUST 是**显式动作**（显式空值或删除指令），不得由「未出现在载荷里」隐含 | 定 |
| C6 | 写·校验 | 校验作用于**原值 + 全部译文的并集**：任一 locale 的译文违反字段约束即**拒绝整次写入**，不按 locale 部分接受。译文本身不是必填 | 定 |
| C7 | 查询与比较 | **已裁 D1**：不禁止 locale 参与查询 / 过滤 / 排序 / 搜索。某字段参不参与，由该字段自己的声明（如 search Pattern 的 `fields`）与 target 的查询能力决定。字段已声明参与而所选策略做不到 → `I18N-011`，禁止静默改按源语言排 | 定 |
| C8 | 引用显示 | 引用投影的显示值按**请求 locale** 解析并回退；sc-mini 的「引用 `*_label` 仅默认语言」**不作为规范** | 定 |
| C9 | SRA 字段授权 | 字段被裁 → 原值与全部译文一并裁；字段运行时过滤 → 同上。**授权以字段为单位，不以 locale 为单位** | 定 |
| C10 | 导入导出 | **已裁 D4**：声明里多语字段只写一次字段名（与 RFC-0019 的 `columns` 一致）。文件表头展开为每个 locale 一列，形如 `name@zh_CN`。不另加「原值」列。字段被裁则全部分列消失（C9）。导入认同一套表头；未知 locale 报错 | 定 |
| C11 | 并发更新 | **已裁 D2**：冲突单位是整行，合并单位是 locale 键。并发冲突则整次写入失败，不按 locale 部分提交。逐 locale 锁不在本轮。锁的实现归 target | 定 |

**已裁项（owner 2026-10-15；不由存储方式反推）：**

| # | 裁定 |
|---|---|
| D1 | 不禁止 locale 参与查询 / 过滤 / 排序 / 搜索。参不参与由字段声明与 target 能力决定。做不到则 `I18N-011`，禁止静默改按源语言排 |
| D2 | 冲突单位是整行；合并单位是 locale 键（C4：未出现的 locale 保留；C5：删除必须显式）。并发冲突则整次写入失败。逐 locale 锁不在本轮。行锁或版本号归 target，语义不随 JSON 列或翻译表改变 |
| D3 | 新增 locale 不迁移旧数据：旧行上该键缺席，读取走 C2。从清单去掉的 locale 退出目录与查询面；已存文本保留且不再读出。编译器不生成清除迁移。真列策略若要删列，是 target 的显式操作，默认不删 |
| D4 | 非多语字段的表头仍是字段名。`localized_string` 在 `columns` 里只出现一次；表头为 `{字段}@{locale}`（`name@zh_CN`）。`@` 不与字段名、也不与 `zh_CN` 相撞。不另设「原值」列。未知 locale 的导入表头报错，不静默丢弃 |
| D5 | 菜单 key 用 path，不给 `MenuCap` 加 `name`。`/customers` → `menu.customers`。见 §11.1 #9 |
| D6 | 枚举值的源文案就是取值 token。key 不变。`ColSpec` 无逐值标签，本轮不发明该字段，§11.1 #8 不产出。日后若有逐值标签，只替换源文案 |
| D7 | 视图动作与 related-list 的 key 本轮不产出。`Page` 无这两类字段。无稳定坐标则不造 key，不预留号位 |

**不沿用 sc-mini 4e 的三条**（`docs/i18n.md`「已定案 4e」，任务文件明令不得设为统一约束或默认）：

| sc-mini 4e | 本 RFC |
|---|---|
| locale 不进 SQL（列表搜索、service filter、引用 `*_label` 仅默认语言） | **不作为全局禁令**（D1）。字段已声明参与而 target 做不到时，`I18N-011`。引用显示见 C8 |
| PUT 全量替换 `name` + `i18n` | **不作为规范**：C4 要求 MUST 支持部分更新，C5 要求删除必须显式 |
| 接受缺口 D4 PATCH（部分 locale 更新）不拉回 MVP | **拉回**：C4 是契约的一部分，不是缺口 |

复数 / 性别形态、RTL、日期与数字格式本地化**不在本契约内**（RFC-0007 §5 Escape 已排除，归 Presentation / Formatting 层）。这些格式类能力当前登记为「**当前不可表达**」（Presentation / Formatting owner 待指定），见 [spec/07-conformance.md §9.1](../../spec/07-conformance.md)。

### 11.6 动态轨：物理实现候选比较与选择

> `docs/patterns/i18n.md` §3.2 写「候选比较见 RFC-0007 §4 A.1」——该锚点在本 RFC 原稿中不存在（悬空引用），**本节即其应指向的位置**（修链接需改 `docs/patterns/i18n.md`，不在本批文件归属内，已登记为发现）。

**候选**（覆盖任务文件点名的 schema 演化、查询、DP 投影、SRA 字段授权、导入导出、并发更新，另加迁移成本与跨 locale 完整性）：

| 维度 | A · 每实体集中 JSON 列 | B · 每字段 JSON 列 | C · 翻译表 | D · 每 locale 独立真列（`name_en`） |
|---|---|---|---|---|
| schema 演化（增删 locale） | 不动 schema | 不动 schema | 不动 schema | **改 schema** |
| 查询 / 过滤 / 排序 | JSON 路径，跨方言能力不一 | 同 A，列数随字段数增长 | JOIN + `WHERE locale`；索引友好、跨方言一致 | 原生列，索引/排序最省 |
| DP 投影 | 一列 → 需按 locale 展开键 | 每字段一列 → 逐字段展开 | 需额外一跳 join | 每 locale 一真列，直接投影 |
| SRA 字段授权 | 列内形状 MUST 为 `{字段: {locale: 文本}}`，投影时按字段键裁剪后才满足 C9。不是「一列天然等于一个字段」 | 逐字段一列，与 C9 同粒度 | 需字段授权 + **行级** locale 过滤 | 授权面膨胀为「字段数 × locale 数」 |
| 导入导出 | 需展开 | 逐字段展开 | 需 pivot | 天然 |
| 并发更新 | 整列替换，逐 locale 锁难 | 逐字段锁 | 逐行锁，粒度最细 | 行锁 |
| 存储 / 迁移成本 | 低 | 中（列多） | 中（表多、join 多） | 高（迁移重） |
| 跨 locale 完整性 | 单列内易保证 | 每字段自洽 | 需外键 / 唯一约束保证 | 列存在性即完整性 |

**选型（owner 2026-10-15）**：每实体一列、每字段一列、翻译表、每 locale 真列都由 target 的 `storage.i18n` 自选。编译器不设默认，也不把其中一种写成跨 target 约束。example 可以选 **A · 每实体集中 JSON 列**。凡使用 JSON 列，文档形状 MUST 为 `{字段: {locale: 文本}}`。C9 靠字段键加投影时按键裁剪成立，并须有会变红的测试。BIR 仍不声明列名。`vue-cap` 不持有存储，只消费 `t(key)` 与动态字段的 locale 解析结果。

**选择记在哪里**：target 的 `storage.i18n` 词汇段（与既有 `storage.column_types` / `storage.aggregates` / `storage.buckets` 同一节、同一**覆盖契约**：**缺条目即构建失败，不产空串**）。列名与「默认语言是否另留真列」是词汇表条目，**不进 BIR、不进语义契约**。JSON 形状不是词汇表可选项。

**换实现不需要换契约**：把 `storage.i18n.strategy` 从 `entity_json` 改成 `per_field_json` / `translation_table` / `locale_columns` 即可；**改了必须仍满足 C1–C11，否则编译器诊断**（`I18N-010` / `I18N-011`）。一致性断言以**语义行为**为准，不把某个物理布局当作跨 target 的验收条件。

### 11.7 「编译器诊断不做 i18n」——保持

沿用 sc-mini 的定案（`docs/i18n.md`「已定案」第 5 条）。补充理由：诊断的读者是**作者/开发者**，其文本随编译器版本演进；一旦诊断文本进入语料，就出现「编译失败时无法产出语料、却又需要语料来渲染失败信息」的自依赖。**诊断码与诊断文本始终是编译器自己的资产，与 §11.2 的产物语料完全隔离。**

### 11.8 两个 target 的产物形态

#### vue-cap（frontend，`root: frontend`）

| 项 | 声明 |
|---|---|
| 产物语料 | `paths.i18n_catalog: "src/i18n/{{ .Locale }}.json"`——每 locale 一个 JSON，key → 译文的扁平映射 |
| 引导文件 | `paths.i18n_index: "src/i18n/index.ts"`——**generated**，串起 locale 集、源语言回退与 JSON import |
| 写语义 | **generated**（每编重写，进 manifest）；不声明 `once` |
| 模板文案 | `list.vue.jet` / `form.vue.jet` 已有 `t('common.*')` 调用面；阶段 B 扩展到 IR 派生 key：列标题（#7）、字段标签（#3）、枚举值标签（#4）、页面标题（#6） |
| 运行时 locale | skeleton 的 `src/plugins/i18n.ts` 现从 `localStorage('scc_locale')` 读取、locale 集硬编码为 `zh_CN` / `en`；阶段 B 改为随产物语料集（应用级 `locales:`） |

**与既有 skeleton 语料的共存（阶段 B 必须处理，本批不实现）**：`templates/vue-cap.v2/skeleton/src/lang/{zh_CN,en}.json` 与 `src/plugins/i18n.ts` **已经存在**，承载 shell 自有 key（`app.` / `auth.` / `common.` / `list.`）。按 §11.1 第 12 行，chrome 归 target，故**不并入编译产物**。example 的标签拼写就是 skeleton 已用的 `zh_CN`（§11.3）：

- 编译产物写 `src/i18n/`（新目录），skeleton 语料保留在 `src/lang/`（shell 资产）；
- 两份 messages 的合并接线由 **vue-cap 模板**完成（skeleton 的 `i18n.ts` 改为 import 编译产物路径，或由新增 generated overlay 承担）——这是 target 模板的改动，不进编译器；
- 同一 target 内清单、产物文件名与 skeleton 只用一种拼写。编译器照该 target 选定的标签写出，不另造 `zh-CN` 与 `zh_CN` 两套。

#### laravel-cap（backend，`root: backend`）

| 项 | 声明 |
|---|---|
| 产物语料 | `paths.i18n_catalog: "lang/{{ .Locale }}/{{ .Group }}.php"`——按 Laravel 的 group 语义，group 由 key 的顶层坐标分类 |
| group 闭集 | `{app, entities, views, menu, ui, errors}`：#1 → `app`；#2–#5 → `entities`；#6–#7 → `views`；#9 → `menu`；运行时 `err.*` → `errors`。#8、#10、#11 不产出。chrome 归 target，故 `ui` 组只在 target 自有 chrome 落入产物时才产出——**无对应 key 的 group 不产出文件** |
| 写语义 | **generated**（每编重写，进 manifest） |
| 校验消息 | 控制器侧 `Lang::get('<Entity>.constraints.<name>.message')` 解析 constraint 消息 key；运行时错误返回 `err.*` 的 key（**不**使用 FormRequest `messages()` 形态） |
| locale 协商 | `Accept-Language` → 命中应用级 `locales` 之一，否则源语言（sc-mini 的 `Negotiate` 行为作为参考，实现在 target 侧） |
| 动态轨 | example 可选每实体一列 JSON。列类型由 `storage.i18n.column_type` 声明；文档形状 MUST 为 `{字段: {locale: 文本}}`。model cast 与 Resource 按字段键展开，并按 C8 / C9 裁剪 |

### 11.9 诊断码

沿用 S2a 映射表（`docs/planning/integrate-sc-mini/code-mapping.md` §4.15）已登记的 `I18N-001`…`I18N-007`，本批处置如下：

| 码 | 级别 | 语义 | 本批处置 |
|---|---|---|---|
| `I18N-001` | error | locales 在 BIR 与 `i18n/locales.yaml` 双处声明 | **转 reserved**：§11.3 取消第二个声明位置，条件不可表达（号位保留不挪用，先例 `PAT-RPT-006`） |
| `I18N-002` | warning | 声明的 locale 无语料文件 / 语料缺 key | 保留并启用 |
| `I18N-003` | error | 语料 inline `locale:` 与文件名不一致 | 保留；**优先级反转**（文件名权威），见 §11.4 |
| `I18N-004` | error | 语料 locale 等于源语言 | 保留并启用（理由 §11.4） |
| `I18N-005` | error | 语料 key 未知但其父坐标在 IR 中存在 | 保留；**chrome 前缀显式排除**，见 §11.1 |
| `I18N-006` | warning | 语料 key 的顶层坐标不在 IR 中 | 保留；同上排除 |
| `I18N-007` | warning | BIR 源语言与 `i18n/.source` 锁文件不一致 | **转 reserved**：源语言锁移到显式 scaffold，编译期不写输入、不比对（§11.2） |

**新增（本批登记，号位自 `I18N-008` 起，已查重不占用既有号位）：**

| 码 | 级别 | 条件 | 出处 |
|---|---|---|---|
| `I18N-008` | error | 字段级 `localized_string.locales` 含应用级 `locales:` 之外的 locale | §11.3 / C1 |
| `I18N-009` | error | `localized_string.fallback` 不在该字段的 `locales` 内 | §11.3 / C1 |
| `I18N-010` | error | BIR 声明了 `localized_string` 字段，但 target 的 `storage.i18n` 未声明（或声明的策略不在 target 支持的闭集内） | §11.6 覆盖契约：缺条目即构建失败，不产空串 |
| `I18N-011` | error | 字段已声明参与按 locale 的查询 / 过滤 / 排序 / 搜索，但所选 target 策略做不到 | D1：显式拒绝，**禁止静默改按源语言排** |
| `I18N-012` | error | 应用级 `locales:` 声明非法（空表、重复项、locale tag 形态非法） | §11.3 |

**不预留死号**：上表之外不再登记。D1–D7 已裁，本批不为此新开号位。导入表头出现未知 locale 时的诊断，在阶段 B 落地时再登记。

**号位 drift（D-39 已闭合）**：`BIR-033` / `BIR-034` / `BIR-035` 曾映射到 `KERN-023` / `KERN-024` / `KERN-025`。这三个条件依赖已否决的 `i18n: true` 作者面，父项目不可表达。owner 裁定映射行改为「暂不迁移」，不注册这三个号。见 `code-mapping.md` §4.2。

### 11.10 阶段 B 的前置条件

| # | 需批准 / 需闭合 | 不批准的后果 |
|---|---|---|
| 1 | ✅ **§11.0 的归属裁决**（存储 = target 词汇表；key = 编译器机制；locale 集 = BIR 顶层应用级） | 已批准 |
| 2 | **BIR 版本位推进到 0.5**（`locales:` 顶层段；schema / `validate.go:41` / drift guard 三处同步） | 设计已批准。版本位在阶段 B 落地；本轮不派阶段 B |
| 3 | ✅ **存储策略归 target**；JSON 列形状 MUST 为 `{字段: {locale: 文本}}`；example 可选每实体一列。不是编译器默认，也不是跨 target 约束 | 已批准 |
| 4 | ✅ **D1–D7**（§11.5） | 已批准 |
| 5 | ✅ **vue-cap 产物语料与 skeleton `src/lang` 共存**（新目录 + 模板侧合并；同一 target 一种标签拼写，example 为 `zh_CN`） | 已批准 |
| 6 | ✅ **KERN-023 / 024 / 025 的号位 drift** | D-39：映射行改为暂不迁移，不注册号。本行不派阶段 B |
| 7 | ✅ **§11.1 第 12 行（chrome 归 target）** | 已批准 |

> **修订注记（owner 2026-10-16 裁定，S6b-B 落地）**：第 2 行原句保留作沿革。**版本位取 `0.6`**，理由同上（§11.3 修订注记）：`0.5` 已由 RFC-0023 的 `date` / `datetime` 占用（`internal/bir/validate.go:52-54`、`schemas/business.ir.schema.yaml:26`）。三处同步已按 `0.6` 落地，`locales:` 的 `version < 0.6` 门控用 `PROC-001`。

### 11.11 本节速览

| # | 裁决 |
|---|---|
| 1 | 存储形态、产物语料路径与格式 → **target 词汇表**；key 体系、语料发现/合并/校验/回退 → **编译器机制**；locale 集 → **BIR 顶层应用级**（BIR 0.5；**修订：实际落地为 0.6**，见 §11.3 / §11.10 #2 注记） |
| 2 | key 由 **IR 坐标派生**（闭集生产者，§11.1 表），target 只决定载体格式，不得重命名 |
| 3 | 固定 chrome（`ui.*` / `err.*`）**改归 target**——编译器只派生有 IR 坐标的 key |
| 4 | 输入语料 `<输入目录>/i18n/<locale>.yaml`（编译器输入契约）；产物语料由 `paths.i18n_*` 声明 |
| 5 | 「源语言无语料文件」**保留**（源文案唯一权威在 BIR/PS 的 `label`）；「文件内 `locale:` 权威」**反转**（文件名权威） |
| 6 | 动态轨**先契约（C1–C11）后实现**。存储策略归 target；JSON 形状固定为 `{字段: {locale: 文本}}`；example 可选每实体一列 |
| 7 | 不把「locale 不进 SQL」「PUT 全量替换」写成全局禁令。字段已声明参与而 target 做不到 → `I18N-011`。D1–D7 已裁 |
| 8 | 编译器诊断 **不做** i18n（保持） |
| 9 | 新增 `I18N-008`…`I18N-012`；`I18N-001` / `I18N-007` 转 reserved |
