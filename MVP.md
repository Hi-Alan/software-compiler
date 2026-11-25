# Software Compiler

> Compile Business into Software.

Software Compiler 是一个面向 AI 时代的软件编译器。

它不是 Low-Code，也不是代码生成器，而是将**业务模型**编译成为企业软件。

最终目标：

```
Business Model
↓
Business DSL
↓
Business IR
↓
Compiler
↓
Backend / Frontend / Workflow / AI Agent
↓
Deployable Enterprise Software
```

---

# Why

今天的大模型已经可以写代码。真正困难的是把企业业务准确、稳定地描述出来。

Software Compiler 希望解决：

> 软件开发不是生成代码，而是编译业务。

详见 [MANIFESTO.md](MANIFESTO.md)、[PHILOSOPHY.md](PHILOSOPHY.md)、[ARCHITECTURE.md](ARCHITECTURE.md)。

完整理论体系见 [theory/](theory/README.md)：BOSE（业务导向软件工程）、BCT（业务编译理论）、POEA（模式导向企业架构）、AAC（AI 增强编译器）。本仓库是该理论体系的参考实现，MVP 是其中可证伪命题的第一个实验。

---

# MVP（当前）

**范围：** IR ⇒ Code（从手写 Business IR 起步），业务样例为客户与联系人管理。

**技术目标：** Go 编译器 → Laravel + Vue(TDesign) + MySQL。

**规范目标：** 符合 [BM Spec 0.2.0-rc.1](spec/README.md) Level 2：
BIR `0.2`、结构化诊断、Normalize/Relation/Expand/LowerToTarget 完整 Pass 链、
Capability IR golden 与确定性测试；30+ Pattern（可执行 27 + validation-only 7）。

**不在本轮核心范围：** Domain DSL / Parser、完整 Workflow Pass、AI Pass、
Interaction Pattern 接线。第二个后端 Target `gin` 已存在（`templates/gin/target.yaml:26`），不属于 MVP 默认栈。
Presentation Spec `presentation.x6` 已接线（样例见 `examples/crm/presentation.yaml`），
Interaction Pattern 仍未接线；MVP 仍用 BIR `list_columns` / `form_fields` hints（Deprecated-toward-PS）。

**不做：** Domain DSL / Parser、权限、工作流、AI Pass；**Interaction Pattern 接线**（设计与样例见 [theory/INTERACTION.md](theory/INTERACTION.md)）。Presentation Spec 已接线：`scc` 在 `internal/compile/compile.go:167` 读取输入目录的 `presentation.yaml`（设计见 [theory/PRESENTATION.md](theory/PRESENTATION.md)）；没有该文件时仍用 BIR 上的 `list_columns` / `form_fields` hints。

```
examples/crm/business.ir.yaml
        │
        ▼
   Normalize / Relation（enrichment）
        │
        ▼
   Expand（Pattern Registry → Capability IR）
        │
        ▼
   Lower → portable Target IR
        │
        ▼
 output/ir/business.ir.normalized.yaml + diagnostics.json + conformance.yaml
         + capability.ir.yaml + backend.ir.yaml + frontend.ir.yaml
        │
        ▼
 Renderer Registry（laravel / vue-tdesign）
        │
        ▼
 output/backend + output/frontend
```

### IR 分层（本 MVP 兑现）

> 对外沿用「Dual IR」作为两层语义哲学（业务语义层 Business IR vs 可移植技术层 Target IR）；二者之间由 Pattern 展开产生 **Capability IR**，属可移植、业务能力级中间表示，归入技术侧。

| 层 | 职责 |
|----|------|
| **Business IR** | 业务实体 / 字段 / 关系 / pattern；技术无关（`reference` / `collection`） |
| **Capability IR** | Pattern 展开后的可移植能力语义（actions / pages / menus）；不含物理表名 |
| **Target IR** | 可移植语义中间层（schema / resource / endpoint / page）；不含框架 DSL |
| **Renderer** | 唯一允许出现框架词法（Eloquent、Laravel Validation、TDesign） |

扩展新 Target：实现 Renderer + 注册 + `templates/` 目录；语义不足时再扩展 TIR。见 [docs/mvp/extending-targets.md](docs/mvp/extending-targets.md)。

### 快速开始

```bash
# 仅执行 Level 1 校验与 Expand
go run ./cmd/scc validate examples/crm

# 输出规范化 BIR；执行完整 Level 1 conformance
go run ./cmd/scc normalize examples/crm -o /tmp/crm.normalized.yaml
go run ./cmd/scc conformance

# 编译 CRM 样例
go run ./cmd/scc compile examples/crm -o output

# 可选：指定 target（默认 laravel + vue-tdesign）
go run ./cmd/scc compile examples/crm -o output --backend laravel --frontend vue-tdesign

# 启动 MySQL
docker compose up -d

# 后端（需 PHP 8.4+ 环境；详见 AGENTS.md §7）
cd output/backend && cp .env.example .env
composer install --prefer-dist && php artisan key:generate && php artisan migrate && php artisan serve

# 前端（另开终端）
cd output/frontend && npm ci && npm run dev
```

编译采用 staging + replacement 发布；危险或与 input/templates 重叠的输出目录会被拒绝。
成功产物包含 normalized BIR、结构化 diagnostics、conformance 声明、
Capability IR 与 Target IR：

```text
output/ir/
├── business.ir.normalized.yaml
├── diagnostics.json
├── conformance.yaml
├── capability.ir.yaml
├── backend.ir.yaml
└── frontend.ir.yaml
```

无 Docker 时：`output/backend` 可用 SQLite（`DB_CONNECTION=sqlite` + `touch database/database.sqlite`）。

CI 会把 [`examples/crm/acceptance/GeneratedCRMTest.php`](examples/crm/acceptance/GeneratedCRMTest.php)
注入生成后端，并在 MySQL 8 上验证 CRUD、关系映射、搜索和输入校验。

文档：[docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md)

### 目录结构

```
SoftwareCompiler/
├── cmd/scc/                 # CLI
├── internal/
│   ├── bir/                 # Business IR
│   ├── tir/                 # portable Target IR
│   ├── pass/                # Compiler passes + enrichment
│   ├── render/              # engine + registry + laravel/vue
│   └── compile/             # Pipeline
├── templates/
│   ├── laravel/{skeleton,overlays}  # overlays: Jet (*.jet)
│   └── vue/{skeleton,overlays}
├── schemas/                 # IR / Presentation Spec schema
├── examples/
│   ├── crm/                 # 手写 Business IR（MVP 主样例）
│   └── quote-to-cash/       # 多 Pattern 规划样例（L1 仅 crud 子集）
├── packages/                # SRA 等旁路运行时（非编译器权限 MVP）
├── conformance/             # BM Spec 一致性套件
├── testdata/crm/            # Target IR golden
├── docs/mvp/                # MVP 说明
└── docker-compose.yml       # MySQL
```

---

# Design Philosophy（摘要）

- **Business First** — 业务优先于技术栈
- **Dual IR** — Business IR → portable Target IR → Target-specific Renderer → Code
- **Pattern 一等公民** — `internal/pattern/*.go` + `patterns/registry/*.yaml` + README.md 索引三层纪律；当前 30+ Pattern（结构族 / 流程族 / 权限族 / 协作数据族）
- **Convention over Configuration** — 缺省由 Pass / enrichment 补全
- **Validation-only wave** — validation/audit-log/snapshot 等不投影 CapIR，执行文档级静态断言（2026-08）

当前 Level 2 Core 已收敛；更多 Pattern 与 Presentation Spec 接线见 theory / spec。
