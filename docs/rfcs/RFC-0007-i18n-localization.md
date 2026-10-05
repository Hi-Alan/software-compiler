# RFC-0007: Internationalization / Localization（拆分落点裁决）

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-27 |
| **Closes** | `lookup.yaml` `unspecified.localization: [display_i18n, code_plus_name]`（"No cross-system normative shape yet"） |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.4（新增 `localized_string` 字段类型）；[03-patterns.md](../../spec/03-patterns.md)（i18n 非 Pattern 裁决 + 协调说明）；[patterns/registry/lookup.yaml](../../patterns/registry/lookup.yaml)（`display_i18n` / `code_field` 出 unspecified）；Presentation Spec（结构标签 i18n） |
| **Conformance** | Level 2（Kernel `localized_string`）+ Presentation 层（结构标签）；i18n **非独立 Pattern** |
| **Reference case** | [patterns/registry/lookup.yaml](../../patterns/registry/lookup.yaml) `unspecified.localization`；[docs/patterns/lookup.md](../../docs/patterns/lookup.md) §未确定语义；EP-13 code+name；OD-07 enum 判据 |

---

## 1. Summary

i18n / localization **不是业务 Pattern**，而是横切关注点：它无业务不变量、不展开动作/页面、不产生记录级语义。本 RFC 裁决其**拆分落点**：

- **内容 i18n（content i18n）**——目录 display 值、code+name 拆分——进 **Kernel**：新增 `localized_string` 字段类型（参数 `locales` / `fallback`），作为 `lookup` 目录的 `display_field`；`lookup` 新增 proposed `display_i18n` / `code_field` 参数落实 code（稳定 Kernel key）+ name（本地化）拆分。
- **结构标签 i18n（structural-label i18n）**——实体/字段/枚举的 `label`——进 **Presentation / Target 层**消息目录，**不进 BIR**；与 [02-kernel.md §3.3-3.4](../../spec/02-kernel.md) 将 `list_columns` / `form_fields` deprecated-toward-PS、禁止 Target 污染的轨迹一致。

并给出 `enum` / `lookup` / `reference` 与 i18n 的**协调矩阵**（§6）。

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

### A.1 语义声明与物理实现分离

**字段统一声明为 `localized_string`，不采用 `i18n: true` 作者面。** 类型表达字段拥有多语言内容的业务语义；`locales` / `fallback` 是语义参数，不代表物理列布局。BIR 不声明 JSON 列名、翻译表、存储策略或数据库表达式。

语义契约须定义语言集合、回退、缺失与空值的区别、删除译文、字段校验、查询与比较、引用显示以及读写更新行为。当前 `locales` / `fallback` 形状不代表这些规则已全部定案；未确定项由 S6b 阶段 A 补充并审阅，不得由某种存储方式反向决定。

| 物理实现候选 | 适用需求与收益 | 需要评估的成本 |
|---|---|---|
| 默认语言普通列 + 每实体集中 JSON | 保留普通列路径，集中承载多个字段的译文 | JSON 键迁移、字段级授权裁剪、查询索引与并发更新 |
| 每字段多语言 JSON | 每个逻辑字段独立承载多语值 | 标量查询、校验、索引与回退处理 |
| 每实体翻译表 | 按语言查询、独立更新与翻译管理 | 关联查询、回退、约束与事务处理 |

以上均为候选，**集中 JSON 不构成约束，也不作为默认实现方式**。存储方案按 target 能力和应用需求在实现层显式选择；配置归属及 Lower/Renderer 分工由实施设计明确，遵守现有分层边界。不同实现须满足同一语义契约；目标无法满足已声明能力时须显式诊断，不能静默退化为仅默认语言行为。

### A.2 与 sc-mini 实现的整合

sc-mini 静态轨的 key 发现、语料目录、bundle 和 scaffold 可作为实现参考；结构标签继续归 Presentation / Target 消息目录。语言清单位置与语料权威规则仍由 S6b 阶段 A 审阅。

动态轨将 sc-mini 的 `string/text + i18n: true` 语义映射到 `localized_string`。每实体一列 JSON、默认语言留在普通列是一个实现候选；“locale 不进 SQL”、查询与引用标签仅默认语言、PUT 全量替换都是该参考实现的取舍，不提升为本项目规范或默认行为。是否需要按语言查询、如何更新译文，必须先由语义契约确定。

DP 必须保留字段的多语言语义；SRA 的字段读写授权同时覆盖原值和全部译文。导入导出、引用投影与校验不得因物理存储不同而改变约定行为。一致性测试验证这些行为，特定存储布局只在对应实现测试中断言。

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
- 结构标签 i18n 经 Presentation Spec 承载，BIR 不含结构标签消息表（对齐 02-kernel §3.4 Target 污染检查）；内容字段的 `locales` / `fallback` 仍属于语义参数。

---

## 7. Normative Text（proposal）

> 以下文本待 `accepted` 后写入 [spec/02-kernel.md](../../spec/02-kernel.md) §2.4 及 [patterns/registry/lookup.yaml](../../patterns/registry/lookup.yaml)。当前为提案。

### 7.0 Kernel 字段类型（提案）

```
FieldType ::= string | enum | reference | localized_string | ...
localized_string ::= {
  locales: Locale+,     # 支持的 locale 集合
  fallback: Locale      # 缺失时的回退 locale
}
```

`localized_string` 仅用于**内容 display**（如 lookup 目录的 `name`）；结构 `label` 不进 BIR。

### 7.1 lookup 参数（提案）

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

---

目标能力不足时必须提供结构化诊断；具体诊断码与能力检查位置由 S6b 阶段 A 按码表登记流程确定，不借用既有码表达新的含义。

## 9. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| `localized_string` 字段类型 | — | **Specified（本 RFC）** | MUST |
| `lookup.display_i18n` / `code_field` | — | MAY（proposed） | MAY |
| 结构标签 i18n（Presentation） | — | MAY | MAY |

---

一致性判据为 `localized_string` 的语义行为，不要求跨 target 使用相同物理存储。回退、字段授权、查询/引用显示和更新行为按获批契约验证；未实现能力显式标记，不把 sc-mini 的限制当作统一合规行为。

## 10. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| localization 未定项 | lookup.yaml `unspecified` | 本 RFC `draft` | pending | — |
| code + name | EP-13 | 本 RFC | pending | — |
| enum 封闭值 | OD-07 | — | 02-kernel §2.4 | — |
| 呈现层轨迹 | 02-kernel §3.3-3.4 | 本 RFC（标签归 PS） | — | — |

详见 [appendix-a-traceability.md](../../spec/appendix-a-traceability.md)。
