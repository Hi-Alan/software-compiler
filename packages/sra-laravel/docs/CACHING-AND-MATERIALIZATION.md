# 缓存与物化策略（Phase 5）

SRA 的难在 **list 集合化 + 推导可编译**，不在任意深图遍历。默认路径应优先 SQL 谓词编译；物化是可选加速。

## 1. 默认路径（v1）

| API | 策略 |
|-----|------|
| `check` / `abilities` / `explain` | 实例路径；可缓存用户 L1 角色集合（短 TTL / 请求内） |
| `scopeVisible` | `OR` 各 `GrantSource::compileScope`；禁止逐行 check |
| `scopeAbility` | 仅 `listable`；不可编译则注册期失败 |
| `subjectCategories` | 配置/规则静态描述，可进程内缓存 |
| `subjects`（实例） | 有界源 `compileSubjects` UNION |

## 2. 可选物化

### 2.1 队列 ability 物化

高频「待我审批」类 listable ability 可维护：

```
(subject_id, entity_type, entity_id, ability)
```

- **写入**：状态/授权变更时增量维护；与业务库同事务。
- **慎用**：与状态强耦合的 ability（审批中冻结）优先谓词编译，避免全量物化过期。
- **读路径**：`scopeAbility` 可 `WHERE EXISTS` 物化表，再 AND 可编译状态谓词。

### 2.2 L2-D Derived 物化

推导规则（R4）与 org 边矩阵（R5）在 **check / explain / R6 实例路径**上已实现；`DerivedStakeholderGrantSource::compileScope` 与 `OrgEdgeMatrixGrantSource::compileScope` 当前均 **`return null`**（list SQL 全量编译 deferred）。因此 `scopeVisible` **不会**默认得到这两路的 SQL 谓词。

若规则复杂、需要 list 集合化：

- 物化「虚拟干系人」行到旁路表（非替换 `sra_stakeholders` 显式边），或实现完整 `compileScope`
- **失效**：L1 成员变更、部门边变更、规则版本 bump → 按 `rule_id` / `dept_id` 失效
- `explain` 仍返回 `l2d` / `l2d_org_edge` + `rule_id`，即使命中物化行

### 2.3 R6 subjects 加速

实例级 `subjects` 可对热点实体维护：

```
(entity_type, entity_id, ability, user_id, path)
```

非 v1 主路径；无界 L1 **不得**写入此表冒充全集。

## 3. 缓存边界

| 缓存什么 | 不要缓存什么 |
|----------|--------------|
| 用户 L1 角色集合（请求级） | 跨请求的「某记录全部有效权限」而不带版本 |
| 规则字典 / org 矩阵配置 | 未失效的 Derived 物化跨 L1 变更 |
| subjectCategories（配置级） | 类型级 subjects（无界源） |

**版本键建议：** `authz_config_version` + `l1_membership_version(user)`；任一 bump 则丢弃相关缓存。

## 4. 反模式

- 列表时对每行跑推导闭包
- 用图数据库作在线授权主存（本库明确不采用）
- 物化后去掉 `explain` 路径信息
- 未声明 listable / subject_listable 时静默扫全表
