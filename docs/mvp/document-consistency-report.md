# 文档一致性分析报告

> 生成时间：2026-07-27
> 范围：核心矛盾（Dual IR / Capability IR 结构性不一致）已直接修正；次要不一致仅列建议，本次未改。

## 1. 核心矛盾：Dual IR 叙事 vs Capability IR 实现事实（已修正）

### 1.1 事实源（实现侧，未改动）
- 代码层 `internal/capir/` 已真实实现 Capability IR。
- `MVP.md` 描述三层管线：`Business IR → Capability IR → Target IR`，落盘 `capability.ir.yaml` / `backend.ir.yaml` / `frontend.ir.yaml`。
- `docs/mvp/ir-mvp.md` 有独立「Capability IR（MVP）」一节，明确 `ExpandPass（Pattern Registry → Capability IR）` → `LowerToTargetPass（BIR + Enrichment + Capability IR → Target IR）`。
- `schemas/capability.ir.schema.yaml` 存在。

### 1.2 受影响的对外文档（已修正）
| 文档 | 原问题 | 修正 |
|------|--------|------|
| `README.md` | 图示 `Business IR → Compiler Pass → Target IR` 缺 Capability IR；文档入口称 ir-mvp.md 为「Dual IR 与 Pass 细节」 | 图示插入 Capability IR 节点；文字说明其位于 BIR 与 TIR 之间；文档入口改「IR 分层与 Pass 细节」 |
| `Intro.md` | 「为什么需要双 IR」图示 `Business IR → Target IR` 缺 Capability IR | 图示插入 Capability IR 节点 |
| `ARCHITECTURE.md` | Dual IR mermaid 缺 Capability IR；Target IR 表仅列单一 `portable TIR`，掩盖 MVP 已产出 `backend.ir.yaml` + `frontend.ir.yaml` 拆分 | mermaid 插入 Capability IR；补充 Target IR 子产物拆分说明 |
| `theory/README.md` | §4 术语表只定义 Business IR 与 Target IR，缺 Capability IR；§5 映射未提 `internal/capir/` 与 `schemas/capability.ir.schema.yaml` | 术语表新增 Capability IR；§5 映射补 `internal/capir/` 与 `schemas/capability.ir.schema.yaml` |
| `MVP.md` | 标题「Dual IR（本 MVP 兑现）」与脚注表格列出 3 个 IR（BIR/CIR/TIR）自相矛盾 | 标题改为「IR 分层（本 MVP 兑现）」 |

### 1.3 统一后的术语链路
保留「Dual IR」作为**两层语义哲学**（业务语义层 Business IR vs 可移植技术层 Target IR）；在二者之间显式补入 **Capability IR**——Pattern 展开产生的可移植、业务能力级中间表示（actions / pages / menus，不含物理表名），归入可移植技术侧而非业务侧。

```mermaid
flowchart TD
    BIR[Business IR<br/>业务语义层] --> CIR[Capability IR<br/>Pattern 展开·业务能力级·不含物理名]
    CIR --> TIR[Target IR<br/>可移植技术层]
    TIR --> BE[backend.ir.yaml]
    TIR --> FE[frontend.ir.yaml]
    TIR --> R[Renderer]
```

---

## 2. 次要不一致（仅建议，本次未改）

| # | 位置 | 不一致 | 建议 |
|---|------|--------|------|
| S1 | `docs/mvp/ir-mvp.md` §运行产物 用 `npm install`；`README.md` / `MVP.md` 用 `npm ci` | 命令不统一，可能破坏 lockfile 可复现性 | 统一为 `npm ci`（CI/可复现优先） |
| S2 | BIR `version: "0.1"`（`examples/crm/business.ir.yaml`、`MVP.md`「封闭 BIR `0.1`」）vs 规范 `0.1.0-draft`（`spec/README.md`、`appendix-b`、`conformance.yaml` `0.1.0-dev`） | 版本号表示混用 `0.1` 与 `0.1.0` | 在 `MVP.md` 或 `spec/README.md` 明确 BIR `0.1` 与 BM Spec `0.1.0` 的对应关系 |
| S3 | `docs/mvp/ir-mvp.md` 写「Laravel 12 API」；`README.md` / `MVP.md` / `ARCHITECTURE.md` 只写「Laravel」 | 主版本标注不统一 | 在对外文档统一标注目标 Laravel 大版本（如 Laravel 12） |
| S4 | `README.md` / `MVP.md` 的 `internal/` 目录树只列 `bir/ tir/ pass/ render/ compile/`，遗漏真实存在的 `capir/`、`pattern/`、`conformance/`、`diagnostic/`、`sra/`、`buildinfo/` | 目录树与真实 `internal/` 不符 | 同步更新目录树（至少补 `capir/` 与 `pattern/`） |
| S5 | `ARCHITECTURE.md` Business IR 概念表列 `Menu(目标)` / `Dashboard`，而 MVP 的 `crud` Pattern 实际已产出 menus（`frontend.ir.yaml`） | 目标态标注与实现偏差 | 将 Menu 从「目标」调整为「MVP 由 crud Pattern 产出」 |
