# R44 只读取证：S3d 切换闸门 dossier（批次代号 `r44-s3d-gate`）

- **日期**：2026-10-14
- **执行**：只读取证 agent（`r44-s3d-gate`）
- **工作区**：`integrate/sc-mini`，开工 `HEAD = e4fc36c`（详见 §7）
- **允许写入**：仅本文件。未产生任何提交；未触碰 `internal/conformance/targetlayer.go`（工作区 `M`，兄弟会话在途）。
- **取证纪律**：所有 `文件:行号` 用 `git show HEAD:<file> | grep -n` / `/usr/bin/grep` 实测（⛔ 不读工作区行号）；否定性结论已做双手段复验或明确标注未穷举。

---

## §0 结论速览

**S3d 现在能不能切？——「能切，但切换裁决点已不是闸门」。**

`S3d-prebatch.md` §6 列出的 4 个 owner 裁决点，其 as-of（`2026-10-09`）之后仓库发生了**数十个批次**，其中至少 12 个 commit 直接改写了 §6 的结论。**逐条复核结果：3 个已过期（附反证）、1 个按设计保持。** 因此 prebatch §6 已**不能作为当前人审输入**。

阻塞项清单（每条给状态 + 证据锚点）：

| # | 阻塞项 | 状态 | 证据锚点 |
|---|---|---|---|
| B1 | prebatch §6.2-1「4 项有效 v2 回归（RB-02/SR-01/SR-02/RC-02）阻断切换」 | 🟢 **已过期**（4 项全部转绿） | SR-01/02：`1edcf9c`（2026-10-10）+ `8c49c72`；RB-02：`b18c741`（2026-10-11）；RC-02：`92fce5c`（2026-10-11）。见 §1.1 |
| B2 | prebatch §6.2-2「ownership merge 丢字段」 | 🟢 **已过期**（字段已到达 IR） | `internal/capir/types.go:514-515`、`internal/pattern/merge.go:209-242`、`internal/compile/v2_authz_test.go:143-150`（已由 `0511476`+`4168f76` 修复）。见 §1.2 |
| B3 | prebatch §6.2-3「KERN-015/016 号位 drift」 | 🟢 **已过期**（drift 归零） | `docs/planning/integrate-sc-mini/code-mapping.md:62`（逐字「号位 drift 已归零（code-drift 批，2026-10-11）」）；`:104`（BIR-013 → 暂不迁移）、`:112`（BIR-021 → KERN-003）。⚠️ **同族新号位 `KERN-023/024/025` 仍待 owner**（`:79`，见 §1.3） |
| B4 | prebatch §6.2-4「Z01–Z13 专题」 | 🟡 **仍然成立**（按设计保持 pending，**不阻断**） | `PROGRESS.md:139`「维持 pending，不因切换扩大范围」；探针 `internal/compile/capabilities_probe_test.go` 断言 pending 精确 15 项。见 §1.4 |
| B5 | **时序约束**：analytics 轨词汇表锚点依赖 `templates/*.v2/target.v2.yaml` | 🔴 **未解决**（切换前置条件） | `PROGRESS.md:4562`（§62.1）逐字：「`R44-3`（analytics 语料…）**必须排在 S3d 改名动作之前**」。见 §2.4 |
| B6 | **工作区在途**：`internal/conformance/targetlayer.go` 为兄弟会话 `M` | 🔴 **未解决** | `git status --porcelain` 实测：` M internal/conformance/targetlayer.go`（本批不得触碰）。见 §6 |
| B7 | **切换动作本身的放行** | 🟡 owner 已于 `2026-10-14` 裁定「下批优先 S3d 切换本体」 | `PROGRESS.md:4548-4552`（§62）。这是「放行信号」，但按任务书原文「规模中。动手前先请人确认」，切换批仍需在一次人审中确认 §3 的动作清单与 §3 的分批计划 |

**一句话**：prebatch §6 的 4 个裁决点中，**前 3 项已被 2026-10-10~11 的修复批实质闭合、第 4 项按设计保持**；当前真正的闸门是 **B5（时序）+ B6（在途文件）+ B7（切换动作的显式确认）**，而不是「v1 能力缺口」。

> **结论强度声明**：以上基于静态阅读 + `git log`/`git show` 溯源 + 仓库内既有 `spec-report.json` 实跑证据（§1.1）。**未重跑**任何 acceptance / conformance（本批纯只读，且任务禁止全量回归）。「4 项回归已闭合」的证据链**引自仓库内报告与 evidence JSON**（已在 §1.1 逐条给出出处），非本 agent 独立实跑复现。

---

## §1 4 个裁决点的逐条现状复核

复核方法：先读 `S3d-prebatch.md:156-221`（§6），再对每条做 (a) 复核提交、(b) 当前实体状态（`git show HEAD:<file>|grep -n` 实测）、(c) 判定。

### §1.1 裁决点 1：v1 能力缺口的阻断判定（SR-01/SR-02/RC-02 + RB-02）

**(a) 复核提交**（`git merge-base --is-ancestor <c> HEAD` 全部为真，均为 HEAD 祖先）：

| 提交 | 时间 | 内容 |
|---|---|---|
| `1edcf9c` | 2026-10-10 20:35 | `fix(s3b): laravel.v2 list 端点补齐白名单 filter/sort/多字段搜索` |
| `8c49c72` | 2026-10-10 20:48 | `fix(s3d): 补 cap 分区注入的 ValidationException import 判据`（含 `keywords`/`search` 收敛） |
| `6402737` | 2026-10-10 21:00 | RB-02 第一步（ring 2 入参面并入 required） |
| `b18c741` | 2026-10-11 01:14 | `fix(rfc-0020): ownership 身份半边归 ring 1，越权访问返回 403` |
| `92fce5c` | 2026-10-11 07:38 | `feat(rfc-0021): 声明式累计 effect，RC-02 转绿` |

**(b) 当前实体状态（版本锚点，`git show HEAD:` 实测）**：

1. **SR-01/SR-02 的原定性锚点「模板零 filter、零 sort」已被反证。** prebatch 与 `S3d-decision-1` 均称 `templates/laravel.v2/overlays/methods/list.php.jet:1-13` 只渲染单字段 `search` + 硬编码 `orderByDesc('id')`。实测 `git show HEAD:templates/laravel.v2/overlays/methods/list.php.jet` 现含：
   - `:4-25` **C1 multi-field keyword search**（`SearchColumns` 白名单多列）
   - `:27-41` **C2 whitelist field filter**（`QueryMaps`，`filter[...]=v1,v2`）
   - `:43-51` **C3 whitelist sort**（`sort=`/`sort_dir=`，缺省回落 `orderByDesc('id')`）
   - 该模板由 `1edcf9c` 追加（`git log --follow` 实测三笔：`8c49c72`/`1edcf9c`/`14b44f7`）。
2. **契约侧锚点仍成立**：`internal/compile/testdata/v2ir/led-erp/data.projection.yaml:27-33` 仍为 `query_keys: [filter, page, page_size, search, sort, sort_dir]`（实测）。即「契约声明了、模板没实现」——**现状是模板已照契约补齐**。
3. **实跑证据（仓库内）**：`docs/planning/integrate-sc-mini/reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json`（`generated_at 2026-10-11T02:18:49`）摘要 `{"total":10,"executed":10,"passed":9,"failed":1,"failed_ids":["RB-02"]}`，其中 `SR-01`/`SR-02` 均 `status:pass`。**RB-02 此时仍红**（422/403）。
4. **RB-02 的最终转绿证据**：`PROGRESS.md:140`（§3.2 #10）逐字「RC-02/RB-02/SR-01/SR-02 四项回归分别由 `92fce5c`/`b18c741`/`6402737`/`8c49c72` 闭合，GAP-006 全闭合，双轨 acceptance `8 通过 0 失败 0 skipped` EXIT=0」。`S3D-PROGRESS.md:728-744`（§10.5）记录 `rc02-impl` 的 lead 独立实跑：plain 与 cap 均 `5 通过, 0 失败, 0 skipped`。

**(c) 判定**：**已过期（附反证）**。prebatch §6.2-1 的两条子结论**均被推翻**：
- 「SR-01/SR-02 未实现」⇒ 被 `1edcf9c` 实现（模板 `:4-51` 三块齐备）。
- 「RB-02 新发现、待归属」⇒ 被 `b18c741` 修复（RFC-0020 方案 A，越权回 403）。
- 「RC-02 需新增 effect 累加算子」⇒ 被 `92fce5c` 实现（RFC-0021）。

> ⚠️ prebatch §6.2-1 的「🔴 2026-10-10 18:2x 实质更正」段本身也**只对到 2026-10-10**——它在写「有效回归 4 项」时，其后 24 小时内 4 项全部闭合。

### §1.2 裁决点 2：`ownership:required-owner-decision` 的 merge 丢字段

**(a) 复核提交**：`0511476`（2026-10-11 20:03，`fix(pattern): carry the ownership decision through the p...`）+ `4168f76`（2026-10-11 20:06，两份 CapIR golden 补字段）。

**(b) 当前实体状态（`git show HEAD:` 实测）**：
- `internal/capir/types.go:514` `RequiredOwner bool`、`:515` `OwnershipTarget string`（字段在）。
- `internal/pattern/merge.go:209-242`：`OwnershipField` 块内（`:209-214`）与 `OwnershipTarget`/`RequiredOwner` 块（`:226-242`）**均携带并对冲突 fail-closed**（`:232-239` 返回 `m.conflict(...)`）——**不再丢弃**。
- `internal/compile/v2_authz_test.go:143-150`：断言已反转为**期望字段到达 IR**（`:143` `ep.Permissions.RequiredOwner == nil` 视为失败、`:149` `OwnershipTarget != "Group"` 视为失败）。prebatch §3.1 所述「断言它们**到不了 IR**」的旧形态**已不存在**。

**(c) 判定**：**已过期（附反证）**。prebatch §6.2-2 的「修复需动共享 CapIR 产物与 v1 golden，需独立前半段修复批批准」——**该独立批已执行完毕**（`0511476`+`4168f76`），且 `PROGRESS.md:140` 记录「6 份 v2 golden + 2 份 CapIR golden 已 regen 且逐行归因零漂移」。

### §1.3 裁决点 3：`KERN-015/016` 号位 drift

**(a) 复核提交**：`43e1ed7`（2026-10-11 09:01）+ `64cefab`（2026-10-11 09:33），批量均 `docs(diagnostic): 号位 drift 归零`。

**(b) 当前实体状态（`git show HEAD:` / 工作区实测 code-mapping）**：
- `code-mapping.md:62` 逐字：「**号位 drift 已归零（code-drift 批，2026-10-11）**……八个号位均未注册，故两批均不新增任何注册项」。
- `:104` BIR-013 → 「暂不迁移」（理由：父项目 `bir.Entity` 无 `role` 字段，闭集不可表达）。
- `:112` BIR-021 → 「映射 `KERN-003`」（语义已由 `internal/bir/validate.go` 表达；该文件 `:367`/`:374` 等处确有 `KERN-003` "reference target not found"，实测）。
- **⚠️ 新发现（同族）**：`code-mapping.md:79` 逐字「`BIR-033`/`034`/`035` → `KERN-023`/`024`/`025`……**三行仍待 owner 在「注册为 Reserved」与「同样改暂不迁移」之间定调**——本批未触碰」。这是**同一号位 drift 家族的残留**，prebatch §6.2-3 未涵盖（当时只提 015/016）。

**(c) 判定**：**已过期（附反证）**——prebatch §6.2-3 的 015/016 两行已处置。**但需向 owner 补报**：同族 `KERN-023/024/025` 三相仍悬（`code-mapping.md:79`），且 `PROGRESS.md` 的 R5 建议表（`:1052`）将其列为「owner 定调」项。**此项与 S3d 切换无因果关系**（不阻断切换），但属切换前的未决登记。

### §1.4 裁决点 4：`Z01–Z13` 专题保持 pending

**(a) 复核提交**：未发现改动该结论的提交（`git log` 未见触及 Z01–Z13 归属的实现批）。

**(b) 当前实体状态**：
- `PROGRESS.md:139`（§3.2 #9）：「维持 pending，不因切换扩大范围。探针已锁：`internal/compile/capabilities_probe_test.go` 的 `wantProbePending` 断言 pending **精确 15 项**（本轮已复核在位）。`pattern:*` 类属 S5b/S6a 承接的新增能力」。
- prebatch §6.2-4 的表述与此一致。

**(c) 判定**：**仍然成立**（且明确为**不阻断切换**）。这是唯一一条未被后续批次推翻的裁决点。

---

## §2 切换本体（改名 / 删除）的精确动作清单

> 规则来源：`tasks/S3d-pipeline-cutover.md`（§「切换快照与恢复」`:22-27`、§「目标」`:39-49`、§「验收」`:51-55`）与 `README.md:110`（§「切换规则」）、`:108`（§「双管线规则」）。
> ⚠️ 纪律：`grep -l` 的文件级命中**不等于被消费**。下面每条给出**消费点性质**（代码 / 注释 / 报错字符串 / 发现逻辑）与 `文件:行号`。

### §2.1 必须改名的路径全集

| # | 当前形态 | 目标形态 | 命中/存在数 | 消费点（性质 + `文件:行号`） |
|---|---|---|---|---|
| R1 | `templates/{laravel,laravel-cap,vue,vue-cap,gin}.v2/`（5 个目录） | `templates/{同名}/`（去掉 `.v2`） | 5 目录（实测 `find templates -maxdepth 1 -type d`） | **发现逻辑（代码）**：`internal/render/v2/discover.go:29` `strings.HasSuffix(d.Name(), ".v2")`；`:14-21` 注释说明该后缀与 v1 发现分离 |
| R2 | `templates/<t>/target.v2.yaml`（5 个文件） | `templates/<t>/target.yaml` | 5 文件（实测 `find templates -name 'target*.yaml'`：5 个 `.v2` + 4 个 v1 `target.yaml`） | **发现逻辑（代码）**：`internal/render/v2/target.go:60` `const manifestName = "target.v2.yaml"`；`internal/conformance/action_vocab.go:141,455,481` 硬编码 `<target>.v2` + `target.v2.yaml` 拼路径（**代码消费**）；另 `conformance/targets.yaml` / `scripts/lib/v2-acceptance-prepare.sh` / `scripts/acceptance.sh` 字面命中（**配置消费**，待逐点复核） |
| R3 | `internal/render/v2/`（包 `v2`） | `internal/render/`（与 v1 同名槽位合并）——⚠️ **与 v1 `internal/render/pipeline` 的删除耦合**，须先删后并 | 1 目录；**import 者（非测试）11 个** | `internal/render/overlay_registry.go`、`internal/compile/compile.go`、`cmd/scc/analytics.go`、`internal/conformance/{action_vocab,targetruntime,targetlayer,analytics_artifacts,actions,scenario,onceabi}.go`（实测 `grep -rl 'internal/render/v2'`） |
| R4 | `internal/tir2/`（包 `tir2`） | `internal/tir/`（任务书原文「`tir2 → tir`」）——⚠️ **移除 v1 `internal/tir` 后同名槽位** | 1 目录；**import 者（非测试）29 个**（实测含 `internal/lower/*`×10、`internal/render/v2/*`×15、`internal/compile/compile.go`、`internal/projection/wire/wire.go`、`internal/conformance/{action_vocab,closedset,derived}.go`、`cmd/scc/main.go`） | 代码 import（大量）；`internal/render/v2/go.go:5`、`php.go:5`、`js.go:6` 注释提及目录名（**注释**，非消费） |
| R5 | CLI 开关 `--pipeline v1\|v2`（默认已是 v2） | 删除该参数 | — | **代码**：`internal/compile/compile.go:88-101`（`opts.Pipeline==""` → `PipelineV2`；`case PipelineV1` / `case PipelineV2` / `default` 报错）；**帮助文本**：`cmd/scc/main.go:227` `[--pipeline name] … [--pipeline v1\|v2]`（**报错/帮助字符串**） |
| R6 | 函数 `runV2` / 类型 `PipelineV1`/`PipelineV2` | 规范化命名（删除 v1 分支后 `runV2` 即唯一管线） | — | **代码**：`internal/compile/compile.go:98`（`return runV2(opts)`）、`:239`（定义）；`PipelineV1`/`PipelineV2` 常量（`compile.go:89,92,94`）；**测试/注释**多处提及 `runV2`（`internal/compile/v2_ir_test.go:119-122` 等，属测试辅助函数名） |
| R7 | IR 产物名 `backend.ir.v2.yaml` / `frontend.ir.v2.yaml` | `backend.ir.yaml` / `frontend.ir.yaml`——⚠️ **须与 v1 同名产物消失对齐，否则 golden 冲突** | 全仓 **40 个 `.go` 文件含 `.v2`**（实测 `grep -rl '\.v2' --include=*.go | wc -l`），其中**非测试 16 个** | **代码（写）**：`internal/compile/compile.go:383-388`；**代码（读/golden）**：`internal/conformance/runner.go:180,184,322,…`（十余处）、`internal/compile/v2_ir_test.go:50`、`internal/conformance/v2_conformance_golden_test.go:65` 等 |

**R7 待办提示**：`.v2` 后缀同时用于**目录名**、**manifest 名**、**IR 产物名**三类。三者删除时机不同：目录/manifest 在「改名」批；IR 产物名涉及 **golden 目录全量重命名**（`internal/compile/testdata/v2ir/**`、`conformance/goldens/**` 等），应属**独立改名批**并逐字节对照（任务书 `:26`「改名删除后逐字节比较」）。**本 dossier 未穷举 golden 目录清单**——属未覆盖项（§6）。

### §2.2 必须删除的 v1 资产

> ⚠️ **任务书表述校正**：S3d 任务书 `:44-46` 列「删除 v1：旧 `internal/tir`…、`internal/pass/lower.go` 及其附属、`internal/render/pipeline` 中的 v1 驱动、v1 模板目录」。**注意区分两对同名字面**（实测澄清）：
> - ✅ **v1 lowering = `internal/pass/lower.go`**；**`internal/lower/` 是 v2 的 lowering 包（保留）**（`S3a-1` 交付，`README.md:129`）。
> - ⚠️ `internal/pass/` **不是全 v1**：`normalize.go`/`expand.go`/`relations.go` 等是**双管线共享的前半段**（`compile.go:226-228` 注释「runV2 executes… the shared front half — Normalize, relation validation, Pattern expansion」）。**只删 v1 专属的 `lower.go` 及其 v1 附属**，不能整包删。

| # | v1 资产 | 还有谁在引用（实测计数 / 消费点） |
|---|---|---|
| D1 | `internal/render/pipeline/`（v1 驱动，实测 22 个文件） | **import 者（非测试）5 个**：`internal/pass/naming.go`、`internal/render/v2/discover.go`（仅注释提及 v1 发现）、`internal/render/v2/target.go`、`internal/compile/compile.go`、`internal/naming/naming.go`；另有 `internal/conformance/closedset_v2_mechanism_test.go` 与自身的 11 个 `_test.go`（实测 `grep -rl 'internal/render/pipeline'`） |
| D2 | `internal/pass/lower.go` 及其 v1 附属 | 属 `internal/pass/`（26 文件）中 v1 专属部分；引用面见 `internal/tir` 的 import 者（D4）。**精确附属清单未逐文件穷举**（见 §6） |
| D3 | `internal/tir/`（v1 的 Tir，实测**仅 `types.go` 1 个文件**，已被 v2 `tir2` 取代） | **import 者（实测 28 个）**：`internal/pass/{multicompany_lower,documentflow_lower,lower,field_expand}*.go`、`internal/render/pipeline/*`×8、`internal/render/registry.go`、`internal/compile/{compile,x6_test}.go`、`internal/presentation/spec.go`、`internal/conformance/{negativepatch,traceability_test}.go` 等 |
| D4 | v1 模板目录 `templates/{laravel,laravel-cap,vue,vue-cap}/`（各含 `overlays`+`skeleton`+`target.yaml`，实测 4 目录） | v1 发现逻辑 `internal/render/pipeline/discover.go`；`cmd/scc/main.go` 的 v1 分支。**注意**：`gin.v2` 对应无 v1 `gin` 目录（v2-only），故 v1 模板目录为 4 个而非 5 个 |
| D5 | `baselines/`（v1 手写 baseline，实测存在 `baselines/led-erp-handwritten/**`） | acceptance 双轨对照轨（`shared/acceptance/` 的 runner 对 v1 副本）；`reports/evidence/v1-*.json` 引用。**是否随 S3d 删除需 owner 定**——它是**双轨对照的 v1 参照物**，删掉后「v1 侧实跑对照」能力消失（见 §5 代价表） |

**⚠️ D3 的连带风险**：`internal/presentation/spec.go` 与 `internal/projection/psdriven.go` 引 `internal/tir`/`internal/pass`——这些是 **S3c 已交付的 L3/L4 呈现链**，若其实现依赖 v1 `tir` 类型，删除会波及**已交付能力**。**本 dossier 未验证 `presentation`/`projection` 对 `internal/tir` 的依赖是否为 v1 专属**（见 §6 未覆盖项）——这是**切换批动手前必须落回代码核实的头号风险点**。

### §2.3 单列：`templates/*.v2/target.v2.yaml` 是 analytics 轨词汇表的宿主

> ⚠️ **任务书路径校正**：任务书称 `internal/analytics/analytics_artifacts.go` 的 `const artifactTargetName`。**实测该文件不存在于 `internal/analytics/`**；实际位置是 **`internal/conformance/analytics_artifacts.go`**（实测 `find . -name analytics_artifacts.go` 唯一命中）。

**事实链（`git show HEAD` / `grep -n` 实测）**：

1. `internal/conformance/analytics_artifacts.go:59` `const artifactTargetName = "laravel"` —— 值是**target ID（manifest 的 `name` 字段）**，**不是目录名**（`templates/laravel.v2/target.v2.yaml:18` `name: laravel`；该文件 `:10-16` 注释明说「The target ID is `name` below, never the directory name」）。
2. `:197-206` `artifactTarget(templatesDir)`：调用 `render2.DiscoverBackends(templatesDir)`（`internal/render/v2/discover.go:46`），在返回 map 里按 `"laravel"` 取后端，并断言它 `Storage.Aggregates` 非空。
3. `internal/analytics/sqlgen.go` 消费该 target 的词汇表（`Storage.Aggregates`/`Storage.Buckets`/`key_cast` 等）——**经 target 结构体，不经路径字面**（消费者实测：`internal/analytics/sqlgen.go`、`internal/conformance/analytics_artifacts.go`）。

**受影响的具体文件与行号**：

| 受影响点 | 性质 | 说明 |
|---|---|---|
| `internal/render/v2/discover.go:29` | **代码（发现逻辑）** | 依赖 `.v2` 后缀筛选目录；改名后 `templates/laravel` 不再匹配 ⇒ **`DiscoverBackends` 找不到 `laravel`** ⇒ `analytics_artifacts.go:197-206` 报错「pinned to target "laravel", which is not a backend」 |
| `internal/render/v2/target.go:60` | **代码（manifest 名）** | `manifestName = "target.v2.yaml"`；改名后须读 `target.yaml` |
| `internal/conformance/analytics_artifacts.go:59,197-206` | **代码（词汇表宿主解析）** | `artifactTargetName="laravel"` 的值**安全**（ID 不变），但其**解析路径**随 R1/R2 变 |
| `internal/conformance/action_vocab.go:141,455,481` | **代码（字面拼路径）** | 硬编码 `<target>.v2` + `target.v2.yaml`——改名后**必然失效**（**已确认的代码消费点**） |
| `conformance/targets.yaml`、`scripts/lib/v2-acceptance-prepare.sh`、`scripts/acceptance.sh` | **配置（待逐点复核）** | 字面命中 `laravel.v2`/`target.v2`（实测 `grep -rln` 三文件）；**未逐行读取确认是否真消费**（见 §6） |

**结论**：改名的 **ID 语义不变**（`name: laravel` 不随目录名变），但 **5 处代码消费点**（`discover.go:29`、`target.go:60`、`action_vocab.go:141/455/481`）**必然失效**，且 `analytics_artifacts.go` 的词汇表宿主解析链**经 `DiscoverBackends` 间接受损**。这与 `PROGRESS.md:4562`（§62.1）「一旦执行切换，analytics 轨的全部词汇表锚点路径失效」**互相印证**。

### §2.4 时序约束的落地含义

`PROGRESS.md:4562` 逐字：「S3d 切换本体含「`target.v2.yaml` 落回 `target.yaml`、`templates/*.v2` 改名」⇒ 一旦执行切换，analytics 轨的全部词汇表锚点路径失效。⇒ `R44-3`（analytics 语料，触及 `templates/laravel.v2/target.v2.yaml` 的消费面）**必须排在 S3d 改名动作之前**。」

⇒ **切换批的前置**：`R44-3`（analytics 语料批）先落地；否则切换会同时打断 analytics 轨的锚点与其在途语料。**本 dossier 未核实 `R44-3` 的当前状态**（见 §6）。

---

## §3 A→B→C 分批切换计划

> README `:110`「切换规则」+ S3d 任务书 `:31`「矩阵 pending 的既有行为阻断切换；S4/S5b/S7 新增能力 pending 不阻断」+ `PROGRESS.md`（本项目纪律「不得一次删完」的等效要求：`S3D-PROGRESS.md:210` 等反复出现「先补 → 条目才可加」的顺序纪律）。
> **域划分要求**：三批必须是**严格划分**（无交集、无空档）。下面按**风险递减**排序（先动影响面最小的命名层，后动删除层）。

### 批 A：命名规范化（只改名 + 全局修正 import；不删任何 v1）

- **域**：`templates/*.v2/` → `templates/*/`；`target.v2.yaml` → `target.yaml`；`internal/render/v2/discover.go:29` 后缀判据；`internal/render/v2/target.go:60` manifestName；`internal/conformance/action_vocab.go:141,455,481` 路径拼接。
- ⚠️ **本批不能改 `internal/tir2`→`tir` / `internal/render/v2`→`render`**——那些槽位**当前被 v1 占用**（`internal/tir`、`internal/render/pipeline`），须等批 C 删除后才能并名。
- **验收判据**：
  - `bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` → exit 0（改名后 import 全部可解析）。
  - `regress.sh conformance targets.x6` → PASS，且**分层计数与改名前三文件的计数逐数一致**（T0/T1/T2）。
  - `regress.sh conformance analytics.x6` → PASS（验证 §2.3 的词汇表宿主链未被改名打断）。
  - **逐字节**：改名前后对同一素材重生成产物，`backend.ir.v2.yaml`/`frontend.ir.v2.yaml`/`data.projection.yaml` 逐字节一致（任务书 `:26`）。若 IR **产物名**也在本批改（R7），则需先建 golden 目录重命名批并逐字节对照。
- **回滚点**：`git revert` 批 A 的提交（纯改名，可逆）。

### 批 B：CLI 与默认管线收敛（删参数，不删实现）

- **域**：`internal/compile/compile.go:88-101`（删 `case PipelineV1`/`default`，`opts.Pipeline` 字段与常量）、`cmd/scc/main.go:227` help 文本。**保留** v1 实现（`pass/lower.go`、`render/pipeline`）但不再可达。
- **验收判据**：
  - `regress.sh build` exit 0；`go vet ./...`（仅改动文件）无新增。
  - `scc compile <sample> --pipeline v1` 应报「unknown flag」（预期行为改变——须在报告中登记）。
  - `scc compile <sample>` 默认仍走 v2，产物与批 A 逐字节一致。
- **回滚点**：批 B 的提交 revert。
- **依赖**：批 A（默认已是 v2，`compile.go:88-90`，本批只是删掉 v1 入口）。

### 批 C：删除 v1 资产（不可由批 A/B 覆盖的删除）

- **域**：D1 `internal/render/pipeline/`、D2 `internal/pass/lower.go` 及 v1 附属、D3 `internal/tir/`（`types.go`）、D4 v1 模板目录（4 个）；**并名** `internal/tir2`→`internal/tir`、`internal/render/v2`→`internal/render`（⚠️ 仅在 D1/D3 删除后可并）。
- ⚠️ **D5 `baselines/` 是否删除单列**：它是 acceptance **双轨对照的 v1 参照物**（`S3D-PROGRESS.md:213-220` 记录双轨 spec 已分叉）。删除后「v1 侧实跑对照」不可再执行 ⇒ 属 **owner 裁决点**（并入 §5）。
- **验收判据**：
  - `regress.sh build` / `go vet ./...` exit 0。
  - 任务书 `:53`：`grep -rn "pipeline v1|tir2|\.v2" <WT> --type go` 无命中（⚠️ 该判据的精确正则在实施时以任务书为准；本 dossier 实测当前非测试 `.go` 含 `.v2` 者 **16 个**，见 §2.1 R7）。
  - `regress.sh conformance` 全扩展（`analytics.x6`/`actions.x6`/`presentation.x6`/`reporting.x6`/`service.x6`/`targets.x6`/`wire.x6`）逐数不降、0 skipped。
  - `go test -count=1 ./...` 无**新增失败**（按 S0 测试名清单核对，任务书 `:54`）。
  - 删除前后各样例 v2 产物逐字节一致（任务书 `:55`）。
- **回滚点**：批 C 为**破坏性删除**——回滚须用**批 C 前的完整提交 SHA** 在新 worktree 建恢复分支（任务书 `:27`「不使用破坏性 reset」）；已完成任务的产物用验证过的快照恢复。
- **依赖**：批 A（IR/模板命名已定）+ 批 B（v1 入口已断）；**且 `R44-3` 必须先于批 A 的改名动作**（§2.4 时序约束）。

### 批间依赖与空档检查

- A → B → C 串行（B 依赖 A 的命名；C 依赖 A+B）。
- **划分完整性核对**：A 管「命名」，B 管「入口」，C 管「删除 + 并名」。**`baselines/`（D5）与 `KERN-023/024/025`（§1.3）不在 A/B/C 任何批内**——须 owner 单独认领（否则是「无人认领的空档」）。
- ⛔ 三批**均不得**触碰 `internal/conformance/targetlayer.go`（兄弟会话在途，§6）。

---

## §4 与另两条工作流的关系

### §4.1 Target 通用性审计 42 处违例的 v1/v2 归属

**出处**：`reports/target-genericity-audit-2026-10-13.md`（总报告，合并去重后 **42 处**：阻塞 6 / 重要 18 / 次要 18，存疑 4，按设计 9）；分报告 A（core，4）、B（pattern，8）、C（render+templates，31）。

**按 v1/v2 归属（据总报告 §0 与 `:19`、`:177`）**：

| 归属 | 条数 | 出处 | 随 S3d 删除而消失？ |
|---|---|---|---|
| **v1 资产**（`internal/render/pipeline`） | **16**（C 域 31 条中） | 总报告 `:19` 逐字「v1 管道（`internal/render/pipeline`）是系统性违例区（**16/31 条 C 域违例在 v1**）」；具体如 `crud_backend.go:272-281`（R-01）、`crud_backend_vm.go:671-704`（R-16）、`:341-385`（R-18）等 C1–C7 条目 | ✅ **随 S3d 删除 v1 pipeline 而消失** |
| **v2 仍存在**（词汇表缺口型） | **C 域约 15 条 + B 域 8 条 + A 域约 3 条 ≈ 26** | 总报告 `:19`「v2 管道剩余违例是『词汇表缺口型』——target.v2.yaml 有机制、无条目（R-27）」；B 报告 8 条全在 `internal/pattern`（**共享层，S3d 不删**）；A 域 A-F4 与 C-R-11 同一处（`render/v2/target.go` 方言闭集） | ❌ **仍需修** |

**⚠️ 计数纪律声明**：
- 「16 条 v1」是总报告**明写**的数字（`:19`）。
- 「≈26 条仍需修」是 **42 − 16 = 26 的算术推论**，**本 dossier 未逐条枚举核对**（未把 42 条逐条打上 v1/v2 标签）。B 域 8 条在 `internal/pattern`（共享）**已逐条读 B 报告 §② 确认**；A 域 4 条中仅 A-F4 与 C-R-11 去重关系已确认（总报告 `:23` 表格「A-F4 与 C-R-11 为同一发现的两侧」）。⇒ **属「倾向」而非「已确证」**（见 §6）。
- **B 域部分条目触及 v1 作为「消费点」而非「住处」**：如 B-P-01 的消费点含 `internal/pass/lower.go:150`（v1）。**删除 v1 不会消除 B-P-01 的违例**（发射源在共享的 `internal/pattern/crud.go:156`）。
- **A 域 B-P-06 触及 `internal/tir/types.go:112`（v1 的死字段）**——这一半随 D3 删除消失。

**另需登记的交叉项**：总报告 `:194` 表格把 `O4｜v1 退役时间表（C-R-40）` 列为未决 owner 项，逐字「决定 16 条 v1 违例是修还是标 legacy」——**与 S3d 直接相关**：S3d 一旦执行，这 16 条**自动消失**，O4 只剩「确认无 v1 残留引用」的收尾。

### §4.2 `T-F` 线程（analytics）尚未落地项与切换的时序冲突

**出处**：`PROGRESS.md` §60.4（`:4470-4475`）与 §61.5（`:4541-4544`）。

- **§60.4 四项 `duration` 缺口（⛔ 均未处置）**：① 数值层判别性未达成；② `median` duration 无语料覆盖；③ 值层验证靠手工脚本（`results.json` 是离线 fixture，不在任何闸门里）；④ `duration` + 兄弟 measure 的 fail-closed 无诊断码。⇒ **均属分析轨能力缺口，与 S3d 无因果关系**（不阻断切换）。
- **§61.5 残留**：
  - `internal/conformance/targetlayer.go`（`+30`）——**兄弟会话在途**，§61.5 逐字「判为兄弟会话在途写入，按 §5「认不出来源的改动先定性再动」留给对方」。⇒ **与 §0-B6 / §6 同一件事**。
  - 下一步候选含 **⑤ Target 通用性审计 42 处违例**（`D-22` 已排期）。
- **`T-F` 与切换的时序冲突**：`PROGRESS.md:4562`（§62.1）明确 `R44-3`（analytics 语料，触及 `templates/laravel.v2/target.v2.yaml` 消费面）**必须排在 S3d 改名之前**。⇒ **冲突点是「改名的路径锚点」**，不是 `T-F` 的能力实现。
- **§62.1 的两项 lead 推断（owner 可 veto）**：
  - A：S3d 的硬门 = prebatch §6.2-1 的 4 项回归 ⇒ 「削门比审阅门更能推进 S3d」。**依据 README`:110`**「切换规则」逐字「S3d **只要求 v1 既有能力等价**」。
  - B：`R44-2`（SR-01/02）**不需要新决策**：报告已定性为「契约声明了、模板没实现」（`data.projection.yaml:27-33` 声明 `filter/sort/sort_dir`，`list.php.jet:1-13` 只渲染单字段 `search`）。
  - ⚠️ **本 dossier 对 B 的复核**：`list.php.jet:1-13` 的表述**已过期**（实测模板现含 C1/C2/C3，见 §1.1），但**结论方向反而更强**——`1edcf9c` 已把模板补齐到契约；`R44-2` 若仍要派，其性质应为「**验证已修复**」而非「实现修复」。

---

## §5 人审所需的最小决策集（可勾选式 + 代价表）

> 把 4 个裁决点压缩为可勾选提问。**每个选项给出量化代价**（涉及文件数 / golden 数 / 闸门计数 / 是否需新批次）。

### 决策 1：S3d 切换动作是否现在放行？

- ☐ **(1A) 现在放行**，按 §3 三批执行（先 A 后 B 后 C）。
  - 代价：**1 个切换批次 + 2~3 个子批**；涉及文件：改名 **5 目录 + 5 manifest + 7 处 Go 消费点**（§2.1）、删除 **4 类 v1 资产**（§2.2）；golden：**IR 产物名与 golden 目录全量重命名**（数量本 dossier 未穷举，§6）；闸门：`targets.x6`/`analytics.x6` 必须逐数不降；**新增批次**：需 1 个「改名批」+ 1 个「删除批」+ 可能的「golden 重命名批」。
- ☐ **(1B) 暂缓，先补 B5/B6 前置**。（即：先落 `R44-3`、先由兄弟会话收 `targetlayer.go`、先处理 `KERN-023/024/025`）后再放行。
  - 代价：延后切换；但消除 §2.4 的路径失效冲突与 §6 的在途文件风险。
- ☐ **(1C) 只放行批 A（改名）**，B/C 留待下一轮。
  - 代价：批 A 即可暴露 §2.3 的 analytics 锚点问题（早发现）；但 v1 仍在（双管线并存延续）。

### 决策 2：prebatch §6 的 4 个裁决点如何处理？

- ☐ **(2A) 宣告裁决点 1–3 已闭合、裁决点 4 保持**，不再逐条人审（依据 §1 的反证）。
  - 代价：**0 新批次**；但需把 §1.3 的 `KERN-023/024/025` 残留**改挂独立登记**（否则留空档）。
- ☐ **(2B) 要求对 4 项回归再做一次双轨实跑复证**（⛔ 本 agent 未跑，禁止全量）。
  - 代价：**1 个验证批**（容器实跑 plain+cap 双轨 acceptance）；收益是 §1.1 的证据链从「引报告」升级为「自实跑」。

### 决策 3：`baselines/`（D5，v1 手写基线）是否随 S3d 删除？

- ☐ **(3A) 删除**（v1 参照物随 v1 退役）。
  - 代价：**丧失双轨对照能力**——`S3D-PROGRESS.md:213-220` 记录双轨 spec 已分叉，删除后无法再跑 v1 侧对照；`reports/evidence/v1-*.json` 成为唯一 v1 证据（冻结）。
- ☐ **(3B) 保留为 legacy 快照**（不删，仅供对照）。
  - 代价：仓库保留一份手写 Laravel 应用（体积）；与「删除 v1」的目标部分冲突，但**可逆**。

### 决策 4：`KERN-023/024/025`（同族号位 drift 残留）如何处置？

- ☐ **(4A) 注册为 Reserved**。
- ☐ **(4B) 同样改「暂不迁移」**（照 `BIR-013` 先例，`code-mapping.md:104`）。
- ☐ **(4C) 暂不处置，维持登记**。
  - 代价（三选项）：均为 **1 行/3 行 markdown 改动**，**0 代码**；不阻断 S3d。

### 「两条路」的代价对照（README 逐字 vs 接受缺口先行）

| | 路线 I：按切换规则字面等待闭合 | 路线 II：接受登记缺口先行切换 |
|---|---|---|
| 依据 | `README.md:110`「S3d **只要求 v1 既有能力等价**……已交付新增能力也不得回归」 | 任务书 `:31`「S4/S5b/S7 新增能力 pending 不阻断既有能力切换」 |
| **当前实际状态** | **4 项回归已在 2026-10-10~11 全部闭合**（§1.1）⇒ **路线 I 事实上已满足**（就这 4 项而言） | 无需接受缺口——4 项已闭合 |
| 剩余未闭合 | `KERN-023/024/025`（不阻断）、§60.4 四项 duration 缺口（不阻断）、两轨 spec 分叉说明（`S3D-PROGRESS.md:220` 建议更正「唯一真相」说法） | 同上 |
| 代价 | 0 新批次（就 4 项而言）；但需把「引报告」升级为「自实跑」的成本（决策 2B） | 若强行「接受缺口先行」反而**无缺口可接受**，属**多余豁免** |
| 建议 | ✅ **路线 I**（因为 §1 已证明它已满足） | ❌ 不建议（无对象） |

**关键判断**：prebatch §6.2-1 的「等闭合 vs 接受缺口」二选一，**其前提（4 项未闭合）已消失** ⇒ 该决策本身**已失效**，无需 owner 再选。

---

## §6 未覆盖 / 不可判定项（如实声明）

1. **未重跑任何 acceptance / conformance**。「4 项回归已闭合」的证据来自仓库内 `spec-report.json` 与 `PROGRESS.md`/`S3D-PROGRESS.md`/`S3d-decision-1` 的**报告转述**，**非本 agent 独立实跑复现**（本批纯只读 + 任务禁止全量回归）。⇒ 「已闭合」是**仓库记录的当前定性**，本 agent **未独立证伪**。
2. **IR 产物名 / golden 目录清单未穷举**。§2.1 R7 只给出「40 个 `.go` 含 `.v2`、非测试 16 个」的**文件计数**，未列出需重命名的 golden 目录全集与数量。⇒ 决策 1 的 golden 代价是**下界估计**。
3. **`internal/presentation`/`internal/projection` 对 `internal/tir` 的依赖是否为 v1 专属未验证**（§2.2 D3 风险点）。若它们依赖 v1 `tir` 类型，删除会波及 S3c 已交付结果。**这是切换前必须落回代码核实的头号风险**。
4. **`conformance/targets.yaml`、`scripts/lib/v2-acceptance-prepare.sh`、`scripts/acceptance.sh` 对 `laravel.v2`/`target.v2` 的引用未逐行确认是否真消费**（§2.3 表末行）——`grep -l` 命中 ≠ 消费。
5. **审计 42 条的逐条 v1/v2 归属未穷举核对**（§4.1）。仅「16 条 v1」为报告明写；「≈26 条仍需修」为算术推论。
6. **`R44-3`（analytics 语料批）的当前状态未核实**——它是 §2.4 时序约束的前置，本 dossier 未查其是否已落地/在途。
7. **`baselines/` 的完整引用面未穷举**（D5）：只知道它是双轨对照的 v1 参照物，未列全部引用者。
8. **`code-mapping.md` 的 `KERN-023/024/025` 处置是否已有新进展未核实**（读到的是 `:79` 的「待 owner 定调」）。
9. **本 dossier 未读 `internal/render/registry.go`（v1 registry）全文**，故 D1 的 v1 注册消费面计数可能偏低。
10. **禁止触碰 `internal/conformance/targetlayer.go`**（兄弟会话在途）——其 `+30` 改动内容**未读**，故 §4.2 对它的描述**完全转述 §61.5**。

---

## §7 锚点

### 7.1 提交锚点

| 项 | 值 |
|---|---|
| 开工 HEAD | `e4fc36c`（`integrate/sc-mini`，2026-10-14 开工时实测 `git rev-parse HEAD`） |
| 收工 HEAD | `e4fc36c`（本批**未产生任何提交**；工作区除本报告外无新增） |
| 工作区在途（非本批） | ` M docs/planning/integrate-sc-mini/PROGRESS.md`（兄弟会话）、` M internal/conformance/targetlayer.go`（兄弟会话，⛔ 未触碰）、`?? .workbuddy/skills/scc-lowcost-regress.zip` |

### 7.2 被读取的关键文件版本锚点表

| 文件 | 锚点 | 实测手段 |
|---|---|---|
| `docs/planning/integrate-sc-mini/reports/S3d-prebatch.md` | 全文 251 行（as-of 2026-10-09） | Read |
| `docs/planning/integrate-sc-mini/tasks/S3d-pipeline-cutover.md` | 全文 60 行 | Read |
| `docs/planning/integrate-sc-mini/README.md` | `:108-110,127,129,136,154` 等 | Read + Grep |
| `docs/planning/integrate-sc-mini/S3D-PROGRESS.md` | 全文 1062 行 | Read |
| `docs/planning/integrate-sc-mini/reports/S3d-decision-1-acceptance-gate.md` | 全文 291 行 | Read |
| `docs/planning/integrate-sc-mini/PROGRESS.md` | `:126-185,4426-4582`（§3.2/§60/§61/§62） | Read（**工作区版本，兄弟会话在途修改中**） |
| `docs/planning/integrate-sc-mini/reports/target-genericity-audit-2026-10-13.md` | `:1-90,19,177,194` | Read |
| `...-2026-10-13-B-pattern.md` / `-C-render-template.md` | `:1-60` / `:1-40` | Read |
| `templates/laravel.v2/overlays/methods/list.php.jet` | `:1-65`（含 C1 `:4-25`/C2 `:27-41`/C3 `:43-51`） | **`git show HEAD:` 实测** |
| `internal/compile/testdata/v2ir/led-erp/data.projection.yaml` | `:27-33`（`query_keys`） | **`git show HEAD:` 实测** |
| `internal/compile/compile.go` | `:88-101`（管线分派）、`:226-262`（runV2）、`:383-388`（写 .v2 IR） | **`git show HEAD:` 实测** |
| `internal/render/v2/discover.go` | `:14-29`（`.v2` 后缀判据）、`:46`（`DiscoverBackends`） | **`git show HEAD:` 实测** |
| `internal/render/v2/target.go` | `:60`（`manifestName`） | **`git show HEAD:` 实测** |
| `internal/conformance/analytics_artifacts.go` | `:59`（`artifactTargetName="laravel"`）、`:197-206`（`artifactTarget`） | 工作区 `sed`（未在 `git status` 变更列表 ⇒ 与 HEAD 一致） |
| `internal/capir/types.go` | `:508,514,515` | **`git show HEAD:` 实测** |
| `internal/pattern/merge.go` | `:209-242` | **`git show HEAD:` 实测** |
| `internal/compile/v2_authz_test.go` | `:143-150` | **`git show HEAD:` 实测** |
| `internal/bir/validate.go` | `:367,374`（`KERN-003`） | **`git show HEAD:` 实测** |
| `docs/planning/integrate-sc-mini/code-mapping.md` | `:62,79,104,112` | 工作区 `grep -n` |
| `reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json` | 全文（`summary` + 逐场景） | Read |
| `templates/{laravel,laravel-cap,vue,vue-cap}/target.yaml` 及各 `.v2/target.v2.yaml` | 存在性（`find`，9 文件） | 实测 |

> **行号漂移声明**：除标注 `git show HEAD:` 者外，`PROGRESS.md` 与 `code-mapping.md` 的锚点为**工作区**读取——`PROGRESS.md` 当前为兄弟会话 `M`，其行号在会话结束后可能偏移。`internal/conformance/targetlayer.go` 未读。

---

## 附：本批的「有把握 / 存疑」边界（供最终汇报引用）

**有把握（已落回仓库事实，双手段或 `git show HEAD:` 实测）**：
- prebatch §6.2-1 的「SR-01/SR-02 模板零 filter/sort」**已被反证**（`list.php.jet` 实测含 C1/C2/C3）。
- 4 项回归的修复提交**均为 HEAD 祖先**（逐个 `merge-base --is-ancestor` 实测）。
- `ownership` 两字段**已到 CapIR 且 v2_authz_test 断言已反转**（`git show HEAD:` 实测）。
- `KERN-015/016` 号位 drift **已在 code-mapping 标注归零**（工作区实测）。
- 改名/删除的**代码消费点**（`discover.go:29`、`target.go:60`、`action_vocab.go:141/455/481`、`analytics_artifacts.go:59/197-206`）为**直接读取**。
- **`internal/lower` 是 v2（保留）、`internal/pass/lower.go` 才是 v1 删除对象**——任务书与 prompt 的「`internal/lower` 的 v1 部分」表述**有误**，已校正。

**存疑（依赖静态阅读或他人报告，未独立复现）**：
- 「4 项回归实跑转绿」——引仓库 evidence JSON 与报告，**未自跑复现**。
- 审计「≈26 条仍需修」——**算术推论**，未逐条打标。
- `presentation`/`projection` 对 v1 `tir` 的依赖——**未验证**（头号风险）。
- golden 目录重命名的工作量——**未穷举**。
- 三个脚本/config 对 `laravel.v2` 的引用是否真消费——**未逐行确认**。
- `R44-3` 的当前状态——**未查**。
