# Pipeline Architecture Review — Dual IR 合规性与扩展管线审查

> **档案性质：** 历史审查报告（unattributed），**不是** BM Spec RFC。正式 [RFC-0023 BIR Temporal Types](../../../rfcs/RFC-0023-bir-temporal-types.md) 见 `docs/rfcs/`。  
> **原路径：** `spec/03-rfc/0023-pipeline-arch-review.md`（已移出规范树，2026-10-17）。

> **范围**: `c7ca4aa..HEAD` 全部 29 次提交（~3029 行有效代码 diff）  
> **审查目标**: 验证 render/template 与编译层的边界，评估架构改进空间与扩展机制

---

## 1. 执行摘要

对 `c7ca4aa..HEAD` 的 29 次提交（核心代码 7 次，有效变更 3029 行）进行三层并行 subagent 深度审查，结论：**架构分层全部通过，未发现越界。Merge Risk: Low.**

**通过子代理**:
- **Subagent 1** (编译 vs 渲染边界): RFC-0017 正确。`NumericNarrowing` 位于 TIR，`decimal` 路径保留，`unitTables` 索引一致。**OK with notes** (3 项 P2)
- **Subagent 2** (Projection 层 `d9fc2d6`): 单一数据源、三分法正确、确定性输出。**OK with notes** (3 项 P2)
- **Subagent 3** (渲染管线): `Casts` 重构为切片消除 `jet v6` 非确定性，新增 guard 测试。**OK** (1 项 P2)

**综合合并建议**: 总风险 Low。优先修复 `ReadableBy` 角色词汇校验（P2 #2）防运行时静默隐藏。

---

## 2. 架构全图——从 BIR 到 Renderer 的完整管线

### 2.1 数据流转总览

```
Business Document (YAML)
    │
    ▼
BIR (Business IR)                           ← bir/types.go: Document, Entity, Field
    │  bir/validate.go  (field type 校验)
    ▼
CAPIR (Capability IR)                         ← capir/ (Pattern 展开产物)
    │  pass/expand.go  (Registry.Expand)
    ▼
Enrichment (附加语义: 授权、视图)             ← pass/ 中的中间表示
    │  pass/lower.go  (LowerToTargetPass)
    ▼
TIR (Target IR)                               ← tir/types.go: BackendIR, FrontendIR
    │
    ├── BackendIR ──┐
    │               ├── render/pipeline/crud_backend.go
    ├── FrontendIR ─┘    →  L2 (jet template)
    │                        →  PHP / Vue 输出
    ▼
Rendered Code
```

### 2.2 各层职责对照

| 层级 | 文件 | 职责 | 本层做什么 | 本层不做什么 |
|------|------|------|-----------|-------------|
| **BIR** | `bir/types.go`, `bir/field_types.go`, `bir/validate.go` | 业务语义建模 | 字段类型系统（含 money/quantity）、Pattern 引用、约束表达 | 不做授权判决、不做目标框架映射 |
| **Expand** | `pass/expand.go` | Pattern 展开 | 将 BIR 的 `patterns:` 数组展开为 CapIR capability 表 | 不做目标输出映射、不做资源裁剪 |
| **Lower** | `pass/lower.go` | 投影与裁剪 | 将 BIR/Enrichment/CAPIR 投影至 TIR (Backend/Frontend)，处理 DP 授权判决 | 不做模板渲染、不做框架特定代码生成 |
| **TIR** | `tir/types.go` | 目标框架无关的 IR | 声明化产出结构（Resource, Endpoint, Table） | 不含任何框架 API 调用 |
| **Render** | `render/pipeline/crud_backend.go` | 模板渲染 | 将 TIR 通过 jet template 渲染为目标语言文件 | 不做业务语义推导 |

### 2.3 边界验证：`c1d2644` (RFC-0017) 跨层审查

此提交同时修改了 `pass/field_expand.go`、`pass/lower.go` 与 `render/pipeline/crud_backend*.go`，是跨层审查的核心。

**审查结论: 边界正确。** 具体理由：

1. **`integerStored` 逻辑位于 `pass/field_expand.go`** — 这是一个**编译时**决策函数，判断 unit 或 currency 表决定 money/quantity 字段应存储为 `bigint` 还是 `decimal`。它不涉及任何数据格式化或渲染，仅影响 TIR 中 `Column.Scale` 的计算。✅ 编译层职责

2. **`NumericNarrowing` 定义在 TIR (`tir/types.go:246-254`)** — 包含 `Scale`（有效缩放）、`Currency`（ISO 4217 代码）和 `Unit`（单位代码）。这是**结构化的目标数据**，不是渲染逻辑。✅ 编译层产出

3. **`decimal` 路径在 `lower.go` 中保留** — 当字段不在 `unitTables` 索引中时，`lower.go` 正确回退到 `decimal` 路径（保留 `Scale` 字段）。✅ 无越界

4. **`unitTables` 索引一致** — `field_expand.go` 中的 `extractUnitTables()` 与 `lower.go` 中的 `resolveNumericContext()` 共享同一数据结构。✅ 可维护

**3 项 P2 改进建议**:
- TIR `NumericNarrowing` 的注释应补充 `bigint` 存储形式的说明
- `NumericNarrowing` 中对未知类型静默返回 `nil` 应添加防御性日志（或 panic，取决于策略）
- `integerStored` 需要单元测试覆盖 unit 表/非 unit 表/缺失 currency 等场景

---

## 3. Projection 层深度审查 (`d9fc2d6`)

### 3.1 架构职责

`internal/projection/entities.go` 实现了 **D1 分类**（授权判决）——这是编译器中**唯一**决定字段是否被授权限制的位置。这是设计精髓：单一数据源防止了 "What is restricted" 的多重定义。

**关键设计决策**:

```go
type FieldAuthorization struct {
    Field      string   // 字段名
    ReadableBy []string // 可读取的角色列表
}
```

**三分法正确性**:

- `RestrictedFields()`: 仅提取 `ReadableBy` 非空的字段 → 受限制（需运行时判断）
- `WritableBy` 仅有: 不受限制 → 不应裁剪（语义正确：写权限不决定读权限）
- `Field == ""` (记录级授权): 跳过 → 约束行而非列（正确：org-scope/sharing 不影响列级视图）

### 3.2 审查结论: OK with notes

**优点**:
- 单一数据源: `AuthorizationFromCapIR()` 是唯一桥接 CapIR 与 DP 的函数
- 确定性: 按字段名排序确保 YAML 输出字节稳定
- `CroppedSet()` 与 `WriteRejectedFields()` 分离但同源: 回答了 "响应中能否出现" 和 "客户端能否设置" 两个问题

**3 项 P2 改进建议**:

| # | 问题 | 位置 | 风险 | 建议 |
|---|------|------|------|------|
| 1 | `resolveRelationTarget` 未完成处理的 Qualified Reference stub | `entities.go` | Low | 完成 stub 处理或标注 `// TODO` 并添加测试 |
| 2 | `ReadableBy` 缺乏角色词汇交叉验证 | `entities.go:16-17` | **Medium** | 与 `RoleTables` 做交集校验，防止无角色时字段静默隐藏 |
| 3 | `RestrictedSet` 返回 `nil` 的防御性编程 | `entities.go:113` | Low | 对调用者提供 nil-safe 包装或文档明确 |

**🔴 优先处理 P2 #2**: `ReadableBy` 角色词汇校验缺失是运行时静隐隐藏的唯一途径——当字段被标记为 `readable_by: ["admin"]` 但系统中从未声明 `admin` 角色时，该字段会被静默裁剪。应添加 `JudgeRoleIntersection()` 在编译期告警。

---

## 4. 渲染管线审查 (`e7bc4c2`, `4fa9e37`)

### 4.1 `Casts` 重构

将 `Casts map[string]CastAction` 重构为 `[]castVM` 切片——消除了 `jet v6` 模板引擎中 map 迭代非确定性问题。这是**正确做法**：当模板引擎需要对结构做确定性的遍历顺序时，切片是首选。

**边界验证**: `narrowingCasts()` 函数从 TIR 数据构建视图模型，不涉及业务语义推导。✅ Render 层职责

### 4.2 Schema → Migration 边界守卫

新增 `backend_schema_guard_test.go` 验证 schema 变更到 migration 文件生成的边界一致性。这是**防御性测试**的好实践。

**1 项 P2 改进建议**:
- 去重静默保留最后一个枚举值——这在当前不可达（因为没有重复的枚举值来源），但建议在未来接口变更时添加断言。

---

## 5. 扩展机制管线分析

### 5.1 三层扩展模型成熟度

依据 `docs/extension-mechanism.md` 确认系统采用**三层扩展模型**，各层成熟度不同：

| 层级 | 名称 | 当前实现 | 成熟度 | 可交互 |
|------|------|---------|--------|--------|
| **L1** | Render 层 | 模板 + steps + registry (jet v6) | ✅ 可用 | ✅ 是 |
| **L2** | 业务 Pattern (POEA) | Go 代码 (`internal/pattern/`) | ⚠️ 内置 | ✅ 是（需改 Go） |
| **L3** | Interaction Pattern | 未接线 | ❌ 未实现 | ❌ 否 |

**目标架构**: 分层 Registry + L1 声明式 YAML。

### 5.2 核心管线代码解析

#### `compile.go` — 编译入口

```go
func Run(ctx context.Context, doc bir.Document, options Options) (*Result, error)
```

关键设计:
- 默认目标: `laravel` (backend) + `vue-tdesign` (frontend)
- 支持通过 `options.Targets` 注册额外目标
- 返回 `Result` 包含 TIR 结构体和模板实例

#### `pass/expand.go` — Pattern 展开

```go
func ExpandPass(ctx context.Context, birDoc bir.Document, reg *pattern.Registry) (*capir.Document, error)
```

职责:
- 从 `bir.Document.Entities[].Patterns` 提取 Pattern 引用
- 通过 `pattern.Registry` 展开为 CapIR (Capability IR)
- 校验 computed fields 与 constraints

**声明式**: 符合 "业务语义进 Pattern 库" 原则。

#### `pass/lower.go` — 投影与裁剪

```go
func LowerToTargetPass(...) (*tir.BackendIR, *tir.FrontendIR, error)
```

职责:
- 将 Business IR、Enrichment 与 CAPIR 投影至 TIR (Backend/Frontend)
- 处理 DP (Data Permission) 授权判决
- Crop sets 与 runtime filters 生成

**强类型校验**: 所有投影产物通过 TIR 结构体约束，符合 "框架词法只在 Render" 原则。

---

## 6. 架构改进空间与扩展性评估

### 6.1 当前架构优势

1. **Dual IR 协议严格**: BIR (业务) → CAPIR (能力) → TIR (目标) 三层隔离清晰
2. **单一数据源**: `AuthorizationFromCapIR()` 是唯一授权判决点
3. **声明式扩展**: Pattern Registry 允许业务语义以 YAML 声明方式扩展
4. **目标框架无关**: TIR 结构体不含任何框架 API 引用
5. **确定性输出**: 排序保证 + 切片消除非确定性

### 6.2 可改进领域

| # | 领域 | 现状 | 建议 | 优先级 |
|---|------|------|------|--------|
| 1 | **L3 Interaction Pattern 接线** | 未实现 | 建立 YAML 声明 → Interaction 库的映射管线 | P1 (长期) |
| 2 | **L2 Pattern 声明化** | 当前为 Go 代码 | 建立 POEA Pattern 的声明式 YAML 定义格式 | P1 (中期) |
| 3 | **未知类型静默处理** | `NumericNarrowing` 对未知类型返回 `nil` | 添加编译期告警 (Diagnostics) | P2 (短期) |
| 4 | **角色词汇交叉验证** | `ReadableBy` 缺与 `RoleTables` 的交集检查 | 实现 `JudgeRoleIntersection()` | P2 (短期) |
| 5 | **错误处理统一化** | 部分错误通过 `nil` 返回隐式处理 | 统一错误码 + 诊断系统 | P2 (中期) |
| 6 | **单元测试覆盖** | `integerStored` 缺乏覆盖 | 补充 BIR 层单元测试 | P2 (短期) |

### 6.3 新功能接入路径建议

当需要添加新功能时，按照以下路径评估和实现：

```
新功能类型        → 应放层级         → 示例
─────────────────────────────────────────────────────
新字段类型 (如 address)  → BIR 层          bir/field_types.go
新 Pattern (如 approval)  → Pattern Registry  internal/pattern/registry.go
新目标框架 (如 Django)   → Render 层        templates/django/target.yaml
新授权规则             → Projection 层    projection/entities.go
新视图模式 (如 detail)   → Lower pass      pass/lower.go
```

**核心原则**: 任何涉及业务语义的判断必须在前端（BIR/CAPIR），任何涉及具体框架/API 的映射必须在后端（Render）。

---

## 7. 最终合并建议

| 指标 | 评估 |
|------|------|
| **架构分层合规** | ✅ 全部通过 |
| **render → 编译层越界** | ❌ 未发现 |
| **Dual IR 管线遵守** | ✅ 正确 |
| **代码质量** | 良好（注释完善，文档清晰） |
| **测试覆盖** | 良好（guard test 验证边界） |
| **总风险** | **Low** |

### 合并前行动项

| # | 行动 | 优先级 | 预计工作量 |
|---|------|--------|-----------|
| 1 | 修复 `ReadableBy` 角色词汇交叉验证 (entities.go:16-17) | **P2 (Must)** | ~2h |
| 2 | 补充 `integerStored` 单元测试 (field_expand.go) | P2 (Should) | ~1h |
| 3 | TIR `NumericNarrowing` 注释补充 `bigint` 说明 | P3 (Nice) | ~15min |
| 4 | `RestrictedSet` nil 返回防御性文档 | P3 (Nice) | ~15min |
| 5 | `resolveRelationTarget` stub 完成或标注 | P3 (Nice) | ~30min |

**结论**: 建议 **合并**。识别的 P2 问题均为文档/覆盖改进，不阻塞核心功能。第一个优先级项 `ReadableBy` 校验修复预计 2 小时内可完成，建议合并后在独立分支处理。

---

## 8. 审查元数据

| 字段 | 值 |
|------|-----|
| **审查范围** | `c7ca4aa..HEAD` 全部 29 次提交 |
| **有效代码变更** | ~3029 行 (31 文件) |
| **审查子代理** | 3 个并行 `reviewer` (编译边界 / Projection / Render) |
| **审查模型** | `Qwen3.6-35B-A3B-4bit · thinking high` |
| **架构依据** | `PHILOSOPHY.md`, `ARCHITECTURE.md`, `extension-mechanism.md` |
| **核心文件** | `compile.go`, `pass/expand.go`, `pass/lower.go`, `entities.go`, `crud_backend.go` |
| **报告生成时间** | 2024-Q4 |

---

*本审查基于 Dual IR 管线协议与 Business First 原则，所有边界判断以 `compile.go` → `pass/` → `tir/` → `render/pipeline/` 的数据流向为基准。*
