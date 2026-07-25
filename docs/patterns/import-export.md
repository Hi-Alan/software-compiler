# Import-Export Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/import-export.yaml`](../../patterns/registry/import-export.yaml)  
> Scope: Business Pattern / data（批量互换）/ proposed Level 3

## 应用场景

`import-export` 表达「宿主实体支持**批量导入 / 导出**：按匹配键 upsert、可下载模板、行级错误报告，并在权限边界内交换字段」。典型说法是「主数据 CSV 导入」「按模板导出客户表」（首批 5/5 + SN；WD EIB / IN DMT 为定论证据；EN-30 动作级 `import`/`export`）。

它适合以下场景：

- 主数据或扁平行记录的批量进入系统（新建或按业务键更新）；
- 用户下载空模板填写后再导入，失败行要可定位（行号 + 字段 + 原因）；
- 在记录可见性与字段安全约束下导出当前可交换字段集。

它不适合：

- 企业集成总线 / 定时同步 / 外部 API ETL——那是 Declared Service / Escape（EIB、DMT 只证明「需要批量互换」，不把总线参数收进本 Pattern）；
- 分析汇总与下钻——那是 `report` / `dashboard`；
- 单据 A→B 派生与溯源——那是 [`document-flow`](document-flow.md)；
- 列表多选批量动作的 UI 壳——那是 Interaction Pattern `batch-bar`（见 [INTERACTION.md](../../theory/INTERACTION.md)）；
- 把 PDF/Word **导入**当作与 csv 同级的 MUST 主路径——见格式族建议（呈现型默认仅导出）。

**易混句：** import-export = **结构化批量互换 + 模板 + 错误报告**；不是 ETL 总线，不是报表引擎，不是转单。

## BIR 包络 vs 配置 vs 运行时（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。是否启用批量互换、方向、匹配键与字段集是产品结构；具体格式、版式模板与 locale 建议落 Target / 租户配置；文件与作业是运行时。

| 层 | 放什么 | 例 |
|----|--------|-----|
| **BIR 包络** | 启用；`directions`；`match_on`；可选 `fields`；可选 `formats_ceiling` | `directions: [import, export]`；`match_on: [code]` |
| **Target / 租户配置（建议）** | 默认格式、模板目录、多行表头版式、列别名、formatters / locale | 「国标多行表头 xlsx」；默认导出 csv |
| **永远是运行时** | 上传文件、作业 id、行错误报告、进度、本次选中的模板 | 某次导入失败行文件 |

本版**不把**多行表头版式、pdf 样式、日期 mask 字符串 lock 进 BIR（与 [`sequence`](sequence.md) 的 mask overlay 不同轴：那些是编号规则；这里是互换呈现）。改「能否导入、按哪个业务键 upsert」= 改 BIR；改「用哪套表头」= 改配置。

**反模式：** 为每个租户 fork `business.model.yaml` 只为换多行表头；把某次作业文件路径写进 BIR；把 PDF/Word 导入写成 Pattern MUST。

## 业务需求

一个可移植的批量互换模式至少需要确定：

- 哪个宿主 Entity 启用 import-export；
- 支持导入、导出，或两者；
- 导入时用哪些字段做 upsert 匹配（`match_on`）；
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
```

Expand 产生数据族 Capability IR 候选：

- 校验 `directions` 非空子集；含 `import` 时 `match_on` 非空且字段存在；
- 校验可选 `fields` 在宿主上存在；可选 `formats_ceiling` 为已知族名；
- 注入宿主动作词汇 `import` / `export`（按 `directions`）；
- 投影可交换字段集与导入作业意图（模板生成、行级错误报告、按 `match_on` upsert）；
- **不**把作业实例、文件内容、具体模板版式写入 BIR；**不**实现集成总线。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `directions` | `import` \| `export` 的非空列表 | 否 | `[import, export]` | 启用的方向 |
| `match_on` | Field name[] | **含 import 时必填** | — | upsert 匹配键（相对宿主） |
| `fields` | Field name[] | 否 | 省略 = 可交换非系统字段 | 显式交换集 |
| `formats_ceiling` | format family[] | 否 | 建议视为 `[interchange]` | 可选天花板：Target 不得开放超出所列族；**不是** mime 终态枚举 |

隐式：含 `import` → MUST 能按当前模板生成空模板；失败行 MUST 可产出错误报告（行号 + 字段 + 原因）。

| 条件 | 诊断 |
|------|------|
| 空 `directions` 或非法方向名 | `PAT-002` |
| 含 `import` 但缺 / 空 `match_on` | `PAT-002` |
| `match_on` / `fields` 项在宿主上不存在 | `PAT-002` |
| `formats_ceiling` 含未知族名 | `PAT-002` |
| 宿主不是 Entity | `PAT-003` |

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
parse(format, template) → coerce(formatters) → validate(model) → upsert(match_on)
```

| 阶段 | 建议来源 | 失败表现 |
|------|----------|----------|
| 解析 | 格式 + 模板版式 | 文件级（无法解析 / 表头不匹配） |
| 类型强制 | 字段类型 + formatters | 行级：类型不匹配 |
| 必填 / 唯一 / 枚举 | Field `required`、唯一约束、enum | 行级 |
| 引用存在性 | reference / lookup 目标 | 行级 |
| Expression 校验 | 宿主 constraint（若有） | 行级，可定位字段 |
| 权限 / FLS | 不可写字段不得经导入写入；导出裁剪不可见列 | 作业拒绝或列省略 |

**不变量建议：** 与表单 / API 写入同源；Pattern **不**发明第二套校验语言。部分成功 vs 全有全无 = Target 策略（见尚未确定）。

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
| [`rbac`](rbac.md) | Expand 注入 `import` / `export` 动作词汇（EN-30）；矩阵键 ⊆ 已登记动作 |
| [`field-security`](field-security.md) | 导出 MUST 裁剪不可见字段；导入 MUST NOT 写入不可写字段（从业要求与报表同源倾向一致） |
| [`ownership`](ownership.md) / [`org-scope`](org-scope.md) | 导出 MUST 继承记录级可见性；导入新建记录的归属规则由 Target / 权限族决定 |
| [`audit-log`](audit-log.md) | 可记录「谁跑了哪次作业」；**不**替代行级错误报告正文 |
| [`lifecycle`](lifecycle.md) | 本版**不**默认「仅某状态可导入」；状态门控见尚未确定 |

## 划界

| 对方 | import-export 是 | 对方是 |
|------|------------------|--------|
| `report` / `dashboard` | 行级结构化互换 | 聚合、下钻、分析呈现 |
| [`document-flow`](document-flow.md) | 文件 ↔ 宿主实例批量 | A→B 派生 + 溯源 |
| soft-delete / archive | 进出系统的数据面 | 归档/可恢复删除语义 |
| G2 / EIB / DMT / ETL | 用户向模板作业能力包络 | 企业集成总线、定时同步 |
| Interaction `batch-bar` | 业务能力与作业语义 | 多选后出现的 UI 批操作条 |
| PDF 报表引擎 | 可选 `document` 导出通道 | 分析/打印版式中心（常与 report 相邻） |

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| ERPNext / Odoo 等动作级 import·export | EN-30；首批 5/5 | 动作词汇由 Pattern 注入 rbac |
| Dolibarr `import_key` 等杂项 | DL-11 | 幂等/外部键可落字段或 match_on，勿每表复制粘贴无模型 |
| Workday EIB / Infor·Epicor DMT | inventory | 定论级「需要批量互换」；总线本身划出 Pattern |
| Pipedrive / Dolibarr 导出权限位 | PD-34、DL-30 | export 独立于 CRUD 四位 |

## 模式总结

### POEA 六元组

| 要素 | `import-export` 候选定义 |
|---|---|
| Name | `import-export` |
| Intent | 宿主支持按方向批量导入/导出：模板、行级错误报告、按 `match_on` upsert，并尊重权限边界 |
| Params | `directions` 可选；含 import 时 `match_on` 必填；`fields` / `formats_ceiling` 可选 |
| Requires | 宿主 Entity；`match_on`/`fields` 可解析；方向合法 |
| Expansion | 注入 `import`/`export`；投影交换字段集与作业意图；不写作业/版式进 BIR |
| Invariants | 不发明第二套校验 DSL；不实现 ETL 总线；导出继承可见性与 FLS；模板版式不进 BIR |

### 与其它 Pattern

- **rbac / FLS / ownership / org-scope / audit-log / lifecycle：** 见上文结合专节。
- **report / document-flow / soft-delete / G2：** 见划界表。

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

## 尚未确定的语义

- 部分成功 vs 全有全无的正式默认与作业级开关；
- 跨实体 master-detail **单文件联表**导入的参数语法；
- `document` 族导入（OCR / 人工映射）是否另开近亲能力；
- 与 lifecycle 的「仅某状态可导入」门控；
- xlsx 公式宏安全、异步队列、超大文件分片——纯 Target；
- 与 soft-delete 归档导出的组合矩阵；
- Q2C / conformance 挂点（本版无样例实体挂载）。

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

当前 Registry 可执行集仍仅 `crud`。本草案不接入编译器；Q2C model **不**挂 import-export。
