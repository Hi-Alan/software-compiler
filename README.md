# Software Compiler

> Compile Business into Software.

Software Compiler 将**业务模型**编译为企业软件——不是 Low-Code，也不是泛用代码生成器。

```
Business Model
      ↓
Business IR  (+ Presentation Spec → Frontend overlay；可绑定 Interaction Pattern)
      ↓
Compiler Pass → Target IR → Renderer
      ↓
Backend / Frontend / …
```

业务语义写在 Business IR；信息架构与可移植呈现写在 [Presentation Spec](theory/PRESENTATION.md)（与 BIR 并列）；交互壳收敛靠 [Interaction Pattern](theory/INTERACTION.md)（呈现侧分库，不进 POEA 业务六族）。Presentation v0.1 已由 `presentation.x6` 扩展接入 `scc compile`；Interaction Pattern 仍未接线、也不属于本轮核心范围。

---

## 文档入口

| 文档 | 用途 |
|------|------|
| **[MVP.md](MVP.md)** | **当前实现事实源**：范围、快速开始、目录 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 愿景架构（含 MVP / 目标分层） |
| [MANIFESTO.md](MANIFESTO.md) / [PHILOSOPHY.md](PHILOSOPHY.md) | 宣言与设计原则 |
| [Intro.md](Intro.md) | 叙事导读 |
| [theory/](theory/README.md) | 理论体系与术语表 |
| [spec/](spec/README.md) | BM Spec（Level 1/2 executable draft） |
| [corpus/](corpus/README.md) | 语料库 |
| [packages/](packages/README.md) | SRA 等旁路运行时（独立于编译器权限 MVP） |
| [docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md) | Dual IR 与 Pass 细节 |

---

## 快速开始（当前 MVP）

**范围：** 手写 Business IR ⇒ Laravel + Vue(TDesign) + MySQL。  
**Level 2 核心：** BIR 0.2、master-detail、受限 CEL 校验/计算字段、
lifecycle、ownership/RBAC；org-scope、sharing、field-security、approval、
Presentation Spec / Interaction Pattern 接线仍不做。

```bash
go run ./cmd/scc validate examples/crm
go run ./cmd/scc normalize examples/crm -o /tmp/crm.normalized.yaml
go run ./cmd/scc conformance
go run ./cmd/scc compile examples/crm -o output
docker compose up -d
cd output/backend && cp .env.example .env && composer install && php artisan key:generate && php artisan migrate && php artisan serve
# 另开终端
cd output/frontend && npm ci && npm run dev
```

完整步骤与 Dual IR 说明见 [MVP.md](MVP.md)。

### 输入示例（Business IR，非 DSL）

```yaml
version: "0.1"
app: { name: crm, title: CRM }
entities:
  - name: Customer
    fields:
      - { name: name, type: string, required: true, label: 名称 }
    patterns: [crud]
```

样例目录：[`examples/crm/business.ir.yaml`](examples/crm/business.ir.yaml)。  
Presentation Spec 样例（由 `presentation.x6` 扩展消费）：[`examples/crm/presentation.yaml`](examples/crm/presentation.yaml)。

---

## 仓库结构（摘要）

```
SoftwareCompiler/
├── cmd/scc/                 # CLI
├── internal/                # bir / tir / pass / render / compile
├── templates/               # laravel + vue skeletons & overlays
├── schemas/                 # IR / Presentation Spec schema
├── examples/                # crm、quote-to-cash 等
├── packages/                # sra-laravel、sra-schema（旁路包）
├── conformance/             # BM Spec 一致性套件
├── theory/ · spec/ · corpus/
└── docs/mvp/
```

当前 Level 2 MVP 实现 `crud`、`master-detail`、`lifecycle`、`ownership`
与 `rbac`；`lookup` 作为显式 extension 保留。更多 Pattern 与呈现接线见
theory / spec / corpus。
