# SRA Laravel Authz — 对话案例测试用例（Golden）

| Field | Value |
|-------|-------|
| **Status** | `executable` — Phase 0–4 由 `packages/sra-laravel` PHPUnit 覆盖；schema/golden 由 Go runner 校验 |
| **Plan** | [2026-07-15-sra-laravel-authz.md](../plans/2026-07-15-sra-laravel-authz.md) |
| **Created** | 2026-07-15 |
| **Runner** | 实施时由 `packages/sra-laravel` PHPUnit 执行；可选 Go golden runner |

代数：`effective = State ∧ WSB ∧ (G_sys ∨ G_obj ∨ G_rel ∨ G_par)`（grant 侧单调 OR）。

每个用例须断言：`allow`、`paths`（explain reason codes）、以及如有则断言 `list`/`scope` 的记录集合；R6 用例另断言 `categories` / `subjects`。

Reason codes：`state` | `wsb` | `l1` | `l2e_user` | `l2e_org` | `l2d` | `l2d_org_edge` | `l3p` | `l3c`

---

## 共享 Fixtures

### 部门

| id | 说明 |
|----|------|
| dept_A | 监督部门候选 |
| dept_B | 执行部门候选 |
| dept_C | 协调部门候选 |
| dept_D | 无关 / 归属部门 |
| OrgEast / OrgWest | 销售组织（R2/R3 org-scope） |

### 用户

| id | 说明 | L1 |
|----|------|-----|
| u_zhang | 张三 | dept_B assistant；项目助理 + doc_admin |
| u_li | 李四 | dept_B assistant；项目助理 |
| u_auditor_A | 审计员甲 | dept_A auditor |
| u_pm_B | 执行 PM | dept_B pm |
| u_coord_asst_C | 协调助理 | dept_C assistant |
| u_dept_asst_D | 部门 D 助理 | dept_D dept_assistant |
| u_dept_asst_D_new | 部门 D 新助理 | （换人后）dept_D dept_assistant |
| u_outsider | 外人 | 无 |
| u_sales_east | 东区销售 | sales @ OrgEast |
| u_mgr_east | 东区经理 | sales_manager；managed_orgs=[OrgEast] |

### 项目 `proj_A`

| role_code | subject_type | subject |
|-----------|--------------|---------|
| assistant | user | u_zhang, u_li（基数 N） |
| doc_admin | user | u_zhang |
| supervising_dept | org | dept_A |
| executing_dept | org | dept_B |
| coordinating_dept | org | dept_C |

另：`proj_type_match`（type=special_type, dept=dept_D）；`proj_type_other`（type=other, dept=dept_D）。

### 订单 / 明细 / 合同

| id | 要点 |
|----|------|
| order_1 | draft，owner 张三 |
| order_2 | pending_approval，owner 张三 |
| line_1 / line_2 | 分属 order_1 / order_2；L3-C → Order |
| contract_1 | project=proj_A，department=OrgEast |
| contract_2 | project=proj_A，department=OrgWest |
| contract_dept_D | project=proj_type_match，department=dept_D |

### 配置摘要

- L3-C：`OrderLine → Order`
- L3-P：`Project.doc_admin → Contract.read`
- L2-D 规则 `rule_dept_asst_doc_admin`：`dept_assistant` ∧ `project.department_id = user.org` ∧ `type∈{special_type}` → `doc_admin`
- org 边矩阵：监督×auditor→read+audit；执行×pm→read+update；协调×assistant→read+comment
- State：`Order.update` 要求 `status ≠ pending_approval`
- WSB：`Contract.create/update` 要求 `department_id ∈ user.org_or_authorized_depts`
- listable：`[sales_appr]`
- subject_listable：`[Contract.read]`（类型级 subjects 测试用；须各参与源有界）

---

## 用例清单

### Phase 0 — 状态门与 explain

#### TC-STATE-01 — 审批中订单不可修改

| | |
|--|--|
| **refs** | 对话：业务状态优先 |
| **given** | user=u_zhang, ability=update, Order=order_2 |
| **expect** | allow=false；paths=`[state]`（即使有 owner/助理 grant 也短路） |

#### TC-STATE-02 — 草稿订单可修改

| | |
|--|--|
| **given** | user=u_zhang, ability=update, Order=order_1 |
| **expect** | allow=true；paths 含 `l2e_user` 或 `l1`；不含 `state` |

#### TC-EXPLAIN-01 — explain 可审计

| | |
|--|--|
| **refs** | 对话：explain 可解释性 |
| **given** | api=explain；user=u_zhang, ability=read, Project=proj_A |
| **expect** | allow=true；paths=`[l2e_user]`；返回含 decision / paths / role_code |

#### TC-R6-00 — 无界类型级 subjects 硬拒绝

| | |
|--|--|
| **refs** | R6：有界类型级枚举 |
| **given** | api=subjects；ability=read, target=Contract::class（仅无界 L1 tenant-admin 可命中） |
| **expect** | throws `AbilityNotSubjectListableException` 或 `UnboundedSubjectLookupException`；`subjectCategories` 仍返回 `[l1: tenant-admin]` |

---

### Phase 1–2 — 多人同岗（R5 之一）

#### TC-R5-MULTI-01 — 张三李四均为助理可读项目

| user | expect | paths |
|------|--------|-------|
| u_zhang | allow | l2e_user (assistant) |
| u_li | allow | l2e_user (assistant) |
| u_outsider | deny | — |

#### TC-R5-MULTI-02 — 同一 role 基数 N

| | |
|--|--|
| **query** | stakeholders where role=assistant, subject_type=user on proj_A |
| **expect** | subject_ids = {u_zhang, u_li}；cardinality ≥ 2（禁止单 FK 模型） |

---

### Phase 3 — R1 L3-C

#### TC-R1-01 — 明细权限随父

| | |
|--|--|
| **given** | user=u_zhang, update, OrderLine=line_1 |
| **expect** | allow=true；paths=`[l3c]`；parent=Order/order_1 |

#### TC-R1-02 — 父单审批中则明细不可改

| | |
|--|--|
| **given** | user=u_zhang, update, OrderLine=line_2 |
| **expect** | allow=false；paths 含 `l3c` 与 `state` |

#### TC-R1-03 — 明细 scopeVisible 随父半连接

| | |
|--|--|
| **api** | scopeVisible(OrderLine) for u_zhang |
| **expect.read** | {line_1, line_2}（读随父） |
| **constraint** | 必须 SQL 编译，禁止逐行 check |

---

### Phase 3 — R3 L3-P ∨ L1

#### TC-R3-01 — 文档管理员看合同（L3-P）

| | |
|--|--|
| **given** | u_zhang, read, contract_2 |
| **expect** | allow=true；paths=`[l3p]`；via Project.doc_admin |

#### TC-R3-02 — 本部门经理看合同（L1）

| | |
|--|--|
| **given** | u_mgr_east, read, contract_1 |
| **expect** | allow=true；paths=`[l1]`；via org_scope |

#### TC-R3-03 — 双路径 OR 时可多 path

| | |
|--|--|
| **setup** | 给 u_zhang 另授 OrgEast org-scope |
| **given** | u_zhang, read, contract_1 |
| **expect** | allow=true；paths 为 `[l3p]` 或 `[l3p,l1]` |

#### TC-R3-04 — 外人跨部门不可看

| | |
|--|--|
| **given** | u_outsider, read, contract_2 |
| **expect** | allow=false |

#### TC-R6-R3-01 — 合同 read 类别（R3）

| | |
|--|--|
| **refs** | R6 + R3 |
| **given** | api=subjectCategories；ability=read, target=Contract::class |
| **expect.categories** | 含 `{path:l3p, role:doc_admin}` 与 `{path:l1, org_scope}` |

#### TC-R6-R3-02 — 合同 read 实例用户（R3）

| | |
|--|--|
| **given** | api=subjects；ability=read, target=contract_1 |
| **expect.subjects** | 含 u_zhang（l3p doc_admin）；含 u_mgr_east（l1 org_scope OrgEast）；不含 u_outsider |

---

### Phase 1/3 — List 纪律

#### TC-LIST-01 — scopeVisible 集合化

| | |
|--|--|
| **given** | u_mgr_east, scopeVisible(Contract) |
| **expect** | ids={contract_1}；不含 contract_2；`must_compile_to_sql` |

#### TC-LIST-02 — 非 listable 禁止 scopeAbility

| | |
|--|--|
| **given** | scopeAbility(update, Order) |
| **expect** | throws `AbilityNotListableException` |

#### TC-LIST-03 — listable 允许 scopeAbility

| | |
|--|--|
| **given** | scopeAbility(sales_appr, Order) |
| **expect** | 不抛「未 listable」；必须 SQL 编译 |

---

### Phase 4 — R2 WSB

#### TC-R2-01 — 起草本部门合同允许

| | |
|--|--|
| **given** | u_sales_east, create Contract, attrs.department_id=OrgEast |
| **expect** | allow=true；无 wsb 否决 |

#### TC-R2-02 — 起草外部门拒绝

| | |
|--|--|
| **given** | u_sales_east, create Contract, attrs.department_id=OrgWest |
| **expect** | allow=false；paths=`[wsb]` |

#### TC-R2-03 — 更新改出部门范围拒绝

| | |
|--|--|
| **given** | u_sales_east, update contract_1, attrs.department_id=OrgWest |
| **expect** | allow=false；paths=`[wsb]` |

---

### Phase 4 — R4 推导干系人

#### TC-R4-01 — 部门助理自动成 special_type 文档管理员

| | |
|--|--|
| **given** | u_dept_asst_D, read, proj_type_match |
| **expect** | allow=true；paths=`[l2d]`；rule_id=`rule_dept_asst_doc_admin` |

#### TC-R4-02 — 类型不匹配不推导

| | |
|--|--|
| **given** | u_dept_asst_D, read, proj_type_other |
| **expect** | allow=false |

#### TC-R4-03 — 助理换人自动切换（不改项目用户边）

| step | user | expect |
|------|------|--------|
| before | u_dept_asst_D | allow + l2d |
| mutate | dept_D.dept_assistant → u_dept_asst_D_new | — |
| after | u_dept_asst_D | deny |
| after | u_dept_asst_D_new | allow + l2d |
| meta | — | `project_stakeholder_user_rows_unchanged=true` |

#### TC-R4-04 — 推导 doc_admin 经 L3-P 可读合同

| | |
|--|--|
| **given** | u_dept_asst_D, read, contract_dept_D |
| **expect** | allow=true；paths 含 `l2d` 与 `l3p` |

#### TC-R6-R4-01 — 推导规则类别

| | |
|--|--|
| **refs** | R6 + R4 |
| **given** | api=subjectCategories；ability=read, target=Project::class |
| **expect.categories** | 含 `{path:l2d, rule_id:rule_dept_asst_doc_admin}` |

#### TC-R6-R4-02 — 推导用户枚举（proj_type_match）

| | |
|--|--|
| **given** | api=subjects；ability=read, target=proj_type_match |
| **expect.subjects** | 含 u_dept_asst_D；不含 u_dept_asst_D_new（换人前） |

---

### Phase 4 — R5 部门边 × 矩阵

#### TC-R5-ORG-01 — 监督部门审计员

| abilities allow | deny | paths |
|-----------------|------|-------|
| project.read, project.audit | project.update | l2d_org_edge（rel=supervising_dept） |

#### TC-R5-ORG-02 — 执行部门 PM

| abilities allow | deny | paths |
|-----------------|------|-------|
| project.read, project.update | project.audit | l2d_org_edge（rel=executing_dept） |

#### TC-R5-ORG-03 — 协调部门助理

| abilities allow | deny | paths |
|-----------------|------|-------|
| project.read, project.comment | update, audit | l2d_org_edge（rel=coordinating_dept） |

#### TC-R5-ORG-04 — 未挂接部门不经 org 边获权

| | |
|--|--|
| **given** | u_dept_asst_D, project.read, proj_A |
| **expect** | allow=false（dept_D 非 proj_A 的 org 边） |

#### TC-R5-ORG-05 — org 边成员换人自动切换

| step | expect |
|------|--------|
| 将 dept_A.auditor 从 u_auditor_A 换为 u_auditor_A2 | — |
| u_auditor_A @ project.audit | deny |
| u_auditor_A2 @ project.audit | allow + l2d_org_edge |
| meta | `project_org_edges_unchanged=true` |

#### TC-R6-R5-01 — org 边矩阵类别

| | |
|--|--|
| **refs** | R6 + R5 |
| **given** | api=subjectCategories；ability=project.audit, target=Project::class |
| **expect.categories** | 含 `{path:l2d_org_edge, rel:supervising_dept, l1_role:auditor}` |

#### TC-R6-R5-02 — org 边实例用户（proj_A audit）

| | |
|--|--|
| **given** | api=subjects；ability=project.audit, target=proj_A |
| **expect.subjects** | 含 u_auditor_A；不含 u_pm_B |

---

### 负面 / 纪律

#### TC-NEG-01 — L3-C 实体禁止再挂 L2-E

| | |
|--|--|
| **config** | OrderLine 同时 controlled_by_parent 与 stakeholders |
| **expect** | throws `ConflictingPermissionModelException` |

#### TC-NEG-02 — State/WSB 不得扩大授权

| | |
|--|--|
| **config** | state 写成无 grant 也 allow |
| **expect** | 配置期拒绝（Monotonicity / PAT-PERM 类） |

#### TC-NEG-03 — 仅关系数据库

| | |
|--|--|
| **expect** | composer 不得依赖 neo4j/图库包；在线路径仅 SQL |

#### TC-NEG-R6-01 — 非 subject_listable 禁止类型级 subjects

| | |
|--|--|
| **refs** | R6 纪律 |
| **given** | api=subjects；ability=update, target=Order::class |
| **expect** | throws `AbilityNotSubjectListableException` |

#### TC-NEG-R6-02 — subjects 禁止逐用户 check

| | |
|--|--|
| **given** | api=subjects；ability=read, target=contract_1 |
| **expect** | `must_compile_to_sql=true`；禁止 N×check 实现 |

---

## 与实施阶段映射

| Phase | 必须通过的用例 |
|-------|----------------|
| 0 | TC-STATE-*, TC-EXPLAIN-01, TC-R6-00, TC-NEG-02, TC-NEG-03 |
| 1 | TC-LIST-01 |
| 2 | TC-R5-MULTI-* |
| 3 | TC-R1-*, TC-R3-*, TC-R6-R3-*, TC-LIST-02/03, TC-NEG-01 |
| 4 | TC-R2-*, TC-R4-*, TC-R5-ORG-*, TC-R6-R4-*, TC-R6-R5-*, TC-NEG-R6-* |

实施时可将本文件机械转换为 `sra-laravel-authz-cases.yaml` 供 runner 加载；本 Markdown 为对话案例的**规范 golden 源**。
