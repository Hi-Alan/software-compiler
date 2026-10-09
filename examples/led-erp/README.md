# examples/led-erp — LED 灯饰 B2B 分销（演示样例）

> 镜像真实项目 [`/Users/edo/Projects/realsee/`](../../../realsee)（LED 灯饰 B2B 分销 ERP）业务域，
> 用 software-compiler 的 Business IR 建模的可编译演示。目标不是 1:1 还原 realsee 的每个表，
> 而是用**当前 IR 可表达能力**呈现同域单据闭环，并尽量铺开已完善的 pattern。
>
> 追溯文档（realsee 表 → BIR 实体/字段 → pattern → 渲染边界 + CapIR 存活审计）：
> [`docs/examples/led-erp/realsee-mapping.md`](../../docs/examples/led-erp/realsee-mapping.md)。

## 领域叙事

11 个实体构成两条主轴：

- **主档**：经销商（Partner）/ 联系人（Linkman）/ 产品分类（ProductCategory，可树形）/ 产品（Product）。
- **销售闭环**：销售线索（Lead）→ 报价单（Quotation，头+行）→ 销售订单（SalesOrder，头+行，来自报价 source_quote）
  → 发货单（DeliveryOrder，仓储角色）→ 收款单（Receipt，财务角色）。

```text
Partner/Linkman ──► Lead ──► Quotation ──► SalesOrder ──► DeliveryOrder ──► Receipt
                  (线索)      (头+行)    (source_quote)    (warehouse)      (finance)
ProductCategory(树)/Product ──────────────────────────────────────────────────► 行引用
```

单据状态机（全部为已渲染 `lifecycle`，`POST /api/{res}/{id}/transitions/{action}`）：

| 单据 | 状态机 |
| --- | --- |
| Lead | `new → contacting → qualified → won \| lost` |
| Quotation | `draft → pending_approval → sent → won \| lost` |
| SalesOrder | `draft → confirmed → cancelled` |
| DeliveryOrder | `draft → delivering → delivered` |
| Receipt | `draft → confirmed` |

## 实体 × pattern 分配（当前 BIR 实际状态）

| # | 实体 | realsee 对应（近似） | 已渲染 pattern | tier-B（仅 CapIR 投影） |
| --- | --- | --- | --- | --- |
| 1 | Partner 经销商 | `Partner` / `DistributorLevel` | crud | crud-behaviors（soft_delete） |
| 2 | Linkman 联系人 | `PartnerLinkman` | crud | field-security（phone/email 限角色读取） |
| 3 | ProductCategory 分类 | `ProductCategory` | crud + lookup | tree（parent/children 自引用） |
| 4 | Product 产品 | `Product` | crud + validation(price>0) | — |
| 5 | Lead 销售线索 | `Lead` | crud + lifecycle + ownership + rbac | — |
| 6 | Quotation 报价单 | `Quotation` | crud + master-detail + lifecycle + ownership + rbac | approval + audit-log |
| 7 | QuotationLine 报价明细 | quotation 明细 | crud + master-detail + validation(qty>0) + computed(line_total) | — |
| 8 | SalesOrder 销售订单 | `SalesOrder`（明细 ≈ `c_order_detail`） | crud + master-detail + lifecycle + ownership + rbac | audit-log + document-flow |
| 9 | OrderLine 订单明细 | `c_order_detail` | crud + master-detail + computed(line_total) | — |
| 10 | DeliveryOrder 发货单 | `DeliveryOrder`（Box/Sku 行级简化） | crud + lifecycle + rbac(warehouse) | — |
| 11 | Receipt 收款单 | `Receipt`（`ReceiptDetail` 简化） | crud + lifecycle + rbac(finance) | — |

角色词汇（`User.role`）：`sales` / `general_manager` / `warehouse` / `finance`（`none` 用于 403 负例）。

## 编译与验收

前置：仓库根目录 `go run ./cmd/scc`（Go 1.26+）、Docker（MySQL 8 + PHP 8.4 + Node 22 镜像）。

```bash
# 1) 校验 + 编译（零诊断门禁）
go run ./cmd/scc validate examples/led-erp
go run ./cmd/scc compile examples/led-erp -o output/led-erp
#    中间产物：output/led-erp/ir/{capability,backend,frontend}.ir.yaml；diagnostics.json 应为 []

# 2) MySQL（docker-compose.yml：root/root，库 crm，用户 crm/crm）
docker compose up -d

# 3) 后端：composer install → migrate → 注入验收测试 → php artisan test
#    （白名单镜像 scc-acceptance-php:8.4，自带 Composer 与 bcmath/intl/zip；只需补装 migrate 用的 pdo_mysql）
docker run --rm --pull=never -v "$PWD/output/led-erp/backend":/app -w /app scc-acceptance-php:8.4 bash -lc '
  docker-php-source extract && docker-php-ext-install pdo_mysql && docker-php-source delete
  composer install --no-interaction --prefer-dist
  cp -n .env.example .env && php artisan key:generate --force
  export DB_CONNECTION=mysql DB_HOST=host.docker.internal DB_PORT=3306 DB_DATABASE=crm DB_USERNAME=crm DB_PASSWORD=crm
  php artisan migrate --force
  cp ../../../examples/led-erp/acceptance/GeneratedLedErpTest.php tests/Feature/GeneratedLedErpTest.php
  php artisan test   # 期望 3 passed / 96 assertions
'
# 注：cel-php（computed 运行时）需要 bcmath（bccomp）；测试走 phpunit.xml 的 sqlite :memory:。

# 4) 前端：typecheck + build（node:22 为前端构建链路的白名单外例外，本机已有该镜像；
#    PHP/MySQL 验证一律用白名单镜像，规则见 docs/planning/integrate-sc-mini/reports/image-env-audit-2026-10-08.md）
docker run --rm --pull=never -v "$PWD/output/led-erp/frontend":/app -w /app node:22 bash -lc \
  'npm ci && npm run typecheck && npm run build'
```

验收覆盖（`acceptance/GeneratedLedErpTest.php`，注入生成后端后执行）：
CRUD/search/reference/validation/computed、lifecycle（transition + 直改 state 422）、ownership（owner 自动落库 + 读隔离 + 403）、
rbac（四角色分离 + none 403）、lookup（哨兵禁删/禁改名 422）、master-detail（删头级联清明细，DB 断言）。

## 渲染边界（三分类速览）

1. **已渲染 + 硬断言**：crud / search / master-detail / lifecycle / ownership / rbac / lookup / computed / validation。
2. **tier-B 仅 CapIR 投影**（可编译、可投影、**不渲染进生成端**）：crud-behaviors、field-security、tree、approval、audit-log、document-flow。
   存活审计与证据行见 `docs/examples/led-erp/realsee-mapping.md` §5。
3. **表达局限 / 排除**：自动单号（sequence 未接线 → string 单号）、多规格×价格矩阵（→ integer 单基准价）、
   金额类型（integer 分/元近似）、多租户 tenant_id（org-scope/multi-company/ledger 排除）、媒体附件、
   发货 Box/Sku 行级、收款明细行、approval/audit/tree/document-flow 运行时语义。
