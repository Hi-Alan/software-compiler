# S5b：Canonical Action Contract（路线图 Phase 1–2，加 Phase 3/4 的最小执行切片）

- **依赖**：S5（Declared Service）
- **性质**：RFC（G2 RFC，**写完停下等人审**），获批后写代码
- **规模**：L

## 背景

按 §7 决策，sc-mini 的 `actions:` 不迁移成新的 BIR 块，而是落在父项目已经设计、但尚未实现的 Canonical Action Contract 上：

- Pattern 是书写的主视图；
- Action Contract 是派生出来的只读视图。

合并后的判定公式及服务端求值顺序固定为：

```text
allowed = authorization ∧ parameters_valid ∧ case_allowed(lifecycle from + when)
        ∧ preconditions ∧ action_guards ∧ binding_complete
UI 可见 = PS 场景 ∧ allowed 中可投影到前端的部分
```

## 必读

- `../00-decisions.md` §7，以及 §8 中"规则因场景而异"的部分（constraint 的 `on:`）
- `WT/docs/superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md`：§3（统一语义、合并不变量、最小字段），§4 的 Phase 0–4
- `WT/spec/05-actions-and-capabilities.md`、`WT/theory/BM-SPEC.md` §3、`WT/docs/rfcs/RFC-0004-workflow-bir-boundary.md`
- `WT/internal/capir/types.go`：`EndpointCap.Actions`、`ActionGuard`（零消费）、`Lifecycle`、`FieldRules`
- `WT/patterns/registry/crud.yaml`、`lifecycle.yaml`、`search.yaml`
- `SC/internal/bir/types.go`：`Action`（约第 218–232 行），以及 `Constraint` 的 `On`
- `SC/docs/action-availability.md`、`SC/docs/action-plan.md`
- `SC/internal/pass/availability.go`、`command_test.go`、`SC/internal/presentation/view_action.go`
- `SC/templates/gin/overlays/command_handler.go.tmpl`
- `SC/examples/mini-crm/run.sh` 的 step 5：六个 action kind 的全链路断言

## 阶段 A：G2 RFC（路线图 Phase 1 的范围，并加入以下 sc-mini 输入）

在路线图 Phase 1 的清单之外，RFC 还必须裁决：

1. crud Pattern 的 `actions` 子集参数：默认 5 个全开；catalog 实体只开 list。决定对应诊断码的编号（从 sc-mini 结构类的 ACT 码迁到 PAT）。
2. Action Contract 的字段：取路线图 §3.3 的最小集，加上 `kind`（`list|get|create|update|delete|command|export|transition`）和 `bindings`（参数来源：path、body、当前主体、选中行）。
3. preconditions 的两种形态：
   - 闭集谓词：可投影，前端 disabled，服务端返回 422；
   - CEL：只在服务端执行，并发出投影降级诊断。
4. constraint 的 `on: [action]` 从 precondition 扩展到 validation（§8 中按业务操作限定规则的那一类）。"x 不可改"表达为：x 不在该 Action 的入参契约里，入参契约就是 L1 的写投影。
5. 命名切片（scope）的落点。两个候选，选一个或都否决：
   - search 的 `saved_views` 改为编译期声明；
   - lifecycle 的每个 state 自动派生同名切片。
6. PS `view.actions` 和 `bind` 如何引用 Action Contract：只能引用已经存在的 Contract ID，不能新增语义。
7. 码：`ACT-*` 只留给 Action Contract 的合并冲突；sc-mini 中与父项目 spec §5 撞号的 ACT-001/002 按 S2a 映射表处理。
8. 本次实现的范围：
   - Phase 3 只做"统一 Action 端点 + 参数校验 + 授权 + 前置条件 + 边守卫 + 事务"；
   - Outbox、异步、重试、审计明确推迟，并写入路线图执行记录。

RFC 写完后**停下等人审**。

## 阶段 B：代码

1. Normalize（Phase 2 全部清单）：
   - lifecycle transition 生成隐式 Action 和 `transition.cases`；
   - 显式 Action 单调合并；
   - CRUD 归一化；
   - `EndpointCap.Actions` 降为派生字段；
   - `ActionGuard` 合取进对应 Contract；
   - 实现 Phase 2 列出的全部冲突诊断；
   - 保留 SourceRef。
2. CapIR 输出 `ActionContract`。`scc` 增加一个只读视图，例如 `scc actions <example>`，输出由 Pattern 确定性再现的 Contract。
3. DP：每个 Action 的入参契约等于 L1 的写投影；L4 由 Contract 生成 method 和 path（统一命名约定，不支持覆盖）。
4. v2 laravel：生成统一的 Action 端点，按固定顺序求值，每个环节有稳定的错误码；command 类 Action 通过 `effects` 调用 S5 的 service，与本地事务同进同退。
5. v2 vue：
   - 动作入口消费 Contract；
   - 可投影的 preconditions 用来 disable 按钮；
   - lifecycle 按当前状态筛选候选动作。
6. T2 场景：迁移 sc-mini 的 step 5，再加上以下负例：权限拒绝、前置条件失败、非法迁移、边守卫失败、CRUD update 直接改状态字段被拒绝。

## 不做

- Outbox、异步 effect、重试、审计（Phase 3 后半）。
- OpenAPI、Agent Tool 输出（Phase 4 后半）。
- Phase 6 及以后。

## 验收

- 阶段 A：RFC 覆盖路线图 Phase 1 清单和上面 8 个问题；路线图中的两个案例写成样例。
- 阶段 B：
  - 确定性：同一语义、不同声明顺序，Contract 输出逐字节一致（T0）。
  - Phase 2 的每个冲突诊断都有 `negative_patch` 负例。
  - 求值顺序：构造一个同时违反授权和前置条件的请求，返回的错误码必须是授权那一环的。
  - `rg -n "ActionGuard" WT/internal` 显示 ActionGuard 有消费方。
  - T2 中六个 kind 的全链路通过，负例也全部通过。
  - conformance 全绿。

## 交付物

- RFC、代码、`reports/S5b-A.md`、`reports/S5b-B.md`
