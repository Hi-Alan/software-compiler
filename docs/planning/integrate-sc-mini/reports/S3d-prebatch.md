# S3d 前置收尾批 — cap 验证条目、S3a 收尾实现、T12a 映射清尾

- **日期**：2026-10-09
- **执行人**：s3d-prebatch-agent
- **工作区**：`integrate/sc-mini`（分支 integrate/sc-mini，基线 `16ff033`）
- **范围**：清偿 S3d（管线切换，须 owner 人审）前置的三项欠账，使 owner 下一轮可以做人审切换决策。S3d 本身的切换动作不在本批范围。
- **SC 只读、PARENT 冻结**，全程未触碰。

## 0. 结论速览

- **任务 A（cap 对 targets.x6 条目）**：crm-cap 条目实跑全绿。前置清偿了 S4-B/S5-B 登记移交的 cap 模板三缺口（reporting/export/service），cap 对四类检查齐备：T1 `build_and_routes` + `service_contracts` + `typecheck_and_build`、T2 全部场景（crud_flow / metrics / export / 2 derived）、`t1.once_abi.crm-cap`。
- **任务 B（S3a 收尾实现批）**：S3a-5 §4 四条全部落地——14 项 CapIR 级探针、pending 按子能力拆分（validation）、KERN-017「声明未执行」warning 三族、pending 增删与源能力锁定。探针顺手抓到并修复两个从未编译过的死路径（validation 约束被 merge 整体丢弃；attachment 端点 resource/actions 违反合并代数）。
- **任务 C（T12a 映射清尾）**：§2.2 六行「未迁移（登记）」全部清尾——2 行闭合（go build/vet、metrics）、4 行显式再分派（WRN 文本→S6a、i18n→S6b、analytics→S7a/S7b、前端形状 grep→golden/契约已承担+残余归 S6a），无静默豁免。T12a.md §6 已加注记指向本报告终表。
- **硬闸门**：conformance T0 50/0；wire.x6 51/0；reporting.x6 77/0；service.x6 66/0；`go test -count=1 ./...` 全绿；targets.x6 最终复跑见 §4。

## 1. 提交列表

| # | commit | 内容 |
|---|---|---|
| A1 | `e2fc2b2` | feat(s3b-cap): reporting/export/service 到达 cap 目标对——laravel-cap 词汇表（aggregates/buckets/service paths）、registry（service 三 overlay + reporting/export 段）、六个 fragment 复制、controller/scc_api 接线、vue-cap StatsFetch/BreakdownFetch + stat-bar/breakdown-table 区域 |
| A2 | `f24dfbd` | feat(t12a): crm-cap targets.x6 条目 + once-abi golden + laravel-cap service_contracts verify |
| B | `9d29940` | feat(s3a-5): 探针 fixture 与测试、pending 拆分、AttachmentCapabilities 承载、merge 修复（attachment 端点 + validation 约束）、KERN-017、runV2 接线、code-mapping §3.1 |
| C | （本报告批） | T12a.md §6 清尾注记 + 本报告 + README 检查点（独立 docs commit） |

## 2. 任务 A：cap 对（laravel-cap / vue-cap）targets.x6 验证条目

### 2.1 前置：cap 模板三缺口清偿（A1）

T12a 交付的机制（target_verify/behavior/once ABI）就绪，但 `scc compile examples/crm --backend laravel-cap --frontend vue-cap --pipeline v2` 在改动前失败：`target laravel-cap declares no whole-query storage.aggregates entry for "count"`——crm 样例自 S4-B 起带 reporting 声明，cap 词汇表没跟上。这正式清偿 S4-B §7 / S5-B §8 登记的「cap 对 reporting/export/service 支持 → cap 模板后续批」移交。

按 cap 变体的既定规则（adds coverage, does not fork semantics），全部从 laravel.v2 / vue.v2 原样移植：

- **laravel-cap.v2**：`storage.aggregates`（7 agg，median 为 query 形态）与 `storage.buckets`（5 粒度 × sqlite/mysql）；service 三 overlay（contract / once+abi impl / provider）与 paths；`reporting:`/`export:` fragment 段；stats/breakdown/export 三个 method fragment 复制；controller 的 `HasReporting` DB use-line；scc_api 的 ReportingRoutes/ExportRoutes 段（apiResource 之前，复用 S4-B 防遮蔽形态）。
- **vue-cap.v2**：api.ts 的 StatsFetch/BreakdownFetch（path 取 wire sources）；list 页 stats 卡片与 breakdown 表区域（cap chrome 保持：i18n、分页控件、DialogPlugin）。

证伪（先红后绿）：改动前编译失败于 aggregates 缺失（红）→ 改动后编译通过，产物实证：`routes/scc_api.php` 含 `visits/stats`、两条 breakdown、`visits/export` 路由；VisitController 4 个方法（stats + 2 breakdown + export）；service 三件套（Generated/SyncErpOrderContract.php、Services/SyncErpOrder.php、Providers/SccServiceProvider.php）；前端 `api/visits.ts` 三个 fetch、VisitList.vue stat-bar/bd-section。

### 2.2 条目与实跑（A2）

`conformance/targets.yaml` 新增 `crm-cap` 条目（crm 样例 + laravel-cap/vue-cap + verify_targets 双侧 + scenarios + once_abi + required）。once-abi golden：先以 Go 程序实测提取（entry = service_impl/sync_erp_order，与 plain 对逐字节相同——同一 TIR 投影过通用驱动），落盘 `conformance/goldens/targets/crm-cap.once-abi.json` + `TestCrmCapOnceAbiGolden`（golden 同时被 go test 守护）。laravel-cap 补 `service_contracts` verify（与 laravel.v2 逐字相同——cap 渲染同一 service 产物，契约漂移须同样可见）。

首轮全量实跑（`scc conformance --extension targets.x6`，Docker 现有镜像实跑）：

```
T0 compiler: 50 passed, 0 skipped
T1 target static: 11 passed, 0 skipped
T2 behavior: 13 passed, 0 skipped
```

crm-cap 条目明细（含 service_contracts 的最终复跑见 §4）：

| 检查 | 结果 |
|---|---|
| `t1.target_verify.crm-cap.laravel-cap.build_and_routes` | ✓ |
| `t1.target_verify.crm-cap.laravel-cap.service_contracts` | ✓（A2 增补后复跑） |
| `t1.target_verify.crm-cap.vue-cap.typecheck_and_build` | ✓（npm ci + vue-tsc + Vite） |
| `t2.behavior.crm-cap.crm_crud_flow` | ✓ |
| `t2.behavior.crm-cap.crm_metrics_windows` | ✓（窗口恒等式/scope 过滤/补零守恒跑在 cap 后端） |
| `t2.behavior.crm-cap.crm_export_projection` | ✓（CSV 列集/过滤/body_absent） |
| `t2.behavior.crm-cap.derived.customer` / `derived.contact` | ✓ |
| `t1.once_abi.crm-cap` | ✓ |

golden 证伪：缺失→红；篡改 `ERP_UNAVAILABLE`→`ERP_TAMPERED`→drift 红；恢复→绿。

## 3. 任务 B：S3a 收尾实现批

### 3.1 完整清单与逐项处置（开列自 S3a-5 §2/§3/§4 + closure 报告 §5）

判定口径：**S3a 范围** = S3a-5 §4 四条代码工作（探针/拆分/强语义阻断/锁定）；**v1 等价点名项**（00-decisions §12：transition 路由、直接改状态拒绝、分页 envelope、CEL、关系、权限、复合类型契约、field-security 授权、lifecycle terminal/field_rules、write_only/sensitive）逐项核对——**全部已由 S3a-1..4 + S3b + S3c + T12a 场景交付**（lifecycle.yaml / validation.yaml / composite.yaml / crud_flow.yaml / smoke 派生的 AuthTrimmed absent），本批无新增欠账。

| # | 项（S3a-5 §2） | 处置 | 去向 |
|---|---|---|---|
| 1 | notification | 探针锁定投影（Watch/Events/Rules 进 CapIR）；`pattern:notification` pending 保持 | Z01（未来专题，未批准） |
| 2 | audit-log | 探针锁定投影；pending 保持 | Z02 |
| 3 | approval | 探针锁定投影（含 freeze_rules）；**FreezeRules 升级 KERN-017 warning**（参数级强语义）；`pattern:approval` pending 保持（步骤/候选人/决策执行） | S5b 承接 ActionGuard 最小合取；Z03 |
| 4 | sequence | 探针锁定投影；pending 保持 | Z04 |
| 5 | snapshot | 探针锁定投影（on_state/captures）；pending 保持 | Z05（Action effect 触发，不提前实现） |
| 6 | ledger | 探针锁定投影；pending 保持；Receipt hook 仍归 S5/S5b（D5） | Z06 |
| 7 | import-export | export 半边已由 S5-B 交付（不在 pending）；`import-export:import` pending 保持 | Z07（import 半边） |
| 8 | reporting | 已由 S4-B 交付（batchPatterns 消费）；探针 fixture 不声明（避免与本批无关的 reporting 样例噪声） | 闭合 |
| 9 | assignment | 探针锁定投影；pending 保持 | Z08 |
| 10 | stakeholder | 探针锁定投影；pending 保持 | Z09 |
| 11 | webhook | 探针锁定投影（endpoints/allowed events）；pending 保持 | Z10 |
| 12 | validation | **pending 拆分**：`pattern:validation` 删除；五类伪 CEL（is unique / => / matchesRegex）→ `validation:legacy-expressions`；Constraints 承载修复（见 3.2）；Validatable 投影保留无消费扩展点 | Z11（五类表达式语法/语义修复） |
| 13 | attachment | 探针锁定投影（**新增 AttachmentCapabilities 承载**）；`pattern:attachment` pending 保持（端点已复制 ≠ 文件行为）；**配置族升级 KERN-017** | Z12（文件存储专题） |
| 14 | permission-propagation | 探针锁定（validation-only 路径：sources/via/direction 校验经 fixture 实跑）；`pattern:permission-propagation` pending 保持 | Z13 |

S3a-5 §3 转入项核对（全部已有落点，无需新代码）：`lifecycle:transition-guards`（collectPending，tr.Guard 非空触发）✓；`field-security:storage/profile`（collectPending）✓，其中 storage 的 encrypt_at_rest 本批升级 KERN-017；mask Default/Reveal 已由 S3a-3 承载 ✓；`org-scope:role-predicate` / `sharing:predicate`（authz.go rowGrant 内登记）✓；`ownership:required-owner-decision`（pending 保持——merge 丢 RequiredOwner 的修复需动共享 CapIR 产物与 v1 golden，**属 owner 裁决点**，见 §6）✓；`multi-company:cross_partition`（pending 保持）✓。

### 3.2 实现（B 批 commit `9d29940`）

1. **探针**（§4 条 1）：`internal/compile/testdata/v2capabilities/` 声明 12 个 pending pattern + field-security storage 于单宿主（含 plain 对照实体）；`capabilities_probe_test.go` 断言 CapIR 各段投影、backend pending 精确列表（15 项）、KERN-017 恰 3 条且各点名一族。
2. **pending 拆分**（条 2）：`collectPending` 对 validation 特判——`hasLegacyValidationExpressions`（Kind=="validation" 且表达式含 is unique/matchesRegex/=>）→ `validation:legacy-expressions`；纯承载不 pend。BIR 声明的 constraints 用作者自己的 kind 且过 expression.Check，不受影响。
3. **强语义阻断**（条 3）：新码 **KERN-017**（warning，active，code-mapping §3.1 登记）。`lower.DeclaredButUnexecuted(cap)` 报三族：approval FreezeRules、FieldGrants[].Storage.EncryptAtRest、Attachment 配置；runV2 在 Lower 成功后追加，warning 不中断编译。判据（代码注释+映射表）：参数级强语义（作者声明了具体运行时行为期望），区别于整 pattern pending（pending 列表承担）。
4. **锁定**（条 4）：pending 精确列表断言 + `TestCapabilitiesProbeDeclarationDelta`（删 attachment+validation 声明 → pending 恰减两项、attachment warning 消失、其余不动）+ `TestRegistryStillCarriesAllPatterns`（27 个 pattern 名单，源能力未删除）+ 既有 v2 IR golden 继续锁六个样例的 pending。
5. **CapIR 承载补齐**：`AttachmentCapabilities`（StorageBackend/MaxFileSizeBytes/FileTypes/AccessInheritance/ThumbnailGeneration/VirusScan）；attachment.go Expand 投影（默认值应用后）；merge 单值 first-claimant + PAT-CONFLICT-001。

### 3.3 探针抓到的两个死路径（本批修复）

1. **attachment 声明从未通过合并**：端点 Resource 用 `attachments`/`attachment`/`attachment_preview`，违反 merge 的 host-entity 校验（PAT-INV-001）；Actions 用 HTTP 动词（POST/GET），越出 action 闭集。任何 attachment 声明在改动前必然编译失败——无 fixture 曾声明过，路径死而不自知。修复：Resource 用宿主名（子资源形状在 path，与 lifecycle transition 路由同构）、Actions 用 create/get。
2. **validation 约束被 merge 整体丢弃**：Expand 返回的 Constraints 在 capabilityMerger 无合并路径——validation pattern 的规则（含伪 CEL）根本到不了 CapIR。修复：按 (kind, field, expression) 去重累积。这同时是拆分的前提：lower 由此才看得到 legacy 表达式。

### 3.4 证伪记录

| # | 主张 | 证伪方式 | 结果 |
|---|---|---|---|
| B-1 | attachment 配置进 CapIR | fixture 在承载/端点修复前编译失败（PAT-INV-001） | 红→绿，capability.ir.yaml 出现 attachment 段（s3/max_file_size_bytes=20971520/2 types） |
| B-2 | validation 约束到达 CapIR | 修复前 capability IR 无 Kind=validation 规则、pending 无 validation:legacy-expressions | 修复后两者出现 |
| B-3 | KERN-017 接线有效 | 注释掉 runV2 的追加行重跑探针 | expected 3 KERN-017, got 0 → 红；恢复 → 绿 |
| B-4 | cap once-abi golden | 缺文件→红；篡改错误码→drift 红；恢复→绿 | 见 §2.2 |
| B-5 | cap 编译（任务 A 前置） | 改动前 aggregates 缺失编译失败 | 红→绿（§2.1） |

## 4. 验收输出摘要

| 命令 | 结果 |
|---|---|
| `go build -o /tmp/scc-wt ./cmd/scc` | 成功 |
| `/tmp/scc-wt conformance` | T0 50/0，exit 0 |
| `/tmp/scc-wt conformance --extension wire.x6` | 51/0 |
| `/tmp/scc-wt conformance --extension reporting.x6` | 77/0 |
| `/tmp/scc-wt conformance --extension service.x6` | 66/0 |
| `/tmp/scc-wt conformance --extension targets.x6` | 首轮（A2 前）T0 50 / T1 11 / T2 13，0 skipped；**最终复跑（含 service_contracts）**：T0 50 / T1 12 / T2 13，0 skipped，exit 0 |
| `go test -count=1 ./...` | 全绿（含新增 capabilities_probe / onceabi_crmcap） |

容器纪律：全部使用本机现有镜像（`scc-acceptance-php:8.4`），未 pull/build 新镜像；composer `--no-dev`。

## 5. 任务 C：T12a 映射终表（run.sh 每步 → 新检查名或去向）

原表来源：T12a 报告 §2.1/§2.2/§2.3。本批清尾聚焦「未迁移（登记）」行；已闭合行维持原判。

| run.sh 步骤 | 原状态 | **终表处置** | 去向 |
|---|---|---|---|
| 1/9 `scc compile` + 产物存在性 | 已闭合 | targets.x6 条目编译 + T1 verify | — |
| 1/9 WRN-005/006/007 编译日志点名 | 未迁移（登记） | **显式再分派 → S6a** | 父项目映射 PAT-WARN-004 / PAT-WARN-005 / KERN-026 实测均未实现（codes.go 未注册、全库零触发点）。触发依赖 presentation 交互面（filter-bar / 视图消费声明），归 S6a 呈现批实现 warning 时落地；验证形态届时为 conformance 的 positive_patch expectCodes（warning 断言），不再迁日志文本 grep。v2 侧「warning 有编号不静默」的形态已由本批 KERN-017 建立 |
| 1/9 i18n 重编不覆盖语料 + I18N-002 | 未迁移（登记） | **显式再分派 → S6b** | 实测六个样例均无 i18n 声明（零消费者）；「重编不覆盖」的等价机制是 once（S2b 已交付），语料是否 once 化由 S6b RFC 裁决 |
| 1.5 IR golden（normalize diff） | 已闭合 | once ABI golden + TestV2IRGolden（v2 IR 三件套逐字节） | — |
| 2/9 `go build/vet` 生成后端 | 未迁移（登记） | **已闭合** | v2 laravel 产物无 Go 工具链；构建完整性等价物 = `t1.target_verify.*.build_and_routes`（composer install/key/migrate/route:list）。「产物可编译」断言语义由 T1 全绿承担，无需 Go 工具链 |
| 2/9 analyticspub / sessionanalytics / skill 断言 | 未迁移（登记） | **显式再分派 → S7a/S7b** | 实测 v2 样例无 analytics 声明（能力缺口非验证缺口）；analytics 编译归 S7a、PHP 运行时归 S7b；skill 是 mini-crm 专属声明 |
| 2.5 once ABI golden | 已闭合 | `once: abi: read_shape` + service_signature + canonical JSON golden（本批扩至 cap 对） | — |
| 2b-1a 键集 == wire 闭集 | 已闭合 | T2 keyset 断言（`wire.read_shapes.*`） | — |
| 2b-2 字段可见性三档 | 已闭合 | 行为层 `{absent}` / AuthTrimmed 派生断言 | — |
| 3/9 前端静态断言（文件存在/grep） | 部分未迁移 | **拆解：构建半已闭合，形状半显式改判** | 构建完整性 = vue verify（typecheck_and_build）。细粒度模板形状 grep 不迁移：v2 的「只能有意变更」语义由 Frontend IR golden（T0）+ wire 契约（api.ts path 取 wire sources，TestWireIsReadOnly）承担——文本 grep 断言是 v1 骨架专属。呈现形状（blocks/emphasis 等）的断言归 S6a/S3c-PS 消费批 |
| 3.5 `npm install && npm run build` | 已闭合 | vue.v2 / vue-cap verify | — |
| 4/9 启动后端 + /healthz | 已闭合 | T2 `runtime:` prepare/start/ready_url | — |
| 5/9 六个 action kind 全链路 | 已闭合 | T2 场景（crud_flow + 派生 smoke） | — |
| 6/9 度量口径/窗口偏移 + 6.5 分组分析 | 未迁移（登记）→ **已闭合（S4-B）** | `t2.behavior.crm.crm_metrics_windows`（窗口恒等式/恒等分布/scope 过滤/补零守恒）+ reporting.x6 27 负例 + 双方言 SQL golden 26/26；本批 cap 对同场景亦绿 | — |
| 7/9 服务端强制校验 422 | 已闭合 | T2 validation 场景 | — |
| 7/9 手写文件不被覆盖（sha256 往返） | 已闭合 | once ABI golden + S5-B T1 契约变化双通道检出 | — |
| 7.5 负例编译 | 已闭合 | T0 50 + wire.x6 51 + reporting.x6 77 + service.x6 66 | — |
| `--dev` 持久后端 + Vite | 不适用 | 开发辅助，非验证 | — |
| assertions.baseline 下界闸门 | 已闭合 | runner 分层计数即基线 | — |
| led-erp AcceptanceM1/Otc（v2 双轨） | 已闭合 | acceptance.sh --pipeline v2 + T12a §4 seed tenant 修复 | — |

净结果：**「未迁移（登记）」六行全部清零**——两行闭合（go build/vet 由 T1 verify 承担；metrics 由 S4-B 承担）、四行显式再分派（S6a/S6b/S7a/S7b，各附实测依据）。T12a.md §6 已更新注记指向本表。

## 6. S3d 人审输入（供 owner 做切换决策）

### 6.1 三项欠账清偿后的闸门状态

| S3d 闸门（README 切换规则） | 状态 |
|---|---|
| T12a 四套 target 必需 T1/T2 实际执行 | ✅ 四套全覆盖：laravel（3 条目）、vue-tdesign（crm.typecheck_and_build）、laravel-cap（crm-cap.build_and_routes + service_contracts）、vue-cap（crm-cap.typecheck_and_build） |
| skipped 为零 | ✅ targets.x6 最终复跑 T0 50 / T1 12 / T2 13，0 skipped，exit 0 |
| 已交付新增能力不回归 | ✅ reporting.x6 77/0、service.x6 66/0、wire.x6 51/0、T0 50/0、go test 全量绿 |
| 原 PHP acceptance 全部实际执行 | 🔴 **不满足（2026-10-10 实测更正，取代原「M1 8/10 + OTC 4/5、125 条断言实际执行」记录）**。真实形态：M1 **7/10 通过、3 失败**（RB-02/SR-01/SR-02）；OTC **3/5 通过、2 失败**（RC-02/DF-02）。双轨对照确认 5 个场景 v1 全绿而 v2 失败，其中 **DF-02 经复核撤销**（v2 行为正确、spec 断言写错）⇒ **有效回归 4 项**。证据：`reports/evidence/v{1,2}-led-erp-{m1,otc}.spec-report.json` |
| S3a 收尾实现批 | ✅ 本批交付（探针/拆分/KERN-017/锁定） |
| T12a 映射「未迁移」项 | ✅ 清零（终表 §5） |
| 切换前保存 SHA 与 v1/v2 快照、改名删除后逐字节一致 | ⏳ 属 S3d 任务本体动作 |

### 6.2 仍挡在 S3d 前的事项（owner 裁决点）

1. **v1 能力缺口的阻断判定**：SR-01/SR-02（多字段 keywords 与 filter/sort）与 RC-02（received_cents 累加）在原 PHP acceptance 上失败。属已登记缺口（S3b 模板批/S5/S5b），非本批引入。owner 须裁决：按切换规则严格字面等待闭合，还是接受登记缺口先行切换（v1 侧这些行为仍可用，双管线并存）。

   > **🔴 2026-10-10 18:2x 实质更正（本条以下内容取代上段）**
   >
   > 原记录「M1 8/10 + OTC 4/5、125 条断言实际执行」**不成立**，成因有二：
   > ① `shared/acceptance/RunnerEngine.php` 的 `specRunAll` 在**首个失败场景即 `throw $e`**，
   > 后续场景从未执行；且 `SPEC_REPORT` 写在循环**之后**，失败时根本不生成报告文件
   > ——即「拿不到分母」是机制性的，不是记录疏忽。
   > ② 汇总数字把**从未执行的场景计入了分子**。
   >
   > **更正后的真实数字（容器内实跑，`scc-acceptance-php:8.4`，`--pull=never`）**：
   >
   > | spec | 通过 | 失败 | 失败场景 |
   > |---|---|---|---|
   > | M1 | **7/10** | 3 | RB-02、SR-01、SR-02 |
   > | OTC | **3/5** | 2 | RC-02、DF-02 |
   >
   > **双轨对照（v1 baseline 同 spec 实跑）—— 5 项为 v2 回归，非 2 项**：
   >
   > | 场景 | v1 | v2 | 判定 | 失败断言（实测 detail） |
   > |---|---|---|---|---|
   > | RB-02 | pass | **fail** | 🔴 v2 回归 | `hack` 期望 403 实得 **422**（授权判定被校验遮蔽） |
   > | SR-01 | pass | **fail** | 🔴 v2 回归 | `k1` 不应含 $p2 实含 —— search 未生效 |
   > | SR-02 | pass | **fail** | 🔴 v2 回归 | `f1` 不应含 $p2 实含 —— filter/sort 未生效 |
   > | RC-02 | pass | **fail** | 🔴 v2 回归 | `received_cents` 期望 3000 实得 **NULL** |
   > | DF-02 | pass | fail | ⚠️ **已撤销，非回归** | 写入侧完整、`partner_id`=5 正确落库；读取侧按 L4 输出逻辑名 `partner`（无 `partner_id` 键）⇒ **spec 断言用了 v1 的泄漏拼写** |
   > | RB-03 | **fail** | pass | ✅ v2 修好了 v1 的失败 | v1 `list_all` 不含 $ob（manager 数据范围缺陷） |
   > | 其余 9 项 | pass | pass | 两轨同态 | — |
   >
   > ⇒ **有效回归 4 项**（RB-02/SR-01/SR-02/RC-02）。
   >
   > ⚠️ **RB-02 是本次新发现的回归，原表从未登记**。
   > **DF-02 已撤销**（`reports/DF-02-diagnosis.md`）：`resource.php.jet:27-33` 刻意分离
   > 「线上键」与「存储列」（L4 契约设计），v1 因show 直吐裸 Eloquent 模型
   > （`baselines/.../DeliveryOrderController.php:67-76`）而把存储拼写泄漏成线上拼写。
   > ⇒ **v2 行为正确，应修 spec 键名**（须同步 v1 副本）。
   > 证据：`reports/evidence/v2-led-erp-{m1,otc}.spec-report.json`、`v1-*`（含逐场景 detail）。
   >
   > ⚠️ 「125 条断言」这个数字**无处可溯**：yaml 实测断言总数 m1=19、otc=7（全跑完也只 26 条），
   > 而 `php artisan test` 报的是 PHPUnit assertion 计数（含框架内部断言），与业务断言不是同一口径。
   >
   > ⚠️ SR-01/SR-02 的根因应升级表述：**L4契约已声明 `filter/sort/sort_dir`**
   > （`internal/compile/testdata/v2ir/led-erp/data.projection.yaml:27-33`），
   > 但 `templates/laravel.v2/overlays/methods/list.php.jet:1-13` 只渲染单字段 `search`
   > +硬编码 `orderByDesc('id')`，**零 filter、零 sort** ⇒ **契约声明了、模板没实现**，
   > 不是「未声明的新增能力」。
2. **ownership:required-owner-decision 的 merge 丢字段**（S3a-5 §3）：修复需动共享 CapIR 产物与 v1 golden，需独立前半段修复批批准。当前以显式 pending 呈现，不静默。
3. **KERN-015/016 号位 drift**（code-mapping §4.2 两行映射指向未注册号位；实测 reference target 校验发 KERN-003）：是否回填注册或修正映射行，待裁决。
4. **Z01–Z13 专题**：全部保持 pending + 探针锁定，不因本批扩大实现范围。

## 7. 未完成项 / 再分派登记

| 项 | 去向 |
|---|---|
| PAT-WARN-004/005、KERN-026 的实现（WRN-005/006/007 等价物） | S6a |
| i18n 验证（I18N-002、语料不覆盖） | S6b |
| analytics 验证（analyticspub/sessionanalytics 等价物） | S7a/S7b |
| 呈现形状断言（v1 前端 grep 残余语义） | S6a（PS/DP 完整呈现消费批） |
| SR-01/SR-02（多字段查询面） | S3b 模板批收尾 / S5 |
| RC-02（received_cents 累加） | S5/S5b（声明式累计 effect） |
| **RB-02（403→422，授权被校验遮蔽）** | **新增登记，待归属**（疑似 S5b action 六环 / S3b 校验顺序） |
| ~~**DF-02（derive 丢失 partner_id）**~~ | **已撤销**（2026-10-10 复核）：非能力缺失，spec 断言键名须由 `partner_id` 改为 `partner`，须同步 v1 副本 |
| KERN-017 触发面扩展（notification 投递规则、sequence 掩码、snapshot 捕获、ledger 桶、webhook 投递等参数级候选） | 探针锁定下按需扩展，不预留死号 |
| `validateFileTypes` 死代码（attachment.go：定义未调用） | Z12 文件专题时接线（file_types 的 MIME 形状校验），当前以 PAT-ATT 族校验 storage_backend/size 为界 |
| ownership merge 丢 RequiredOwner/OwnershipTarget | 独立前半段修复批（owner 裁决） |

## 8. 发现（任务外）

1. **KERN-015/016 号位 drift**（见 §6.2.3）：code-mapping §4.2 的 BIR-013/BIR-021 映射行指向从未注册的号位；实测 `internal/bir/validate.go` 的 reference target 校验发 KERN-003。已在 code-mapping §3.1 登记。
2. **attachment 的 `validateFileTypes` 从未接线**：定义存在、零调用。属 Z12 范围，本批不激活（避免无消费者的新校验路径），已登记。
3. **sc-mini run.sh 的 `has` 断言族**（WRN 日志点名）本质是「v1 编译器 warning 的文本断言」——父项目对 warning 的形态是编号诊断（本批 KERN-017 即其 v2 范例），迁移路径应是 conformance 的 expectCodes 断言而非日志 grep。已在终表写明。
4. **本机 sed -i '' 间歇失败**（"No such file or directory" 于 zsh）：改用 perl -pi -e 完成同等编辑，无结论影响。

## 9. 停止条件核查

- 必读文档与任务描述无矛盾；T12a「S5-B.md」实为仓库根 `reports/S5-B.md`（非 docs/planning 下），已读。
- 未动「不做」范围：S3d 切换本身、S5b Action effects、S7a CEL→SQL 均未触碰。
- 容器纪律全程遵守（现有镜像、--no-dev、无 pull/build）。
- 无同一失败两次无进展（attachment 的三次编译失败各前进一格：reciprocal relation → PAT-INV-001 → action 闭集 → 绿）。
