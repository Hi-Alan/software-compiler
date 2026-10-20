# 09 — Data Projection

> **Status:** Normative（cap-audit GAP-PERM-1；RFC-0027 draft）
> **Version:** 0.3.0-rc.1
> **Layer:** 编译期数据切片（L1–L4）；不新增 Kernel 概念

---

## 1. Purpose

Data Projection（数据投影，DP）定义生成应用**读什么数据、从哪个请求面读、以什么线缆形状读**的编译期契约。DP 由 Presentation Spec 的消费集与授权声明确定性派生，是 Lower 的输入之一和 L4 的唯一产物；它不是业务真值源，也不是运行时安全边界（运行时行/字段过滤由运行时授权层承担）。

DP 分四层：

| 层 | 名称 | 回答的问题 | 产物落点 |
|----|------|-----------|----------|
| **L1** | 视图投影 | 这个视图要读/写哪些字段，授权后剩下哪些 | `views` |
| **L2** | 实体聚合 | 这个实体对外的闭集读键是什么 | `entities`（含 L3） |
| **L3** | 请求限定 | 列表/详情请求允许哪些过滤、排序、搜索、分页 | `entities`（含 L3） |
| **L4** | 线缆形状 | 客户端按什么方法、路径、响应键集、区域结构调用 | `wire` |

**Normative requirement：** 实现产出 `data.projection.yaml`（或等价的四层可审计契约）时 MUST 满足本章。未产出该契约的实现 MAY 不实现本章；**MUST NOT** 据本章增加 Level 1/2 Profile 的现行符合性要求（见 §7）。

---

## 2. Layer definitions

### 2.1 L1 — 视图投影

**Normative requirement：** L1 MUST 是每个视图的**读写投影**，由以下交集与差集决定：

- 读侧：视图声明的消费集 ∩ 该实体可读字段 ∩ 授权；
- 写侧：视图声明的写入集 ∩ 可写字段 ∩ 授权。

读侧与写侧 MUST 分开投影，MUST NOT 用读键集反推写键集，反之亦然。读侧落在 `views` 的 `fields` / `granted` / `cropped`；写侧在同一判定中确定，并由 L4 动作面的 `write_projection` 与输入契约承载，MUST NOT 以读侧键集代替。

对每个字段，编译期 MUST 只作出一种处置，并 MUST 在产物中留下可审计痕迹：

| 处置 | 条件 | 产物 |
|------|------|------|
| 授予（granted） | 无类型层隐藏、无授权裁剪 | 进入 L1 `granted` 与 L2 键集 |
| 裁剪（cropped） | 授权判定为不可达或未知 | 进入 L1 `cropped`，MUST NOT 进入任何读键集 |
| 运行时过滤 | 授权判定为可达 | 保留在 L1/L2，携带角色元数据，由运行时按主体过滤 |

MUST NOT 对同一字段在同一读路径上同时采用「编译期裁剪」与「运行时过滤」两套互相替代的口径；判定 MUST 只有一个落点。

若视图声明 include，则 include 的目标实体 MUST 由 BIR 关系解析；include 的字段 MUST 服从与根实体相同的 L1/授权规则。关系不可解析、include 成环或超过深度上限 MUST 报诊断（见 §5）。

### 2.2 L2 — 实体聚合

**Normative requirement：** L2 MUST 是每个实体对外的闭集读键，由 L1 派生，方向不可逆：

- `list_keys` MUST 是该实体所有 list 读视图的已授予键之并集，加上跨实体 lookup 所需的稳定键；
- `get_keys` MUST 是该实体所有预填式表单（编辑表单）与显式 API 声明的已授予键之并集；
- 无 Presentation Spec 时，实现 MAY 以显式基线（BIR 表单面 ∩ 授权）代替视图消费集；该基线 MUST 是显式闭集，MUST NOT 回退到实体全字段；
- 创建表单不预填实体，MUST NOT 因其消费字段而扩大 `get_keys`；
- L2 MUST NOT 回读实体全字段、资源形状或数据库列作为键集来源。

一个实体若有视图消费但全部被拒，仍 MUST 以空键集出现；一个实体若没有任何读视图且无授权记录，MUST NOT 出现。

复合字段的卫星常量键（如金额的币种、数量的单位、地址的子键）MUST 随其基字段一并进入键集，且 MUST NOT 单独参与授权分拣。

**Informative note：** 在无 PS 的基线路径上，实现可以让 `get_keys ≡ list_keys`；这是基线实现的阶段性事实，不是本章对 L2 的一般要求。

### 2.3 L3 — 请求限定

**Normative requirement：** 对每个提供 list 动作的实体，L3 MUST 由 Capability IR 的查询意图与输入契约派生为闭集：

- `filter_keys`、`sortable`、`search_keys` MUST 只含输入契约声明且通过可见性/授权裁剪的字段；
- `query_keys` MUST 是封闭的请求意图集合，具体传输参数名由 target 词汇声明（见 [10-target-vocabulary.md](10-target-vocabulary.md)），规范正文 MUST NOT 绑定某一种传输拼写；
- `pagination.mode` MUST 取自 `{page, cursor}`；`cursor` 模式 MUST 同时给出可用的稳定排序键，否则 MUST 报错；
- 分页默认值与上限 MUST 来自 Capability IR 或 Pattern registry 的单一声明位；实现 MUST NOT 在 DP 内另设一套硬编码默认值；
- 输入契约引用了不存在的字段时 MUST 报诊断，MUST NOT 静默丢弃；
- 类型层隐藏字段、授权裁剪字段、`computed` 字段与输入契约未声明字段 MUST NOT 进入 L3 键集。

### 2.4 L4 — 线缆形状

**Normative requirement：** L4 MUST 是 Lower 之后由已降低的目标 IR 组合出的只读契约，至少包含：

- 每个视图的 sources：逻辑名、方法、路径、响应种类、分页形状、查询/过滤/lookup 键；
- 每个实体的读形状：`list_keys` 与 `get_keys` MUST 从 L2 原样取得，MUST NOT 在 L4 重新推导；
- 视图的行键/输入键、统计与分组区域、过滤条与关联列表区域；
- 由 Action Contract 派生的动作面（方法、路径、绑定、写投影、迁移分支、前置条件与效果中可投影的部分）。

L4 MUST 只读：MUST NOT 回流 Lower，MUST NOT 改变后端或前端目标 IR 的类型集合。包依赖方向 MUST 可验证（直接 import 与传递可达性都要验证）；MUST NOT 以未导出函数代替依赖隔离。

模板与生成器 MUST 只读 L4 取得路径与键集，MUST NOT 各自重新拼接或重新推导。

---

## 3. Abstract syntax

`data.projection.yaml` 的形状如下（字段名是规范词汇；省略号表示本章未展开的区域细节）：

```yaml
version: "0.1"
views:                       # L1
  - id: <view-id>
    entity: <EntityName>
    kind: list | form | api
    mode: list | get
    fields: [<field>, ...]   # 声明的消费集
    granted: [<field>, ...]
    cropped:
      - field: <field>
        reason: authorization
    includes:
      - relation: <relation>
        target: <EntityName>
        fields: [<field>, ...]
        granted: [<field>, ...]
        cropped: [...]
        limit: <int>
        depth: <int>
entities:                    # L2 + L3
  - entity: <EntityName>
    list_keys: [<key>, ...]
    get_keys: [<key>, ...]
    auth_trimmed: [<field>, ...]
    field_authorizations:
      - field: <field>
        readable_by: [<role>, ...]
    filter_keys: [<field>, ...]
    query_keys: [<intent>, ...]
    sortable: [<field>, ...]
    search_keys: [<field>, ...]
    pagination:
      mode: page | cursor
      default_size: <int>
      max_size: <int>
      stable_sort_key: <field>
wire:                        # L4
  app: <app-name>
  views: [...]
  actions: [...]
  read_shapes: [...]
```

**Normative requirement：** 所有键集 MUST 去重并按稳定顺序输出；同一输入与同一实现版本 MUST 产生逐字节稳定的产物。

---

## 4. Static semantics

### 4.1 派生顺序与两条硬约束

1. L1–L3 MUST 在 Lower 之前派生，并作为 Lower 的输入；
2. L4 MUST 在 Lower 之后组合，且 MUST NOT 回流；
3. DP 语义 MUST 只有一个落点，Lower MUST 只消费、MUST NOT 重新判定授权或重新推导读键集；
4. L2 MUST 是 L4 读侧的唯一来源。

### 4.2 D1：受限字段分类

对每个实体字段：

- 字段授权含非空 `readable_by` ⇒ **受限**；
- 仅有写授权（`writable_by`）⇒ **不受限**；写授权不构成读限制；
- 记录级授权（无字段名，如整行范围）⇒ MUST NOT 进入字段分类，也 MUST NOT 进入任何字段键集。

字段分类 MUST 只由上述规则决定，MUST NOT 以字段名、类型或启发式猜测替代显式声明。

### 4.3 D2：角色交集

D2 只使用两份输入：字段的 `readable_by` 与实体的已声明角色表（来自 rbac 权限声明）。判定 MUST 是 target 无关的。

| 情形 | 判定 | 编译期处置 | 诊断 |
|------|------|-----------|------|
| 有角色表，交集非空 | **Reachable** | 保留字段，携带匹配角色，运行时按主体过滤 | `PRES-PROJ-008` warning |
| 有角色表，交集为空 | **Unreachable** | 裁剪字段 | 被 PS 消费时 `PRES-PROJ-001` error |
| 无角色表（缺失或空） | **Unknown** | 仍裁剪 | MUST NOT 发角色存在性 warning；被 PS 消费时按普通裁剪报 `PRES-PROJ-001` |

**Normative requirement：**

- Unknown MUST NOT 被当作 Empty；「编译器看不到角色表」不构成「角色不存在」；
- Unknown 的「不告警」仅指 D2 MUST NOT 发角色存在性判断；PS 消费被裁字段时仍按 §5 报 `PRES-PROJ-001`，两者不是同一诊断；
- Reachable MUST NOT 被编译期裁剪，否则会隐藏一个被声明为可读的角色；
- Unreachable 与 Unknown 都是裁剪，但只有 Unreachable 的裁剪原因可被表述为「无任何已声明角色可读」；
- 同一字段在多个视图中的判定 MUST 一致：D2 的结果是实体级事实，不是视图级偏好。

### 4.4 类型层可见性与授权分拣

两个类型层可见性标志按其声明的语义参与 DP：

- `write_only`：可写不可读；MAY 出现在写投影，MUST NOT 出现在任何读键集或响应；
- `sensitive`：整个接口面不可见；MUST NOT 出现在写投影、表单、读键集或响应。

二者 MUST 在授权分拣之前生效，且 MUST NOT 进入授权分拣（它们不是角色授权判定）。类型层隐藏字段 MUST NOT 因其同时具有授权声明而重新进入键集。作者面声明语法与互斥/必填约束归 Kernel 章（待 GAP-PERM-2 收口）；本章只规定其在 DP 中的后果。

### 4.5 `auth_trimmed`

**Normative requirement：** `auth_trimmed` MUST 是以下两类字段的并集，按稳定顺序输出：

1. **永不暴露的字段**：类型层隐藏字段，以及 D2 判定为 Unreachable / Unknown 而裁剪的字段；
2. **运行时受限的字段**：D2 判定为 Reachable、保留在键集中但必须由运行时按主体过滤的字段。

只记录被裁集而遗漏「保留但需运行时过滤」的字段，MUST 视为不符合本章：读者将无法知道运行时还需要过滤哪些字段。`field_authorizations` MUST 记录 Reachable 字段及其匹配角色；被裁字段 MUST NOT 出现在该列表中。

### 4.6 L2 的闭集性

L2 的键集是**各视图已授予键的并集**，只覆盖已声明角色可见字段中**被消费的部分**；因此它只是编译期可确定的**上界**，不是某个主体的实际可见集。运行时 MUST 在此上界内按主体进一步过滤。符合性断言 MUST 使用独立场景的授权预期；MUST NOT 把静态读形状当作单一主体的可见集。

### 4.7 L3 的闭集性

L3 是请求面的闭集，不是开放查询面。实现 MUST 拒绝闭集外的过滤、排序、搜索或分页参数；MUST NOT 以「目标端会忽略」为由放行。reporting 等旁路查询若复用同一实体，MUST 使用自己的声明消费集，但 MUST 复用同一授权分拣规则；MUST NOT 用页面消费集充当查询上限。

### 4.8 L4 的单向性与 CrossCheck

L4 的一致性检查 MAY 由构造保证，MAY 保留为独立 CrossCheck；实现 MUST 逐项证明其选择，MUST NOT 以同源函数的自反检查冒充独立不变量。要求可写字段读回预填的检查 MUST NOT 存在：`write_only` 字段按定义不可读回。

### 4.9 R4：声明未执行与 DP 裁剪

按 [05-actions-and-capabilities.md §1.1](05-actions-and-capabilities.md) 的 R4，作者声明本代尚未执行的能力 MUST 允许声明并以 warning 可见；该声明 MUST NOT 被 DP 当作已执行的裁剪依据——DP 的裁剪与放行 MUST 只依据本章已执行的规则，声明未执行的能力既不得假执行为裁剪，也不得假执行为放行。

---

## 5. Diagnostics

本章使用 `PRES-PROJ-*` 与 `WIRE-*` 前缀。`PRES-PROJ-001/002/003/004/008` 的语义以本章为准；其命名空间总表由 [06-processing-and-diagnostics.md §5.3](06-processing-and-diagnostics.md) 收口。`PRES-PROJ-005/006/007` 已被其他语义占用或保留，本章 MUST NOT 复用。

| Code | Severity | Condition |
|------|----------|-----------|
| `PRES-PROJ-001` | error | PS 消费了 D2 判定为不可达或未知而裁剪的字段 |
| `PRES-PROJ-002` | error | 消费字段、emphasis 目标或 include 关系在目标实体上不存在 |
| `PRES-PROJ-003` | error | include 关系成环 |
| `PRES-PROJ-004` | error | include 深度超过上限（允许 1–5） |
| `PRES-PROJ-008` | warning | 受限字段被保留在形状中，须由运行时按主体过滤 |
| `WIRE-007` | error | L3 请求面无法派生：缺少输入契约，或声明的搜索/排序/分页键非法 |

**Normative requirement：** 诊断 MUST 携带可定位的来源；MUST NOT 以 warning 掩盖授权裁剪，MUST NOT 以 info 替代声明未执行的 warning。

---

## 6. Examples

**Example（Informative）— 一个受限字段的三种判定：**

```yaml
entities:
  - entity: Customer
    list_keys: [id, name, level, ssn]
    get_keys: [id, name, level, ssn]
    auth_trimmed: [ssn, token]
    field_authorizations:
      - field: ssn
        readable_by: [finance]       # Reachable：保留，运行时过滤
```

- `ssn` 在角色表含 `finance` 时保留并报 `PRES-PROJ-008`；
- 若角色表不含 `finance`，`ssn` 被裁剪并进入 `auth_trimmed`，视图消费时报 `PRES-PROJ-001`；
- 若无角色表，`ssn` 仍被裁剪并进入 `auth_trimmed`，但不得声称「不存在 `finance` 角色」；
- `token` 若声明为 `sensitive`，不进入任何键集，只进入 `auth_trimmed`。

---

## 7. Conformance

- **DP-CONF-001（产物与确定性）**：声明支持 DP 的实现 MUST 产出可审计的四层契约，且同一输入产生稳定字节序。
- **DP-CONF-002（单向性）**：L4 MUST NOT 被 Lower 可达；依赖方向 MUST 由构建图验证。
- **DP-CONF-003（诊断）**：§5 的条件 MUST 产生对应诊断，且 MUST NOT 产生未登记的 DP 码。
- **DP-CONF-004（R4）**：声明了但未执行的层 MUST 以 warning 可见，且 MUST NOT 声称该层符合性。

本章不在 Level 1/2 Profile 的闭集内：Level 1 明确排除 Presentation Spec 与 Permission，Level 2 明确排除 Presentation Spec 与 field-security。DP 的符合性门作为 **Level 3 数据/分析族**候选另行纳入；在纳入前，实现 MAY 不产出 DP 契约，MUST NOT 因本章被判定为 Level 1/2 不符合。

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| 决策记录（L1–L4、两段编译、V1/V7、L4 包划分） | [ADR-0001](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md) §3、§7 |
| 本仓 RFC | [RFC-0027](../docs/rfcs/RFC-0027-data-projection.md)（draft） |
| 能力审计 | [CAP-PERM-review](../docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-PERM-review.md)（GAP-PERM-1） |
| 参考实现 | [`internal/projection`](../internal/projection)、[`internal/projection/wire`](../internal/projection/wire) |
| 呈现层契约 | [theory/DATA-PROJECTION.md](../theory/DATA-PROJECTION.md)（Informative） |
| 相关诊断 | [RFC-0018 §10](../docs/rfcs/RFC-0018-reporting-metrics-breakdown.md)（`PAT-RPT-028`，L1 裁剪的 reporting 面） |
| 待收口 | `spec/02` 的 `write_only`/`sensitive` Kernel 条款（GAP-PERM-2）。`PRES-PROJ-*`/`WIRE-*` 的命名空间与状态登记已由 `spec/06 §5.3` 承载（批次 4.7） |
