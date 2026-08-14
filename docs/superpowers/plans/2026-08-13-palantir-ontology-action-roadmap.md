# Ontology 借鉴与 Action Contract 分期实施计划

| Field | Value |
|-------|-------|
| **Status** | `planned` — 尚未开始实施 |
| **Created** | 2026-08-13 |
| **Target BIR** | `0.3` |
| **Experimental profile** | `level3.actions` |
| **Primary spec** | [Actions and Capabilities](../../../spec/05-actions-and-capabilities.md) |
| **Open decision** | [G2 声明式副作用动作](../../../spec/appendix-b-open-decisions.md) |

> 本文是可分步骤执行的实施计划，不是 BM Spec 规范正文。任何能力只有在 RFC、Spec、Schema、实现、Conformance 与真实生成目标验收同时完成后，才可从 `planned` 改为 `done`，也不得在此前宣称正式支持 Level 3。

---

## 1. 目标与边界

本计划吸收 Palantir Ontology 中值得本项目借鉴的结构性设计：稳定资源身份、一等动作、一等关系、领域值类型、Schema 演化和类型安全消费接口。它不复制 Foundry 的专有运行时、Space/RID、数据源映射、Render Hint 或统一对象存储。

首要目标是关闭 G2：在不取消 Lifecycle Transition 的前提下，将 CRUD、生命周期动作、权限动作、ActionGuard、Capability 与 API/Agent 调用收敛到统一的 Action Contract。

边界纪律：

1. Lifecycle Transition 继续是状态机的首选作者语法。
2. Action Contract 是 Normalize 后的规范动作形状，不要求作者重复书写 Transition 已表达的状态条件。
3. Presentation Spec 继续负责信息组织与呈现；控件、布局、图标和颜色不进入 BIR。
4. Laravel 类、HTTP 实现地址、队列产品、数据库表名等 Target 词汇不得进入 BIR。
5. Level 1/2 的语义范围保持不变，但仓库模型与 Conformance 序列化统一升级为 BIR `0.3`。
6. 后续 Value Type、Relation、Interface 等能力必须分别通过“两个独立真实案例 + RFC”门禁，不因本计划存在而自动进入 Kernel。

---

## 2. 已锁定决策

| 主题 | 决策 |
|------|------|
| BIR 版本 | 使用 `0.3`；`1.0` 代表规范与兼容策略已经稳定 |
| 旧版本兼容 | `compile` / `validate` / `normalize` 只接受 `0.3`，不保留 `0.1/0.2` 主链兼容分支 |
| 旧模型升级 | 独立迁移入口读取 `0.1/0.2` 并确定性输出 `0.3`；旧解析器不进入主编译 Pass |
| `0.x` 演化 | 破坏性变更递增 MINOR，并提供迁移说明或迁移工具；`1.0` 后破坏性变更递增 MAJOR |
| Action 模型 | Declared Action 是命令；成功后可产生 Domain Event；ActionRule 订阅事件并调用 Capability |
| Lifecycle | 保留 Transition；Normalize 为带 transition cases 的隐式 Action |
| 显式 Action | 仅补充参数、业务前置条件、授权、事务、副作用、返回值和错误契约 |
| 合并 | 按稳定 Action ID 单调合并；禁止覆盖 Lifecycle 拓扑、最后写入者胜出和重复状态条件 |
| 事务 | sync 失败回滚本地主体事务；async 使用 Transactional Outbox，至少一次投递 |
| 幂等 | 异步 Service 必须声明幂等；投递键由 action execution、rule 与 step 身份组成 |
| 首批消费面 | Laravel 后端、OpenAPI、TypeScript 客户端、Agent Tool JSON Schema |
| 稳定身份 | 使用可读的全限定 ID，例如 `sales.order.approve`；禁止随机 UUID/RID |
| Relation 演化 | 新增双端规范形状；旧 reference/collection 写法只由迁移器归一化，不进入 `0.3` 主链 |
| 后续门禁 | 每项至少两个独立真实案例，通过 RFC 后才进入 Schema、实现和 Conformance |

---

## 3. 统一 Action 语义

### 3.1 作者模型与规范模型

```text
Lifecycle Transition ──→ 隐式 Declared Action ──┐
                                                ├─→ Normalize / Merge
Explicit Declared Action ───────────────────────┘
                                                         ↓
                                              Canonical Action Contract
                                                         ↓
                                              Capability IR → Target IR
```

仅有状态迁移时，作者只写 Lifecycle：

```yaml
transitions:
  - { from: draft, to: pending, action: submit }
  - { from: pending, to: approved, action: approve }
  - { from: pending, to: rejected, action: reject }
```

Normalize 为：

```yaml
actions:
  - id: sales.order.approve
    name: approve
    subject: SalesOrder
    transition:
      field: status
      cases:
        - { from: pending, to: approved }
```

需要额外契约时，作者才补显式 Action：

```yaml
actions:
  - id: sales.order.approve
    name: approve
    subject: SalesOrder
    parameters:
      - { name: comment, type: string, required: false }
    preconditions:
      - expression: "total_amount <= approval_limit"
        error: APPROVAL_LIMIT_EXCEEDED
    authorization: { action: approve }
    effects:
      - capability: send_approval_notification
        mode: async
```

### 3.2 合并不变量

有效执行条件固定为：

```text
allowed = transition_exists_for_current_state
       AND lifecycle_allows
       AND explicit_preconditions_pass
       AND action_guards_pass
       AND authorization_allows
       AND parameters_are_valid
```

编译器必须保证：

- 同一 Lifecycle 内 `(from, action)` 唯一；同一对键不得指向两个目标状态。
- 同一 Action 可以有多个 transition case，由当前状态确定唯一 case。
- Transition 是状态合法性的唯一事实源；显式 Action 不得重复声明 `status == ...`。
- 显式 Action 不得直接赋值 Lifecycle 状态字段，也不得删除或替换 Transition。
- subject、参数类型、返回类型或 transition target 不兼容时报告结构化冲突。
- 普通 Action 可以没有 Lifecycle transition，例如 `send_reminder`、`export_pdf`、`sync_to_erp`。
- CRUD、Lifecycle、RBAC、前端按钮和 Agent Tool 使用同一动作词汇，不再分别定义。

### 3.3 Action Contract 最小字段

| 字段 | 语义 |
|------|------|
| `id`, `name`, `status` | 稳定身份、程序符号与演化状态 |
| `subject` | 动作宿主 Entity |
| `parameters`, `returns` | 类型化调用契约 |
| `preconditions` | Lifecycle 之外的业务前置条件及稳定错误码 |
| `authorization` | 动作级授权引用，不复制授权矩阵 |
| `transition.cases` | 由 Lifecycle 派生的状态迁移集合 |
| `transaction` | 本地原子性、同步/异步边界 |
| `effects` | Capability 调用或 Domain Event |
| `idempotency` | 调用与异步投递的去重契约 |
| `errors` | 稳定错误码、可重试性与调用方可见性 |
| `source` | BIR、Pattern 或交互规则的 provenance |

---

## 4. 分阶段执行清单

### Phase 0 — 冻结基线与实验 Profile

**目标：** 建立可比较基线，并为后续实验能力划出独立边界。

- [ ] 记录 Go test/race/vet、Level 1/2 Conformance、Presentation 扩展和生成 Laravel/Vue/MySQL 的当前结果。
- [ ] 核对 Git 状态，后续修改不得带入 `.codebuddy/`、`.github/`、`AGENT.md` 等无关未跟踪内容。
- [ ] 在版本规范中写明 `0.x` 允许 MINOR 破坏性演化但必须提供迁移路径。
- [ ] 定义 BIR `0.3` 与 `level3.actions` 实验 Profile；Level 1/2 Coverage Matrix 不纳入实验能力。
- [ ] 定义资源状态 `experimental | active | deprecated` 和破坏性变更分类。
- [ ] 增加实验 Profile 的 CLI 选择、报告字段和空套件验证，但不改变编译产物。

**完成门禁：** 既有基线全部通过；CLI 能独立选择实验 Profile；没有新增 Level 2 MUST。

### Phase 1 — G2 RFC 与 BIR 0.3 Schema

**目标：** 关闭 Action/Capability 的核心未决语义，先规范后实现。

- [ ] 编写 G2 RFC，覆盖 Declared Action、Domain Event、ActionRule、Capability 与 Lifecycle 的边界。
- [ ] 固定 Action Contract 字段、合并规则、错误码、事务语义和投影规则。
- [ ] 更新 Actions and Capabilities、Processing、Conformance、Versioning 与追溯表。
- [ ] 将 `level3.actions` Profile 明确为实验规范，不宣称完整正式 Level 3。
- [ ] 定义 BIR `0.3`、Capability IR Action Contract 及 Domain Event/ActionRule 的伴随 Schema。
- [ ] 选定两个独立案例：订单审批后通知，以及不同业务域中包含失败与重试的动作。

**完成门禁：** RFC accepted；规范中不再将本阶段已裁决内容标为 `Unspecified`；两个案例覆盖命令、迁移、副作用和失败路径。

### Phase 2 — Normalize、合并与静态诊断

**目标：** 将多种作者入口归一化为唯一 Action 事实源。

- [ ] 为 Lifecycle Transition 生成确定性的隐式 Action ID 与 transition cases。
- [ ] 解析显式 Action，并按稳定 ID 与隐式 Action 单调合并。
- [ ] 将 CRUD 动作归一化为同一 Contract；`Endpoint.actions` 降为派生兼容字段。
- [ ] 将现有 ActionGuard 合取到对应 Action，不从动作词汇中删除被限制的动作。
- [ ] 校验 Capability 存在性、类型签名、`usable_in`、pure/service 隔离和幂等要求。
- [ ] 增加重复 ID、未知 Action、冲突 transition、状态条件重复、非法状态写入和参数冲突诊断。
- [ ] 为每个 Action Contract 保留可追溯 SourceRef。

**完成门禁：** Normalize 结果确定；同一语义不同声明顺序输出一致；全部冲突在 Lower 前被拒绝且失败不发布旧/半成品输出。

### Phase 3 — Laravel/MySQL 执行语义

**目标：** 证明 Action Contract 不只停在 IR，而能生成受治理的真实运行行为。

- [ ] 生成统一 Action Endpoint、参数校验、授权、前置条件和 Lifecycle transition。
- [ ] sync Capability 失败时回滚本地数据库事务；文档明确不承诺跨外部系统分布式原子性。
- [ ] async effect 与主体变更同事务写入 Outbox，提交后至少一次投递。
- [ ] 拒绝未声明幂等的异步 Service；实现稳定幂等键。
- [ ] 生成 action execution、effect attempt、成功/失败与重试审计记录。
- [ ] 默认使用封顶指数退避，最多十次；耗尽后进入可查询终态，不静默丢失。
- [ ] 保持普通 CRUD update 无法直接修改 Lifecycle 状态字段。

**完成门禁：** MySQL 验证成功迁移、非法迁移、权限拒绝、同步回滚、Outbox 原子写入、重复投递去重、重试耗尽和审计可追溯。

### Phase 4 — 多消费面契约生成

**目标：** 证明一个 Action Contract 可以消除 API、前端与 Agent 的重复定义。

- [ ] 从 Canonical Action Contract 生成 OpenAPI operation、参数、结果和稳定错误码。
- [ ] 生成 TypeScript 类型安全客户端，不允许手写第二套 Action 参数类型。
- [ ] 生成 Agent Tool JSON Schema，仅包含已声明、当前 Target 已绑定且对主体可用的 Action。
- [ ] 前端动作入口消费统一 Contract；Lifecycle 按当前状态筛选候选动作。
- [ ] Presentation 只决定动作入口的组织与显示，不改变 Action 业务语义。
- [ ] 增加四个消费面的契约一致性测试与确定性 golden。

**完成门禁：** Laravel、OpenAPI、TypeScript 与 Agent Tool 对参数、错误、可用动作和返回值的理解一致。

### Phase 5 — 旧模型一次性迁移与主链切换

**目标：** 将全部仓库资产升级到 `0.3`，然后删除主编译链兼容逻辑。

- [ ] 提供 `scc migrate <input> --from 0.1|0.2 --to 0.3 -o <output>`。
- [ ] 迁移器使用独立 legacy decoder；不得复用为主编译入口的兼容解析器。
- [ ] 迁移 App、Entity、Field、Relation、Pattern、Lifecycle、Presentation 引用和稳定 ID。
- [ ] 无法确定性推断的内容报告结构化错误并停止发布，禁止静默猜测。
- [ ] 一次性迁移所有示例、Conformance 输入、golden、Schema 版本和文档片段。
- [ ] `compile`、`validate`、`normalize` 对 `0.1/0.2` 统一报告 unsupported version。
- [ ] 删除主链旧版本条件和旧默认逻辑；只保留迁移器固定夹具与迁移测试。

**完成门禁：** 仓库不存在主编译用旧 BIR；迁移重复运行输出逐字节一致；迁移前后可表达业务语义的生成行为等价。

### Phase 6 — 稳定资源身份与演化诊断

**目标：** 让重命名、弃用和破坏性变化成为可审计的业务 diff。

- [ ] 为 App、Entity、Field、Relation、Action、Capability、Value Type 定义全限定稳定 ID。
- [ ] 分离稳定 ID、程序 `name` 与人类 `label`；重命名不得表现为删除加新增。
- [ ] 实现新增、重命名、弃用、删除、类型变化、参数变化和关系基数变化的 diff 分类。
- [ ] active 资源删除、Action 参数收紧、类型或目标变化必须报告破坏性诊断。
- [ ] 稳定 ID 不可变；别名只服务迁移，不能形成两个同时有效的事实源。

**完成门禁：** 相同 ID 重命名保持引用连续；破坏性变化在生成和部署前被拦截。

### Phase 7 — Value Type Registry

**前置门禁：** 至少两个独立真实案例，例如 EmailAddress 与 CurrencyCode/Money 标识；RFC accepted。

- [ ] Value Type 采用 `base type + semantic constraints`，不扩张 Kernel 基础类型枚举。
- [ ] 固定 ID、版本、约束、格式、示例和兼容类别。
- [ ] 投影到数据库、后端、OpenAPI、前端输入语义和 Agent 参数 Schema。
- [ ] 无法全层投影时发出显式降级诊断，不允许各层静默不一致。

**完成门禁：** 两个案例跨消费面一致；重复校验规则被消除；破坏性升级必须显式迁移。

### Phase 8 — 一等 Relation 与统一关系图

**前置门禁：** 两个包含双向 role、不同 cardinality 或多对多的真实案例；RFC accepted。

- [ ] BIR `0.3` 使用显式双端 Relation：稳定 ID、两端 Entity、role、cardinality、ownership、on-delete。
- [ ] 迁移器将旧 reference Field + collection Relation 归一化为新形状。
- [ ] 编译器检查双端一致性、角色重名、非法基数、悬空目标与 ownership/on-delete 冲突。
- [ ] 数据库外键、关联表、API 导航和前端关系选择器从统一关系图派生。

**完成门禁：** 一对一、一对多、多对多、普通引用与主从关系均有正负 Conformance 和 MySQL 验收。

### Phase 9 — Contract Slice、Catalog 与 SDK

- [ ] 从完整 BIR/Capability IR 派生按应用与权限裁剪的 Contract Slice。
- [ ] Catalog 首版输出确定性 JSON，并提供编译期 `list/get/resolve/search` 语义。
- [ ] 运行时发现只暴露当前主体获授权且 Target 已实现的 Action。
- [ ] 为 OpenAPI、TypeScript 和 Agent Manifest 增加兼容性检查。
- [ ] Python SDK 不进入本阶段门禁。

**完成门禁：** 消费者只获得所需且获授权的模型子集，所有制品可追溯到 BIR/Action Contract。

### Phase 10 — Interface 与共享语义词汇

**前置门禁：** 至少两个真实多态场景证明 Pattern、Value Type 与 Capability 无法充分表达；RFC accepted。

- [ ] Interface 只约束 Property、Relation 和 Action capability，不包含执行代码、Target 绑定或布局。
- [ ] 缺失必需属性、关系或 Action 时编译失败。
- [ ] Shared Property 先评估能否由 Value Type、稳定 ID 和 Presentation 词汇覆盖，不默认进入 Kernel。
- [ ] Object Type Group 仅作 Catalog/编辑器分类元数据，不进入业务语义 Core。

**完成门禁：** 新增实现类型无需修改面向 Interface 的 SDK/Agent Workflow；行为约束不仅验证参数形状。

---

## 5. 通用验收门禁

每个 Phase 完成前必须执行与风险相称的下列检查：

- [ ] `go test -count=1 ./...`
- [ ] `go test -race ./...`
- [ ] `go vet ./...`
- [ ] `git diff --check`
- [ ] Level 1/2 Core Conformance
- [ ] 对应实验 Profile 的正例、负例、golden、determinism 与 no-publish
- [ ] Schema 与 Go Validator 一致性测试
- [ ] Laravel/PHP/MySQL 真实生成目标验收
- [ ] Vue audit/typecheck/build（影响前端或契约时）
- [ ] OpenAPI、TypeScript、Agent Schema 一致性（Phase 4 起）
- [ ] RFC、Spec、Schema、实现、示例、Coverage 与 Traceability 同步
- [ ] 确认未把无关工作区修改带入提交

不得用 Go 单测单独替代生成目标验收，也不得把实验扩展行混入 Level 2 Core Coverage Matrix。

---

## 6. 分步执行方式

后续每次执行只选择一个未完成 Phase，按以下顺序推进：

1. 重新核对当前 Git、规范、实现和测试状态，不假设本文状态仍然最新。
2. 将该 Phase 的第一个任务标为进行中，并记录本次目标。
3. 先完成 RFC/Spec 裁决，再修改 Schema 和实现；不得以实现反向替代未决语义。
4. 逐项勾选任务，并在 Phase 门禁全部通过后才更新 Phase 状态。
5. 在下方执行记录中写明日期、提交、已验证门禁、残留问题和下一步。
6. 若实际证据推翻本文假设，先修订计划或 RFC，不为保持计划而扭曲模型。

### 执行记录

| Date | Phase | Result | Commit / Evidence | Remaining / Next |
|------|-------|--------|-------------------|------------------|
| 2026-08-13 | Planning | 计划建立；确认 BIR 0.3、Lifecycle 与 Action 兼容策略 | 本文 | 从 Phase 0 开始 |

---

## 7. 明确不做

- 不建设 Palantir Foundry 的替代运行时或数字孪生平台。
- 不引入随机 RID、Space/Organization Marking 或专有数据源绑定。
- 不把 Presentation Render Hint、控件和页面布局放回 BIR。
- 不用任意 Function、循环或 I/O 扩张 Expression Core。
- 不以自由 Workflow 图替代 Lifecycle/Approval 的受控业务包络。
- 不在缺少双案例和 RFC 时提前实现 Interface、Shared Property 或通用多态查询。
- 不保留 `0.1/0.2` 主编译兼容分支；兼容职责只属于一次性迁移路径。
