# Business Model Editor 创作指南

本文描述 **Business Model 维护 UI**（BM Editor）的产品与交互设计：如何帮助用户快速完成业务模型设计，并确保模型在编译意义下**正确**、在建模意义下**完整**。

权威边界见：

- [BM-SPEC](../theory/BM-SPEC.md) — 四层语言、Capability Catalog、config_posture
- [POEA](../theory/POEA.md) — Pattern 六元组与组合代数
- [AAC](../theory/AAC.md) — AI 提案与验证三明治
- [spec/03-patterns.md](../spec/03-patterns.md) — Pattern 语法与诊断
- [spec/06-processing-and-diagnostics.md](../spec/06-processing-and-diagnostics.md) — Normalize / Expand / Validate
- [RFC-0004](rfcs/RFC-0004-workflow-bir-boundary.md) — workflow 图不进 BIR
- [Pattern Schema 前未决决策](patterns/schema-prep-open-questions.md) — meta-schema 编写前的跨切未决与建议（含 category / render_touches / 入库门槛）
- [Pattern 七列字段写作指南](patterns/pattern-field-authoring.md) — Intent/边界、Params、Requires、Expansion、Invariants、Composition、render_touches 含义与写法
- [呈现层完成指南](presentation-authoring-guide.md) — 受约束设计器哲学（PS 侧；本指南为 BIR 侧同构物）

> **当前状态（Web UI 2.0 在途）：** `cmd/bm-editor` 提供项目工作区、`GET /api/bootstrap|projects|model|diagnostics|completeness|compile-state` 与 `POST /api/projects|apply|compile`。BIR 与 `presentation.yaml` 经同一校验门做双文档原子事务；元模型由运行时结构反射与 registry 资产导出；前端为 `templates/vue-bm-editor/skeleton/app` 的 Vue3 工作台，由 `scc compile-editor-ui` 在临时 staging 确定性构建。Web UI 自身的应用声明、路由与生成清单来自 `examples/bm-editor-ui/{business.ir.yaml,presentation.yaml}` 经 `scc compile --backend gin --frontend vue-bm-editor`。权威裁决见 [webui-editor-architecture-decision](planning/integrate-sc-mini/reports/webui-editor-architecture-decision-2026-11-11.md)。模块树、`config_posture` 与 interaction shell 仍不作 BIR 字段；它们的有效能力由元模型诚实登记。

### P0 与本文差异（记录，不删除）

| 主题 | 本文设想 | P0 运行时 |
|------|----------|-----------|
| 左栏模块树 | `module` 字段分组 | BIR **无** `module` 字段；P0 为扁平实体列表 |
| 顶栏 `config_posture` | 编译姿态切换 | **无** BIR 载体；不展示 |
| Interaction shell | list-page / wizard 等可选 | **无机器声明**；元模型 `unavailable` + [RFC-0033](rfcs/RFC-0033-interaction-shell-machine-declaration.md) |
| 写入路径 | `applyIRDelta` 完整语义 | **`POST /api/apply`** + `delta.Patch`；`compile.Check` 闸门 |
| Relations / 实体 CRUD | 专家面完整 | **已**（通用 YAML 文档编辑 + Vue3 工作台） |
| Presentation Spec | PS 侧同构设计器 | **已**（双文档事务、layout/interact 结构编辑与统一校验） |
| Completeness | 启发式不阻断 | **`internal/bmedit/completeness`** + 诊断面板 |

```bash
go run ./cmd/bm-editor --dir examples/crm --registry patterns/registry --allowed-dirs examples
# 控制台打印 token；请求头 X-BM-Editor-Token: <token>
```

产品层远期设计与线框仍见 [prototypes/bm-editor/](prototypes/bm-editor/)。

---

## 1. 目标与用户面

### 1.1 目标

1. **快速完成**：用封闭词表（Pattern Registry、Capability Catalog、字段类型白名单）替代手写魔法字符串与空白画布。
2. **正确**：编辑期跑与编译器相同的 Validate；`error` 阻断「可编译」态。
3. **完整**：用启发式 Completeness 清单提示常见遗漏；默认**不**阻断编译。

### 1.2 双面架构

| 面 | 主用户 | 节奏 |
|----|--------|------|
| **专家面（v1）** | BM 工程师 / 架构师 | **本版交付** |
| **引导面（v2）** | 业务分析师 / 产品 | 后置；只经同一 `applyIRDelta` 合入 |

两面共享：工作副本 BIR、Validate、Diagnostics、Completeness、YAML 镜像。禁止第二套写入路径。

### 1.3 编辑对象

编辑面对象是 **Business Model / BIR 语义**，不是 Target IR、框架 API 或页面组件树。`list_columns` / `form_fields` 若仍存在，视为过渡 hint；长期字段子集归 Presentation Spec。

---

## 2. 信息架构（专家面）

```text
BM Editor（专家面 v1）
├── 顶栏：模型名 / config_posture / 编译态(可编译|草案) / 模型外扩展占比 / Validate
├── 左栏：模块树
│     Module
│       ├── Entities
│       ├── Relations（跨模块边单独标记）
│       └── Module-level 声明（可选）
│     unsorted（未归组暂存）
├── 中栏：当前对象 · 四层 Tabs
│     Kernel | Patterns | Constraints | 受控扩展
├── 右栏：属性 / Pattern Params（Registry 动态表单）
├── 底栏：Diagnostics（正确性）| Completeness（完整性）
└── 旁路：YAML 镜像 · 拓扑只读图
```

### 2.1 模块组织

实体过多时**必须**按模块组织；默认入口是模块列表，禁止默认摊开全模型实体。

| 规则 | 说明 |
|------|------|
| 模块语义 | 编辑期组织与打包单位；序列化预留 `module`；正式 import/overlay 对齐附录 G6（本版不裁决） |
| 跨模块关系 | 允许；拓扑与选择器标注「跨模块」 |
| 搜索 | 全局搜实体/字段/Pattern；结果带 `模块 › 实体` |
| unsorted | 允许暂存；Completeness 记警告 |
| 模块 ≠ Pattern | 领域模块是组织单元；Pattern 是可执行机制（见语料划界） |

### 2.2 与呈现设计器同构

对标 [presentation-authoring-guide.md](presentation-authoring-guide.md)：选词表 → 绑宿主 → 调参数 → 跑校验 → 提交规格。BM Editor 提交的是 BIR 增量，不是 Frontend IR。

---

## 3. 正确性与完整性模型

### 3.1 定义

| 维度 | 含义 | 来源 | 默认对编译的影响 |
|------|------|------|------------------|
| **正确性（Correctness）** | 模型满足 schema、良构性、Pattern Requires / 组合规则 / Invariants | Normalize → Expand → Validate | `severity: error` → **不得**标为可编译；MUST NOT 声称 valid BIR |
| **完整性（Completeness）** | 相对建模意图与常见组合，是否「像一个可交付的业务模型」 | Editor 启发式规则集（产品层） | 默认 **warning / info**；不阻断编译 |

正确性是编译器合同；完整性是创作体验合同。二者分栏展示，禁止混成一条模糊分数。

### 3.2 编译态

| 态 | 条件 |
|----|------|
| **可编译** | 无 `error` Diagnostics（与 [06 §](../spec/06-processing-and-diagnostics.md) 一致） |
| **草案** | 存在 `error`，或用户显式标记未就绪 |

`warning` 存在时编译 MAY 继续（实现须声明）；Completeness 未完成**不**单独把模型打成草案，除非产品策略另行配置「严格完整门」（默认关闭）。

### 3.3 Diagnostics（正确性）

命名空间与规范一致：`KERN-*`、`PAT-*`、`EXPR-*`、`CAP-*` / `ACT-*`、`PROC-*`。

编辑期行为：

1. 每次 `applyIRDelta`（及 YAML「应用」）后跑等价管线；失败增量不写入工作副本。
2. 列表项可跳转：`模块 › 实体 › 字段/参数`。
3. `PAT-CONFLICT-001`：展示冲突双方与显式交互规则入口；禁止静默覆盖。
4. Requires 不满足：添加 Pattern 时可隐藏或灰显并说明原因；强行添加则即时诊断。

### 3.4 Completeness 规则集（v1）

规则为**启发式**，可配置开关；结果码建议前缀 `COMP-*`（产品层，非 BM Spec 规范性诊断）。

| ID | 检查 | 级别 |
|----|------|------|
| `COMP-MOD-001` | 存在实体落在 `unsorted` | warning |
| `COMP-CRUD-001` | 实体无任何访问类 Pattern（通常至少 `crud`） | warning |
| `COMP-OWN-001` | 含金额/交易语义字段的实体无 `ownership` / 明确归属策略 | info |
| `COMP-APPR-001` | 宿主有 `lifecycle` 且存在金额阈值类字段，未挂 `approval` | info |
| `COMP-LC-001` | `lifecycle` 存在不可达或无出口状态（若可静态判断） | warning |
| `COMP-XMOD-001` | 存在跨模块边但未填写说明/依赖声明 | info |
| `COMP-ESC-001` | 模型外扩展 / Capability 引用占比超过警戒阈值（对齐 BM-SPEC ~20% 信号） | warning |
| `COMP-REL-001` | 模块内实体无任何关系且未被他处引用（孤岛） | info |

行业配方（如 Quote-to-Cash）可叠加配方级清单；配方检查仍属 Completeness，不升格为 Validate。

### 3.5 模型外扩展占比

顶栏展示模型外扩展占比；超过提示阈值时点亮 `COMP-ESC-001`。占比定义与 BM-SPEC / BOSE 的警戒线叙述对齐；精确公式实现时单独立项，UI 只消费同一计算。

---

## 4. 专家面核心编辑流

### 4.1 新建模块 → 实体 → 字段 → 关系

1. 新建模块（`name` / `label`；可选依赖其它模块，本版仅组织提示）。
2. 新建实体落在当前模块；默认建议挂 `crud`。
3. 字段类型 = 当前 Conformance 白名单；`reference` 目标选择器按模块分组。
4. 关系：声明端在本模块；属主强度显式控件，门控 `master-detail` 等。

### 4.2 挂 Pattern

1. Patterns Tab：已挂列表 +「从 Registry 添加」。
2. 添加器按 **POEA 六族** 分组；展示 Intent；过滤不满足 Requires 的项（可切换显示原因）。
3. Params 表单由 `PatternDef.params` 生成；缺必填 → `PAT-002`。
4. 组合冲突 → `PAT-CONFLICT-001` + 「打开交互规则 / 移除其一」。
5. **禁止** BPMN / 自由流程图；流程族仅 `lifecycle` / `approval`（及日后入库的封闭步骤模板）参数表单。

### 4.3 约束与受控扩展

| 层 | 编辑方式 | 诊断 |
|----|----------|------|
| Constraints / Expression | 函数与路径从 Catalog 选择 | `EXPR-*` |
| 受控扩展 / Capability | 仅 Capability Catalog；尊重 `usable_in` | `CAP-*` |

### 4.4 YAML 与拓扑

- YAML 默认只读；编辑后「应用」= 再 Validate，失败不写入。
- 拓扑只读：默认「当前模块 + 一跳跨模块邻居」；可切「全模型」。不作为编排画布。

### 4.5 稳定 API（供 v2 / AAC）

```text
applyIRDelta(patch) → { ok, diagnostics }
getDiagnostics()    → Diagnostic[]
getCompleteness()   → CompletenessFinding[]
getCompileState()   → compilable | draft
```

---

## 5. 引导面钩子（v2，本版不实装）

引导面（意图问答、行业配方、AAC Recommendation / Repair）**只产出 IR 增量提案**，经人审后调用 `applyIRDelta`。

| AAC Pass | Editor 集成点 |
|----------|----------------|
| Elicitation / Elaboration | 导入需求 → 实体/字段草案提案 |
| Recommendation | Pattern + 参数建议；Capability 绑定 |
| Repair | 针对 Diagnostics 的修复提案 |
| Verification | 语义审查类建议（仍须过 Validate） |

铁律同 [AAC](../theory/AAC.md)：高风险（权限 / 审批）默认人审；验证器不区分提案来源。

---

## 6. config_posture

| 姿态 | Editor 行为 |
|------|-------------|
| **product** | 可编辑角色码词汇与策略形状；**不**编辑租户任命/矩阵终态（属运行时 overlay） |
| **embedded** | 封闭角色与编译期矩阵可写入 BIR；改规则 = 改模型再编译 |

项级 `admin: overlay|off` 若存在，属性面板按项展示，不发明第二套姿态 UI。

---

## 7. 非目标（YAGNI）

- 不做页面/Interaction 设计器（归 PS；见呈现指南）。
- 不做自由 workflow 图进 BIR（RFC-0004）。
- 本版不裁决 G6 模块 overlay 的正式 BIR schema。
- 本版不实装引导面完整向导与真实 `scc` 接线。
- 不把 Completeness 伪装成 Validate。

---

## 8. 线框与原型

| 屏 | 说明 |
|----|------|
| 专家面主壳 | 模块树 + 四层 Tabs + Params + Diagnostics/Completeness |
| Attach Pattern | 六族筛选 + Requires 门控 + 挂载预览 |
| Topology | 只读拓扑；跨模块边强调 |

可点原型：[prototypes/bm-editor/index.html](prototypes/bm-editor/index.html)。

---

## 9. 实现分期（informative）

1. **P0** — 专家面壳 + Registry 驱动 Params + Validate 诊断面板 + 模块树。
2. **P1** — Completeness 规则引擎 + 拓扑只读 + YAML 双向应用。
3. **P2** — 引导面 + AAC Recommendation/Repair 提案 UI。
4. **P3** — G6 模块包正式语义（若 RFC 落地）与 Editor 对齐。

---

## 10. Pattern 参数 UI 画板索引

专家面右栏 / Patterns 编辑态的 **Pattern Inspector** 高保真画板（Pencil）。可复用骨架：`Pattern Inspector Skeleton`（`vx8e2`）。画板尺寸约 720×1200；tokens 与 Expert v1 一致。Pencil 文件：当前活动 `.pen`（`get_editor_state`）。HTML 导出：[prototypes/bm-editor/patterns.html](prototypes/bm-editor/patterns.html)（20 Inspector + 骨架；入口见 [index.html](prototypes/bm-editor/index.html)「Pattern Inspectors」）。

| 画板名 | nodeId | 族 | status | Registry | Docs |
|--------|--------|----|--------|----------|------|
| Pattern · approval | `Tcm51` | Behavioral | proposal-draft | `patterns/registry/approval.yaml` | `docs/patterns/approval.md` |
| Pattern · assignment | `MtjML` | Collaboration | proposal-draft | `patterns/registry/assignment.yaml` | `docs/patterns/assignment.md` |
| Pattern · audit-log | `JQWn6` | Collaboration | proposal-draft | `patterns/registry/audit-log.yaml` | `docs/patterns/audit-log.md` |
| Pattern · crud | `KDFIa` | Structural | specified-draft | `patterns/registry/crud.yaml` | `docs/patterns/crud.md` |
| Pattern · document-flow | `WnBgz` | Data（`category: data`） | proposal-draft | `patterns/registry/document-flow.yaml` | `docs/patterns/document-flow.md` |
| Pattern · field-security | `GvXZw` | Access | proposal-draft | `patterns/registry/field-security.yaml` | `docs/patterns/field-security.md` |
| Pattern · import-export | `Y3txz` | Data | proposal-draft | `patterns/registry/import-export.yaml` | `docs/patterns/import-export.md` |
| Pattern · ledger | `n8CuaB` | Data | proposal-draft | `patterns/registry/ledger.yaml` | `docs/patterns/ledger.md` |
| Pattern · lifecycle | `E51E5` | Behavioral | proposal-draft | `patterns/registry/lifecycle.yaml` | `docs/patterns/lifecycle.md` |
| Pattern · lookup | `XbKQx` | Structural | proposal-draft | `patterns/registry/lookup.yaml` | `docs/patterns/lookup.md` |
| Pattern · master-detail | `e8OEXy` | Structural | proposal-draft | `patterns/registry/master-detail.yaml` | `docs/patterns/master-detail.md` |
| Pattern · org-scope | `z4WdM` | Access | proposal-draft | `patterns/registry/org-scope.yaml` | `docs/patterns/org-scope.md` |
| Pattern · ownership | `ysav7` | Access | proposal-draft | `patterns/registry/ownership.yaml` | `docs/patterns/ownership.md` |
| Pattern · permission-propagation | `jZVgb` | Access | proposal-draft | `patterns/registry/permission-propagation.yaml` | `docs/patterns/permission-propagation.md` |
| Pattern · rbac | `ZbNQw` | Access | proposal-draft | `patterns/registry/rbac.yaml` | `docs/patterns/rbac.md` |
| Pattern · sequence | `a6VtMv` | Data | proposal-draft | `patterns/registry/sequence.yaml` | `docs/patterns/sequence.md` |
| Pattern · sharing | `oweyW` | Access | proposal-draft | `patterns/registry/sharing.yaml` | `docs/patterns/sharing.md` |
| Pattern · snapshot | `i0b3RE` | Data | proposal-draft | `patterns/registry/snapshot.yaml` | `docs/patterns/snapshot.md` |
| Pattern · stakeholder | `n8XdXX` | Access | proposal-draft | `patterns/registry/stakeholder.yaml` | `docs/patterns/stakeholder.md` |
| Pattern · tree | `rcVUn` | Structural | proposal-draft | `patterns/registry/tree.yaml` | `docs/patterns/tree.md` |

每屏结构：族标签 + status · Name + Intent · HOST 上下文 · Registry Params 表单 · Requires（OK/WARN/FAIL）· Invariants · Interaction 提示。

**未画（POEA §3 提及、尚无独立 registry/docs 屏）：** `polymorphic`、`bpf`、`workflow`（明确不进 BIR）、`comment` / `notification`、`soft-delete` / `versioning`、`time-series-aggregate`、`dashboard` / `report`。待入库后再补 Inspector。
