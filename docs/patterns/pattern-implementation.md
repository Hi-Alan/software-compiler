# Pattern Go 实现规范与验收清单（pattern-implementation）

> **Status:** Working discipline（面向实现者，非规范本体）  
> **Audience:** 实现 `internal/pattern/*.go` 的开发者 / AI 编码助手（LLM）  
> **目的:** 在「三层 + 一索引」纪律下，把**执行层**（Go expander）的实现顺序、诊断码用法、词汇一致性、验收门槛固化为可勾选的清单，防止「YAML 写全了假装已 Expand」与词汇分裂。  
> **配套:** 语义契约见 [`spec/03-patterns.md`](../../spec/03-patterns.md) 与各 `docs/patterns/<name>.md`；写作纪律见 [`pattern-field-authoring.md`](pattern-field-authoring.md)；进度索引见 [`README.md`](README.md)。  
> **机器断言:** [`internal/pattern/status_index_test.go`](../../internal/pattern/status_index_test.go)（索引 ↔ Registry）与 [`internal/pattern/registry_yaml_params_test.go`](../../internal/pattern/registry_yaml_params_test.go)（registry YAML ↔ Go 参数面）。

---

## 1. 先建立坐标系（写 Go 之前必须读）

四份文档的职责不同，**真值来源的优先级**决定了你写的代码是否符合契约：

| 优先级 | 读什么 | 回答的问题 |
|--------|--------|-----------|
| 1 | `docs/patterns/<name>.md` | 该 Pattern 的**目标语义**：Intent、边界、参数含义、组合规则 |
| 2 | `patterns/registry/<name>.yaml` | **机器形状草案**：params 签名、requires、expansion ops、invariants |
| 3 | `docs/patterns/README.md` 索引 | **当前实况**：是否接入、已执行子集、已知缺口——决定你做「完整展开」还是「validation-only」 |
| 4 | `spec/03-patterns.md` §5 | 诊断码的**规范语义**与触发条件 |

**绝对红线（对应历史事故）：**

- **禁止用「YAML 写全了」假装已 Expand。** Registry YAML 是草案，`internal/pattern/*.go` 是唯一执行真相；声明式 ops 意图 ≠ 可执行展开。
- **禁止只写 expander 不注册。** 未注册进 `DefaultRegistry()` 的 expander 对 BIR 表现为未知 Pattern → `PAT-001`（crud-behaviors / notification / org-scope 均发生过此事故）。
- **禁止接受未登记参数。** Go 接受的参数键必须已在 registry YAML 的 `params` / `proposed_params` 登记（或进入显式豁免清单）；否则是契约外静默扩展（词汇分裂，RFC-0013 纪律）。

---

## 2. Go expander 实现步骤清单

按序执行，每步有对应检查点：

- [ ] **① 定义配置结构体。** 为每个参数声明类型化字段，json tag 与 registry YAML 参数键**逐字一致**（多字/少字都会触发 §6 的机器断言）。
- [ ] **② 用 `decodeParams` 严格解码。** `DisallowUnknownFields` 保证未知参数直接报 `PAT-002`，杜绝静默忽略。例外：无类型化配置的 expander（lookup / validation）手工读参，但**接受面必须在 registry 已登记**。
- [ ] **③ 策略参数显式（2026-08-25 结构族审查纪律）。** 凡属业务策略的自由度（默认归属、删除策略、路由策略、root_mode 等），编译器**不**替业务填默认值；缺参报 `PAT-002`/`PAT-003`。技术默认（如 `deterministic: true`）不受此约束。
- [ ] **④ requires 分级校验（诊断码不要混用）：**

| 场景 | 码 |
|------|-----|
| 参数类型/必填/枚举不满足 | `PAT-002` |
| 宿主不满足前置（字段数、引用形状） | `PAT-003` |
| 依赖另一 Pattern 未声明 | 实现 `Requirer` 接口 → `PAT-004`（registry.go 语义） |
| 与其它 Pattern 冲突且无交互规则 | `PAT-CONFLICT-001` |
| 权限构造违反单调性 | `PAT-PERM-001` |
| 展开后不变量失败 | `PAT-INV-001` |

- [ ] **⑤ 投影能力面。** 只产 `capir.EntityCapabilities` 语义构造（端点/页面/边/动作/冻结面），**不写框架词法**（Eloquent、Laravel Validation、Vue 控件名一律不进 IR）。
- [ ] **⑥ 声明 Target 契约。** 若投影了能力面，实现 `HasRenderTouches`（`contract.go`），并为每个官方 Target 的 `registry.yaml` / 前端配方补齐对应语义键。
- [ ] **⑦ 注册进 `DefaultRegistry()`。** 不注册 = BIR `PAT-001`（见红线）。
- [ ] **⑧ 在 `goConfigTypes` 登记配置结构体。** 新增 expander 后同步 `registry_yaml_params_test.go` 的登记表；漏登记会被测试断言拦住。
- [ ] **⑨ 补测试。** `<name>_test.go`（参数正/负例 + 投影断言）；涉及 README 索引变更时同步 `status_index_test.go` 的机器校验块。
- [ ] **⑩ 同步三处索引。** `docs/patterns/README.md` 表格 + 机器校验块 + `status_index_test.go`；「已执行子集 / 已知缺口」如实填写。

---

## 3. 诊断码速查表

| Code | Severity | 触发条件 | 出处 |
|------|----------|----------|------|
| `PAT-001` | error | 未知 Pattern 名（含**实现了但未注册**） | spec §5 |
| `PAT-002` | error | params 类型/必填/封闭字段不满足；未知参数 | spec §5 |
| `PAT-003` | error | requires 前置不满足（宿主/依赖） | spec §5 |
| `PAT-004` | error | ⚠️ **双义，见下方裁决** | — |
| `PAT-CONFLICT-001` | error | Pattern 组合冲突且无交互规则（含 L3-P ↔ L3-C） | spec §3.2.2 |
| `PAT-PERM-001/002/003` | error | 权限单调性 / 缺记录级权限提示 / 字段级耦合记录过滤 | spec §3.2.1 |
| `PAT-INV-001` | error | 展开后不变量验证失败 | spec §5 |
| `PAT-VAL-001` 等 Pattern 私码 | error | 各 Pattern 自述（如 validation 规则缺失） | 各 registry |

> **PAT-004 双义裁决（2026-08 发现，待收口）：** `registry.go` 的 `Requirer` 缺依赖用 `PAT-004`；`approval.yaml` 的 `steps` 约束违反也用 `PAT-004`。同一码两义违反 RFC-0013 统一词汇纪律。**实现新 Pattern 时禁止新增 `PAT-004` 用法**；确需新码，先经 RFC 登记进 spec §5，否则复用既有码。

---

## 4. validation-only vs 完整展开

`docs/patterns/README.md` 索引标注了每个 expander 的「已执行子集」。判断标准：

| 判定 | 做法 |
|------|------|
| 只做文档级静态断言（参数校验 + 组合静态检查），不投影能力面 | **validation-only**：实现校验后返回，缺口如实记入 README「已知缺口」 |
| 参数面稳定 + 投影路径清晰 + 有 golden/conformance 支撑 | **完整展开**：投影 CapIR，声明 RenderTouches，补 Target 覆盖 |

**纪律：** validation-only 不是永久状态，是「已校验未投影」的诚实声明；不得把 validation-only 说成已实现，也不得把 YAML 里的声明式 ops 当作已展开。

---

## 5. 词汇一致性（registry YAML ↔ Go 参数面）

### 5.1 机器断言（新增，CI 强制执行）

`internal/pattern/registry_yaml_params_test.go` 对每份 registry YAML 与 Go 配置结构体做**双向**一致性断言：

- **方向 1（硬失败）**：Go 接受面 ⊆ registry `params` ∪ `proposed_params` ∪ 豁免清单。新增参数必须先在 YAML 登记；确属已知分歧则进 `goParamExemptions` 并**写明理由**（豁免即债务，review 时推动收口）。
- **方向 2（软报告，`t.Log`）**：registry 声明但 Go 未处理 = 已知缺口/未来参数，**必须在 README 索引记录**。
- **注册完整性（硬失败）**：registry YAML ↔ `DefaultRegistry()` 双向覆盖；无 Go 实现者进入 `noGoRegistryPatterns` 显式豁免。

### 5.2 现状已记录的分歧（2026-08-27 断言基线）

以下分歧当前在豁免清单中（方向 1）或软报告中（方向 2），**不是放行理由，是待收口的债务**：

| Pattern | 分歧 | 建议收口方向 |
|---------|------|-------------|
| `document-flow` | YAML 已改 `copy_refs`/`derive_action`/`source_entity`/…；Go 仍是 `from`/`action`/`preserve`/`trace_field`/`source_gate` | 以 RFC 定词汇后同步 Go 或 YAML |
| `approval` | Go 用扁平 `approver_role`；YAML 为判别联合 `approver{kind,role}` | 二选一，与 spec §3 示例对齐 |
| `crud-behaviors` | YAML `version_field` vs Go `optimistic_lock_field` | 命名裁决 |
| `master-detail` | YAML `child`/`relation` 等 vs spec §2.2（README 已记「待裁决」） | 裁决后同步 |
| `webhook`/`search`/`attachment`/`validation` | YAML 登记 `host` 等而 Go 严格解码会拒绝；Go 接受若干未登记键 | proposal-draft 收口时对齐 |

---

## 6. 历史事故清单（血泪史，写代码前先过一遍）

| 事故 | 根因 | 防线 |
|------|------|------|
| crud-behaviors / notification / org-scope「实现了却未注册」→ BIR PAT-001 | 写 expander 忘了进 `DefaultRegistry()` | §2-⑦ + 机器断言（注册完整性） |
| 「YAML 写全了假装已 Expand」 | 把声明式 ops 意图当实现 | §1 红线 + README 索引如实记录 |
| `display_i18n`/`code_field` 被静默忽略 | lookup 手工读参，未知参数不报错 | 机器断言方向 1（接受面须已登记） |
| `PAT-004` 同码两义 | 新码未先登记 spec §5 | §3 裁决纪律 |
| `sequence.yaml` / `attachment.yaml` YAML 语法错误（重复键/坏标量） | 无解析检查 | 机器断言在解析阶段即暴露 |

---

## 7. Definition of Done（提交前逐条勾选）

- [ ] `go vet ./...` 无告警
- [ ] `go test -count=1 ./internal/pattern/` 全绿（含 `registry_yaml_params_test.go` 与 `status_index_test.go`）
- [ ] `go test -race ./...` 通过
- [ ] 新增/改动 Pattern 已补 `conformance/` cases（L1 正/负例 + L2 累计）
- [ ] 改动 IR 形状已同步 `testdata/` golden
- [ ] `docs/patterns/README.md` 索引（表格 + 机器校验块）已同步
- [ ] `registry_yaml_params_test.go` 的 `goConfigTypes` 与豁免清单已同步
- [ ] 对改动样例跑 `go run ./cmd/scc validate` 与 `go run ./cmd/scc conformance --level all`
- [ ] 注入式验收测试（`examples/*/acceptance`）仍通过（若改了生成模板）

---

## 相关链接

- [pattern-field-authoring.md](pattern-field-authoring.md) — 七列写作纪律（写 docs + registry YAML）
- [README.md](README.md) — 进度索引（目标 vs 实况，机器断言）
- [spec/03-patterns.md](../../spec/03-patterns.md) — Pattern 规范本体（六元组、静态语义、诊断码）
- [theory/POEA.md](../../theory/POEA.md) — Pattern 形式化定义与组合代数
