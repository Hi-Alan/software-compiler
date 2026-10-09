# LED-ERP 双轨对照实验 — 冻结快照（freeze.md）

> 归属：`docs/examples/led-erp-full/` ｜ 阶段：M1-0 ｜ 依据：方案 v2（`.workbuddy/plans/radiant-forging-einstein-s8H_IME1.md`）
> 本文件是实验的「基线冻结」。任何代码动工前必须落盘；M1 报告引用 git sha 以此为准。

---

## 1. 实验身份

| 项 | 值 |
| --- | --- |
| 实验名 | LED-ERP 双轨对照（Track A 手写基线 × Track B 编译产物 × Track C 度量） |
| 理论命题 | 稳定性·确定性 / 资产迁移成本比 / 表达力·模型外扩展占比 / Pattern 收敛·命中率（单项目观测） |
| 参照系 | realsee LED 灯饰 B2B 分销 ERP（真实生产项目） |
| 自洽性原则 | 编译代码无需与手写一致、输入输出格式无需一致；**系统内自洽 + 业务能力面对齐**（P1/P2/P3） |
| 规约唯一真相 | `shared/acceptance/led-erp-m1.yaml`（只描述业务状态，不描述 HTTP 形状） |

## 2. 仓库快照

### 2.1 software-compiler（编译器仓，主实验仓）

- **HEAD**：`fd311099682cdfead00866eefde62fc532e682b8`（short `fd31109`，"Field Type System"）
- **最近 5 条提交**：

```
fd31109 Field Type System
ec94719 feat(pattern): L3 wave CapIR projection for ledger/document-flow/snapshot/multi-company
120459c 逻辑编排计划
16d9300 test+docs: 补齐 assignment 直接测试（M1-T5）+ 清理 registry 豁免过期条目 + README 实现进度表同步
0974c7f test: 提交 field-security GDPR compliance 场景测试（M2-T6 交付物，此前遗漏）
```

- **`git status --short` 全文（17 条）**：

```
 M examples.sh
 M templates/vue/overlays/form.vue.jet
?? .codebuddy/
?? .github/
?? .workbuddy/
?? docs/PATTERN_PROGRESS.md
?? docs/class-diagram.mermaid
?? docs/examples/
?? docs/field-type-system.md
?? docs/patterns/p1-improvements-2026-08-26.md
?? docs/patterns/pattern-audit-2026-08-27.md
?? docs/patterns/pattern-check-2026-08-26.md
?? docs/patterns/pattern-review-production-2026-08-26.md
?? docs/planning/
?? docs/sequence-diagram.mermaid
?? examples/led-erp/
?? outputs/
```

- **已知未提交修改**：① `examples.sh`；② `templates/vue/overlays/form.vue.jet`（TDesign `@submit.prevent` 撞自定义事件修复，P0 遗留）。两者均不在 M1 改动清单内，**不碰**。
- **起点资产（untracked，M0 未提交，靠本文件补偿可追溯性）**：`examples/led-erp/`（11 实体旧样例，重要起点资产）、`docs/examples/led-erp/realsee-mapping.md`、`outputs/pattern-audit/`。
- **忽略规则**：`output/` 被 `.gitignore` 忽略 —— 编译产物不可提交，所有可追溯数据落 `docs/examples/led-erp-full/`。

### 2.2 realsee（参照仓，只读）

- **HEAD**：`f7b6552431dce7391b876619c96a228cdcee7021`（short `f7b6552`，"导出多语言的报价单"）
- 最近：`e3daf65 修正Dropdown 无选中项时可能存储为[null]问题` / `22d4e95 导出多语言的报价单`
- 本项目只做**只读参照**，禁止修改 realsee 仓。

## 3. 工具链版本

| 工具 | 版本 | 用途 | 备注 |
| --- | --- | --- | --- |
| Go | 1.26.4 darwin/arm64 | 编译器构建/测试/门禁 | `/usr/local/go/bin/go` |
| Node | 20.18.0 | Track B 前端构建 | managed：`/Users/edo/.workbuddy/binaries/node/versions/20.18.0/bin/node` |
| PHP | **本机无** | Track A/B 后端运行 | 走 Docker `php:8.4-cli`（本地已拉取）；**容器内需装 composer** |
| Composer | 本机无 | 依赖安装 | 容器内 `curl` 安装或用 composer 官方镜像 |
| MySQL | 8.0（镜像 `mysql:8.0`） | 两轨验收数据库 | `docker-compose.yml` 已内置；root/root，库 crm，用户 crm/crm |
| Docker | 有 | 容器化运行 | 已有 `php:8.4-cli` / `php:8.3-cli` / `php:latest` 镜像 |

**PHP 验证路径（两轨统一）**：`docker run --rm -v $PWD/...:/app -w /app php:8.4-cli bash`，容器内 `curl -sS https://getcomposer.org/installer | php` 后使用。

> 注（2026-10-08 环境锁定，后补）：上表与上条 PHP 验证路径为 M1-0 冻结时点的工具链记录，所引 `php:8.4-cli` / `php:latest` 及「容器内 curl 安装 composer」做法**均已废弃**。现一切容器验证只用白名单镜像 `scc-acceptance-php:8.4`（自带 Composer）与 `mysql:8.0`，`docker run` 一律带 `--pull=never`；镜像锁定规则见 `docs/planning/integrate-sc-mini/reports/image-env-audit-2026-10-08.md`。本注不改动上方原始记录。

## 4. M1 能力面基线承诺

- 能力面矩阵 18 项（C1–C18）的**两轨基线状态**见 `capability-matrix.md`，写代码前冻结。
- 业务规则权重预标（1/2/3）见 `capability-matrix.md` §4，在看实现之前标完。
- M1 冻结的能力集 = tier-A（crud / search / master-detail / lifecycle / ownership / rbac / lookup / validation / computed）。
- **M1 明确不做**（登记为 M2 计划，不计入 M1 分母）：软删（crud-behaviors）、树形（tree/nestedset）、审计（audit-log）、审批（approval）、单据流（document-flow）、导入导出、附件、报表、多租户数据范围（A-only 另行登记）。
- **A-only 隔离项**（只进 Track A，不进 BIR，计入模型外扩展分子）：Tenant、TenantCredit 授信、ModelList::applyRoleScope 数据范围、AutoCode 单号。M1 实际落地范围以 M1-4 验收为准。

## 5. 附注

- 本实验所有代码、模板、BIR、规约、报告均收在 software-compiler 仓内。
- 风险登记见方案 v2 §7（R1–R14）；M1 硬门槛见方案 v2 §5（10 条）。
- 中途如需回滚：`git checkout fd31109 -- <path>` 可恢复本快照对应的已跟踪文件；untracked 资产以本文件 §2.1 清单为凭。
