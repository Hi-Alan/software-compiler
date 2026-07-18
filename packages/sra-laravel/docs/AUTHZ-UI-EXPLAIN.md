# 授权 UI：他为什么能看到 / 谁能看到

产品文案与 API 对照。Reason codes 与 `explain` / `subjectCategories.path` 对齐。

## 1. 「他为什么能看到？」（正向）

**API：** `$authz->explain($user, $ability, $record)`

| path | UI 建议文案 | 附加字段 |
|------|-------------|----------|
| `state` | 业务状态不允许此操作 | — |
| `wsb` | 拟写字段超出授权范围 | attribute |
| `l1` | 因系统角色/组织范围 | `l1_role` |
| `l2e_user` | 因本记录上的岗位 | `role_code` |
| `l2e_org` | 因本记录挂接的部门关系 | `role_code` / `org_rel` |
| `l2d` | 因推导规则自动获得 | `rule_id` |
| `l2d_org_edge` | 因部门关系 × 部门内角色 | `org_rel`, `l1_role` |
| `l3p` | 因父对象上的岗位传导 | `role_code`（父岗位） |
| `l3c` | 本明细无独立权限，随父单 | parent 标签 |

### R3 双路径示例

合同可读：文档管理员（L3-P）**或** 本部门经理（L1）。  
`paths` 可为 `[l3p]`、`[l1]` 或 `[l3p, l1]`——UI 应**全部展示**，不要只留第一条。

### R4 规则 id

推导命中时展示 `rule_id`（如 `rule_dept_asst_doc_admin`），并链到规则配置页，避免管理员以为「项目上写死了人」。

## 2. 「谁能看到？」（反向 R6）

| 场景 | API | UI |
|------|-----|-----|
| 授权配置审计 / 说明「哪类人」 | `subjectCategories($ability, Model::class)` | 类别卡片列表（必有） |
| 实例详情「当前有权用户」 | `subjects($ability, $record)` | 用户列表（有界） |
| 类型级用户名单 | `subjects($ability, Model::class)` | 仅 subject_listable；否则显示错误说明 |

类别卡片至少展示：`path` 文案 + `role_code` / `rule_id` / `l1_role` / `org_rel`。

无界 L1（如 tenant-admin）：

- **出现在** `subjectCategories`
- **不出现在** 实例 `subjects` UNION
- 类型级 `subjects` → 硬错误，UI 提示「该能力含无界授权源，无法枚举全部用户」

## 3. 列表 / 按钮分流（性能）

| 界面 | API |
|------|-----|
| 列表 / 搜索 / 导出 | `scopeVisible` |
| 行内按钮 | 当前页 `abilities` |
| 「待我审批」队列 | `listable` + `scopeAbility` |

## 4. 最小交互稿

1. 记录详情 → 「权限说明」抽屉 → 调用 `explain` → 按 path 渲染条目。  
2. 同抽屉 Tab「有权人员」→ `subjectCategories`（类别）+ `subjects`（用户，分页）。  
3. 配置后台「规则」页用 `rule_id` 深链；org 矩阵用 `org_rel` × `l1_role` 表格。
