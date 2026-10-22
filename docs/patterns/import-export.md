# Import-Export Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-25
> **Authority:** yes（`import-export` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/import-export.yaml`](../../patterns/registry/import-export.yaml)  
> Scope: Business Pattern / data（批量互换）/ proposed Level 3

## 应用场景

`import-export` 表达「宿主实体支持**批量导入 / 导出**：按匹配键与**写入模式**交换记录、可下载模板、行级错误报告，并在权限边界内交换字段」。典型说法是「主数据 CSV 导入」「按模板导出客户表」（首批 5/5 + SN；WD EIB / IN DMT 为定论证据；EN-30 动作级 `import`/`export`）。

它适合以下场景：

- 主数据或扁平行记录的批量进入系统（仅新建、仅更新、upsert，或「只保留文件内数据」的 sync）；
- 用户下载空模板填写后再导入，失败行要可定位（行号 + 字段 + 原因）；
- 在记录可见性与字段安全约束下导出当前可交换字段集。

它不适合：

- 企业集成总线 / 定时同步 / 外部 API ETL——那是 Declared Service / Escape（EIB、DMT 只证明「需要批量互换」，不把总线参数收进本 Pattern）；
- 分析汇总与下钻——那是 `report` / `dashboard`；
- 单据 A→B 派生与溯源——那是 [`document-flow`](document-flow.md)；
- 列表多选批量动作的 UI 壳——那是 Interaction Pattern `batch-bar`（见 [INTERACTION.md](../../theory/INTERACTION.md)）；
- 把 PDF/Word **导入**当作与 csv 同级的 MUST 主路径——见格式族建议（呈现型默认仅导出）。

**易混句：** import-export = **结构化批量互换 + 模板 + 错误报告 + 写入模式**；不是 ETL 总线，不是报表引擎，不是转单。

## BIR 包络 vs 配置 vs 运行时（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。是否启用批量互换、方向、匹配键、字段集与**允许的写入模式天花板**是产品结构；具体格式、版式模板与 locale 建议落 Target / 租户配置；文件、作业与**本次选用的写入模式**是运行时。

| 层 | 放什么 | 例 |
|----|--------|-----|
| **BIR 包络** | 启用；`directions`；`match_on`；可选 `fields`；可选 `formats_ceiling`；可选 `write_modes_ceiling` | `match_on: [code]`；ceiling 省略不含 `sync` |
| **Target / 租户配置（建议）** | 默认格式、模板目录、多行表头版式、列别名、formatters / locale；`sync` 删档 soft vs hard | 「国标多行表头 xlsx」；sync 优先 archive |
| **永远是运行时** | 上传文件、作业 id、行错误报告、进度、选中模板、**本次 `write_mode`** | `write_mode: create` |

本版**不把**多行表头版式、pdf 样式、日期 mask、**某次作业选 create** lock 进 BIR。改「能否导入、按哪个业务键匹配、是否允许 sync」= 改 BIR；改「用哪套表头 / 本次 create 还是 update」= 配置或作业。

**反模式：** 为每个租户 fork model 只为换表头或换默认写入模式；把某次作业文件路径写进 BIR；把 PDF/Word 导入写成 Pattern MUST；默认开启无范围整表硬删的 `sync`。

## 业务需求

一个可移植的批量互换模式至少需要确定：

- 哪个宿主 Entity 启用 import-export；
- 支持导入、导出，或两者；
- 导入时用哪些字段做匹配（`match_on`）；
- 允许哪些写入模式（ceiling），作业如何选本次模式；
- 交换哪些字段（显式列表或默认非系统字段）；
- 模板与错误报告能力是否具备；
- 格式族 / 多模板 / 校验 / 格式化落在哪一层（见下文建议）；
- 与 rbac、field-security、ownership / org-scope、audit-log 如何结合；
- 与 report、document-flow、EIB/ETL、batch-bar 如何划界。

## 解决方案

### Customer 蓝本（主数据）

```yaml
- name: Customer
  fields:
    - { name: code, type: string, required: true }
    - { name: name, type: string, required: true }
  patterns:
    - crud
    - import-export:
        directions: [import, export]
        match_on: [code]
        # fields 省略 = 可交换非系统字段
        # formats_ceiling 省略 = 建议默认 interchange 族
        # write_modes_ceiling 省略 → [create, update, upsert]（不含 sync）
        # 若允许「只保留导入数据」：
        # write_modes_ceiling: [create, update, upsert, sync]
```

作业侧（运行时，**非** BIR）：

```yaml
# 某次导入作业示意
write_mode: create   # 或 update | upsert | sync（须 ∈ ceiling）
```

Expand 产生数据族 Capability IR 候选：

- 校验 `directions` 非空子集；含 `import` 时 `match_on` 非空且字段存在；
- 校验可选 `fields` 在宿主上存在；可选 `formats_ceiling` / `write_modes_ceiling` 为已知枚举；
- 注入宿主动作词汇 `import` / `export`（按 `directions`）；
- 投影可交换字段集、写入模式天花板与导入作业意图（模板生成、行级错误报告、按 `match_on` + 作业 `write_mode` 应用）；
- **不**把作业实例、文件内容、具体模板版式、本次 `write_mode` 写入 BIR；**不**实现集成总线。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `directions` | `import` \| `export` 的非空列表 | 否 | `[import, export]` | 启用的方向 |
| `match_on` | Field name[] | **含 import 时必填** | — | 匹配键（相对宿主）；create/update/upsert/sync 均需要；**字段集须满足唯一性**（见下） |
| `fields` | Field name[] | 否 | 省略 = 可交换非系统字段 | 显式交换集 |
| `formats_ceiling` | format family[] | 否 | 建议视为 `[interchange]` | 可选格式族天花板 |
| `write_modes_ceiling` | write mode[] | 否 | 建议 `[create, update, upsert]` | 允许的写入模式；**默认不含 `sync`** |

隐式 MUST 面（含 `import` 即具备）：

- 按当前模板生成**空模板**下载；
- 失败行 MUST 可产出**行级错误报告**（行号 + 字段 + 原因）；
- **dry-run 预检**：作业可按「仅校验不写入」执行并产出与正式运行同形的错误报告（ERPNext Data Import preview、Data Loader 模拟运行的同形）；
- **错误/成功报告可导出为 interchange 文件**（大批量时同步响应装不下；success/error 双文件为业界事实标准）。

作业 `write_mode` MUST ∈ ceiling。

### `match_on` 唯一性（本版 MUST）

upsert/sync 语义成立的前提是 `match_on` 可**唯一定位**记录。`match_on` 字段集 MUST 满足唯一性：单字段具唯一约束，或多字段构成联合唯一（DL-11 `import_key`、SF external ID 同形）；否则 `PAT-002`。此断言编译期可判（对照实体唯一约束声明）。

### 引用字段的导入解析（本版 MUST）

CSV 等互换文件里的 `reference` 字段按**目标实体**解析，内部 id 对用户不可知：

- 解析键 = 目标实体的 `match_on` 业务键；目标实体挂 [`lookup`](lookup.md) 时也可用其 `code_field`（RFC-0007）；
- 解析失败（0 命中或多命中）= **行级错误**，进错误报告；
- 本版**不**引入第二套「按 name 模糊匹配」通道（Odoo name_search 属 Target 便利，非 conformance 口径）。

| 条件 | 诊断 |
|------|------|
| 空 `directions` 或非法方向名 | `PAT-002` |
| 含 `import` 但缺 / 空 `match_on` | `PAT-002` |
| `match_on` / `fields` 项在宿主上不存在 | `PAT-002` |
| `match_on` 字段集不满足唯一性（无单字段唯一或联合唯一约束） | `PAT-002` |
| `formats_ceiling` / `write_modes_ceiling` 含未知名 | `PAT-002` |
| 宿主不是 Entity | `PAT-003` |

## 写入模式

四态与常见导入向导同构。作业运行时选一个 `write_mode ∈ write_modes_ceiling`；**默认作业模式建议 `upsert`**。

| 模式 | 命中 `match_on` | 未命中 | 文件外记录 | 业务说法 |
|------|-----------------|--------|------------|----------|
| `create` | **行失败** | 新建 | 不动 | 只能新增 |
| `update` | 更新 | **行失败** | 不动 | 只能修改 |
| `upsert` | 更新 | 新建 | 不动 | 有则改无则增（默认） |
| `sync` | 更新 | 新建 | **作用域内**删除或归档 | 只保留导入的数据 |

### `sync`（「只保留导入的数据」）

```text
1. 按文件行 create/update（等同 upsert）
2. 在 sync_scope 内：宿主记录的 match_on 键 ∉ 本次文件键集 → 移除
```

| 项 | 决议（本版） |
|----|------|
| **`sync_scope`** | **MUST 为静态谓词**：BIR 可表达的 filter 形状（如 `company = X`），conformance 可复现。「当前用户导出可见集」降为 **Target 便利默认**，显式标注**非 conformance 口径**（运行时权限求值结果当删除依据会使确定性测试不可复现）。**禁止**无范围「整表物理清空」作为默认真相 |
| **移除** | 优先 soft-delete / archive（若宿主有）；否则 hard delete，且须具备 `delete` 权限 + 高危确认。本版**不**另造 `import_sync` 动作名 |
| **失败策略** | **MUST：文件行校验未全过 → 不执行移除阶段**（避免半同步掏空；原「建议」升确定性规则） |

**幂等重放声明：** 同一文件以 `create` 模式导入两次，第二次全部行命中 `match_on` → **全部行失败是预期行为**（`import_key` 防重导入同形）；`upsert` 重放则收敛到同一终态。

产品若允许 sync，须在 BIR 显式写入 ceiling，例如 `write_modes_ceiling: [create, update, upsert, sync]`。

## 格式族建议（非 BIR MUST 全枚举）

分两族，避免把排版文档与行列互换混为一谈。

### A. `interchange`（结构化互换，主路径）

| 格式 | 导入 | 导出 | 建议 |
|------|------|------|------|
| **csv** | ✓ | ✓ | **默认 recommend**；易模板化与 diff；UTF-8 / BOM 由 Target 定 |
| **json** | ✓ | ✓ | API/集成友好；本版主数据仍建议扁平行；数组 = 多记录 |
| **xlsx** | ✓ | ✓ | 业务用户主战场；多 sheet / 多行表头；公式与体积风险由 Target 治理 |

### B. `document`（呈现型，建议默认仅导出）

| 格式 | 导入 | 导出 | 建议 |
|------|------|------|------|
| **pdf** | 一般不作 Pattern 导入 | ✓ | 只读快照 / 打印面；导入需 OCR/人工映射 → Escape 或 Declared Service |
| **word**（docx） | 一般不作 Pattern 导入 | ✓ | 合同/通知类版式导出；导入同 pdf |

省略 `formats_ceiling` 时：Target **至少**支持 `interchange` 中的 csv；强烈建议支持 xlsx / json；`document` 由 Target 能力注册，**不必**在每个实体 BIR 上声明 `pdf`/`word`。合规要禁止文档导出时可用 `formats_ceiling: [interchange]`。

## 多模板 / 多行表头建议

模板 = **列映射 + 版式**，不是第二套实体模型。

| 概念 | 建议落点 | 说明 |
|------|----------|------|
| 逻辑字段集 | BIR `fields` 或默认字段集 | 稳定符号：`code`、`name` |
| 模板实例 | Target / 租户配置 | 如 `default_csv`、`cn_gov_xlsx_multirow` |
| 多行表头 | 模板版式元数据 | 第 1–n 行标题/分组；数据区从 `data_start_row` 起；**不进 BIR** |
| 列别名 / 多语言表头 | 模板映射表 | `客户编码` → `code` |
| 空模板下载 | Expand 能力 | 按当前选中模板生成可填文件 |

**一套 BIR 字段集 × 多套模板**；换表头/换版式改配置，不改 BIR。

## 数据校验与格式化建议

### 校验流水线（复用模型，不另造 DSL）

```text
parse(format, template) → coerce(formatters) → validate(model) → apply(write_mode, match_on)
```

| 阶段 | 建议来源 | 失败表现 |
|------|----------|----------|
| 解析 | 格式 + 模板版式 | 文件级（无法解析 / 表头不匹配） |
| 类型强制 | 字段类型 + formatters | 行级：类型不匹配 |
| 必填 / 唯一 / 枚举 | Field `required`、唯一约束、enum | 行级 |
| 引用存在性 | reference / lookup 目标 | 行级 |
| Expression 校验 | 宿主 constraint（若有） | 行级，可定位字段 |
| 写入模式 | `create` 撞键 / `update` 未命中 | 行级 |
| 权限 / FLS | 不可写字段不得经导入写入；导出裁剪不可见列 | 作业拒绝或列省略 |
| sync 移除（若启用） | 校验全过后按 scope 差集 | 作业级；**校验失败 MUST 跳过移除**（本版确定性规则） |

**不变量建议：** 与表单 / API 写入同源；Pattern **不**发明第二套校验语言。部分成功 vs 全有全无 = Target 策略（见尚未确定）；sync 移除与校验失败的组合**已钉死为 MUST**（校验未全过 → 不移除）。

### 格式化（导入 coerce / 导出 render）

| 轴 | 建议落点 | 例 |
|----|----------|-----|
| 日期/时间 | Target locale / 模板 formatters | `YYYY-MM-DD` vs `DD/MM/YYYY` |
| 小数/货币 | Target + Money 类型（若有） | 千分位；币种列是否拆分 |
| 布尔/枚举标签 | 模板映射 | `是/否` → bool；中文标签 → enum |
| 导出列序与标题 | 模板 | 可与导入别名对称 |

BIR **不锁**具体 mask 字符串。product 姿态下 formatters 可由管理员配置；embedded 可编译期写死一套。

## 与 rbac / field-security / ownership·org-scope / audit-log 的结合

| Pattern | 关系 |
|---------|------|
| [`rbac`](rbac.md) | Expand 注入 `import` / `export`（EN-30）；`sync` 移除复用 `delete` + 确认，不另造动作 |
| [`field-security`](field-security.md) | 导出 MUST 裁剪不可见字段；导入 MUST NOT 写入不可写字段 |
| [`ownership`](ownership.md) / [`org-scope`](org-scope.md) | 导出继承可见性；sync_scope **MUST 为静态谓词**，「当前用户可见集」仅为 Target 便利默认（非 conformance 口径）；导入新建归属由 Target / 权限族决定 |
| [`audit-log`](audit-log.md) | 可记录作业事件与 sync 移除；**不**替代行级错误报告 |
| [`lifecycle`](lifecycle.md) | 本版**不**默认「仅某状态可导入」；状态门控另议（须用 RFC-0013 §6.2 state 钉子形状） |
| [`multi-company`](multi-company.md) | 宿主挂分区维度时，导入文件 MUST 含组织维度列（Odoo/ERPNext 多公司导入同形）；导出按分区谓词过滤 |
| [`lookup`](lookup.md) / RFC-0007 | 引用字段解析可用目标实体 `match_on` 业务键或 lookup `code_field` 作为键（见引用解析 MUST） |
| soft-delete / archive | `sync` 移除优先走归档语义（若有） |

## 划界

| 对方 | import-export 是 | 对方是 |
|------|------------------|--------|
| `report` / `dashboard` | 行级结构化互换 | 聚合、下钻、分析呈现 |
| [`document-flow`](document-flow.md) | 文件 ↔ 宿主实例批量 | A→B 派生 + 溯源 |
| soft-delete / archive | 进出系统的数据面；sync 可调用其移除 | 归档/可恢复删除语义本身 |
| G2 / EIB / DMT / ETL | 用户向模板作业能力包络 | 企业集成总线、定时同步 |
| Interaction `batch-bar` | 业务能力与作业语义 | 多选后出现的 UI 批操作条 |
| PDF 报表引擎 | 可选 `document` 导出通道 | 分析/打印版式中心（常与 report 相邻） |

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| ERPNext / Odoo 等动作级 import·export | EN-30；首批 5/5 | 动作词汇由 Pattern 注入 rbac |
| Dolibarr `import_key` 等杂项 | DL-11 | 幂等/外部键可落字段或 match_on |
| Data Loader 类 Insert/Update/Upsert | 业界同构 | 写入模式四态（本版加 sync） |
| Workday EIB / Infor·Epicor DMT | inventory | 定论级「需要批量互换」；总线本身划出 Pattern |
| Pipedrive / Dolibarr 导出权限位 | PD-34、DL-30 | export 独立于 CRUD 四位 |

## 模式总结

### POEA 六元组

| 要素 | `import-export` 候选定义 |
|---|---|
| Name | `import-export` |
| Intent | 宿主支持按方向批量导入/导出：模板、dry-run、行级错误报告（可导出文件）、按 `match_on` 与作业 `write_mode` 应用，并尊重权限边界 |
| Params | `directions` 可选；含 import 时 `match_on` 必填且唯一；`fields` / `formats_ceiling` / `write_modes_ceiling` 可选 |
| Requires | 宿主 Entity；`match_on`/`fields` 可解析且 `match_on` 唯一；方向与 ceiling 枚举合法 |
| Expansion | 注入 `import`/`export`；投影交换字段集、模式天花板与作业意图（含 dry-run、引用解析、报告落盘）；不写作业/版式/本次 mode 进 BIR |
| Invariants | 不发明第二套校验 DSL；不实现 ETL 总线；导出继承可见性与 FLS；模板版式与作业 mode 不进 BIR；默认 ceiling 不含 sync；sync_scope 为静态谓词、校验失败不移除 |

### 与其它 Pattern

- **rbac / FLS / ownership / org-scope / audit-log / lifecycle / soft-delete：** 见上文结合专节。
- **report / document-flow / G2：** 见划界表。

## 非示例

### 1. 开了 import 却无 `match_on`

```yaml
# 错误
- import-export: { directions: [import, export] }
```

→ `PAT-002`。补 `match_on: [code]`（或等价业务键）。

### 2. 导出绕过 field-security

指望 `export` 动作吐出成本价给无 FLS 授权的角色 → 违反本 Pattern 与 [`field-security`](field-security.md) 建议不变量。

### 3. 把 EIB / DMT 总线当本 Pattern

```yaml
# 错误：把定时同步、外部系统映射写进 import-export 参数
- import-export:
    match_on: [code]
    eib_endpoint: https://...
    schedule: "0 * * * *"
```

**正确方向：** 用户向模板作业用本 Pattern；企业集成走 Declared Service / Escape。

### 4. 把 PDF 导入写成 MUST

```yaml
# 错误：formats_ceiling 或 params 要求 pdf 可导入与 csv 同级
- import-export:
    match_on: [code]
    require_import_formats: [pdf, word]
```

**正确方向：** `document` 族默认仅导出；导入 OCR 另议。

### 5. 把多行表头版式写进 BIR 当产品结构

```yaml
# 错误：每个租户 fork BIR 只为改表头行数
- import-export:
    match_on: [code]
    header_rows: 3
    data_start_row: 4
    column_aliases: { "客户编码": code }
```

**正确方向：** 版式与别名落 Target / 租户模板配置。

### 6. 把 report 汇总当 export

用 import-export「导出」出按月销售汇总透视表 → 应使用 `report` / `dashboard`；本 Pattern 导出的是**记录行**（及权限裁剪后的字段）。

### 7. 发明第二套校验 DSL 只服务导入

在 Pattern 参数里再写一套与 Entity constraint 无关的规则语言 → 禁止；校验复用模型。

### 8. 作业选用 ceiling 外的 `sync`

```yaml
# BIR 省略 write_modes_ceiling → 默认不含 sync
# 作业却 write_mode: sync
```

→ 拒绝。须先在 BIR 显式 `write_modes_ceiling: [..., sync]`。

### 9. `sync` 默认整表硬删、无可见性作用域

把「只保留导入数据」实现成无过滤的 `TRUNCATE` + 插入 → 禁止。须有 `sync_scope`（默认可见集）与显式确认；优先 archive。

### 10. `create` 模式却更新已存在行

命中 `match_on` 时静默 update → 违反 `create` 语义；应行失败并进错误报告。

## 尚未确定的语义

- 部分成功 vs 全有全无的正式默认与作业级开关（sync 移除前置校验已 MUST 化，此处仅余 apply 阶段粒度）；
- 是否单独 `import_sync` 动作（本版建议复用 `delete`）；
- 跨实体 master-detail **单文件联表**导入的参数语法；
- `document` 族导入（OCR / 人工映射）是否另开近亲能力；
- 与 lifecycle 的「仅某状态可导入」门控（若立，须用 RFC-0013 §6.2 state 钉子）；
- xlsx 公式宏安全、异步队列、超大文件分片——纯 Target；
- 与 soft-delete 归档导出的组合矩阵；
- Q2C / conformance 挂点（本版无样例实体挂载）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | directions / match_on / fields / ceiling；作业与文件 ∈ 运行时 |
| 核心 params | `directions`；`match_on`；可选 ceiling |
| proposed / unspecified | 部分成功默认；联表导入语法 |
| Requires | 宿主 Entity；match_on 字段存在且唯一；ceiling 枚举合法 |
| Expansion | import/export 动作 + job/模板意图（dry-run、引用解析、报告落盘） |
| Invariants | 校验同源；sync 须显式 ceiling；sync_scope 静态谓词；校验失败不移除 |
| Composition | 权限走 rbac/FLS；UI 壳属 Interaction |
| render_touches | `fields: [import_export_exchange, import_export_job]` |

**写 schema 候选枚举：** `directions ⊆ {import, export}`；`write_modes` 候选含 `create`/`upsert`/`sync`（ceiling 控制）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 频次与定论 | [`corpus/inventory.md`](../../corpus/inventory.md) §2（5/5 + EIB/DMT） |
| POEA 分类 | [`theory/POEA.md`](../../theory/POEA.md) §3.5 |
| BIR vs 配置 | [BM-SPEC §1.5](../../theory/BM-SPEC.md) |
| 动作注入 | EN-30；DL-30；PD-34 |
| 权限与导出 | [`docs/patterns/field-security.md`](field-security.md)；[`docs/patterns/rbac.md`](rbac.md) |
| 交互壳划界 | [`theory/INTERACTION.md`](../../theory/INTERACTION.md) `batch-bar` |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Q2C model **不**挂 import-export。
