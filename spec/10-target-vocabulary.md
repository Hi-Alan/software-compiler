# 10 — Target manifest vocabulary

> **Status:** Normative (cap-audit R3/R9; RFC-0024 draft)  
> **Loader authority:** [`internal/render/v2/target.go`](../internal/render/v2/target.go) `LoadTarget` with `KnownFields(true)` — unknown top-level keys MUST be rejected.

## 1. Purpose

Target manifest（`target.yaml`）声明**如何把 Target IR 拼成框架产物**。Kernel/Profile 只定义语义；物理列、HTTP 键名、CEL 标量映射、聚合拼写等 MUST 在此声明。本文件是顶层键闭集与「缺声明时行为」的唯一规范落点（一份定义）。

## 2. Closed top-level keys

| Key | Backend | Frontend | 说明 |
|-----|---------|----------|------|
| `name` | MUST | MUST | Target ID；**禁止**用目录名代替 |
| `kind` | MUST | MUST | `backend` \| `frontend` |
| `driver` | MUST | MUST | 现行仅 `generic` |
| `root` | MUST | MUST | 产物子树（如 `backend` / `frontend`） |
| `skeleton` | MUST | MUST | skeleton 相对路径 |
| `overlays` | MUST | MUST | overlays 相对路径 |
| `language` | MUST | MUST | `language.types` 覆盖契约 |
| `storage` | MUST | 部分 | 见 §3 |
| `numeric` | SHOULD | 通常省略 | 后端 narrowing cast / 单位换算舍入 |
| `action` | MAY | MAY | `cel_types` 等（RFC-0020 gate） |
| `pagination` | MUST | MUST | 列表请求 envelope 键名 |
| `transport` | MUST | 部分 | API 前缀、成员槽语法 |
| `service` | MAY | — | 服务渲染词汇 |
| `paths` | MUST | MUST | 输出槽 → 路径模板 |
| `verify` | MAY | MAY | T1 静态检查 |
| `runtime` | MAY | MAY | T2 进程管理 |

⛔ 已废弃、加载器会拒绝的形状：`globals`、`steps`（v1 pipeline op 表）——见 [extending-targets.md](../docs/mvp/extending-targets.md)。

## 3. Coverage contract vs optional

**覆盖契约（缺条目 = 构建失败，禁止空串）：**

- `language.types` — 每个将落库的 IR 类型 MUST 有映射
- `storage.column_types` — 后端
- `storage.aggregates` / `storage.buckets` / `storage.key_cast` — 使用对应 IR 时
- `action.cel_types` — 使用 CEL gate 时
- `storage.i18n` — 当 BIR 存在 `localized_string` 字段时 MUST 声明（策略闭集见 [RFC-0007 §11.6](../docs/rfcs/RFC-0007-i18n-localization.md)；**不选默认策略**，失败见 `I18N-010`）

**可缺省（缺省行为 MUST 在本表或 RFC-0024 附表写清，禁止无声改变产物）：**

- `numeric` — 缺省时 narrowing cast 相关路径 MUST 失败（见 [02-kernel §2.4.2](02-kernel.md)）
- `service.*` — 缺省 = 不启用该排序/拼写行为
- `pagination` 的 caps — IR 未声明时由 target 默认；mode 名闭集见 §4

## 4. Pagination mode normalization

- IR / DP 闭集：**`page` \| `cursor`**（见 `internal/projection`）。
- Pattern registry 作者面历史名 **`offset`** MUST 规范化为 **`page`**（同一语义，禁止两套真值并存）。
- `pagination.size_key` / `page_key` MUST 只承载 HTTP 参数名，MUST NOT 混装默认页大小（页大小默认值唯一落点：Pattern registry `crud` 文档位 + conformance 一致性断言）。

## 5. Member slot (R9)

- Target IR / CapIR 携带**逻辑成员槽名**（如实体 snake_case 或字面量 `id`）。
- **路由语法**（`:id` vs `:customer`）由 target 在 `transport` 词汇中声明映射规则；规范 MUST NOT 强制全局字面量 `id`。
- 规则落地前，参考实现行为以 [`CAP-TARGET-VOCAB` 审计](../docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-TARGET-VOCAB-review.md) 为准；本代只立法，不要求本批改生成器。

## 6. Traceability

Manifest 与 [`schemas/target.manifest.schema.yaml`](../schemas/target.manifest.schema.yaml)、[`docs/mvp/extending-targets.md`](../docs/mvp/extending-targets.md) MUST 与 `LoadTarget` 一致；漂移视为 STALE，以 Go 守门为准直至 schema 重写完成。
