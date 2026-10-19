# RFC-0009: Instance-Level Sharing Permission（`sharing` Pattern；**Profile 外**）

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-07-28 |
| **Closes** | G10 ([appendix-b](../../spec/appendix-b-open-decisions.md#注册表)) |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md) §3.3（`sharing` 仍为 `Unspecified in this version`） |
| **Conformance** | **Profile 外**——0.3.0-rc.1 Level 2 未纳入；不得作为 Level 2 符合性依据 |
| **Reference case** | [corpus/arch/relationship-based-sharing.md](../../corpus/arch/relationship-based-sharing.md) PD-32（Platform Dynamics）、[corpus/systems/salesforce.md](../../corpus/systems/salesforce.md) SF-23（manual + Apex-managed sharing）、SF-22（共享规则两型；Q2C rule 13） |

---

## 0. 规范落点（D-47 Q5）

**`sharing` 属 Profile 外。** 本 RFC 的 `accepted` 是**决策档案**状态，不是符合性状态：

- **不得升为 Level 2 MUST。** [level-2-profile.md](../../spec/level-2-profile.md) L2-SCOPE-001 明列 `sharing` 为 out of scope；
  [spec/03-patterns.md](../../spec/03-patterns.md) §3.3 对 `sharing` 的现行状态是 `Unspecified in this version`。
- 引用本 RFC 的实现**不得**声称符合 Level 2；超范围实现按实验/超前产物处理（口径见
  [docs/rfcs/README.md](README.md)「规范落点台账」）。
- 本代**不写入** Profile 纳入条款；§6 只作为形状与语义的决策输入，Normative 以未来 Profile 演进为准。
- 其依赖的「按组共享」仍为[当前不可表达](../../spec/appendix-b-open-decisions.md#10-当前不可表达d-47-q5)，
  `current_user` 现行封闭集保持 `{id, roles}`（[level-2-profile.md §6](../../spec/level-2-profile.md)）。

---

## 1. Summary

将已 vet 的 [`sharing` Pattern](../../docs/patterns/sharing.md) 定为记录级例外授权的形状（历史裁决目标为 Level 2 MUST；**现行 Profile 未纳入**，见 §0）：实例级（行级）权限覆盖，在「记录级例外授权」这一层补充 RFC-0001 的权限组合代数。语义：

- 为实体生成**共享指针表** `${entity}_${label}`，列含 `record_id` / `record_type`（指向宿主实例）、`shared_with`、`shared_by`、`granted_at` 等——**指针表形态**（§6.0），不把宿主字段反规范化进共享表（反规范化属 RFC-0010 X5 Target/Enrichment 优化）；
- 解析谓词沿 RFC-0001 单调 **OR** 与其他权限源（ownership / org-scope / rbac）合并，**仅 grant**（对称 revoke 延后，见 §4 备选）；
- 支持 owner-based（手动/Apex 逐行写入）与 criteria-based（规则引擎批量物化）**两型**（SF-22）——注意两型区分的是**分享行如何被产生**，而非如何匹配已有行；criteria-based 规则需规则物化引擎，明确为**扩展子形态**（SF-22 沉重代价：异步重算、上限 100 条、criteria 禁用 lookup/公式字段）；
- 组合代数沿用 RFC-0001，不引入新算子。

状态 `accepted`：证据 **convergent**（PD-32 / SF-23 / SF-22 独立收敛于「关系驱动 + 记录级例外」），且 Pattern 文档已 vet。

---

## 2. Motivation

Level 2 权限族（ownership / org-scope / rbac，RFC-0001）提供的是「**类型级 / 角色级**」授权；缺少「**同一张表内、某一行额外对某人可见 / 可编辑**」的实例级覆盖，这是 Salesforce 共享、Platform Dynamics 关系共享的共同刚需：

1. 纯 owner/role 授权无法表达「这一条记录临时开放给某用户 / 某组」；
2. SF-23 的 manual + Apex-managed sharing、PD-32 的关系共享均收敛到「**共享表 + subject 维度**」机制；
3. SF-22 Q2C rule 13 显式区分 **owner-based** vs **criteria-based** 两型；
4. `sharing` 的 `subject_categories + subjects` 实例级覆写恰好对应 [sra-laravel-authz](../../packages/softrepo/rbac/)（Laravel 授权库）的「授权规则表」实现，已具备可编译蓝本。

故将 `sharing` 升格为规范性 Pattern，闭合 G10。

**不得声称语料完备。** 仅两系统 + 一架构；多角色列（G3）、时态授权（G14）、合并（G9）不在本 RFC。

参考案例断言（informative）：

```yaml
# conformance/level-2/sharing/manifest.yaml（规划）
- id: pattern.sharing
  expect:
    resolved_table: account_share  # pointer table form (not denormalized)
    columns: [record_id, record_type, shared_with, shared_by, granted_at]
    composition: OR(ownership, org_scope, rbac, sharing)
    kinds: [owner_based, criteria_based]  # criteria_based = extension
  corpus: [PD-32, SF-23, SF-22]
```

---

## 3. Corpus Evidence

| 样本 | 语料 | 形态 | 简述 |
|------|------|------|------|
| **关系模型 + 共享表** | **PD-32** | convergent | Platform Dynamics：关系驱动的可见性；共享 = 一组「谁对哪条记录有何种访问」的行 |
| **manual + Apex-managed sharing** | **SF-23** | convergent | Salesforce：记录级例外授权；手动共享 + 程序化（Apex）共享，落共享表 |
| **共享规则两型** | **SF-22** | convergent（Q2C rule 13） | owner-based（主人级）vs criteria-based（按字段值） |

**强度结论：convergent** → 状态 `accepted`（与 appendix-b G10 判定一致）。

---

## 4. Alternatives

### A. `sharing` Pattern 单列（采纳；历史目标 L2 MUST，现行 Profile 外）

语义见 §6。与 RFC-0001 组合代数 OR 对齐；仅 grant。

### B. 对称 revoke（否决）

允许共享表「取消某人权限」（显式 revoke）。

| 优点 | 缺点 |
|------|------|
| 表达力强 | 与 OR 单调代数冲突（revoke 需 NOT / 优先级，违反 RFC-0001）；SF/PD 实例级 revoke 均走「改行 / 删行」而非显式 deny 算子 |

**否决 B**：实例级「回收」通过**删除共享行**表达，不引入 deny。revoke 算子留待权限代数扩展 RFC。

### C. 并入 ownership（否决）

把实例级覆盖塞进 ownership Pattern。

| 优点 | 缺点 |
|------|------|
| 少一个 Pattern | ownership 是「主人级」授权，与「任意 subject 维度例外」语义不同；会污染 ownership 静态语义 |

**否决 C**：`sharing` 单列。

---

## 5. Pattern vs Kernel

`sharing` 是 **Pattern**（实例级属性），非 Kernel：

- 它**复用** Kernel 的 relation / owner 概念（宿主字段、owner 解析），不引入新 Kernel 类型；
- 其「解析表形态」是 **Target / Enrichment 关注面**（见 RFC-0010 X5），Pattern 只定语义契约；
- 多个 Pattern（master-detail / ownership / rbac）可各自产生共享表，**重复由 RFC-0001 组合代数的单调 OR 消解**（不变量：更多授权来源 → 授权只增不减）。

**为何不进 Kernel：** 它是「权限的一种来源」，已被 RFC-0001 代数覆盖；进 Kernel 会破坏「权限族 = Pattern + 组合代数」的整洁分层。

---

## 6. Pattern 形状（Informative；Profile 外）

> 以下为决策档案中的形状与语义（原拟写入 [spec/03-patterns.md](../../spec/03-patterns.md) §3.3）；
> 现行 spec §3.3 仍标 `Unspecified in this version`。**本节不构成 Level 2 符合性要求**
> （见 §0）；若未来纳入 Profile，须经 Profile 演进后另立规范性文本。

### 6.0 Pattern abstract syntax（Informative 形状；Profile 外）

```
shared(entity, {
  via: EntityName,            # 分享实体（独立实体，承载分享行；如 RecordShare）
  predicate: expr,            # 匹配「当前主体是被分享方」；省略 → PAT-002
  record_types?: entity[],    # 多态分享表时限定本宿主类型；默认 [host]
  actions?: action[],         # 匹配时授予动作；默认 [read]
  record_id_field?: FieldName,   # 指向宿主实例的字段；缺省 record_id
  record_type_field?: FieldName, # 多态类型字段；缺省 record_type
})
```

分享行落在独立实体 `via`（如 `RecordShare`），其字段含 `record_id` / `record_type`（指向宿主实例）、`shared_with`、`shared_by` 等；**不**把被分享用户写进 BIR（运行时数据）。

### 6.1 Semantics（决策形状；非 Profile 符合性要求）

| 规则 | 级别 |
|------|------|
| Expand MUST 校验 `via` 实体存在；解析 `record_id_field` / `record_type_field` | MUST |
| Expand MUST 注入记录级 grant：存在 `via` 行满足「指向本宿主实例」∧ `predicate` | MUST |
| 默认动作 `[read]`；标注 **monotone relaxation**（RFC-0001） | MUST |
| 两型区分的是**分享行如何被产生**：owner-based（手动/Apex 逐行写入，核心）vs criteria-based（规则引擎批量物化，**扩展子形态**——SF-22 沉重代价证明须主动收窄）。核心参数面只覆盖 owner-based（manual/Apex-managed）半边 | MUST（owner-based）/ 扩展（criteria-based） |
| 共享表为**指针表形态**：`record_id` / `record_type` / `shared_with` / `shared_by` 等；**不**把宿主字段反规范化进共享表（反规范化属 RFC-0010 X5 Target/Enrichment 优化，须额外生成「宿主字段更新时同步共享表」的维护语义） | MUST |
| **不**注入对象级 rbac；**不**替代 ownership / org-scope；**不**生成分享 UI；**不**把具体被分享用户写进 BIR | MUST |

### 6.2 Composition（决策形状；非 Profile 符合性要求）

```
allowed_grants(op, r, u) ⇔ ∨_i P_i(op, r, u)   # 记录级 grant 源
# 本 Pattern 贡献：∃ via 行 ⇒ (指向本宿主实例) ∧ predicate(当前主体)
access(E.row, actor) :=
    ownership(E.row, actor)          # RFC-0005
  ∨ org_scope(E.row, actor)          # RFC-0001
  ∨ rbac(actor, E)                   # RFC-0001
  ∨ sharing(E.row, actor)            # 本 RFC（仅 grant）
```

不变量（RFC-0001）：任一来源为真 ⇒ 授权为真；**仅 grant**，revoke 延后（见 §4）。

### 6.3 Diagnostics（决策形状；非 Profile 符合性要求）

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-002` | error | `predicate` 省略 |
| `PAT-003` | error | `via` 不存在 / `record_id_field`（或 type 字段）在 `via` 上不可解析 |

---

## 7. Spec Impact

| 文档 | 动作 |
|------|------|
| [03-patterns.md](../../spec/03-patterns.md) §3.3 | 维持 `sharing`：`Unspecified in this version`（Profile 外；不填入 §6） |
| [02-kernel.md](../../spec/02-kernel.md) | 无变更（不引用本 RFC 作为 Level 2 谓词来源） |
| [docs/patterns/sharing.md](../../docs/patterns/sharing.md) | 已标「未纳入 Level 2 Core Profile」；本批不改该文件 |
| [appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | `pattern.sharing` 维持 unspecified |
| [appendix-b](../../spec/appendix-b-open-decisions.md) | G10 → RFC-0009 `accepted`（决策档案）；按记录例外登记为当前不可表达 |
| `conformance/level-2/` | **不新增** `sharing` gate（Profile 外） |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无 `sharing` MUST |
| Level 2 | **无 `sharing` MUST**（Profile 外，见 §0）；`sharing` Expand 不属本代 Profile 义务；`pattern.sharing` golden 不登记 |
| Level 3 | 继承 Level 2；revoke 算子仍 Unspecified |

测试计划见 §10。

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 已实现 `sharing` 的示例（如 `sra-laravel-authz` 授权规则表） | 直接对齐 §6.0；无需破坏性迁移 |
| 旧 BIR 无 `sharing` | 零影响 |
| 既有共享表命名 | 建议贴合 `${entity}_${label}`；不一致由 Enrichment（RFC-0010 X5）桥接 |

BIR `version`：Level 2 结构族扩展，MINOR bump；不破坏无 `sharing` BIR。

---

## 10. Test Plan

### 10.1 Golden（PD-32 / SF-23 / SF-22）

| 断言 | expect |
|------|--------|
| `via` | `RecordShare`（独立分享实体） |
| `predicate` | `current_user.id in shared_with` |
| `actions` | `[read]`（默认） |
| `composition` | `OR(ownership, org_scope, rbac, sharing)` |
| `kinds` | `owner_based`（owner 维度） / `criteria_based`（字段值，SF-22）由 `predicate` 形状表达 |

Manifest（规划）：`conformance/level-2/sharing/manifest.yaml` 条目 `pattern.sharing`。

### 10.2 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| `shared(entity, {})`（无 hosts） | `PAT-002` |
| `subject_category` 未声明 | `PAT-003` |

### 10.3 Artifacts

- Manifest：`pattern.sharing`
- 可执行 runner：**follow-up**（当前 Registry 可执行集仅 `crud` / `lookup`；`sharing` 编译接线为 follow-up 波次；golden 待登记）

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| — | 对称 revoke 算子（NOT / 优先级） | 权限代数扩展 RFC |
| G3 | 多角色列 | appendix-b |
| G14 | 时态授权 | appendix-b |
| G9 | 合并 / 去重展示 | appendix-b |
| X5 | 共享表物理列 / 表名（Enrichment） | RFC-0010 |

---

## 12. Decision Record

**裁决（2026-07-28，accepted）：**

1. **Accept A**：`sharing` 的语义形状见 §6（**历史目标为 L2 MUST，现行 Profile 未纳入**——D-47 Q5，见 §0；不得据本条声明 Level 2 符合性）；
2. **Reject B**（对称 revoke，违反 RFC-0001 单调 OR）、**Reject C**（并入 ownership）；
3. 组合沿用 RFC-0001 单调 OR；**仅 grant**；
4. `sharing` 为 Pattern，不进 Kernel；
5. 解析表物理形态交 RFC-0010（X5 Enrichment）。

**补充裁决（2026-08-19，审查改进）：**

6. 共享表锁定**指针表形态**（§6.0）：`record_id` / `record_type` / `shared_with` / `shared_by` 等——不把宿主字段反规范化进共享表。反规范化形态降为 RFC-0010 X5 Target/Enrichment 优化；修掉 §1 原「含全部宿主字段」的矛盾文本；
7. criteria-based 共享规则明确为**扩展子形态**（规则物化引擎），核心参数面只覆盖 manual/Apex-managed sharing 半边；
8. `record_id` 类型 MUST 跟宿主主键类型走（非写死 integer）；宿主删除 MUST 级联/禁止择一（invariant）。

**理由：** 证据 convergent（PD-32 / SF-23 / SF-22 独立收敛于「共享表 + subject 维度」），Pattern 已 vet，且 sra-laravel-authz 提供可编译共享表蓝本；与 RFC-0001 权限代数自然衔接。
