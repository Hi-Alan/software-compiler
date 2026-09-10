# LED-ERP 双轨对照 — M1 差异报告（diff-m1.md）

> 归属：`docs/examples/led-erp-full/` ｜ 阶段：M1-9 ｜ 依据：方案 v2（`radiant-forging-einstein-s8H_IME1.md`）
> 冻结基线：`freeze.md`（software-compiler @ fd31109 / realsee @ f7b6552，均只读参照）
> 数据文件：`reports/acceptance.a.json`（Track A）· `reports/acceptance.b.json`（Track B）
> 登记表：`business-rules-registry.yaml`（分母）· `out-of-model-registry.yaml`（分子）

---

## 1. 对照口径（P1/P2/P3 摘要）

- **P1 自洽优先**：跨轨 HTTP 形状（列表协议、响应信封、认证方式）**不参与**等价判定；各轨内部贯通一致即可。
- **P2 能力面对齐**：跨轨唯一强制对齐 = `capability-matrix.md` §3.3 的 18 项能力清单（C1–C18）。
- **P3 规约唯一真相**：`shared/acceptance/led-erp-m1.yaml`（10 场景×权重，只描述业务状态）。
- **传输适配器纪律**（§3.6）：RunnerEngine（协议无关编排）+ CompilerDialect（Track B REST）/ RealseeDialect（Track A POST+`@`body）；两方言全部方法 ≤ 20 行、只做 URL/方法映射、请求体组装与响应字段提取（复核表见 §8）。

## 2. 验收结果矩阵（M1-5/M1-9，双轨最新产物树）

| case_id | 权重 | 场景 | Track A | Track B | A(ms) | B(ms) |
| --- | --- | --- | --- | --- | --- | --- |
| SO-01 | 3 | 订单草稿→审核，行金额 computed 自洽 | ✅ pass | ✅ pass | 79 | 67 |
| QA-01 | 3 | 主子表级联删除 | ✅ pass | ✅ pass | 8 | 8 |
| RB-01 | 3 | 仅 manager 可审核；sales 越权 403 | ✅ pass | ✅ pass | 8 | 5 |
| RB-02 | 2 | ownership：他人单据修改 403 | ✅ pass | ✅ pass | 5 | 4 |
| RB-03 | 2 | ownership 列表数据范围 | ✅ pass | ✅ pass | 12 | 6 |
| SR-01 | 2 | 多字段关键词搜索 | ✅ pass | ✅ pass | 7 | 2 |
| SR-02 | 1 | 字段过滤 + 白名单排序 | ✅ pass | ✅ pass | 5 | 1 |
| VL-01 | 3 | 必填校验 422 | ✅ pass | ✅ pass | 2 | 2 |
| VL-02 | 3 | 行数量为正 422 | ✅ pass | ✅ pass | 3 | 3 |
| CM-01 | 3 | computed 只读 422 | ✅ pass | ✅ pass | 3 | 3 |

- **逐 case_id 状态一致率 = 10/10（100%）**；assertion 总数 A=88 / B=89。
- ⚠️ QA-01 在 Track B 多计 1 条框架内部断言（B=Laravel 12 / A=Laravel 11；场景级 seed/action/assert 分发经插桩逐分支核对**完全一致**，两轨均 pass）→ 记为**观测噪声**，不计入能力差异，也不进入 §6 分子分母。

## 3. 能力面逐项对照（C1–C18，M1 目标 vs 两轨最终态）

| # | 能力 | M1 目标 | Track A 落地 | Track B 落地 | 判定 |
| --- | --- | --- | --- | --- | --- |
| C1 | 多字段关键词搜索 | 多字段 | `$searchFields`（name/code/phone/region） | list 模板多字段 OR where | ✅ |
| C2 | 字段过滤 | eq/in 子集 | `allowFilter` + `@filter` 三元组 | filterable 白名单（逻辑字段→列） | ✅ |
| C3 | 白名单排序 | 白名单 | `allowSortBy` + `@sort` | sortable 白名单 + sort_dir | ✅ |
| C4 | 可指定分页 | size≤100 | `allowPageSize[]` | per_page（1..100 钳制） | ✅ |
| C5 | 关联预加载 | 白名单 with | `allowWith` + `@with` | with 白名单（belongsTo） | ✅ |
| C6 | 字段投影 | ⛔ M2 | — | — | 不入分母 |
| C7 | 状态机 | 持平 | transitions + allowedFrom（四/三态） | transition 端点 match 全表 | ✅ |
| C8 | 主子表 | 持平 | m_ 头行 + cascade FK | master-detail 渲染 | ✅ |
| C9 | 计算字段 | 持平 | booted 行小计 + prohibited | CelEvaluator computed | ✅ |
| C10 | 校验 | 持平 | FormRequest rules | 生成 Request + CEL assertConstraint | ✅（BR-09 unique 除外，见 §6） |
| C11 | 字典/枚举 | 持平 | ProductCategory lookup | lookup extension 渲染 | ✅ |
| C12 | 角色×动作授权 | **生成 Policy** | Bouncer + PolicyBase 四层 | 生成 Policy + authorizeRecord | ✅ |
| C13 | 声明式业务条件授权 | Policy 算子子集 | **M1-4 决策**：状态门下沉 transition allowedFrom（abilityLogic 算子 M2 解禁） | 同左（状态门承担） | ✅（口径收缩并记录） |
| C14 | 归属/Owner | 持平 | owner data-role + applyRoleScope | principal + scopeRead | ✅ |
| C15 | 认证 | Sanctum 自洽 | Fortify 会话 + Sanctum（SPA 同域） | Sanctum token（独立前端） | ✅（实践差异） |
| C16 | 统一错误/401 拦截 | skeleton | axios 拦截（A 前端） | http.ts Bearer + 401 跳 login | ✅ |
| C17 | 状态管理/i18n | skeleton | Pinia + vue-i18n（js 版） | Pinia + vue-i18n（ts 版） | ✅ |
| C18 | 路由守卫 | requiresAuth + 能力守卫 | 三级守卫（js 版） | 路由守卫（ts 版） | ✅ |

**结论**：18 项中 17 项入 M1 口径全部达标；C6 按冻结降 M2。跨轨未发现「Track B 缺失而 Track A 具备」的 M1 能力面缺口（唯一例外 = BR-09 唯一约束，见 §6）。

## 4. Divergence 归因清单（逐条分类）

| # | 差异 | 类别 | 归因与证据 |
| --- | --- | --- | --- |
| D-1 | Track B 早期编译产物：FieldMaps ⊉ validation 写集（create 丢 master-detail 父引用 FK 映射） | **编译器自洽性缺陷（已修复）** | M1-5 修复 `internal/render/pipeline/crud_backend_vm.go`（FieldMaps 补写集内引用映射）；修复后双轨验收才可能绿灯。属「能力缺失—编译器侧—已闭环」，不计残留。 |
| D-2 | Track B 早期编译产物：资源形状 ⊉ 声明状态/引用（lifecycle state 与父引用不入 fillable，store 静默丢弃 `state=draft`） | **编译器自洽性缺陷（已修复）** | M1-5 修复 `internal/pass/lower.go`（第二循环放宽至 enum+reference）；与 D-1 同批闭环。 |
| D-3 | BR-09 Partner code 唯一约束：Track A 手写 `unique:m_partner,code`；Track B 产物无 unique（BIR 字段与 constraints 均无 unique 语义，唯一性仅存于 backend.ir 列级） | **能力缺失（模型表达能力缺口）→ 计分子** | `out-of-model-registry.yaml` BR-09（weight 2）。M2 候选：BIR 增 `unique` 约束语义。 |
| D-4 | A-only 四项（Tenant / TenantCredit / applyRoleScope / AutoCode）：Track A 手写、不进 BIR | **能力面外扩展（单轨）→ 计分子（扩展点）** | freeze.md §4 预登记；`out-of-model-registry.yaml` A-1..A-4（4 点）。 |
| D-5 | 列表协议 POST + `@`body（`_method=GET`）vs REST GET + query | 工程实践差异 | P2/D9 各轨自洽；等价性由同一 spec 经两方言跑通证明（§2）。 |
| D-6 | 响应信封 `{message,status,data,abilities,meta,error}` / `record` 顶层 vs Laravel Resource | 工程实践差异 | P1；Runner 只读业务字段（`data.*`），不依赖信封。 |
| D-7 | 认证：cookie 会话（A）vs Bearer token（B） | 工程实践差异 | C15 各轨自洽；RB/VL 语义经 actingAs/token 两路径均成立。 |
| D-8 | 前端形态：A = realsee `defineComponent+setup()+reactive()`+js；B = `<script setup>`+ts+独立工程 | 工程实践差异 | P2（§3.5⑤）；两轨 `vite build` 均绿（A 131 模块；B vue-tsc+vite ✅）。 |
| D-9 | 表名/列名命名（`m_` 前缀 vs 无前缀；`partner_id` vs 逻辑 `partner` 引用） | 工程实践差异 | spec 词表经方言 `specFkMap`/`specResourcePath` 翻译；业务等价。 |
| D-10 | Laravel 11 vs 12、PHPUnit 同版本下 QA-01 断言计数 +1 | 观测噪声 | §2 ⚠️ 注；场景级插桩逐分支一致，不计缺陷。 |

**分类统计**：能力缺失 = 2（D-1/D-2，均已修复闭环）+ 1（D-3，分子）；能力面外 = 1（D-4）；工程实践差异 = 5（D-5..D-9，P2 不计缺陷）；观测噪声 = 1（D-10）。

## 5. 稳定性·确定性（命题①）

- 同一 `business.ir.yaml` 连续编译 **20 次**（每轮全新输出目录 `--backend laravel-cap --frontend vue-cap`），按方案 §M1-9 排除清单（vendor/node_modules/storage 缓存/bootstrap cache/.env）计算产物树 sha256：
- **20/20 哈希一致**：`a6f991889bb183994b97d6e0ec2dbb325830b090a56fddff6fb2ed2d03803e49` → **一致率 100%**。
- 复现：`go run ./cmd/scc compile examples/led-erp-full -o /tmp/ledhx --backend laravel-cap --frontend vue-cap && cd /tmp/ledhx && find . -type f <排除清单> -print0 | sort -z | xargs -0 sha256sum | sha256sum`

## 6. 表达力·模型外扩展占比（命题③，单项目观测）

- **分母**（`business-rules-registry.yaml`）：BR-01..18 逐条合计 **41**。
  > 勘误：capability-matrix.md §4 注记「合计 39」为笔误（表内 18 行实为 w3×8=24 + w2×7=14 + w1×3=3 = 41）。
- 分子（BR 权重口径）：
  - BR-09 unique（weight **2**）→ 模型外（Track A 手写；BIR 无 unique 语义，Track B 产物无该能力）。
- 分子（A-only 扩展点，与 BR 权重隔离）：Tenant / TenantCredit / applyRoleScope / AutoCode = **4 点**。
- **观测值**：BR 口径 分子/分母 = **2/41 ≈ 4.9%**（A-only 4 点另计；均不含任何代码行数或纯格式差异）。
- 解释边界遵守：①分母≠代码行数；②纯格式差异零计入（§4 D-5..D-9 全部只登记不计数）；③未实现的 deferred 规则（BR-02/07/08/17/18，权重 14）既不入分子也不虚增分母——分子只记「确实手写实现」的缺口。
- **本命题为单项目观测值**：不能证真（VALIDATION.md §3），回写理论文档时须保留此限定。

## 7. M1 硬门槛核对（方案 v2 §5，10 条全绿）

| # | 门槛 | 结果 |
| --- | --- | --- |
| 1 | `scc validate examples/led-erp-full` 零诊断 | ✅ |
| 2 | compile 后 `diagnostics.json == []` | ✅（最新产物树复核 `[]`） |
| 3 | `go test ./...` 全绿 | ✅（含六道 pattern 门禁） |
| 4 | Track A `php artisan test` 全绿 | ✅ **45 passed / 263 assertions**（含共享规约 + Realsee 方言） |
| 5 | Track B 注入共享规约全绿 | ✅ **1 passed / 89 assertions**（共享规约 + Compiler 方言，最新产物树） |
| 6 | acceptance.a/b 逐 case_id 一致 | ✅ 10/10；差异 100% 归因（§2/D-10） |
| 7 | 两轨前端构建 | ✅ A `vite build`（131 模块）；B `vue-tsc -b && vite build` |
| 8 | 20 次重编译哈希一致率 | ✅ **100%**（§5） |
| 9 | 分子不含代码行数；纯格式零计入 | ✅（§6 + 复核声明） |
| 10 | 方言方法 ≤20 行且无业务判断 | ✅ 全部方法 2..16 行；仅 URL/方法/字段名翻译与响应提取（CompilerDialect 14 方法 / RealseeDialect 16 方法复核通过） |

> ⚠️ 门禁 7 复验说明（2026-09-04）：当日对 Track B 前端做同树复验构建时，本地 npm broker 策略硬阻塞（`CODEBUDDY_BROKER_DENY: Brokered host mkdir requires an available runtime file rule`，/tmp 与 output 两路径、含沙箱外均失败）。门禁 7 的 B 轨证据来自此前完整 `npm ci` + `vue-tsc -b && vite build` 绿跑；该绿跑产物与当前产物树同源（编译确定性 20/20 哈希一致 + 期间 `templates/{laravel-cap,vue-cap}` 与 Go 渲染层零改动），判定证据有效。属环境基础设施限制，非代码问题。

## 8. 失败样本与排除理由

- 场景失败：**0**。deferred（未实现/未入断言）规则：BR-02（头合计聚合，R7 关联）、BR-07（至少 1 行，M2 头行一致性）、BR-08（草稿态限改删，C13 算子 M2 解禁）、BR-17（自动单号，sequence M3）、BR-18（行默认单价联动，前端 M2 行编辑页）。以上全部两轨同口径，**不构成跨轨差异**。
- 排除理由均登记：模型表达能力边界（R7/R6/§6）或 M2/M3 排期，非实现失误。

## 9. 结论与下一步

**M1 三个可交付命题**：确定性 100% 达成；双轨能力面对齐 + 共享规约 10/10 达成（含 2 个编译器自洽性缺陷被验收实验暴露并修复的实证价值）；表达力占比观测值 2/41（≈4.9%）+ A-only 4 点，口径与冻结一致。

**下一步（M2）**：① 修 `merge.go` 白名单（R6）；② `decimal/money` 上 computed 解禁评估（R7，BR-02）；③ tier-B 渲染化首推 `crud-behaviors`（软删）；④ 规约扩 M2 场景（含 quotation 转移动作上共享断言，闭合 BR-05 双轨断言覆盖）；⑤ 评估 BIR 增 unique 约束语义（闭合 BR-09 分子项）；⑥ `docs/patterns/README.md` 机器校验块同步。M1 结束建议补一次 git 提交（R9）。

## 附注：复现命令

```bash
# 编译与校验
go run ./cmd/scc validate examples/led-erp-full
go run ./cmd/scc compile examples/led-erp-full -o output/led-erp-full --backend laravel-cap --frontend vue-cap
# 双轨验收（容器 php-run 挂载仓库根 /repo；Track B 需先注入 tests/Acceptance + composer install）
docker exec -u $(id -u) php-run sh -c 'cd /repo/baselines/led-erp-handwritten && SPEC_REPORT=/repo/docs/examples/led-erp-full/reports/acceptance.a.json php artisan test --filter=AcceptanceM1ATest'
docker exec -u $(id -u) php-run sh -c 'cd /repo/output/led-erp-full/backend && SPEC_REPORT=/repo/docs/examples/led-erp-full/reports/acceptance.b.json php artisan test --filter=AcceptanceM1Test'
```
