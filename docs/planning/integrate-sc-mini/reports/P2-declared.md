# P2-declared：乐观锁 / 系统字段的 pending 登记与 soft_delete 解耦

- **日期**：2026-10-17
- **仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **范围**：只改 `internal/lower/lower.go` 与 `internal/lower/zero_consumption_test.go`。
- **状态**：完成（未 commit；工作区仍带着 P1 的未提交改动）

## 1. 问题

`lowering.collectPending`（`internal/lower/lower.go`，符号名 `collectPending`）把两条
crud-behaviors 的 pending 登记放在一个额外的门槛后面：

```go
if ec.DeleteSemantics == "soft_delete" && (ec.OptimisticLock || len(ec.SystemFields) != 0) { ... }
```

后果：实体声明 `optimistic_lock` 但 `delete_semantics: hard_delete` 时，编译产物里
**一条 pending 都没有**。也就是说，越是没人实现乐观锁的宿主，越不会在 `pending` 里
留下机器可读的缺口记录——与同一函数里 `pagination:host_caps`
（`if ec.Paginated || len(ec.PerContextPageSizeOverrides) != 0`）的登记方式相反：
那里只问「声明了没有」，不问别的能力怎么配。

审计报告「不合理项 §3」（`reports/production-design-audit-2026-10-17.md`）记录的正是这一条。

## 2. 改动

`internal/lower/lower.go` / `collectPending`：删除 `DeleteSemantics == "soft_delete"`
这个前置条件，两条登记各自只看自己的声明。

```go
if ec.OptimisticLock {
    l.pend["crud-behaviors:optimistic_lock"] = true
}
if len(ec.SystemFields) != 0 {
    l.pend["crud-behaviors:system_fields"] = true
}
```

键名不变（`crud-behaviors:optimistic_lock`、`crud-behaviors:system_fields`），
所以既有以键名断言的地方不受影响；`pendingList` 的排序也不变。

`soft_delete + optimistic_lock` 的组合仍然登记（回归用例覆盖），只是不再独占。

改动的边界：只登记缺口，不新增消费者。`lowerEntity` 早已把
`OptimisticLock`/`OptimisticLockField` 带进后端 IR（`internal/lower/fields.go`），
本次没有动它；`SystemFields` 仍然只是 CapIR 上的声明。

## 3. 测试

新增 `internal/lower/zero_consumption_test.go`：
`TestCollectPendingCrudBehaviorsIndependentOfDeleteSemantics`，四例：

| 用例 | 声明 | 期望 |
| --- | --- | --- |
| `optimistic lock with hard delete` | `hard_delete` + `optimistic_lock` | 登记 `crud-behaviors:optimistic_lock` |
| `system fields with hard delete` | `hard_delete` + `system_fields` | 登记 `crud-behaviors:system_fields` |
| `both with soft delete keep the pre-existing entries` | `soft_delete` + 两者 | 两条都登记（旧行为不回归） |
| `neither declared` | `soft_delete`，无两者 | 两条都不登记 |

**红-绿证据**：把 `collectPending` 临时还原成旧门槛后跑该测试（跑完立即还原，工作区
最终即为修复版）：

```
--- FAIL: TestCollectPendingCrudBehaviorsIndependentOfDeleteSemantics/optimistic_lock_with_hard_delete
    zero_consumption_test.go:208: crud-behaviors:optimistic_lock pending = false, want true (pend=map[dp:l1:true dp:l4:true])
--- FAIL: TestCollectPendingCrudBehaviorsIndependentOfDeleteSemantics/system_fields_with_hard_delete
    zero_consumption_test.go:211: crud-behaviors:system_fields pending = false, want true (pend=map[dp:l1:true dp:l4:true])
```

修复版全部通过：

```
ok  github.com/Alan/SoftwareCompiler/internal/lower
```

（含同包既有的 `TestLowerCarriesOptimisticLockField`、
`TestLowerOptimisticLockAbsentWhenUndeclared`、`TestCollectPendingPaginationHostCaps`、
`TestCollectPendingNoPaginationPendingWhenUndeclared`，均 PASS。）

## 4. 回归

用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh` 定向跑：

```
[test] running 1 package(s) with -count=1 ...
  PASS  ./internal/lower
[test] running 2 package(s) with -count=1 ...
  PASS  ./internal/conformance
  PASS  ./internal/compile
```

金标未动：全仓 `conformance/`、`examples/` 下没有任何输入声明
`optimistic_lock`/`system_fields`（`grep -rl optimistic_lock conformance examples`
为空），`examples/led-erp` 的 crud-behaviors 只写了
`delete_semantics: soft_delete`，因此新增登记的宿主形状在当前树里不存在，
`internal/conformance` 的 v2 金标与闭集断言不变。

未跑：`./...` 全量、`targets.x6`、docker 相关；`internal/render/v2` 与
`internal/pattern` 由其他 agent 同时在改，不在本次回归范围内。

## 5. 发现（不在本次修，留给后续批次）

以下都是同一类「声明了却不执行，编译仍成功」，本次刻意只做 pending 登记可见化，
不做实现：

1. **乐观锁没有模板消费者**。`tir.Entity.OptimisticLock` /
   `OptimisticLockField` 已经落到后端 IR，但 `templates/` 里没有任何 target
   生成 compare-and-swap 的 UPDATE/DELETE（Laravel 的 `where('version', ...)`
   或等价物）。要真正交付，需要模板侧消费该载体；这一层不能靠 pending 代替。
2. **系统字段没有归属写入**。`SystemFields` 只到 CapIR。lowering 无条件产出
   `created_at`/`updated_at` 两列（`fields.go`），`created_by`/`updated_by`
   既不建列也不填值；`system_fields` 声明中的归属语义没有任何执行点。
3. **`unique` 仍是字符串**。`"is unique"` 走 legacy validation 表达式
   （`hasLegacyValidationExpressions`），不进数据库唯一约束；每实体最多一个且
   不能加在 reference 上。收成库级约束是 schema 生成侧的独立改动。
4. **Gin 的 `SCC_UNSUPPORTED`**。action 门禁、CEL 校验、分区、行级授权在 Gin
   目标上输出注释，T1 把该注释锁成绿。注释不是拒绝，也不是实现。
5. **审批 / 通知 / 审计没有运行时**。审批的 `freeze_rules` 由
   `DeclaredButUnexecuted` 报 KERN-017 警告；通知、审计、编号、派工、webhook
   至多投影到 CapIR。它们需要的是运行时载体（事件、订阅、写入点），不是 pending
   字符串能补的。

第 1、2 条与本次改动直接相邻：本次让缺口「可见」，但可见不等于已修；任何完成度
声明都不能把 `pending` 里的这两条读成已交付。
