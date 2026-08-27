# RFC-0014: UserFinder Registry（审批人解析策略词表：契约式注册 · 词表解析 · 运行时执行）

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-08-27 |
| **Closes** | 审批人路由词表空白（approval 判别联合仅 `role`/`user_field`，L3 候选 `org_relative` 之外的真实域解析策略无表达通道） |
| **Amends** | [RFC-0013](RFC-0013-unified-cross-pattern-vocabulary.md) §6.1（角色词表小节补充「finder 词表」开放词表判据）；[approval.md](../patterns/approval.md) §扩展候选 3（`org_relative` 承接为内置 finder 词条） |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md) §3.1（实例引用规则新增 finder 词表解析）；approval 判别联合 |
| **Conformance** | Level 3（finder 词表解析 / anchor 求值 / fallback） |
| **Reference** | [approval.md](../patterns/approval.md)；[RFC-0004](RFC-0004-workflow-bir-boundary.md)；[extension-mechanism.md](../extension-mechanism.md) §3.2；[RFC-0013](RFC-0013-unified-cross-pattern-vocabulary.md)；语料 WD-22 / WD-06 / OD-24 / DL-25 / EN-23 / SF-30 / SN-34 |

---

## 1. Summary

将「审批人按解析策略求值」升格为一等词汇：

1. **`user_finder` 词条**（`code` + 参数 schema + `cardinality` + `nullable` + `anchors` 契约）可顶层登记；pattern 参数以 `{kind: finder, code, params}` 引用；
2. **开放但有契约的词表**：引用 MUST 可解析（复用 `PAT-003`），参数/锚点/回退环静态校验（新增 `PAT-FND-*`）；
3. **执行属运行时**：BIR 只引用码名 + 类型化参数，候选人解析与快照在运行时（对齐 RFC-0004 / `assignee` 退化码先例）；
4. **组合与回退**是表达力主通道（`fallback` / `empty_candidates`），禁止组合名单独入库；
5. `approver` 判别联合新增 `{kind: finder}` 分支；`org_relative`（approval.md 扩展候选 §3）**承接为内置 finder 词条**，不保留双通道。

**明确不做**：不开放任意代码注册；不把解析逻辑 Turing 完备化；不规定具体运行时实现产品。

---

## 2. Motivation

### 2.1 现状缺口

`approver` 判别联合当前为 `{kind: role} | {kind: user_field}`（L2 核心）+ `{kind: org_relative}`（L3 扩展候选）。真实 workflow 实践中出现的解析策略已超出该空间：

| 实践例子 | 选择子 | 锚点 | 现有能力 |
|----------|--------|------|----------|
| 某部门的经理 / 总监 | manager / director | 部门（组织树节点） | `org_relative`（L3 候选，未接线） |
| 公司某领域的分管领导 | leader | 领域（**非树形**） | **无表达通道** |
| 此项目的经理 | manager | 项目（宿主引用字段） | `user_field: project.manager`（点路径，已可表达） |
| 此合同的签约人 | signer | 合同 | `user_field: contract.signer`（已可表达） |

关键事实：**多数例子已被 `user_field` 点路径或 `org_relative` 覆盖**；真正缺的是三类——非树形锚点（领域/分管）、组合与回退链、锚点的求值来源。若按「每出现一个策略就加一个 kind 分支」演进，判别联合会随企业而膨胀，编译器无法预知词表，L3 conformance 不可测——这正是 RFC-0013 用封闭词汇纪律解决过的问题的另一面。

### 2.2 为什么不能封闭

角色（`rbac` 角色码）是**有限产品概念**：语义可枚举、跨企业可移植，封闭词表成立。解析策略（finder）是**域特异解析函数**：`分管领导` 依赖具体公司的领域划分、`签约人` 依赖合同实体字段、`上级部门经理的经理` 是任意组合——语义无界、跨企业零移植价值的条目必然存在。封闭内置集必然被用户 hack 绕过（临时字段、运行时旁路），比显式注册更不可控。

### 2.3 为什么不能自由

若允许任意代码注册 finder（写 PHP/Go 实现即生效、无形状契约），编译器对引用一无所知：拼写/参数/锚点错误全部推迟到运行时爆炸，BOSE §6 模型外扩展占比失控，conformance 不可测，且「业务是源代码」的主张退化为「用户写代码」。契约式注册是唯一同时满足「编译器可静态校验」与「域特异策略可表达」的形态。

---

## 3. Corpus Evidence

| 样本 | 语料 | 强度 | 支撑的决议 |
|------|------|------|------------|
| 路由按「角色 × 组织上下文」沿组织树求值（如「该 Worker 所在监督组织的 HR Partner」） | WD-22 | strong | 组织相对 finder（`org.relative`）形态最完整；选择子 × 锚点两轴 |
| 组织树为权限+路由公共骨架 | WD-06 | strong | `org_node` 锚点依赖 `tree`（与 RFC-0013 同源） |
| 金额阈值审批中审批人按角色 / 记录字段解析 | OD-24 / DL-25 / EN-23 / SF-30 | strong | 条件路由 × 解析策略正交；`user_field` 点路径先例 |
| 审批任务（ApprovalTask）挂任意宿主、候选人快照 | SN-34 | strong | finder 解析结果 = 候选人集 → 运行时快照 |
| 职责分离：发起人 ∉ 审批人 | WD-24 | strong | 候选人集后处理（`exclude_initiator` 等 SoD），finder 只产出候选集 |
| 领域/分管锚点（非树形） | — | **设计裁决**（informative） | 语料无直接证据；按「组织相对」形态外推的扩展轴，与 tree 正交 |

**不得声称语料完备。** 「领域锚点」为设计裁决（对标公司经营班子分工惯例的外部证据，informative），不冒充语料内 strong 证据；首次语料门槛见 §10 Open Questions。

---

## 4. Alternatives

### 决议一：finder 的注册形态

**A. 契约式注册：词条进词表，pattern 按名引用，编译器校验（采纳）**

| 优点 | 缺点 |
|------|------|
| 编译器静态校验（词表/参数/锚点） | 契约本身要设计（一次成本） |
| conformance 可测；核心库可沉淀、私有库隔离 | 企业私有 finder 的实现仍是代码（收敛在运行时注册表） |
| 对齐角色词表 / lifecycle 钉子先例 | — |

**B. 自由代码注册**——否决：编译器失去校验能力；拼写/签名漂移运行时才炸；BOSE 占比失控；与 RFC-0013 词汇纪律冲突；不可 conformance。

**C. 封闭内置集**——否决：分管领导/领域锚点无表达通道；用户会 hack 绕过，比显式注册更不可控。

### 决议二：词表语义

**A. 开放但有契约**（采纳）——finder 词表与角色词表同属「引用 MUST 可解析」的公共规则，但**词表内容是开放的**：角色 = 有限产品概念（封闭）；finder = 域特异解析策略（开放）。判据写入规范正文，防止后人把两类词表混为一谈。

**B. 封闭词表（角色词表直接复用）**——否决：语义无界，封闭即 hack 温床。

### 决议三：与 `approver` 判别联合的缝合

**A. 联合新增 `{kind: finder}` 分支；`org_relative` 承接为内置 finder 词条（采纳）**

- 保留 `{kind: role}` / `{kind: user_field}` 为 L2 快路径（零新依赖、完全确定性），**不**收编为 finder——避免破坏现有 conformance 与已接线参数；
- `org_relative`（approval.md 扩展候选 §3，WD-22 直接证据）不再新增判别联合分支，由内置 finder 词条 `org.relative`（同参数面）承接——**同一语义只留一个表达通道**，防双词汇；
- 新策略一律走 finder 通道，联合分支数从此封闭为三分支。

**B. 每种策略加一个 kind 分支**——否决：联合随企业膨胀，编译器无法预知词表。

**C. 把 role/user_field 也收编为 finder 退化词条**——否决：L2 零依赖确定性被破坏，迁移成本非零，收益为零（finder 通道已可表达等价物，重复表达属豁免而非必需）。

---

## 5. Pattern vs Kernel 分层

| 内容 | 归属 | 论证 |
|------|------|------|
| finder 引用规则（词表解析、`{kind: finder}` 引用形状） | **spec 03 §3.1**（实例引用规则） | 与角色词表、lifecycle 钉子同级——词表内容是产品概念，规范只定义「引用必须可解析」的公共规则 |
| `anchor_kind` 封闭枚举（`host | field_path | org_node | domain`） | **spec 03 §3.1**（引用规则） | 同钉子先例：锚点是 Pattern 实例参数的引用形状，不是元模型位 |
| 词条形状（params schema / cardinality / nullable / fallback） | **finder 词表本身**（BIR 顶层登记，非 Kernel 实体） | 同角色词表论证：不进 Kernel 实体形状层 |
| finder 执行 | **运行时 / Target** | 候选人解析需查真实组织/实体数据；BIR 只引用码名（RFC-0013「assignee 解析属运行时」同构） |

**Escape 影响**：无新增 Escape。企业私有 finder 的实现类注册属运行时注册表（Target 契约），不计入 BIR Escape 面。

---

## 6. Normative Text

> 拟修订 [03-patterns.md](../../spec/03-patterns.md) §3.1 并写入 [approval.md](../patterns/approval.md) 参数决议。本 RFC 状态为 `draft`；accepted 后对引用 Level 为规范性要求。

### 6.1 顶层登记与词条形状（可选；MUST 一致）

```
BIR 顶层（可选）:
  user_finders:
    - code: <qualified_name>          # 限定名规则同角色码：[group.]model.name
      label: <human-readable>
      params: { <name>: { type: string|ref|anchor, ... } }
      cardinality: single | many      # 解析结果 ≤1 或多候选
      nullable: bool                  # 候选集可否为空
      anchors: [ host | field_path | org_node | domain ]
      fallback?: <code>               # 候选集为空 → 回退到另一 finder
```

- `code` 限定名规则与角色码一致（`[group.]model.name`，两段为主、三段消歧，全局唯一），每个词条 MUST 附带 `label`；
- `params` 的每个参数 MUST 有类型；`anchor` 类型参数同时约束锚点 `kind`；
- `cardinality: many` 的消费点 MUST 支持多候选人聚合（会签/或签 `quorum`，见 approval.md 扩展候选 §2）；
- `fallback` MUST 引用已登记词条，MUST NOT 成环（自引用或间接环）。

**anchor 形状**（引用侧）：

```
anchor ::=
  { kind: host }                                       # 宿主记录本身
  | { kind: field_path, path: <dotted.field.path> }    # 宿主/引用链上的字段（点路径，复用 user_field 先例）
  | { kind: org_node, via?: <field_path>, tree_entity: EntityName }
  | { kind: domain, via?: <field_path>, domain_entity: EntityName }   # 设计裁决，informative
```

- `field_path` 的每一段 MUST 在宿主或引用链上可解析（对齐 `user_field: owner.manager_id` 先例）；
- `org_node` 的 `tree_entity` MUST 声明 `tree` Pattern（WD-06）；
- `domain` 锚点为设计裁决形态，语料门槛前保持 proposed 语义（§10）。

### 6.2 引用形状与消费点（MUST）

```
approver ::= { kind: role, role: RoleCode }
           | { kind: user_field, field: FieldPath }
           | { kind: finder, code: FinderCode, params: { ... } }
```

- `code` MUST 在有效词表可解析（有效词表 = 全部已登记 `user_finders[]`），否则 `PAT-003`；
- `params` 与词条 `params` schema 逐参数校验（缺失 / 类型不符 → `PAT-FND-001`）；
- `params` 中的 `anchor` 值 MUST 按 §6.1 求值，不可求值 → `PAT-FND-002`；
- 消费点（本 RFC 锁形状，各 Pattern 文档锁语义）：`approval.approver`（核心）；`assignment` / `notification` 的未来受派与通知对象解析（proposed，共用词表，见 §10）。

### 6.3 内置 finder 词条（Level 3 核心库，学派遣）

| code | params | cardinality | anchors | 承接 |
|------|--------|-------------|---------|------|
| `org.relative` | `role`, `via`（组织字段路径）, `walk: self\|ancestors\|subtree`, `tree_entity` | single | org_node | 承接 approval.md `org_relative` 扩展候选（WD-22） |
| `org.manager` / `org.director` | `dept`（org_node anchor） | single | org_node | 部门经理/总监（WD-22 派生） |
| `entity.field_user` | `path`（field_path） | single | field_path | 记录字段指向用户（`user_field` 等价物，保留快路径不强制） |
| `entity.creator` | — | single | host | 创建人（通用解析） |

- 内置词条由学派实现（L2 Go / 运行时实现类）；企业私有 finder 在运行时注册表注册实现类，BIR 只登记词条形状；
- 企业私有词条进**企业私有库**（extension-mechanism §3.2 分层），不进核心库。

### 6.4 组合与回退（MUST）

- `fallback`：本 finder 候选集为空 → 求值 `fallback` finder（可链式，MUST 无环）；
- 消费点 `empty_candidates` 策略（`error | auto_approve | escalate`，approval.md 扩展候选 §6）与 `fallback` 正交：`fallback` 是词表内重定向，`empty_candidates` 是词表外裁决；
- **禁止**为组合创建新词条（如 `dept-manager-then-director`）——组合用 `fallback` / `steps[]` 表达（对齐 extension-mechanism §8 组合纪律）。

### 6.5 Diagnostics

| Code | Severity | Condition（可判定） |
|------|----------|---------------------|
| `PAT-003` | error | `{kind: finder}` 的 `code` 不在有效词表（复用 RFC-0013 词表解析码） |
| `PAT-FND-001` | error | 引用 `params` 与词条 schema 不匹配（缺失 / 类型不符） |
| `PAT-FND-002` | error | anchor 不可求值：`field_path` 段不存在 / `tree_entity` 未声明 `tree` / `domain_entity` 未声明 |
| `PAT-FND-003` | error | `fallback` 自引用或成环 |
| `PAT-FND-004` | warning | 词条登记但未被任何 pattern 引用（词表漂移提示，可配置关闭） |

---

## 7. Spec Impact

| 文档 | accept 动作 |
|------|-------------|
| [03-patterns.md](../../spec/03-patterns.md) §3.1 | 新增「finder 词表解析」：开放词表判据、`{kind: finder}` 引用形状、anchor 形状、PAT-FND-* |
| [approval.md](../patterns/approval.md) | `approver` 判别联合新增 `{kind: finder}`；扩展候选 §3 `org_relative` 标注「由 RFC-0014 `org.relative` 词条承接」 |
| [RFC-0013](RFC-0013-unified-cross-pattern-vocabulary.md) | §6.1 加修订注记：角色词表为封闭、finder 词表为开放有契约，判据区分 |
| [extension-mechanism.md](../extension-mechanism.md) | §3.2 分层库补「finder 词条」登记示例 |
| schemas（implemented 波次） | business.ir.schema.yaml：顶层 `user_finders` + `approver` union 扩展 |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无新 MUST（L1 BIR 无 approver / 无顶层登记，零影响） |
| Level 2 | 无新 MUST；`approver` union 加 `{kind: finder}` 分支不破坏现有 `role`/`user_field` 用例 |
| Level 3 | finder 词表解析（PAT-003 复用）、anchor 求值（PAT-FND-002）、fallback 无环（PAT-FND-003）、内置词条投影 |

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 现有 L1/L2 BIR（`approver: {kind: role/user_field}`） | **零修改**（分支保留，语义不变） |
| `org_relative` 草案（approval.md 扩展候选，未接线，无现存 BIR） | **零修改**：语义由 `org.relative` 词条承接，参数面（role/via/walk/tree_entity）不变 |
| 新 BIR 使用 finder | 顶层登记 `user_finders` + 引用；登记省略而引用 → PAT-003 |

BIR `version`：MINOR bump（新增可选顶层段 + 判别联合分支）。

---

## 10. Open Questions

| ID | 问题 | 归属 |
|----|------|------|
| — | `domain` 锚点的首次语料门槛（哪家系统的「领域分管」有可引用形态） | 未来 RFC / corpus 增补 |
| — | finder 词表与 `assignment` 受派解析（`assignee`）是否共用词表 | assignment 修订 RFC（倾向共用） |
| — | 运行时 finder 实现接口契约（sra-laravel `UserFinderInterface`、注册表、快照时序） | Target 契约 RFC |
| — | `fallback` 与 `steps[]` 的组合次序（回退发生在 step 内还是跨 step） | approval 修订 RFC |
| — | 词条版本化与弃用（finder 语义演进时的 deprecated 流程） | spec 08 演化 |
| — | `PAT-FND-004` 漂移 warning 是否默认开启 | implemented 波次 |

---

## 11. Test Plan

### 11.1 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| `approver: {kind: finder, code: dept.manger}`（未登记/拼写漂移） | `PAT-003` |
| 词条 `params: {dept: anchor}` 而引用 `params: {}` | `PAT-FND-001` |
| `anchor: {kind: field_path, path: project.manager}` 而宿主无 `project` 引用 | `PAT-FND-002` |
| `anchor: {kind: org_node, tree_entity: SalesOrg}` 而 SalesOrg 未声明 `tree` | `PAT-FND-002` |
| 词条 A `fallback: B`、B `fallback: A` | `PAT-FND-003` |

### 11.2 Golden

| 断言 | expect |
|------|--------|
| 顶层 `user_finders` 登记 + `approver: {kind: finder}` 投影 | 归一化形状保留 code/label/cardinality/anchors；Capability IR 路由挂点携带 finder 引用 |
| 内置 `org.relative` 词条参数面 | 与 approval.md `org_relative` 候选参数面一致（role/via/walk/tree_entity） |
| `fallback` 链归一化 | 无环链按声明顺序投影为候选人解析顺序 |

---

## 12. Decision Record

**提议裁决（2026-08-27，draft 待接受）：**

1. **注册形态**：契约式注册——finder 词条（code + 参数 schema + cardinality + nullable + anchors + fallback）可顶层登记，pattern 以 `{kind: finder, code, params}` 引用；拒绝自由代码注册与封闭内置集；
2. **词表语义**：开放但有契约——finder 词表与角色词表共享「引用 MUST 可解析」（PAT-003），但词表内容开放；判据（有限产品概念 vs 域特异解析策略）写入规范防混淆；
3. **联合缝合**：`approver ::= role | user_field | finder` 三分支封口；`org_relative` 承接为内置词条 `org.relative`，不保留双通道；role/user_field 快路径保留不收编；
4. **校验**：词表解析复用 PAT-003；参数/锚点/回退环新增 PAT-FND-001..003；漂移提示 PAT-FND-004（warning）；
5. **执行边界**：BIR 只引用码名 + 类型化参数，候选人解析与快照属运行时（RFC-0004 / assignee 先例）；企业私有 finder 实现类在运行时注册表注册；
6. **分层**：内置词条进核心库（学派遣），行业/企业私有词条进对应库（extension-mechanism §3.2）。

**理由：** 真实 practice 已撞到 `user_field`/`org_relative` 之外的解析策略（领域锚点、组合回退）；封闭集必然被 hack 绕过，自由代码注册摧毁编译器可校验性与「业务是源代码」主张。契约式注册是唯一同时满足「编译器静态校验 + 域特异表达 + conformance 可测」的形态，且与 RFC-0013 词汇纪律、RFC-0004 运行时边界同构，零破坏迁移。
