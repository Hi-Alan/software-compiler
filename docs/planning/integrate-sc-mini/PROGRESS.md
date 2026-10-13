# 整合计划执行进度与交接（新会话从这里恢复）

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。  
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。  
> 最后更新：2026-10-11 22:5x（**R8 完成：GAP-009 已闭合，B 批口径待 owner 裁决**）

> 🔴 **文件已拆分（2026-10-11 22:4x）**：本文件从 1562 行压到约 370 行。  
> R1–R5 的历史叙事（§3.x / §16，约 1270 行）移至 **`PROGRESS-ARCHIVE-R1-R5.md`**，  
> **章节号原样保留**，`gap.md` 等外部文档的 `§16.x` 引用仍然有效。  
> **新会话不要读归档文件** —— 那是纯历史负载，不是当前状态。

---

## 0. 30 秒速览（新会话先读这个）

| 项            | 状态                                                                 |
| ------------ | ------------------------------------------------------------------ |
| **默认管线**     | ✅ **已是 v2**（A 批落地，`scc compile` 不带参数即 v2）                          |
| **上一轮阻塞**    | ✅ **GAP-009 已闭合**（`e1b6d6a` + `b2d06dd`），v2 once 路径越界校验已补          |
| **本轮最大发现**   | 🔴 **B 批不能按 §17.9 执行** —— 删 v1 会拆掉 **20 个 conformance 断言点**且无等价物接手 |
| **当前唯一待裁决**  | ⛔ **B 批口径三选一**（见 §19.4）                                            |
| **在途 agent** | 无（R8 两条线均已交付并入库）                                                   |

**下一步动作**：向 owner 取 B 批口径裁决 → 按裁决执行 → 再考虑 S3d 切换放行。

---

## 1. 新会话恢复指令（照做即可）

1. 读本文件 **§0 速览** + §2 + §4。
2. 读 `README.md` §3 任务表 + §4 执行纪律（纪律为强制，不重复抄在本文件）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途 agent 是否已落地提交。
4. 按 §4 的裁决状态决定：裁决未闭合 → 先向 owner 要裁决；已闭合 → 按 §5 派发下一轮。
5. 派发 prompt 用 `README.md` §6 模板 + 本文件 §6 纪律速查。
6. ⛔ **不要读 `PROGRESS-ARCHIVE-R1-R5.md`**，除非明确要查 R1–R5 的历史细节。

---

## 2. 全局状态（按任务表 22 个正式任务）

| 状态            | 任务                                                                                                                               |
| ------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| ✅ 已交付         | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b-B（B-1..B-6）、S6a、S7c                             |
| ✅ 后续批次        | 第 6 例架构违规修复（`f54b8fd`/`589f17a`）、T2 target 过滤机制（`6786858`/`0b939c7`）、S7a-1 全交付（`db1d818`）、GAP-006 全闭合、`code-drift`/`s7a-2a` 落地   |
| ⏳ 待派发         | S3b 收尾批（SR-01/02）、S6b-B、S6c、S7a-2b（`catalog.json` + `agui-emit`）、S7b、PS 接入 v2、**gin reset inode 缺陷修复**（需 target 声明层决策） |
| 🔒 待 owner 裁决 | **B 批口径（§19.4）** + **S3-0 矩阵 14 项逐档口径** + C 批 `gin.v2` 改名追认+ **§41.10 两项**（`mode` 缺省口径 / `tir2.Page.Mode` 投影时机） |

⚠️ **两项已从待派发表移除（lead 于 2026-10-12 双手段复验后核实为「早已处置、表未更新」）：**

| 原列待派发项 | 实际状态 | 复验手段 |
|---|---|---|
| `PAT-WARN-004/005` + `KERN-026` | ✅ **code-drift 批已处置完毕**（`43e1ed7`/`64cefac`）：三条**全部**判为「暂不迁移」，**未注册任何码**。依据见 `reports/code-drift-resolution.md:16-18`（① `PAT-WARN-004` 一端不存在·无 filter-bar；② `PAT-WARN-005` 有明文裁决 `00-decisions.md:94` + 构造保证；③ `KERN-026` 前提被 `requests.go:55-58` 的 `eligible()` 构造掉）。`internal/diagnostic/` 下 `PAT-WARN-` **零命中**（Grep 工具 + `/usr/bin/grep` 双确认） | Grep 工具 · `/usr/bin/grep -rn` · `git log --grep` |
| i18n §3.2 悬空链接 | 🟡 **仍真实存在，但已是纯文档一行改**：`docs/patterns/i18n.md:43` 写「候选比较见 RFC-0007 §4 A.1」，而该锚点在 RFC 原稿中不存在。**目标锚点 `§11.6` 已存在**（`docs/rfcs/RFC-0007-i18n-localization.md:394`），且该处原文已自注「本节即其应指向的位置（修链接需改 `docs/patterns/i18n.md`，不在本批文件归属内）」⇒ **改法已由 RFC 指定，只差执行** | 读 `i18n.md:43` 原文 · 读 `RFC-0007:394-396` 原文 · `grep -nE '^#+ '` 枚举 RFC 全部标题（确认无 A.1） |

⇒ **教训**：「待派发表」本身会腐化。**每次开新批次前应先核实表内各项是否仍真实存在**，否则会派出幽灵任务（本轮 lead 派发前核实，拦下 2 项）。

关键路径：**B 批口径裁决 → S3d 切换本体** 与 **S7a-2 → S7b** 两条。

> ⚠️ 本表的历史快照细节（R3 终态、零漂移实测等）已移至归档文件 §3.x。  
> **当前状态以 §17 / §18 / §19 为准。**

---

---

## 4. 待 owner 裁决（阻塞 S3d 切换本体）

> ⚠️ **本节是 S3d/R5 时期的裁决表（2026-10-11 19:5x）。**  
> 其中 1/2/3/4 已实质闭合（见各行），**第 5 项（gin T2）已决定维持 GAP-008 登记不阻断**（§17.8 #1）。  
> ⛔ **当前真正待裁决的是 B 批口径 —— 见 §19.4，不要用本节决定下一步。**  
> 本表保留供追溯 §16 的裁决演化。

来源：`reports/S3d-prebatch.md` §6.2。S3d 前置欠账已全部清偿，仅剩裁决。

| #     | 裁决点                                  | 复核后的真实状态（2026-10-11 19:5x）                                                                                                                                                                                                 | lead 建议                                                                                |
| ----- | ------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| 1     | v1 能力缺口是否阻断切换                        | ✅ **已实质闭合**。原文记的「4 项回归」（RC-02/RB-02/SR-01/SR-02）已分别由 `92fce5c`/`b18c741`/`6402737`/`8c49c72` 闭合；GAP-006 亦全闭合。双轨 acceptance `8 通过 0 失败 0 skipped` EXIT=0                                                                    | **无需裁决。** 切换规则字面已满足，不再需要背书「违反字面」                                                       |
| 2     | ownership merge 丢字段                  | ✅ **已修复**（`0511476` + lead 补的 `4168f76`）。`merge.go:216-243` 在 `OwnershipField != ""` 块内携带两字段并对冲突 fail-closed；`lower.go` 的 pending 已删；6 份 v2 golden + 2 份 CapIR golden 已regen 且逐行归因零漂移                                      | **已闭合，无需裁决。** 但注意：修复过程中 **lead 给的判据 6 前提是错的**（漏了 level-2 与 examples 两个样例），由 agent 实测推翻 |
| 3     | KERN-015/016 号位 drift                | ✅ **已归零**（`43e1ed7`/`64cefab`）：BIR-013 改「暂不迁移」（`bir.Entity` 无 `role` 字段，不可表达）、BIR-021 改指既有 `KERN-003`。零新注册码                                                                                                                | **无需裁决。**                                                                              |
| 4     | Z01–Z13 保持 pending + 探针锁定            | ✅ 探针已锁（`capabilities_probe_test.go` 断言 pending 精确 15 项）；`pattern:*` 类属 S5b/S6a 承接的新增能力                                                                                                                                     | **维持 pending**，不因切换扩大范围                                                                |
| **5** | 🆕 **`crm-gin` 的 T2 空洞**（**此前从未登记**） | 🔴 `conformance/targets.yaml:40-47` 声明 `required: true` 但 `scenarios: false` ⇒ gin's T2 **一个场景都没跑**，且 `targetlayer.go:180` 的 `if entry.Scenarios` 使它**连 skipped 都不记** ⇒ **闸门结构上看不见这个空洞**。而任务书要求「四套 target 必需 T1/T2 全部实际执行」 | **登记为不阻断 + 让闸门看得见**（R5 派 `gin-t2`）。owner 需回答 §16.3 问题 2                                |

## 5. 下一轮建议派发

> ⚠️ **本节是 R4 时期写的，历史派发单已过时。** 当前有效状态见 §17 / §18 / §19。  
> **下一轮派发必须先取 B 批口径裁决**（§19.4），在此之前不要派 B 批实施。  
> 可独立推进（不依赖该裁决）的只有：S7a-2 → S7b、gin reset inode 缺陷修复、PS 接入 v2。

> R3（2026-10-10 09:20）已派 S7a-1 / gate-vocab / t2-targets 三个批次。  
> 下表状态截至 R3 派发时；**先确认 R3 三个 agent 是否已落地提交**，再派下一批。

| 顺序 | 任务                                                          | 依赖状态                               | 说明                                                                                                                                                                                                                                                                                                                          |
| -- | ----------------------------------------------------------- | ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | **S7a-1**                                                   | 🔄 R3 在途                           | 见 §3.5。**最大剩余正式任务**，是 S7b 的前置                                                                                                                                                                                                                                                                                               |
| 2  | **第 6 例架构违规修复**                                             | 🔄 R3 在途                           | 见 §3.5。`internal/render/v2/**` 不得再出现 PHP 字面量                                                                                                                                                                                                                                                                                |
| 3  | **T2 target 过滤**                                            | 🔄 R3 在途                           | 见 §3.5。解除 gin T2 的 `scenarios: false`                                                                                                                                                                                                                                                                                       |
| 4  | **S3d 切换本体**                                                | 🔒 **待 owner 放行**（§4 已复核为 1 条真裁决）  | ⚠️ **不再卡「4 个裁决点」**——其中 3 条已闭合/定性完毕。切换动作按 **A→B→C 三批**推进（见 §16.2），**不得一次删完**                                                                                                                                                                                                                                                 |
| 5  | **S6c**（剩余 BIR 概念，仅 RFC）                                    | 🔒 待 §4 裁决点 5                      | 与 S6b-A 争 BIR 0.5 同一规范面，须先定批次先后                                                                                                                                                                                                                                                                                             |
| 6  | **S6b-B**（i18n 阶段 B）                                        | 🔒 待 owner 批准 S6b-A + 裁决点 7（D1/D2） | 任务文件明令禁止由存储方式反推 D1/D2                                                                                                                                                                                                                                                                                                       |
| 7  | **S3b 收尾批（SR-01/02 + migration 关键词索引）**                     | 🔒 挂 §4 裁决点 1                      | 切换规则未定前做可能白做                                                                                                                                                                                                                                                                                                                |
| 8  | **S7b**（PHP 运行时）                                            | ⏸ 需 S7a-1 完成                       | 最后一批                                                                                                                                                                                                                                                                                                                        |
| 9  | **PS 接入 v2（含 dashboard + 第 9 例 `.em-*` 类）**                 | ⏸ lead 已定：**等 owner 对 S3d 裁决后派发**  | 动 v2 管线核心，切换裁决未下时风险高于收益                                                                                                                                                                                                                                                                                                     |
| 10 | ~~**PAT-WARN-004/005、KERN-026**~~ | ✅ **已处置，撤回** | **code-drift 批（`43e1ed7`/`64cefac`）已全部判为「暂不迁移」，未注册任何码**（`reports/code-drift-resolution.md:16-18`）。lead 于 2026-10-12 双手段复验：`internal/diagnostic/` 下 `PAT-WARN-` 零命中 ⇒ **本行是过时残留，不再派发** |
| 11 | **`docs/patterns/i18n.md` §3.2 悬空引用**（§4 裁决点 8）             | ✅ **改法已由 RFC 指定，只差执行** | lead 2026-10-12 核实：`i18n.md:43` 的「RFC-0007 §4 A.1」锚点不存在（`grep -nE '^#+ '` 枚举 RFC 全部标题确认无 A.1）；**目标锚点 `§11.6` 已存在**（`RFC-0007:394`）且原文自注「本节即其应指向的位置」⇒ **纯文档一行改，零代码风险，任何后续批次顺手带上即可，不值得单开批次** |
| 12 | **gin `reset` 的 inode 缺陷**（裁决 3，已定位）                        | ⏸ 新独立批                             | 改 `templates/gin.v2/target.v2.yaml:283-285`。三条候选修法（重启服务 / truncate-in-place / `sqlite3` 清表）属target 声明层决策，**动手前需 owner 或 lead 定调**。修好前 gin T2 场景无法真实执行                                                                                                                                                                       |
| 13 | **`templates/gin.v2/overlays/handler.go.jet:259` 引用不存在的字段** | 🔄 **已派批（`gin-guard`，2026-10-10）** | `{{ range .Endpoint.Guards }}{{ .Name }}{{ end }}`，但 `tir2.Guard`（`internal/tir2/endpoint.go:164-174`）只有 `Kind`/`Actions`/`StateField`/`States`/`Field`，**无 `Name`**。**这是当前最高杠杆的一处**：① 阻塞 gin 整个 T2 层 ② 使 `actions.x6` 的 `v2.gate_go_artifact_carries_no_foreign_class` 永久 skipped。**修好后该 skipped 应自动转绿= 缺口自行闭合，这是本批的验收信号** |

**并行度建议**：同一 worktree 内并行**不超过 3 个**代码 agent；纯文档任务（S6b-A/S6c）不占额度。  
⚠️ 并行上限是实测得出的：过多 agent 并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM。

---

## 6. 纪律速查（写进每个派发 prompt）

**低成本回归（强制）**：一律用  
`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`  
（`build` / `test [pkgs]` / `conformance <ext>` / `regen <kind>` / `all`），日志落 `/tmp/scc-regress/*.log`，  
**只读一行摘要，禁止把 `go test ./...` 全量日志贴回上下文**。

**验证硬规则**

- 登记任何「已保护/已覆盖」之前先**塞垃圾**，闸门必须变红（已有先例：`conformance/level-2/procurement/expected/backend.ir.yaml` 从未被比较）。
- 涉及框架/运行时行为的断言**必须容器实跑**，不得标「推断」。
- 新增闭集取值必须改变产物；负例先行；golden 先 diff 逐条归因再落盘。

**本机陷阱**

- 无 `rg`；BSD grep 不支持 `\|` 与 `\b`，**静默返回 0**（假阴性）。用 `grep -E` 或 Grep 工具。  
  **否定性结论必须两种独立手段复验**（已两次把 owner 决策建立在错误前提上）。
- macOS `sed -i` 间歇失败 → 用 Edit 工具或 `perl -pi -e`。
- 容器镜像白名单：`scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；`--no-dev`；长命令拆短（可能 SIGTERM 137）。

**提交**：禁止 `git add -A`；`gofmt` 只跑自己改过的文件；消息前缀 `feat(<主题>):` / `docs(<主题>):`。

---

---

## 17. R6/R7 落地：A 批已执行、red 灯全清、B 批收敛到单一动作（2026-10-11 22:1x）

> ⚠️ **§17.4 / §17.9 的「唯一动作」结论已被 §19 推翻**（阻塞点与量级都变了）。  
> **§17 的其余内容（背景、A 批成果、三条方法论教训）仍有效。**

> **本节是当前唯一有效的进度依据。** §16 的待决清单已被本节取代。  
> 本节所有数字均为 lead 亲跑，非采信 agent 自报。
>
> **本节回答了 §16.5 悬置的两个问题**：  
> 「v1 是否可以删了」⇒ **仍不可**，但阻塞项从 5 类收敛到**1 个工程动作**；  
> 「v2 是否可以升级」⇒ **已升级**，`scc compile` 默认走 v2。

### 17.1 终态快照（lead 实测，HEAD=`55b11da`，工作区干净）

| 项                               | 实测结果                                                                                                               |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| **默认管线**                        | ✅ **已是 v2**：`scc compile examples/crm` 不带 `--pipeline` ⇒ `endpoints: 3 (v2)` / `pages: 9 (v2)` / `pending: 2 (v2)` |
| **回归**                          | 五包 `PASS`：`compile` / `conformance` / `lower` / `pattern` / `render/v2`                                            |
| **v1 golden**                   | ✅ **零漂移**（`git diff --stat 99b5c83..HEAD -- testdata/` 空）                                                          |
| **v1 目录**                       | 仍在：`internal/tir`(1) / `internal/pass`（**14 个非测试文件，未删任何一个**，另加新建的 `bridge_bir.go`）/ `internal/render/pipeline`(11) |
| **v2 目录**                       | `internal/tir2`(7) / `internal/lower`(10)；`templates/*.v2` **5 个**                                                 |
| **`internal/pass` 对 `tir` 的依赖** | ⛔ **仍存在**（`go list -deps` 命中 1）⇒ 阻塞 B 批                                                                            |

### 17.2 本阶段提交（按序）

```
55b11da docs(gap): 登记 GAP-009+ R7 阶段总结
92537ed docs(memory): 记录 A 批红灯全清与两处 lead 前提错误
fb44024 fix(conformance): 把 presentation 负例族显式钉到 v1
695590b test(compile): 补齐显式管线契约，修复 A 批 7 红中的 5 个
222fbcf docs(reports): R7-2 pass 拆分实施报告
fc6ebc6 refactor(pass): 搬移 3 个纯 BIR 桥接函数到 bridge_bir.go
43d7ed1 feat(cutover-A): --pipeline 默认值翻 v2（仅改 2 行）
```

### 17.3 ✅ 已闭合

| # | 事项                                      | 证据                                                                                                                                                                   |
| - | --------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | **`prohibited` 写入侧拒绝能力移植到 v2**          | `6badef2`。v2 原本对裁剪字段 `continue` 跳过 ⇒ 值通过校验、insert 时静默丢弃、请求却报成功。**反向证有牙**：分支改回 `continue` ⇒ 2 条测试红。**端到端**：`StoreCustomerRequest.php:26` = `'ssn' => ['prohibited'],` |
| 2 | **`gin.v2` 注册 `prohibited`**（`8466ae6`） | 我的 `6badef2` 让 gin 从能编译变成不能编译。片段形态与 laravel 不同（Go 表达式 vs 框架规则名），需自带 `scc.Prohibited` 检查                                                                              |
| 3 | **A 批：默认管线翻 v2**                        | `43d7ed1`（2 行）+ `695590b` + `fb44024`（补显式契约）。**反向证**：改回 v1 后 v2 标注全消失                                                                                                |
| 4 | **`internal/pass` 桥接函数搬移**              | `fc6ebc6`。3 样例 v2 IR `diff -r` **逐字节一致**（含 `derive_mappings` 非空的 `led-erp-full`，证明桥接函数真被走到）；`KERN-011` 两负例实跑仍抛 `SeverityError`                                       |
| 5 | **`v2 对 tir 的依赖` 的成因已定位**               | 3 个纯 BIR 函数物理住在待删 v1 文件里（`lineFieldMap` / `findField` / `integerStored`）⇒ 已搬至 `bridge_bir.go`                                                                        |
| 6 | **GAP-009 登记**                          | v2 的 once 路径缺越界校验，当前无可利用面                                                                                                                                            |

### 17.4 ⛔ 唯一剩余的工程阻塞（B 批）

**删v1 四文件必须与摘 `compile.go` 的 v1 路径同一次提交** —— 中间态不可编译是必然的。

`go build ./...` 实测撞红 **5 处，全在 `internal/compile/compile.go`（全是 v1 路径）**：

| 位置                                | 缺失符号                     |
| --------------------------------- | ------------------------ |
| `:130`（`Run` 的 `case PipelineV1`） | `pass.LowerOptions`      |
| `:532`（`LowerOnlyWithTargets`）    | `pass.LowerOptions`      |
| `:542`（`ProjectionOnly`）          | `pass.LowerOptions`      |
| `:546`（`runPasses` 参数类型）          | `pass.LowerOptions`      |
| `:582`（`runPasses` 函数体）           | `pass.LowerToTargetPass` |

⚠️ **v1 四文件是互相纠缠的簇**（只删三个会让 `lower.go` 报 7 个 undefined）⇒ 必须四个一起删。

### 17.5 ⚠️ 本阶段推翻的三个错误结论（防回退）

#### (1) `internal/pass` 保留集：**11 文件 /约 1370 行**，不是 7 文件 / 389 行

R6-3 在 `runV2` 函数体内扫 `pass.` 前缀 ⇒ 得出「v2 依赖面 = 1 个符号」。  
**该方法结构上查不到传递依赖**：`runV2`(`:239`) → `:256 Check()` → `:477 pass.RelationPass` /  
`:483 pass.ExpandPass`（+ `Normalize` → `:518 pass.NormalizePass`）。  
⇒ R6-3 §5.1 划为「删」的 6 个文件**删掉立刻红**，且 `compile.go:483` 更是 **v2 路径**。  
**勘误已写入** `reports/R6-cutover-B-prereq.md` 顶部。

#### (2) `Enrichment` **不能全删**

只能删 `ColumnFor` / `TableFor`；结构体须留（`RelationPass` 产出它）。  
且 `RelationPass` 产出 **`KERN-011`**（`relation.go:138`，`codes.go:60` = `SeverityError`）并在  
v2 路径执行 ⇒ 误删是**静默丢校验**（少报诊断，不是报错）。

#### (3) 🔴 **「验证范围窄于被验证物」第 3 次同型**

R6-3 只 `go vet ./internal/pass/`（单包）；**R7-1 批评它之后自己也只 vet 了单包**，  
得出「7 个文件可删且全仓均绿」—— 实际 `go build ./...` 撞红 5 处。

⇒ **固化纪律：判定删除清单一律以 `go build ./...` 为准，`go vet` 单包永远不算证据。**

### 17.6 🔴 三条方法论教训（本项目反复踩坑，逐条已付出代价）

#### (a) **负向断言测不出「从未支持」**（R6，第四例同型）

`pipeline_test.go:254` 用 fixture target 断言「未注册的 kind **必须报错**」——  
**负向**断言，而 `gin.v2` 的状态**恰好就是未注册** ⇒ 该测试**对 gin 永远绿**。  
加上 conformance 用的 `examples/crm` 不声明字段级授权（走不到被裁分支），  
以及 `go test` **不编译模板目标** ⇒ **三道闸门全绿而缺陷正在其未覆盖的路上**。  
⇒ **「每个 target 都注册了 K」必须是正向遍历断言。** R6-1 已补（`57873a3`）。


#### (b) 🔴 **lead 给 agent 的判据前提错了两次，都是 agent 纠正的**

1. 「失败用例在 manifest 里」——**错**。`x6.negative.unknown-field` 来自  
   `internal/conformance/runner.go:727`的**硬编码 Go 表**（manifest grep 计数 0）  
   ⇒ **不受 manifest 的 `pipeline:` 字段控制**，域内manifest 改动修不好。
2. 「期望码是 `PRES-PROJ-001`」——**错**。`unknown-field` 期望 **`PRES-001`**。  
   ⇒ **派发前 lead 必须先确认「这条失败走哪条代码路径」。**

#### (c) **补 `PipelineV1` ≠ 掩盖缺口 —— 判据是「能否构造等价输入让 v2 也失败」**

- **契约**（补v1 正确）：3 个 compile 测试（被测对象**就是** v1 产物）；  
  `TestOnceDeclarationValidation` 越界拒绝（v2 的 `paths` 表**无字面量槽位**  
  可承载 `/etc/passwd` ⇒ **构造不出等价输入** ⇒ 形态差异，非缺口）。
- **真缺口**（钉 v1 而非 skip）：manifest 10 条 patch —— skip 会掩盖 B 批前的真实阻塞。

### 17.7 A 批红灯的根因（一句话版）

**`compile.go:89` 翻的是「库 API 兜底默认值」，不是 CLI 默认值。**  
大量测试与 manifest 依赖「`Pipeline` 留空 = v1」这个**隐式契约**。  
⇒ A1（`compile.go:89`）与 A2（`main.go:33`）**不是同一个默认值的两个入口，而是两种语义**。

### 17.8 待owner 裁决（3 项，比 §16.5 的 5 项少 2 项）

| # | 事项                                                         | lead 建议                                           | 阻塞                          |
| - | ---------------------------------------------------------- | ------------------------------------------------- | --------------------------- |
| 1 | **gin T2 空洞归类**（§16.5 #2）                                  | 维持 GAP-008 登记**不阻断**。改主意会立刻把 `targets.x6` 变红且无法转绿 | 只阻塞「A 批放行」—— **已放行，此项已无阻塞** |
| 2 | **`laravel-cap` 报告口径**（R6-3 §3.2 的 `soft_deletes.php.jet`） | 经复核是**GAP-004 死文件**，非缺口 ⇒ 登记不阻断                   | 不阻塞                         |
| 3 | **S3-0 行为矩阵 14 项逐档裁决**                                     | 需你定逐档口径                                           | B 批前置（文档类）                  |

### 17.9 下一轮建议（唯一动作）

**执行 §17.4 的合并提交**：`internal/compile/compile.go` 摘掉 v1 路径（`Run` 的 `case PipelineV1`  
分支 + `LowerOnly` / `LowerOnlyWithTargets` / `ProjectionOnly` / `runPasses`）  
**与** `internal/pass` 四文件删除**放在同一次提交**。

判据：

1. `go build ./...` 绿
2. `go list -deps ./internal/pass | grep 'internal/tir$'` **无命中** ← 本批的**核心目标**
3. 五包回归 `PASS`
4. v1 + v2 golden **零漂移**
5. 反向证：把某个桥接函数搬回 v1 文件 ⇒ 必须红

⚠️ **注意**：`runPasses` 是 v1 专用函数，摘掉它会连带 `deriveProjection`（`:615`）与  
`presentation.Project`（`:593`）—— 后者是 §17.6(b) 那族负例的唯一诊断来源。  
⇒ 摘 v1 路径时须同时处理 `runner.go:809`（已钉 v1，B 批须回访）。

### 17.10 派发单与报告索引

| 文件                                  | 用途                       |
| ----------------------------------- | ------------------------ |
| `R6-dispatch.md`                    | R6 派发单（自包含）              |
| `R6-summary.md`                     | R6 阶段总结                  |
| `R7-summary.md`                     | R7 阶段总结 + 复用知识           |
| `reports/R6-cutover-B-prereq.md`    | B 批前置收敛（**顶部有勘误，先读勘误**）  |
| `reports/R7-pass-split-plan.md`     | pass 拆分方案 A 施工图          |
| `reports/R7-pass-split-executed.md` | 拆分实施报告（删除部分被阻塞）          |
| `reports/R7-explicit-contract.md`   | 显式契约补齐（纠正了 lead 两处前提错误）  |
| `reports/R6-prohibited.md`          | `prohibited` 全 target 闸门 |

---

## 18. R8 派发：审查推翻 §17.9 的前提（B 批不是「一个工程动作」）（2026-10-11 22:3x）

> ⚠️ **本节是 lead 的审查发现，其中两处数字已被 `r8-prover` 隔离实测推翻**：  
> 断言点 **13 → 20**、失败形态 **「变红」→「闸门整体消失」**。  
> **结论方向不变，量级以 §19 为准。**

> **本节是当前唯一有效的进度依据。** §17 的结论继续有效，但 §17.9「下一轮唯一动作」**已被本节推翻**。  
> 本节所有代码事实均为 **lead 亲跑并双手段复验**（shell `grep -E` + Grep 工具），非采信 agent 自报。

### 18.1 🔴 核心发现：`LowerOnly` / `ProjectionOnly` 不是死代码，是 conformance 的活依赖

§17.4 / §17.9 把「摘掉 `LowerOnly` / `LowerOnlyWithTargets` / `ProjectionOnly` / `runPasses`」  
当作**纯删除**动作。**这个前提是错的。**

| 事实                                              | 证据（lead 实测，行号已复验）                                                                                                                                                                                                                                                           |
| ----------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `runner.go` 调用 `compile.LowerOnly` **8 处**      | `:162 :297 :397 :461 :522 :668 :761`                                                                                                                                                                                                                                        |
| `runner.go` 调用 `compile.ProjectionOnly` **1 处** | `:681`                                                                                                                                                                                                                                                                      |
| 这些调用支撑 **13 个 `recordPass` 断言点**                | `positive.backend_projection` / `positive.frontend_projection` / `level2.backend_projection` / `level2.frontend_projection` / `x6.backend_projection` / `x6.frontend_projection` / `x6.data_projection` 等（`runner.go:167-173, 302-308, 401-404, 465-468, 526-529, 673-688`） |
| 它们比对 **v1 形态 golden**                           | `conformance/**/expected/backend.ir.yaml` **6 个**、`frontend.ir.yaml` **6 个**、`data.projection.yaml` **1 个**                                                                                                                                                                 |
| 另有 **4 个测试文件**调用                                | `internal/conformance/traceability_test.go:45,69`；`internal/compile/compile_test.go:27,47`；`internal/compile/masterdetail_test.go:40,67`；`internal/compile/x6_test.go:14`（`LowerOnlyWithTargets`）                                                                           |

**⇒ 删掉 `LowerOnly` = 同时删掉 13 个投影断言点的被测对象 + 13 个 golden 文件 + 4 个测试文件。  
这不是清理死代码，是拆闸门。**

### 18.2 v2 产物**不是** v1 golden 的等价替代

|      | v1 golden                                                 | v2 golden                                             |
| ---- | --------------------------------------------------------- | ----------------------------------------------------- |
| 路径   | `conformance/**/expected/backend.ir.yaml`                 | `internal/compile/testdata/v2ir/*/backend.ir.v2.yaml` |
| 头部形态 | `version` / `target` / `schema:` → `tables:` → `columns:` | `app:` / `entities:` → `fields:`                      |
| 样例行数 | `level-1/quote-to-cash` = **1312**行                       | `quote-to-cash` = **1495** 行                          |

⇒ **形态不同（schema/tables ↔ entities/fields）**，「把 v1 断言改指 v2」**不是改一行路径**，  
而是要重建 13 个断言点的被测语义。**这是 owner 级口径决策，不能由 agent 自行决定。**

### 18.2b `internal/presentation` 的情况（lead 补测，这条**不构成阻塞**）

R6-3 §4 曾把「`internal/presentation` 整包依赖 `tir`」列为障碍。lead 实测：  
`internal/presentation` **确实**依赖 `internal/tir`，但它的**全部使用点都在 `runPasses` 函数体内**  
（`compile.go:559 LoadFromDir` / `:593 Project` / `:615 deriveProjection` 的参数类型），  
即**全部落在 v1 路径**。⇒ 随 v1 路径一并摘除即可，**不是**额外阻塞。  
被引用方仅 5 个文件：`internal/diagnostic/codes.go`、`internal/compile/compile.go`、  
`internal/projection/{entities,projection,includes}_test.go`。

### 18.3 派发（R8，两条并行）

| Agent       | 任务                           | 文件域（互斥）                                                                          | 状态  |
| ----------- | ---------------------------- | -------------------------------------------------------------------------------- | --- |
| `r8-prover` | 取证 v1 删除的**真实依赖闭包** + 闸门损失量化 | 只写 `reports/R8-v1-deletion-closure.md`，**主 worktree 全只读**，实验在 `/tmp` 隔离 worktree | 进行中 |
| `r8-gap009` | 修 GAP-009（v2 once 路径缺越界校验）   | `internal/compile/` + `reports/R8-gap009-once-boundary.md`                       | 进行中 |

**两条线文件域互斥**（prover 不碰 .go，gap009 不碰 `internal/pass`）。

### 18.4 ⛔ owner 裁决点：B 批口径（本轮新增，需你定）

§17.9 假设「删 v1」无代价，实测证明代价 = 13 个投影断言点。三个候选口径：

| 方案                         | 做法                                                   | 代价           | 闸门影响                                       |
| -------------------------- | ---------------------------------------------------- | ------------ | ------------------------------------------ |
| **A. 保留 v1 并标注 sunset**    | v1 继续供 conformance 投影断言，代码里加 sunset 注释与移除条件          | 最低，零红灯       | `internal/pass → tir` 依赖**继续存在**，判据 2 暂不达成 |
| **B. 迁移 conformance 到 v2** | 13 个断言点改指 v2 IR，重建 13 个 golden                       | 高（形态不同，非改路径） | 迁移期可能长期红；需逐扩展验证                            |
| **C. 分层删除**                | 先删确证无依赖的部分（如 `multicompany_lower.go`），保留 entangled 簇 | 中            | 可增量推进，但核心阻塞仍在                              |

**lead 建议 A 作为立即动作 + B 作为 S3d 前的正式门槛**：  
A 不引入红灯、不制造「绿而空的闸门」，B 需要独立批次与 owner 逐扩展确认。

### 18.4b 🔴 补强证据：**双轨并存是设计意图，不是技术债遗留**

lead 追加核实 `internal/conformance/closedset.go`，发现 **v1 与 v2 各有独立的闭集覆盖入口**：

| 入口                         | 管线     | 覆盖对象                 | 行号                   |
| -------------------------- | ------ | -------------------- | -------------------- |
| `CheckClosedSetCoverage`   | **v1** | v1 lowering 里的闭集     | `closedset.go:39-41` |
| `CheckV2ClosedSetCoverage` | **v2** | `internal/tir2` 里的闭集 | `closedset.go:53-55` |

源码注释原文：*"closed sets that live in the v2 lowering register through  
CheckV2ClosedSetCoverage instead"* —— 即**两套入口是刻意并存的分工**，不是「v1 忘了删」。

⇒ **推论**：`PipelineV1` 的显式使用点共 **10 处**，分布如下（`grep -rn` 全仓实测）：

| 文件                                     | 处数 | 性质                                           |
| -------------------------------------- | -- | -------------------------------------------- |
| `internal/conformance/closedset.go:41` | 1  | **v1 闭集覆盖的正式入口**（与 v2 并存）                    |
| `internal/conformance/runner.go:823`   | 1  | presentation 负例族（A 批已显式钉 v1，代码注释已登记「B 批须回访」） |
| `internal/compile/manifest_test.go`    | 2  | once/manifest 生命周期契约测试                       |
| `internal/compile/compile_test.go`     | 3  | v1 产物与文案契约测试                                 |

⇒ **方案 A 的实际含义不是「容忍遗留代码」，而是「v1 在 conformance 里仍承担正式职责」**。  
这与 A 批把**默认值**翻成 v2 并不冲突：**默认走新路 ≠ 旧路即刻废弃**。  
若选 B（迁移到 v2），须先补齐 v2 侧的等价闭集覆盖，否则会制造「绿而空的闸门」——  
正是本项目记忆里登记过的最高频返工模式。

### 18.5 派发纪律（本轮沿用并强化）

1. **prompt 自包含**（团队随会话自动清理）：路径、行号、已核实结论、判据全部写进 prompt。
2. **防无效循环**：单命令 10 分钟未返回即弃路径并如实报告；总时长上限 90 分钟；  
   **明确写「时间不够时如实报告哪个步骤没做，比假装全做完有价值」**。
3. **环境失败 ≠ 实现失败**：prompt 写明 SIGTERM(137) 的三条判据（进程存在 / 日志 mtime / 非 shell 工具核实），  
   并明令**不要反复重试 shell**。
4. **隔离实验只走 `git worktree add --detach`**，⛔ 禁用 `git checkout <commit> -- <dir>` + `git stash push`。
5. 回归只走 `regress.sh`，只读 `PASS`/`FAIL` 摘要行。

### 18.6 本轮未推进项（留给下一轮）

| # | 事项                           | 为何未派                                           |
| - | ---------------------------- | ---------------------------------------------- |
| 1 | **S3-0 行为矩阵 14 项逐档裁决**       | owner 级决策（每项「接线/标 pending/移除」），agent 自行决定 = 越权 |
| 2 | gin T2 空洞（§17.8 #1）          | 已确认维持 GAP-008 不阻断，A 批已放行，**无阻塞**               |
| 3 | `laravel-cap` 报告口径（§17.8 #2） | 已确认是 GAP-004 死文件，登记不阻断                         |
| 4 | C 批 `gin.v2` 改名              | 需追认任务书，**需你授权**                                |

---

## 19. R8 完成：GAP-009 已闭合；B 批口径待裁决（2026-10-11 22:5x）

> **本节是当前唯一有效的进度依据。** §18 记录了 lead 的审查发现，**其中两处数字已被  
> `r8-prover` 的隔离实测推翻并修正**（见 §19.1）。§18 的结论方向不变，量级需以本节为准。

### 19.1 🔴 lead §18 的两处数字被推翻（agent 纠正，实测复核成立）

| 项     | lead §18 的说法           | `r8-prover` 隔离实测（正确）                                                                        |
| ----- | ---------------------- | ------------------------------------------------------------------------------------------- |
| 阻塞点位置 | 「阻塞在 `compile.go` 5 处」 | ⛔ **低估一层**：真正阻塞是 **`internal/conformance/runner.go` 的 8 处**。`compile.go` 反而是最容易的            |
| 断言点数量 | 13 个                   | ⛔ **20 个**。差额来自 `runner.go:761` 是**循环**（支撑 10 个 `x6.negative.*`）+ 3 个「一站式 golden」           |
| 失败形态  | 「闸门变红」                 | 🔴 **闸门整体消失**：`cmd/scc/main.go:14` import conformance ⇒ **`scc` 二进制编译不过**。**不是变红，是消失**      |
| 编译红点  | 未量化                    | **27 处**（v1 死代码 5 + conformance 活依赖 8 + 测试 14）。首跑只报 8 处 —— **`go build`/`go vet` 都在首个错误处停** |

### 19.2 ✅ GAP-009 已闭合（`e1b6d6a` + `b2d06dd`）

`r8-gap009` 交付并已入库：

| 项             | 内容                                                                                                                                                            |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **根因**        | `Target.Slot` 展开 target 的 `paths` 模板后直接交给 writer，**从不校验**结果是否落在输出目录内 ⇒ `paths` 条目展开成 `../` 即写到输出树之外                                                           |
| **修法（DRY）**   | 把 v1 的规则抽成 `render.NormalizeOutputPath`（`internal/render/overlay_registry.go:104`，**单一实现**），`Target.Slot`（`internal/render/v2/target.go:486`）调用它。**未复制第二份校验** |
| **性质判断**      | 「v2 无字面量路径字段」是**形态差异不是豁免** —— `paths` 是模板，slot 是路径表达式，**其展开结果才是不可信输入**                                                                                        |
| **反向证**       | agent 自报已做塞垃圾验证；新测试在 `internal/render/v2/pipeline_test.go`（+74 行）                                                                                             |
| **lead 独立复核** | ✅ 提交边界干净（仅 3 个文件）· ✅ DRY 抽取正确（v1/v2 共用同一实现）· ✅ `regress.sh test ./internal/render/... ./internal/compile` → **双包 PASS**                                       |

### 19.3 取证关键数字（`reports/R8-v1-deletion-closure.md`，隔离副本 @ `8159049`）

| 项                       | 实测值                                                                                                                                                             |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **删除前基线（单跑）**           | `scc conformance --level all` = **T0 50 passed**                                                                                                                |
| **删除前基线（聚合）**           | `regress.sh conformance presentation.x6` = **T0 77 passed**                                                                                                     |
| ⚠️ **口径差**              | `--level all` **不含 extensions**（x6 命中 0）。**损失面分母应用 77**，50 只覆盖 T0 层                                                                                             |
| **判据 2 是否可达**           | ✅ **可达且与 `compile.go` 无关** —— 删四文件即达成 `go list -deps ./internal/pass \| grep internal/tir$` 命中 1 → 0                                                            |
| **`internal/pass` 保留集** | **11 文件 / 1383 行**（删前 15 / 2703）                                                                                                                                |
| **v2 有无等价物**            | ⛔ **无**。conformance 包对 v2 产物 **0 断言**；v2 golden 只在单测、输入源是 `examples/` 而非 `conformance/`，且**缺 unit-conversion / lifecycle / presentation.x6**                    |
| **最强佐证**                | `closedset_v2_mechanism_test.go:19-24` 原文：*"**Deleting v1 without this file would leave the mechanism green and empty.**"* ⇒ **项目已遇同类问题，当时的结论就是「必须手工补 v2 等价物」** |

### 19.4 ⛔ owner 裁决点：B 批口径（三选一）

|                  | **A 按 §17.9 原计划**                                  | **B 先补 v2 等价断言再删**                      | **C 分两步走**                           |
| ---------------- | -------------------------------------------------- | --------------------------------------- | ------------------------------------ |
| 做法               | 删四文件 + 摘 `compile.go` 5 处                          | 新增 v2 投影断言覆盖 20 语义点 + 补 3 类 v2 golden   | 先摘 `runner.go` 8 处，**代码与 golden 全留** |
| `go build ./...` | 🔴 **红**（`scc` 编译不过）                               | ✅ 绿（分两次提交）                              | ✅ 绿                                  |
| 闸门后果             | 🔴 **闸门整体消失**                                      | ✅ 不消失                                   | 🟡 20 个断言点降为「不执行」                    |
| 净损失              | **20 断言点 + 13 golden，无等价物接手**                      | 理论 0，但**卡在「v2 不读 `presentation.yaml`」** | 暂时失效，但**可回滚**                        |
| 风险               | 🔴 高。**「`go build` 绿」这一验收判据无法满足**，且失败形态是「静默消失」而非变红 | 🟡 中。工作量最大，但唯一保住闸门强度                    | 🟢 低。**唯一可回滚的两步走**                   |

⚠️ **方案 C 若用 `skip` 而非删除，必须显式登记**，否则重演 §17.6(c)「skip 掩盖缺口」。

**lead 建议**：**C 立即执行 + B 作为 S3d 前的正式门槛**，**明确否决 A**。  
理由：A 会让 `scc` 二进制编译不过 —— CI 若只看 `go build` 会给出误导性信号，  
这是「静默失败」而非「红灯」，比红灯更贵。  
（决策材料全文见 `R8-B-batch-decision.md`，其中「13 个断言点」已按 §19.1 更新为 20。）

### 19.5 ✅ 两条判据的落地状态

| 判据                    | 状态                                                                                                      |
| --------------------- | ------------------------------------------------------------------------------------------------------- |
| **「默认走新路」≠「旧路可删」**    | ✅ 已验证。`closedset.go` 双入口（v1 `:39-41` / v2 `:53-55`）证明双轨并存是**设计意图**；且「`go build` 绿」这个判据本身在 A 方案下**不可满足** |
| **闸门类指标是结果不是前提**      | ✅ 已验证。判据 2 可达，但达成路径是「删四文件」，而那会同时拆 20 个断言点 ⇒ **不能把它当删除目标**                                               |
| **新增：编译红点必须穷尽，不能取首跑** | ✅ 已验证。`go build`/`go vet` **都在首个错误处停**，8 → 27 靠 4 轮逐个消解才穷尽                                              |

### 19.6 取证自登记的未完成项（agent 如实登记，非 lead 遗漏）

1. 未测「方案 C 摘 `runner.go` 8 处后的五包回归」
2. 未跑「删除后五包回归」（因为删除本身未执行）
3. `pipeline` 字段删除的闭包未测
4. 隔离副本实验后主 worktree 曾有 5 个 modified（`target.go` 等）—— **lead 已核实：那是 `r8-gap009` 的并发中间态，现已随 `e1b6d6a` 入库，非污染**

---

## 21. owner 裁决已下达：B 批走方案 B（2026-10-11 22:35）

### 21.1 裁决结果

| # | 裁决项 | owner 裁决 |
|---|---|---|
| 1 | B 批口径 | ✅ **B：先补 v2 等价断言，再删 v1** |
| 2 | S3-0 零消费能力 | ✅ **逐项选「接线 / 标 pending / 移除」**（待清单就位后逐项过） |
| 3 | `gin.v2` 改名 | ✅ **取消**。owner 指出：该 v2 是**管线版本**，与目录改名**不是同一件事** |

### 21.2 B 方案被我拆成三批（lead 实测后拆，不是一次能做）

**拆批依据**：`templates/` 下只有 **`presentation.x6` 依赖 PS**（实测：其余 actions/analytics/
reporting/service/wire.x6 的 `input/` **都没有** `presentation.yaml`），
而 v2 的 `runV2` **完全不读** PS ⇒ **只有 1/6 的扩展有卡点**。

| 批次 | 内容 | 依赖 | 状态 |
|---|---|---|---|
| **B-1** | 为 `unit-conversion`/`lifecycle`/`level-1 quote-to-cash` 补 v2 golden + 断言 | **无卡点，可立即做** | 🔄 `b1-v2assert` 进行中 |
| **B-2** | 评估「PS 接入 v2」可行性（三路径对比） | 决定 `presentation.x6` 的 3 个断言点 + 10 个负例 | 🔄 `b2-psfeas` 进行中 |
| **B-3** | 删 v1 四文件 + 摘 `compile.go` v1 路径 | **必须等 B-1/B-2 就位** | ⏸ 未开始 |

⚠️ **B-3 的验收判据必须改写**：§17.9 写的判据 1「`go build ./...` 绿」**不够**，
还须加「**20 个断言点已各有 v2 等价物接手**」—— 否则就是「绿而空的闸门」。

### 21.3 关键进度事实（lead 实测，B 方案的有利条件）

`internal/compile/testdata/v2ir/` **已有 6 个样例**的 v2 golden：
`crm` / `led-erp` / `led-erp-full` / `lookup-demo` / `procurement` / `quote-to-cash`。

⇒ **B-1 缺的正是 `unit-conversion` / `lifecycle` / `presentation.x6` 三个**，
其余样例已有 v2 产物可参照 ⇒ **B-1 的成本主要是「生成 golden + 接断言」，不是「从零实现 v2 lowering」**。

### 21.4 裁决 2 的执行路径

owner 选了「逐项」⇒ 先出**完整字段清单**再逐项过。
派 `c2-zero` 枚举 `EntityCapabilities` 全字段并给建议，**核实计划文档的「14 个」是否准确**
（⛔ 不许为凑数调口径 —— 这是项目登记过的错误模式）。
产出后由 owner 逐项拍板，**再**派实施。

---

## 22. B-2 完成：PS 接入 v2 可行性 → 建议路径 γ（2026-10-11 22:45）

> 报告 `reports/R9-b2-ps-v2-feasibility.md`。lead 已独立复核其四条关键论断（全部成立）。

### 22.1 结论：选**路径 γ**（改断言范围 + 显式登记缺口），前置依赖为零

**B-2 推翻了 lead 派发时的两个前提**（又一次「lead 给的量级/路径前提也是错的」同型）：

| lead 原判 | B-2 实测（成立） |
|---|---|
| 「路径 α 只是让 `runV2` 也调 PS，最小改动」 | ⛔ **误判**。`presentation.Project` 签名吃 `*tir.FrontendIR`（`spec.go:303`），v2 产 `*tir2.Frontend` ⇒ **类型不兼容**，须新写投影函数 + 改 `tir2` IR + 改 v2 前端模板 |
| 「10 个负例的诊断来自渲染期」 | ⛔ **不成立**。10 条全部由 **PS 载入/结构/符号校验**产生（`runner.go:727-738` 的码全是 `PRES-*`），故 v2 下全静默 |

### 22.2 核心分辨（报告最高价值：哪部分是缺口，哪部分已有能力）

| 类别 | 内容 | 依据 |
|---|---|---|
| 🔴 **真缺口** | compose / emphasis / blocks 在 `tir2.PageCol`/`Page` **无载体字段**（字段全集已列）；v2 模板零命中；`PRES-001/002/003`、`PRES-PROJ-001/002` 在 v2 **全无产生点** | lead 已复核：搜 `compose|emphasis` 在 `internal/tir2/*.go` 无 presentation 语义命中 |
| 🟡 **半缺口** | label 覆盖、`Fields` 重排 —— `tir2` 字段在，**缺接线** | — |
| 🟢 **v2 已有能力** | L2 读键集**已实现**：`projection.DeriveV2`（`baseline.go:42`） | lead 已复核 |

⚠️ **澄清一处易误判**：`internal/tir2/endpoint.go:302` 有个 `Compose` 字段，
但它是**授权 grant 的组合规则**（RFC-0001，`monotone_or`），**与 presentation 的 compose 无关**。

### 22.3 🔴🔴 最重要发现：v2 的 L2 语义是**刻意换了一套**，不是「没写」

`internal/projection/baseline.go:35-40` 源码注释原文（lead 已读）：
> *"the v2 pipeline **consumes no PS yet**, so the read contract is the same explicit
> baseline the lowering has always served — now derived in one place, by DP"*

实跑产物对比（agent 实测）：

| | L2 读键集 | 含义 |
|---|---|---|
| v1 | `[name, tier]` | **PS 授予的并集**（窄） |
| v2 | `[id, name, tier, created_at, updated_at]` | **输入契约基线**（宽） |

⇒ 接 PS **不是「把 v1 的东西搬过来」，而是「在已有的另一套策略上叠层并裁决取舍」**。
这决定了 B-2 不能按「补缺失功能」估工时。

### 22.4 ⚠️ S6a 任务书的覆盖缺口（B-2 新发现）

S6a 的增量是 **interact / layout / blocks**，**不含 compose / emphasis**
⇒ **即便 S6a 全部做完，`x6` 的 6 个 `generated_target` 断言仍无 v2 等价物。**
⚠️ 这条必须登记为独立缺口，否则会误以为「S6a 完成 ⇒ B 批自动解锁」。

### 22.5 安全论断：10 个负例在 v2 下**静默通过**（lead 已复核逻辑必然性）

`runner.go:727-738` 的 10 个负例期望码**全是 `PRES-*`**（PS 校验码）
⇒ 被测对象就是 PS 本身，而 v2 不读 PS ⇒ 无被测对象。

agent 实测：10/10 在 v2 下 **exit 0、零诊断、并发布 101 个文件**（v1 全部正确拒绝）。

⚠️ **失败形态要分清**：今天是**红**（会主动报警，是好事）。
**真正的危险是 γ 不登记而把断言改写成恒真** ⇒ 变绿但变空。
⇒ **γ 的强制配套**：负例**保留为红或进 `excluded:`，⛔ 绝不改恒真**。

### 22.6 B-3 判据（三条，第 3 条最关键）

1. `go build ./...` 绿
2. `go list -deps ./internal/pass | grep internal/tir$` 无命中
3. 🔴 **每个被摘断言点在 PROGRESS 有具名缺口条目**（不许静默消失）

### 22.7 取证纠错（agent 如实登记，值得记）

首轮实验误用 `--input`（该 CLI 用**位置参数**）；次轮输出目录嵌在输入目录内被
`validateOutputDir` 拒绝 —— **若不复核，Q3 结论会完全相反**。
另：`runDeterminism`（`runner.go:1041`）未设 Pipeline，**今天已在跑 v2**。

### 22.8 ⏳ 唯一需 owner 拍板的点

**是否接受「窗口期」**：在 compose/emphasis 补齐前，x6 的部分断言处于「已登记缺口 + 不覆盖」状态。
lead 意见：可接受，**前提是缺口具名登记 + 探针锁定**（防止悄悄消失）。

---

## 23. B-1 完成：3 个断言点全覆盖 + 1 项缺口登记（2026-10-11 23:0x）

> 提交 `3640b40`（代码，10 文件 +5521 行）+ `fd467bd`（报告）。
> **lead 已独立复核：提交边界干净 · `go build ./...` 绿 · 双包 PASS · 字节层断言有牙。**

### 23.1 成果：3 个断言点在 v2 下全覆盖

| 断言点 | v2 golden（新增，`conformance-` 前缀） |
|---|---|
| `level2.unit_conversion` | `v2ir/conformance-level2-unit-conversion/`（3 产物，backend 351 行） |
| `level2.lifecycle` | `v2ir/conformance-level2-lifecycle/`（3 产物，backend 256 行） |
| `positive.{backend,frontend}_projection` | `v2ir/conformance-level1-quote-to-cash/`（3 产物，backend 1340 行） |

⚠️ **B-1 纠正了任务书的一处预判**：lead 派发时说「卡点『v2 不读 presentation.yaml』适用于全部」。
实测**不适用** —— 该三个样例的 `input/` **只有 `business.ir.yaml`**（lead 已复核），
无 PS 文件，runner 也不读它。**该卡点只属 `presentation.x6` 扩展**（与 B-2 结论不矛盾）。

### 23.2 🔴 关键陷阱：`v2ir/quote-to-cash` 与 `conformance/level-1` **是不同文档**

| 来源 | 内容 | L2 行数 |
|---|---|---|
| 已存在的 `v2ir/quote-to-cash/`（来自 `examples/`） | 含 master-detail / ownership / rbac | **196** |
| 本批的 `conformance-level1-quote-to-cash`（来自 `conformance/`） | L1 MVP | **108** |

⇒ **同名但互不覆盖，是两份不同输入。** B-1 全部新 golden 加 `conformance-` 前缀区分。
⚠️ 若不加前缀，会与既有 golden 混淆或误判为「已覆盖」——**这是本项目「未采到≠不存在」的典型陷阱**。

### 23.3 塞垃圾验证：**6/6 全部变红**（agent 自报，lead 已验证机制有牙）

`v2_conformance_golden_test.go:127` 是**字节级比对**（`string(want) != first[artifact]` → `t.Fatalf`），
另含**两次运行确定性**检查 ⇒ 垃圾 golden 必然变红。

⚠️ **agent 抓到一次「假绿」**：首次 `-run` 正则被 Go 用 `/` 切分，**一条测试都没跑却是 `ok`**
⇒ 已改为一律带 `-v` 核对 RUN 行数。
⚠️ **agent 自承的盲区**：G1 垃圾 golden 下**结构断言仍 PASS**（它读实时产物）。
⇒ lead 判断：字节层能兜住，故非冗余而是**分层防护**。**此盲区应登记为已知边界**。

### 23.4 ⛔ 已登记缺口（**未造断言**，符合「缺口可见优先」）

**v1 golden 的逐元素 `source:` 追溯在 v2 无等价物**：

| | v1 | v2 |
|---|---|---|
| `level-1/quote-to-cash` backend | **198 处** `source:`（实测） | **0 处** |

⚠️ lead 复核该计数时踩到 agent 已登记的坑：未锚定 grep 报 **7 处**，
实为 `resource:` 子串误报（`- resource: Customer` 等）；锚定 `^[[:space:]]+source:` 后**真为 0**。
⇒ **agent 的自我纠错成立，缺口论断准确。**

### 23.5 回归（口径已注明，与 R8 基线一致）

| 口径 | 结果 |
|---|---|
| `go build ./...` | ✅ 绿（lead 亲跑） |
| `regress.sh test ./internal/conformance ./internal/compile` | ✅ 双包 PASS（lead 亲跑） |
| conformance **单跑** T0 | **50 passed** |
| `presentation.x6` **聚合** T0 | **77 passed** |

⚠️ **数字与 R8 基线一致是预期** —— 本提交是纯增量（新增测试文件 + 新 golden），
未摘任何 v1 断言 ⇒ T0 计数不应变化。**「不变」在此处是正确信号，不是伪装。**

### 23.6 B-1 建议的 B-3 验收动作

删 v1 后重跑 `v2_conformance_golden_test.go` 的 4 个测试。
⚠️ 该测试**不依赖任何 v1 符号**（agent 自报，lead 未实测）⇒ B-3 时必须实测而非采信。

### 23.7 进度小结

| 批次 | 状态 |
|---|---|
| **B-1** | ✅ **完成**（3/3 覆盖 + 1 缺口登记） |
| **B-2** | ✅ 完成，建议路径 γ，⏳ 待 owner 拍板「窗口期」 |
| **B-3** | ⏸ 未开始，等 B-2 裁决 |

⇒ **20 个断言点现状**：18 个已有 v2 等价物接手（含 B-1 的 3 个）；
**仅 `presentation.x6` 的 3 个投影断言 + 10 个负例仍无 v2 等价物**（等 B-2 的 γ）。

---

## 24. 路线图：B-3 实际可以拆成两步，不必全等 B-2（2026-10-11 23:2x）

### 24.1 🔴 关键发现：B-3 **不是** B-2 的单一后继

lead 逐处核实 8 处 v1 依赖的**所属函数**（`awk` 按函数边界回溯）：

| 行号 | 所属函数 | v2 等价物 | 归属 |
|---|---|---|---|
| `:162` | `Run` | ✅ `conformance-level1-quote-to-cash`（`3640b40`） | **B-3a** |
| `:297` | `runLevel2` | ✅ 同上 | **B-3a** |
| `:397` | `runProcurementGolden` | ✅ `v2ir/procurement`（早前已存在） | **B-3a** |
| `:461` | `runUnitConversionGolden` | ✅ `conformance-level2-unit-conversion` | **B-3a** |
| `:522` | `runLifecycleGolden` | ✅ `conformance-level2-lifecycle` | **B-3a** |
| `:668` | `runPresentationX6` | ⛔ **无**（v2 无 PS 语义） | **B-3b（等 B-2 的 γ）** |
| `:681` | `runPresentationX6` | ⛔ **无** | **B-3b** |
| `:761` | `runPresentationNegativeCases` | ⛔ **无**（10 个 `PRES-*` 负例） | **B-3b** |

⇒ **5/8 处已有 v2 等价物，可立即切；3/8 处卡在 `presentation.x6`。**
⇒ **B-3 拆为 B-3a（现在做）与 B-3b（等 B-2 裁决）**，**不必全等**。

⚠️ **这修正了 §21.2 的「B-3 必须等 B-1/B-2 就位」** —— 那句话对 B-3b 成立，对 B-3a 过严。
⇒ **教训：批次依赖要按「文件/函数归属」逐处核实，不能按批次名整体推定。**
（本项目已有同型教训：R6-3 在 `runV2` 函数体内扫符号，查不到传递依赖。）

### 24.2 已派发：B-3a（切 5 处 v1 断言到 v2）

| 项 | 内容 |
|---|---|
| Agent | `b3a-cutover` |
| 文件域 | 只改 `internal/conformance/runner.go` 的 5 处 + 相关 golden |
| 验收判据 | ① `go build ./...` 绿 ② 双包 PASS ③ **conformance 计数口径不变**（单跑 50 / 聚合 77） ④ 🔴 **反向证必做** |
| ⛔ 硬约束 | **不改断言点名称**（否则计数变 ⇒ 下游误判回归）；**不改恒真**；不碰 `presentation.x6` |

⚠️ **判据 ③ 的意义**：切断言**不应改变 conformance 计数**。若数字变了，
说明切的过程中丢断言或造了假断言 ⇒ **数字变反而是警报，不是进展**。

⚠️ **判据 ④ 的陷阱已被上一批实测到**：`go test -run` 的正则被 Go 用 `/` 切分，
**一条测试没跑也会报 `ok`** ⇒ 一律带 `-v` 核对 RUN 数。

### 24.3 后续路线图（依赖关系图）

```
B-1 ✅ ──┐
         ├──▶ B-3a 🔄（切 5 处，已派发）
B-2 ✅ ──┘         │
                   ▼
              ⛔ owner 拍板「窗口期」
                   │
                   ▼
         ┌─────────┴─────────┐
         ▼                   ▼
   B-3b（切 3 处）      裁决 2 第 1 组
   + 删 v1 四文件       （1–4 项接线）
   + 摘 compile.go         │
         │                 ▼
         └────────▶ B-3c：S3d 切换本体
```

### 24.4 ⏳ 仍需 owner 的两项（不阻塞 B-3a）

| # | 事项 | 时机 |
|---|---|---|
| 1 | **B-2 窗口期**：compose/emphasis 补齐前，x6 部分断言处于「已登记缺口 + 不覆盖」 | B-3b 前 |
| 2 | **裁决 2 逐项**（`R9-decision2-itemized.md`） | 可并行，S3d 前 |

### 24.5 📌 本轮修正的两处自身失误（如实登记，防回退）

| # | 失误 | 已修 |
|---|---|---|
| 1 | §21.2 写「B-3 必须等 B-1/B-2 就位」 | §24.1 改为按函数归属逐处判定 |
| 2 | B-1 派发时说「卡点 v2 不读 PS 适用于全部」 | B-1 实测纠正：只属 `presentation.x6` |

⇒ **共同成因：把「部分适用」当成「全部适用」，未逐项核实适用范围。**
⇒ **推广：给 agent 传「卡点/限制」这类描述时，必须自己先划清适用范围，
否则会被当成全局约束传下去，造成 agent 做无用功或误判。**

---

## 25. B-3a 完成：5 处 v1 断言已切到 v2（2026-10-11 23:3x）

> 提交 `6d28077`（**仅 `internal/conformance/runner.go`**，+189/−24）+ 报告 `0718fa2`。
> **lead 已独立复核：提交边界干净 · `go build ./...` 绿 · 双包 PASS · 剩余 v1 调用点精确等于 3 处。**

### 25.1 🔴 B-3a 纠正了任务书的映射错误（第 3 处 lead 前提错误）

lead 任务书写「`:297 runLevel2` 用 `conformance-level1-quote-to-cash` golden」—— **错**。

| 事实（lead 已实测复核） |
|---|
| `conformance/level-2/quote-to-cash/input/business.ir.yaml` 与 `examples/quote-to-cash/business.ir.yaml` **逐字节相同**（均 **196 行**，`diff` 无差异） |
| ⇒ 二者 v2 产物必然相同 ⇒ `runLevel2` 应用**已存在的 `v2ir/quote-to-cash`**，不是新建的 `conformance-level1-*` |
| agent 实测：其 v2 产物对 `conformance-level1-*` 三产物**全 DIFFER**、对 `quote-to-cash` **全 MATCH** |
| **`procurement` 同理** |

⚠️ **照 lead 任务书原样实现会立刻变红。** 其余 4 处映射实测均正确。

⇒ **推广（本项目第 3 次同型）**：lead 给 agent 的「文件→产物」映射**必须先跑一次 `diff`
确认输入是否真的不同**。⚠️ 特别注意 `diff -r` 的陷阱：`examples/quote-to-cash` 有额外文件
（`README.md`/`ir/`/`scenarios/`/`traceability.yaml` 等）⇒ `diff -r` 报 DIFFER，
但**输入文件本身逐字节相同**。**「目录不同」≠「输入不同」。**

### 25.2 设计判断：DP 折进 backend 检查（agent 决定，lead 复核认可）

**两难**：v2 每样例写 **3** 个产物，v1 只比 **2** 个。

| 选项 | 后果 |
|---|---|
| 不比 DP | 🔴 **绿而空的闸门** —— DP 完全不被验证 |
| 新增 `recordPass` | ⚠️ 计数 50 → 51 ⇒ **下游误判为回归** |
| ✅ **折进 backend check** | 同一 check ID 下同时比对两个产物，`recordPass` 仍只调一次 |

实现见 `runner.go:180`：`sample.compare("backend.ir.v2.yaml", "data.projection.yaml")`
⇒ **DP 真的被比对了**，且计数不变。依据：DP 的 wire 段（L4）本就与 backend 路由面交叉校验。
⇒ lead 判断：**在「不改计数」这个硬约束下，这是正解**，不是妥协。

### 25.3 ✅ 验收四条（agent 自报 + lead 独立复核关键项）

| 判据 | 结果 |
|---|---|
| `go build ./...` 绿 | ✅ lead 亲跑 |
| 双包 PASS | ✅ lead 亲跑（`conformance` + `compile`） |
| **conformance 计数口径不变** | 单跑 **T0 50** / 聚合 **T0 77**。⚠️ agent 的基线是**动代码前亲自跑 `4286088` 建的**，非引用 PROGRESS —— 方法正确 |
| **反向证 6/6 变红** | 改的是样例特有语义字段（address 卫星列 / `unit_scale` / `terminal_state_deny` / `wire:` 段），**非缩进**；每次 exit=1 且报对检查名；还原后 **15/15 md5 与备份一致** |

⚠️ agent 已避开上一批实测到的假绿陷阱（`-run` 正则被 `/` 切分）。

### 25.4 ⛔ B-3 新发现的硬前置（agent 自我纠错，如实登记）

agent 报告初稿称「那 10 个 v1 golden 成死文件」—— **错，它自己推翻了**：

| 事实（lead 已复核） | 位置 |
|---|---|
| `compile_test.go:54-55` 仍在读 `conformance/level-1/quote-to-cash/expected/{backend,frontend}.ir.yaml` | `assertYAMLFile` |
| `masterdetail_test.go:48` 用 `writeGolden` **写回** `backend.ir.yaml`，且受 `UPDATE_GOLDEN=1` 控制 | **能写回，不是只读** |

⇒ **B-3 删 v1 时必须连带处置这两个测试文件**，否则 `./internal/compile` 会红。
⚠️ **「写了断言所以是死文件」是错的** —— 被测试代码引用即活依赖，
**且 `UPDATE_GOLDEN=1` 能写回意味着它还是 golden 的生产者之一**。

### 25.5 当前 v1 依赖剩余精确清单

| 行号 | 函数 | 处置 |
|---|---|---|
| `:712` | `runPresentationX6` | ⏸ 等 B-2 的 γ（**+ owner 窗口期裁决**） |
| `:725` | `runPresentationX6`（`ProjectionOnly`） | 同上 |
| `:805` | `runPresentationNegativeCases`（10 个 `PRES-*` 负例） | 同上 |
| `compile_test.go:54-55` | 测试 | 🔴 **B-3 必须连带处置**（§25.4） |
| `masterdetail_test.go:48` | 测试（可写回） | 🔴 **B-3 必须连带处置**（§25.4） |

`compile.LowerOnly` / `ProjectionOnly` 的**函数定义保留**（仍被 `:712/:725/:805` 调用）。

### 25.6 20 个断言点进度

| 状态 | 数量 | 明细 |
|---|---|---|
| ✅ 已切 v2 | **5 处调用 / 7 个 check ID** | `positive.{backend,frontend}_projection`、`level2.{backend,frontend}_projection`、`level2.{procurement,unit_conversion,lifecycle}` |
| ⏸ 待 γ | **3 处 / 13 个 check** | `x6.{backend,frontend,data}_projection` + 10 个 `x6.negative.*` |

---

## 26. R11 完成：零消费字段接线 3 项 / 登记 pending 2 项（2026-10-12 00:0x）

> 提交 `071f0e7`（10 文件 +526 行）。**lead 已独立复核：build 绿 · 4 包 PASS · conformance PASS ·
> 探针未被改 · golden 仅 5 行**，与 agent 自报完全一致。

### 26.1 逐项处置结论

| 字段 | 处置 | 决定性依据 |
|---|---|---|
| **`ValidationKinds`** | ✅ **接线** | 🔴 **`patterns/registry/tree.yaml:400` 的已批准示例逐字要求 `validations: [acyclic, not_self_parent, not_descendant_parent, root_mode]`**，而 `tree.go:134-143` 从不投影它 ⇒ **注册表契约缺口** |
| **`OptimisticLockField`** | ✅ **接线** | guard 表达式带了字段名，但 **target IR 里无载体**说明要比哪个列 ⇒ 真实断裂 |
| **`CodeField`** | ✅ **接线** | `CatalogMeta` 五个同族**全部已接线**，唯独它被丢弃 |
| **`Paginated`** | ⏸ **登记 pending** `pagination:host_caps` | ⛔ producer 属未批准 pattern；按字面实现会是**行为变更**（见 §26.2） |
| **`PerContextPageSizeOverrides`** | ⏸ **登记 pending**（同上） | 同上 |

### 26.2 🔴 本批最重要的判断：`Paginated` **不该接线**

agent 的论证（lead 复核认可）：
> 按字面把 `Paginated=false` 实现成「抑制分页」，会因**无 producer 可设 true**
> 而让**每个实体都丢分页**，违反 `00-decisions.md:200` 的 v1 等价「分页 envelope」要求
> ⇒ **那是行为变更，不是补缺口。**

⇒ **这正是 lead 派发时最担心的陷阱。** 登记 pending 使其**可见**而非假装生效；
条件挂在「真的声明了」上，**今天不触发** ⇒ pending 产出零变化、探针 15 项未改、计数零变化。

### 26.3 agent 纠正了 lead 的两处事实（第 4、5 处 lead 前提错误）

| lead 原判 | 实测（成立） |
|---|---|
| 「`OptimisticLock` 已接线见 `internal/render/.../crud_behaviors.go:145-147`」 | ⛔ **路径错**：实为 `internal/pattern/crud_behaviors.go`。**更关键**：`:147` 读的是 **pattern 私有 `cfg`**，**不是 capir 字段** ⇒ 同名易误判成「已消费」 |
| 「`ValidationKinds` 是缺口，依据是同族 `QueryIntents` 已接线」 | ⚠️ **依据不够强**。真依据是 **`tree.yaml:400` 已批准示例逐字要求** —— 这是**注册表契约**，比「同族推断」硬 |

⚠️ **第 2 条是方法论升级**：判断「是否缺口」时，**「已批准注册表示例逐字要求」>「同族已接线」**。
后者只是模式推断，前者是契约。

### 26.4 验证与最小影响面

| 项 | 结果 |
|---|---|
| 全仓 `go build ./...` | ✅ 绿（lead 亲跑） |
| `regress.sh test ./internal/{lower,pattern,tir2,capir}` | ✅ PASS（lead 亲跑，capir 无测试文件） |
| `regress.sh test ./internal/conformance` | ✅ PASS（lead 亲跑） |
| **探针 `capabilities_probe_test.go`** | ✅ **未被改**（lead 实测确认 0 处） |
| **golden** | ✅ **仅 `led-erp/backend.ir.v2.yaml` 5 行** —— 唯一使用 tree pattern 的样本 |
| T0 计数 | 单跑 **50** / 聚合 **77** 不变 |

⚠️ **`OptimizationLockField`/`CodeField` 接线后序列化逐字节不变**（零输入声明）
⇒ 这两个改动**当前不影响任何产物**，价值在于「声明即可生效」，而非立即改变输出。

### 26.5 agent 顺带发现（未修，已登记）

`internal/pattern/merge.go:467-497` 的分页合并块**连 `PerContextPageSizeOverrides` 都不搬运**
（其余 5 个同族都搬）⇒ 这是**第四个**零消费点，且是 producer 侧的遗漏。
⚠️ 与 §26.2 的 pending 处置相关：即使未来 producer 就位，merge 也不搬运它 ⇒ **接线前需先修 merge**。

### 26.6 未做项

| # | 事项 | 原因 |
|---|---|---|
| 1 | `DisplayI18n`（`types.go:63`） | 批次外 |
| 2 | `search` pattern status 提升为 accepted | ⛔ **owner 级决策**，agent 正确地未越界 |
| 3 | `merge.go` 的 `PerContextPageSizeOverrides` 搬运 | 需与 §26.2 的 pending 处置一并设计 |

---

## 27. gamma 完成：3 处逐处定性，**2 处偏离任务书预期**（2026-10-12 00:2x）

> 提交 `aadfbaa`（7 文件 +1152 行，含 `gap.md` 206 行 / GAP-011..014）。
> **lead 已独立复核：build 绿 · 三包 PASS · 提交边界干净。**

### 27.1 ⛔ `:805` 的 10 个负例**未删**（agent 偏离任务书预期，lead 复核认可）

lead 任务书写「负例保留为红**或**进 `excluded:`」—— agent 选择**两条都不做**，理由：

1. **实测它们今天在 v1 上真的绿、真的在拦** ⇒ 删是**净损失**
2. ⛔ **`excluded:` 是死 YAML** —— lead 已复核：`internal/conformance/` 与 `conformance/` 全树
   **无任何 manifest 结构体或代码读该键**（grep 命中全是英文单词巧合），
   且这 10 例是 **Go 内联表**（`runner.go:727-738`）不由 manifest 驱动
   ⇒ 写进去「**看起来已登记实则无效**」

⇒ **lead 判断：这是本项目「登记必须可执行」纪律的正确应用。**
一个不生效的登记比不登记更坏 —— 它给人虚假的安全感。
⇒ 10 个负例**继续在 v1 上拦**，等 v2 有 PS 语义后再切。登记 GAP-013。

### 27.2 `:712` backend 切 v2 是**实质覆盖**（agent 纠正 lead 的「缩水」预判）

lead 任务书担心「切过去是覆盖缩水」。agent 实测并给出决定性证据（lead 已复核）：

| v1 golden | 含 `compose`/`emphasis`/`blocks` |
|---|---|
| `presentation.x6/expected/backend.ir.yaml` | **0 处** |
| `presentation.x6/expected/frontend.ir.yaml` | **5 处** |

⇒ **v1 的 backend IR 根本不反映 PS** ⇒ 切 v2 **不丢任何断言**。
新增 golden `internal/compile/testdata/v2ir/conformance-presentation-x6/`。

⚠️ **而 `:712` 的 frontend 断言有意不切** —— 它是**真的 PS 断言**，
而 tir2 无 compose/emphasis/blocks 载体 ⇒ 切过去就是
「**拿不谈 PS 的 golden 比从不读 PS 的编译器：绿且空**」⇒ 登记 GAP-011。

### 27.3 `:725` data_projection 切了，但**注释写明它断言的不是 v1 的 L2**

| | L2 读键集 |
|---|---|
| v1 | `[name, tier]` = **PS 授予并集**（窄） |
| v2 | `[id, name, tier, created_at, updated_at]` = **输入契约基线**（宽） |

⚠️ 二者**语义不同，不可互比**。golden 里 `views: []` 是分叉证据。
⇒ 登记 **GAP-012，待 owner 语义裁决**（这是唯一需 owner 对「语义正确性」表态的点）。

### 27.4 ✅ 新增 `TestPresentationX6V2IsPSIndependent`（本批最高价值）

把「v2 不读 PS」这条**核心论证从注释升级为可执行断言**，且**双向锁定**：

| 断言 | 作用 |
|---|---|
| v2 产物对 PS **必须无反应** | 未来接入 PS 时此测试转红 ⇒ 前提失效立即可见 |
| v1 **frontend** 对 PS **必须有反应** | 防「PS 其实一直没接线」被误当成正常 |
| v1 **backend** 对 PS **必须无反应** | 锁定 27.2 的关键事实 |

⚠️ **为什么这条重要**：若无此测试，下批接入 PS 时只会表现为
「golden 漂移 → regen 即过 ⇒ 前提失效无人知晓」——**静默的失效最贵**。

### 27.5 🔴 GAP-014：排期陷阱

**S6a 的增量是 interact/layout/blocks，不含 compose/emphasis**（agent grep 任务书零命中复核）。
⇒ 即便 S6a 全做完，**x6 的 6 个 `generated_target` 仍有 3 个无 v2 等价物**。
⛔ **「等 S6a 就能关 GAP-011」是错误假设** —— 必须写进 S6a 的验收判据。

### 27.6 验证

| 项 | 结果 |
|---|---|
| `go build ./...` 全仓 | ✅ 绿（lead 亲跑） |
| 三包 regress（conformance/compile/lower） | ✅ PASS（lead 亲跑） |
| **conformance 计数** | **T0 50 / 聚合 77，与基线一致** —— ⚠️ 因**未删负例**故未降；报告 §5 逐项对账 `7+10+2+8=27` |
| **反向证 5/5** | 含**反转新测试极性**后 3 条子断言逐个报红 |

### 27.7 两处自我纠错（agent 如实登记）

1. 授权探针**选错变量**（改 `readable_by` 角色数对产物无影响，一度误判为断言盲区）
2. 反向证首轮用**非法 PS 值**导致「红但红错原因」⇒ **红不等于对**，须确认红在预期位置

### 27.8 ⏳ gamma 批次后仅剩 1 项需 owner

**GAP-012：v2 的 L2 语义（输入契约基线，宽）是否应取代 v1 的 PS 授予并集（窄）？**
⚠️ lead 意见：这是**产品语义决策**，不宜由我或 agent 认定。
但**不决策的后果是**：`:725` 的断言只证明「v2 产物 == v2 golden」，
**不证明这个语义是对的** —— 闸门在，但验证的不是目标语义。

---

## 28. ~~owner 裁决 GAP-012：v2 的 L2 取输入契约基线（宽）~~ 🔴 **本节裁决已作废（2026-10-12 00:3x）**

> ⛔⛔⛔ **警告：本节的「宽基线」裁决已被 owner 主动停止并反转，详见 §29。**
> **有效裁决见 §29**：L2 **必须**取「PS 授予并集」（窄）。
> 核心准则：**BIR 是业务基石，PS 是产品设计；PS 决定页面呈现什么，
> 也就是由需求决定 API 应该返回什么。**
> ⛔ **本节下方关于「宽基线是 RULING」「该裁决推翻了 v1 论证」的表述一律不得采纳** ——
> 它们是**错的方向**。本节仅保留为**决策演化史的记录**，以防后人误引。
> ⚠️ 特别提示：本节 §28.3 引用了 `entities.go:220-223` 的 v1 论证作为「被推翻」的对象 ——
> **事实恰好相反：那段论证与 owner 的最终裁决一致**（lead 当时未质疑，属已登记的失误）。

### 28.1 裁决内容

**v2 的 L2 语义采用「输入契约基线」（宽），取代 v1 的「PS 授予并集」（窄）。**
⇒ GAP-012 从「语义裁决待定」转为**已裁决**，`x6.data_projection` 断言点
「断言的是 v2 实际发出的基线形状 + auth_trimmed 裁剪」这一既有实现**成为正确口径**，无需改动。

### 28.2 ⚠️ lead 必须指出：这条裁决**推翻了 v1 的一条设计论证**（不是纯实现细节）

v1 的 L2 **不是**任意选择，它有明确的书面论证（`internal/projection/entities.go:220-223`，
lead 已读原文）：

> *"L2 is exactly the union of what its views were granted. Using anything else —
> the entity's full field list, the resource shape — would make the answer
> **"what does the API return"** when the question is **"what did a page ask for"**,
> and the two differ whenever a field is declared but unread."*

⇒ **该论证明确反对宽基线。** 你的裁决等于**选择「API 返回什么」而非「页面要什么」**
作为 L2 的语义。这**可以是正确的选择**（宽基线更简单、更安全默认），
但它是**产品语义决策**，不是「v2 还没实现 v1」的权宜之计。

⇒ **因此 GAP-012 不能简单标「已解决」**，应改写为：
**「语义已裁决（宽基线），但 v1 的窄语义论证被有意推翻」** ——
需在 `00-decisions.md` 登记为**已批准的 v1→v2 语义变化**，
否则将来会有人按 `entities.go` 的注释把它「修回」窄语义。

### 28.3 ✅ 已核实：无实现层阻塞

| 检查 | 结果 |
|---|---|
| `TestEntityProjectionGetKeysEquivListKeys`（`entities_test.go:121`，S1 不变量 `GetKeys ≡ ListKeys`） | ✅ **仍 PASS** —— 宽基线同时改 `ListKeys` 与 `GetKeys`（`baseline.go:168-169` 同源赋值），不变量不被破坏 |
| `regress.sh test ./internal/projection ./internal/lower ./internal/conformance` | ✅ 三包 PASS（lead 亲跑） |
| conformance 计数 | 无需改动（`:725` 断言逻辑不变，只是口径从「待裁决」变「已确认」） |

### 28.4 ⛔ 由本裁决**新产生**的待办（不是缺口，是登记义务）

| # | 事项 | 理由 |
|---|---|---|
| 1 | **在 `00-decisions.md` 登记 L2 语义变更** | 否则 `entities.go:220-223` 的旧注释仍是「现行设计」，会被后人当作 bug 改回 |
| 2 | **改写 `entities.go:220-223` 注释** | 它的论证现在只适用于 v1；不加限定词会误导 |
| 3 | **GAP-012 状态从「待裁决」改为「已裁决」** 并保留论证推翻的记录 | 关闭的是「待定」，不是「差异」 |
| 4 | ⚠️ **重核 T12a 的 v1 等价清单是否含 L2** | `00-decisions.md:200` 的 v1 等价要求若含 L2 读形状，**此项会被判为回归**。lead 已查 `internal/` 无 v1 等价检查代码，但 T12a 文档层未逐条核 |

⚠️ **第 4 项是唯一可能推翻裁决可执行性的因素**，建议在改任何代码前先确认。

### 28.5 本裁决与 GAP-011 的关系（**不变**）

⚠️ **裁决 L2 ≠ PS 已接入。** GAP-011（`x6.frontend_projection` 的 PS 语义
compose/emphasis/blocks 在 tir2 无载体）**仍 open**，与本裁决无关。

⇒ 「L2 取宽基线」这个选择实际上**降低了对 PS 的依赖**（不强制要求 PS 进 v2 才能定 L2），
但 **PS 自身的呈现语义仍然缺失**。GAP-014（S6a 不含 compose/emphasis）**依旧成立**。

---

## 29. 🔴 owner 裁决反转：L2 **必须**取 PS 授予并集（窄），推翻 §28（2026-10-12 00:3x）

### 29.1 owner 的核心准则（**本项目的顶层原则，优先于任何实现便利**）

> **BIR 是业务基石，PS 是产品设计。
> PS 决定了页面呈现什么，也就是由需求决定 API 应该返回什么。**

⇒ **L2 读形状必须取「PS 视图授予的并集」（窄），不是「输入契约基线」（宽）。**

⚠️ **§28 的裁决（宽基线）已被 owner 主动停止**，§28 记录的 4 项登记义务全部作废。
**owner 已回滚**：正在落实 §28 的 agent 已停止，其工作区改动已 `git restore` 清理，
**未入库**（HEAD 仍为 `b975cda`）。

### 29.2 权威依据：sc-mini 的实现（owner 指定参考，本项目已实测）

`~/Projects/sc-mini/internal/pass/wire_readshape.go` —— 这是 L2 读形状的权威来源。

**核心注释（lead 已读原文）**：
> *"This file computes the **closed response key sets** (2b-1a): for every entity,
> the exact keys its list read and its entity read return. The sets are
> **unions of what the views declare** — **a response shape nobody declared is how
> phantom keys and silent drift get in, so none is invented here.**"*

⇒ **sc-mini 的立场比「PS 决定返回什么」更强：未声明的响应形状是「幽灵键 + 静默漂移」的成因，
因此**不允许凭空发明**。**宽基线正是「凭空发明」。**

**精确派生规则（`backendReadShapes`，lead 已读 `:22-35`）**：

| 读端点 | 键集来源 |
|---|---|
| **`ListKeys`** | 每个 **list 视图的 `RowFields`** ∪ **任何 form 的 lookup 源读取本 catalogue list 端点的键**（`id`/`display`/`sentinel`） |
| **`GetKeys`** | 每个 **detail 视图的 `DetailFields`** ∪ **每个 edit form 的 `InputFields`** |

⚠️ 注释明确：*「两个消费者对一个 GET 有两种不同需求，**用并集解决而非分叉端点**」*
⇒ **这推翻了我方 v2「`GetKeys ≡ ListKeys`」的 S1 不变量的适用性讨论** ——
sc-mini 是**两个端点两套键集**，且 `ListKeys` 与 `GetKeys` **可以不同**。

### 29.3 ⚠️ sc-mini 有、我方 v2 **完全缺失**的机制（这是「丰富 sc-mini 未完善部分」的靶心）

| # | 机制 | sc-mini | 我方 v2 | 后果 |
|---|---|---|---|---|
| **1** | **跨实体的 lookup 源并入** | ✅ `:74-92` 其他实体 form 的 `LookupKeys` **并入本实体 list 闭集** | ❌ 无 | 🔴 **v2 会漏键**：A 实体 form 的下拉读 B 实体列表，B 的响应必须带 lookup 键，否则 select 读不到 |
| **2** | **edit form 的 `InputFields` 并入 `GetKeys`** | ✅ `:103-110`（且**只有 mode=edit 才算**，非 edit 的 form 不算消费者） | ❌ 无 | 🔴 编辑页 prefill 会缺字段 |
| **3** | **「无消费者端点」回退到全模型键集** | ✅ `:31-33` *"An endpoint no view consumes falls back to the full model key set, so an API surface that outlives its screens keeps its shape instead of collapsing"* | ❌ 无 | ✅ **这条是 v2 宽基线唯一站得住的理由**，但 sc-mini 把它限定为**兜底**而非默认 |
| **4** | **system-carry 键豁免** | ✅ `id` + 两个审计时间戳**恒存在**，豁免裁剪断言 | ⚠️ 我方由输入契约表派生，语义不同 | 需对齐 |
| **5** | **`authTrimmedKeySet` 在派生期就剔除** | ✅ `:53` `suppressed := authTrimmedKeySet(ent)`，`addList`/`addGet` 内直接跳过 | ⚠️ 我方有 `cropped` 但需核实是否同层 | 需对齐 |

### 29.4 我方 v2 当前实现的定性（`internal/projection/baseline.go:42` `DeriveV2`）

**从「已裁决的宽基线」改判为「尚未实现的窄基线占位」。**

⚠️ **但不能简单改窄**：sc-mini 的窄是「**视图声明的并集**」，
而我方 v2 **没有 PS 视图**（`runV2` 不读 `presentation.yaml`）⇒ **没有可授予的集合**。
⇒ **正确路径是「让 v2 消费 PS 然后派生窄键集」，不是「把宽基线调窄」。**

⇒ 这使 **GAP-011（PS 未接入 v2）从「x6 的一个断言缺口」升级为「L2 语义的核心前置」**。

### 29.5 由此产生的排期影响

| 项 | 变化 |
|---|---|
| **GAP-012** | 🔴 **重新 open**，且**不再是「窄 vs 宽哪个好」的语义裁决**（已裁决：窄），而是**「PS 未接入导致无法派生」的实现缺口** |
| **GAP-011** | 🔴 **升级**：从 x6 局部缺口升为 L2 语义核心前置 |
| **GAP-013**（10 负例） | 影响面扩大 —— 它们校验的正是 PS 语义 |
| **GAP-014**（S6a 不含 compose/emphasis） | ⚠️ **更要紧**：S6a 不做 compose/emphasis ⇒ L2/L3 的呈现侧仍缺一块 |
| **B-3b**（删 v1 最后 3 处） | ⛔ **不得执行** —— v1 的 PS 派生是当前唯一正确的实现，删了就只剩宽基线 |

### 29.6 📌 本轮再次出现的失误（lead 自省，防回退）

**lead 在 §28 接受了「宽基线」裁决，未质疑其与 owner 更早确立的架构原则冲突。**
⚠️ 事实是：**`entities.go:220-223` 那段 v1 论证与 sc-mini 的实现完全一致**，
lead 当时已读到原文，却仍在 §28.2 指出「该裁决推翻了 v1 论证」而**未提出它可能本就正确**。

⇒ **推广：遇到「某处实现与我的判断不一致」时，先假设「实现方是对的、我漏了依据」，
再考虑「实现过时了」。** 尤其当实现方是**另一个已验证的项目**（sc-mini 有 28,750 LOC 与 233 诊断码）
而我的判断来自**几分钟的推断**。

---

## 30. R12 完成：L2 已接线，owner 裁决**已生效**（2026-10-12 00:5x）

> 提交 `a2362ed`（实现）→ `a0ba482`（注释）→ `86b87c3`（接线）+ 2 报告。
> **lead 已独立复核：`go build ./...` 绿 · `regress.sh test ./...` 全量零 FAIL · v1 路径零 hunk。**

### 30.1 ✅ 裁决生效：L2 现由 PS 驱动

`internal/compile/compile.go` 的 `runV2`（`:309/:316/:318`）现读 PS：

```
spec, found, _, perr := presentation.LoadFromDir(opts.InputDir)   // 与 v1 runPasses:559 同入口
if found { proj = projection.DeriveV2FromPS(check.Capability, spec) }  // 有 PS → 窄（授予并集）
else      { proj = projection.DeriveV2(check.Capability) }              // 无 PS → 宽（兜底）
```

⚠️ **`DeriveV2` 保留未删**（`:318`）—— 对应 sc-mini 的
*"An endpoint no view consumes falls back to the full model key set"* ⇒ **回退是设计的一部分**。
⚠️ **`runPasses`（v1 路径）零 hunk**（lead 用 `git show | grep -E '^[-+].*runPasses'` 核实为空）。

### 30.2 ✅ `ps:*` pending **7 项一项未减**（agent 依据产物实测，不是推断）

理由：接线后两个带 PS 输入的 `frontend.ir.v2.yaml` 与接线前**逐字节相同**
⇒ **7 项全是「页面怎么呈现」，接线动的是「API 返回什么」** ⇒ 无一项因接线而通。
仅修正 `lower.go` 注释里两处**因接线而失真的旧论断**（保留可核对性，**非减项**）。

⚠️ **这是本批最重要的纪律执行**：agent 手上有「减 pending 让清单变短」的动机，
但它**用产物实测证明减不了**，并选择**只修注释**。
若按「接线了总该有些通了」的直觉去减，就是**把已登记缺口变成静默缺失**。

### 30.3 🔴 agent 两次自我纠错（都值得记）

| # | 它犯的错 | 纠正 |
|---|---|---|
| 1 | 初版断言「DP 必须随 PS 变化」，在接线**正确**时红了 | 根因：x6 的 Customer `ssn` 被 field-security 裁掉 ⇒ **窄规则与宽基线得到同一键集** ⇒ **断言错了不是代码错了** |
| 2 | — | ⚠️ 第 2 条即「红不等于对」的又一实例：**红可能是断言写错，不是实现错** |

### 30.4 🔴🔴 最关键发现：**两个既有 PS 输入都无法证伪接线**

实测：**全仓仅 2 个输入带 PS**（`examples/crm` / `conformance/extensions/presentation.x6/input`），
且**两者的 PS 都授予了全部字段** ⇒ **对着「完全忽略 PS 返回全字段」的编译器，两个 golden 一样绿**。

⇒ **若只看既有 golden，接线与否不可区分** —— 这正是「绿而空的闸门」的最隐蔽形态：
**闸门是绿的，但它对这次改动不敏感。**

⇒ agent 因此**自建 fixture** `TestV2NarrowsToTheDeclaredKeys`：
两个视图授予**不同子集**，`tier` **未被裁剪却不在 form 授予里** ⇒ 它从 `get_keys` 消失
**只可能由窄规则解释**；且 `get_keys ≠ list_keys` 是 `DeriveV2` **结构上无法产生**的。

### 30.5 golden 归因（lead 已独立核实：变化确为纯键序）

`internal/compile/testdata/v2ir/crm/` 两件变，`git show | grep -E '^[-+][^-+]'` 显示
**只有键的顺序变化，集合逐项相同**（`name/email` ↔ `email/name` 等）
⇒ 根因是 `viewConsumptionSet` 返回**字母序**而 `DeriveV2` 用**契约序**。
x6 三件 + 其余 5 个 example **全部逐字节不变**。

### 30.6 ⚠️⏳ 接线暴露的**既有耦合缺陷**（agent 发现，未修，已如实登记）

**窄 L2 会与 BIR 驱动的页面列相撞**，实测报
`wire: page /customers reads key "tier" ...`。

**根因**（lead 已核实 `internal/lower/frontend.go:56-67`）：`out.Columns` 来自
`page.ListColumns`（**BIR 驱动**），而 `read_shape` 现来自 **PS**
⇒ 两套来源在 crosscheck 处必然对不上。

⚠️ **这不是接线引入的缺陷，是接线暴露的既有耦合** —— 页面侧从未接 PS。
agent 选择**绕开**（让测试对准 L2 规则）而**不硬接**，判断正确：
硬接会把「页面侧没接 PS」这个问题伪装成已解决。

### 30.7 未完成项

| # | 事项 | 性质 |
|---|---|---|
| 1 | **页面列也接 PS**（解 §30.6 的耦合） | 🔴 **应优先** —— 否则 `wire:` 诊断会在更多场景触发 |
| 2 | **PS 诊断在 v2 上仍不是门** | 改 fatal 会动 conformance 记录的 exit code ⇒ **属独立决策** |
| 3 | `runner.go:756-781`「v2 = 输入契约基线」注释已过时 | 超出文件域，未改 |
| 4 | `schemas/presentation.spec.schema.yaml` 缺 `mode` / `detail` 种类 | sc-mini 有、我方无 ⇒ create form 会撑宽 `GetKeys`（R12 已注释登记） |

### 30.8 进度更新

| 项 | 变化 |
|---|---|
| **GAP-012** | 🔴 从「实现缺口（PS 未接入）」→ **已解决**（PS 已接入，L2 已由 PS 驱动） |
| **GAP-011**（frontend PS 语义） | ⚠️ 仍 open，但**性质变了**：不再阻塞 L2，改为呈现侧独立缺口 |
| **B-3b**（删 v1 最后 3 处） | ⏸ 可考虑启动 —— 但 §30.6 的页面侧耦合意味着 **v1 与 v2 仍有行为差异**，建议先解 §30.6 |

---

## 31. owner 三问的 lead 侧取证（2026-10-12 05:5x）

> ⚠️ **本节全部为 lead 亲核实测**，两处纠正了 owner 问法中的隐含假设。

### 31.1 问一：form 需区分 create/edit —— 核实结果：**载体已存在，缺的是投影**

| 事实（实测） | 位置 |
|---|---|
| 我方 `tir2.Page` **已有 `Mode` 字段** | `internal/tir2/frontend.go:27`，注释原文：*"Mode is create \| edit, only on form pages. **Not emitted yet**"* |
| 我方 PS schema 的 view `kind` 枚举只有 `[list, form]` | `schemas/presentation.spec.schema.yaml:45` |
| 我方 PS **顶层只有 `views`，无 `pages` 层** | 同上（`:29 views` 是第一个顶层 key） |
| ⇒ **当前 create 与 edit 无法区分** ⇒ create form 的字段也计入 `GetKeys` | R12 已注释登记该副作用 |

**⇒ 修法不是新建载体，而是「把 PS 的 page mode 投影到 `tir2.Page.Mode`」。**
⚠️ 但这需要 PS schema **先有 mode 字段**（当前无）⇒ **两步：schema 加字段 → lower 投影**。

### 31.2 ⚠️ 纠正 owner 问法中的一处假设：sc-mini 的 form mode **也只有两种**

owner 说「甚至可能还有其他多种形式的 form」。实测：

| | 取值全集 | 位置 |
|---|---|---|
| **sc-mini `page.Mode`** | **仅 `create` / `edit`** | `internal/capir/types.go:27-28` |
| **sc-mini `ViewKind`** | `list` / `form` / `detail` / **`dashboard`** | `internal/capir/types.go:22-25` |

⇒ **sc-mini 也只区分 create/edit 两种 form**，没有更多 form mode。
⚠️ lead 一度把实例里的 `mode: dbl/nsew/side/stack` 当成 page mode，
**实为 `LayoutNode.Mode`（布局）**（`internal/tir/frontend.go:141`）——
⚠️ **sc-mini 有两个不同的 `Mode` 字段**，`Page.Mode`(create/edit) 与 `LayoutNode.Mode`(布局) 同名不同义。
⇒ 这是本项目登记过的「同名不等于同源」判据的**新实例**（见 MEMORY 判据七）。

⚠️ **sc-mini 有 `dashboard` 视图而我方没有**（我方 `kind` 只有 list/form）。
⚠️ `ViewDashboard` **不参与 L2 派生**（`wire_readshape.go` 中零命中）⇒ 它不属本次裁决范围，
但**它是 sc-mini 有、我方无的第三种视图形态**，应登记。

### 31.3 问二：API 的两类来源 —— **已派 `api-origin` 取证，不预判**

owner 问：「有些 API 是由于 PS 需求引起的，也有些 API 是预留给第三方系统的。
**这两者是否都应该保留？处理上有什么区别？**」

⚠️ **lead 不预判答案。** 该问题需代码事实支撑，已派 `api-origin` agent 实测：
Q1 端点来源逐个分类（PS 驱动 / Pattern 驱动 / 双重驱动）
Q2 「第三方系统 API」在代码里**有无痕迹**（多路检索，若无则明确说「没有」）
Q3 实测「删掉 PS 后哪些端点消失、哪些不受影响」
Q4 基于事实的建议，**若事实不足则如实说不足并列出需 owner 补充的问题**

⚠️ **lead 已知的相关事实**（供 agent 交叉验证，不作结论）：
- 全部 `internal/pass` v1 文件未删 ⇒ **v1 的 Pattern 驱动端点生成路径仍在**
- `patterns/registry/` 含 `webhook` / `service` / `import-export` / `reporting`
  等疑似面向外部系统的 pattern ⇒ **需确认它们的端点是否算「第三方 API」**

### 31.4 问三：计划是否与裁决相符 —— **已派 `plan-audit` 逐份审查**

范围 `docs/planning/integrate-sc-mini/` 全部 `.md`（含 `reports/` 与 `tasks/`）。
⚠️ **lead 已预判两处最可能冲突的位置**（供 agent 验证，不作结论）：
1. `00-decisions.md` —— 权威决策文件，是否仍把 v1 窄语义当「设计论证」而未说明已采纳为 v2 口径
2. 是否有计划曾论证「宽基线更好」⇒ 若有，需标注该结论**已反转**

---

## 32. R13 计划一致性审查完成（2026-10-12 06:0x）

> 报告 `reports/R13-plan-consistency-audit.md`（agent 唯一新增文件，主 worktree 零代码改动）。
> **lead 已独立复核全部 🔴 项与 Q2 的否定性结论**（原文比对 + 两手段复验）。

### 32.1 Q1 审查结果：🔴 1 条（阻塞）+ 🟡 2 条

#### 🔴 唯一阻塞项：`00-decisions.md` **全文未登记窄基线裁决**

| 位置 | 现状（lead 已读原文） | 问题 |
|---|---|---|
| `00-decisions.md:39` | 只说「L2 每个实体的聚合（ReadShape）：由 L1 派生，方向不可逆」 | ⚠️ 未提「由 PS 授予并集」这个已裁决口径 |
| `00-decisions.md:126` | ⚠️ 仍写 **`mode: create\|edit`「放在 S3 做」** | **S3 早已交付** ⇒ 陈旧。且它还写着「届时 L2 的 GetKeys 与 ListKeys 正式分开」——**这一条至今未实现**（见 §32.3） |
| `00-decisions.md:49` | 硬约束第 2 条：**「不移植 sc-mini 的 `internal/pass/wire_readshape.go`」** | 🔴 **最危险的一条**：owner 已指定该文件为**权威参照**，而这条「不移植」现会被误读为「其语义也不采纳」 |

⚠️ **`:49` 的真实意图**是「DP 语义只写在 `internal/projection`，不把 sc-mini 的代码搬进来」
（同句第 1 条约束）⇒ **它说的是「不搬代码」，不是「不采纳语义」**。
⇒ **建议改法**：在该条补一句限定「不移植**代码**；其 L2 语义已于 2026-10-12 被采纳为本项目口径」。

#### 🟡 两条陈旧项

| 位置 | 问题 |
|---|---|
| `PROGRESS.md:983` §28 | 宽基线裁决**正文无作废标记**，需读到 `:1048` 才知道已被推翻 |
| `gap.md:763` | GAP-012 仍写 `open（语义裁决待定）`，与 `PROGRESS.md:1199`「已解决」**直接矛盾**（跨目录） |

⚠️ `gap.md:884` 还写「`data_projection.derived` **受 GAP-012 阻塞**」⇒ **阻塞已不存在**，会误导后续排期。

### 32.2 Q2（owner 问「API 两类来源」）审查结果：**计划里不存在这个分类维度**

⚠️ lead 已两手段复验（`第三方` / `第三方 API` / `第三方接口` 在全目录检索，排除 PROGRESS.md）：
**业务语义上的「第三方」命中仅 `S7a-2a.md:363` 一处**（指关联实体，属另一语境）
⇒ **确认计划未建立「PS 驱动 API / 第三方 API」这个分类**。

**离该问题最近的三处机制（从未被放在一起比较）**：

| # | 位置 | 内容 | 与 owner 问题的关系 |
|---|---|---|---|
| 1 | `R12-l2-wiring.md:34-36` | sc-mini 规则原文 *"An endpoint no view consumes falls back to the full model key set, so an API surface that **outlives its screens** keeps its shape"* | 🔴 **最接近「预留 API」** —— 「不再有页面但仍保留形状的 API 面」正是 owner 所问 |
| 2 | `tasks/S3c:29` | 「**无 PS API** 使用已批准的显式基线读契约」 | ⚠️ **承认该类别存在，但未说它从何而来** |
| 3 | `00-decisions.md:51` + `tasks/S7a:20` | 分析轨独立声明消费集合，不复用 PS 消费结果 | ⚠️ 是「PS vs 非 PS」二分的最早雏形 |

⇒ **三处各自成立，但没有统一框架**，也**从未讨论产品处置**（谁声明这类 API、
页面删除后是否退役）。

### 32.3 Q3 审查结果：form mode **覆盖良好，不是缺口**

3 处独立登记（`00-decisions.md:126` / `tasks/S3a:28` / `R12-l2-ps-driven-keys.md:49-53,194-196`），
连「create form 撑宽 `GetKeys`」都写进了代码注释。

⚠️ **纠正 lead 的前提**（agent 实测，lead 已复核）：`PROGRESS.md:1213` 提到的
`tir2.Page.Mode` **字段已存在**（注释 "Not emitted yet"）⇒ 缺的是**生产者**，
**建议不新立项**，推进两步修法（PS schema 加 `mode` → lower 投影）。

⚠️ **但 §32.1 的 `:126` 显示「GetKeys 与 ListKeys 正式分开」至今未实现**
⇒ 这与 Q3 的「覆盖良好」并不矛盾：**计划覆盖了，但实现未跟上**。

### 32.4 未读声明（agent 如实登记）

`PROGRESS.md:1-982` 与 `:1420-末尾` 未读；6 份大文件只做定向 Grep。
但已用全目录 `L2|窄|宽|基线|授予并集` 交叉扫，**未发现早于 §28 的宽基线论证**
⇒ 遗漏风险低但非零。

---

## 33. 🔴 R13 API 来源分析：**owner 问二的前提不成立 —— 两类 API 都不存在**（2026-10-12 06:2x）

> 报告 `reports/R13-api-origin-analysis.md`（基线 SHA `a2cc974`，隔离实验已清理）。
> **lead 已独立复核全部核心论断，发现 1 处 agent 误判并修正（见 §33.5）。**

### 33.1 核心结论：**代码里没有「第三方 API」这个类别**

agent 双路复验（lead 已复核其方法有效性）：搜 `third-party` / `external system` /
`public API` / `openapi` / `integration endpoint` / `consumer-facing` ⇒ **全部 0 命中**；
对照搜 `webhook` 得 **57 命中** ⇒ **证明 grep 有效**（非工具故障）。

`tir2.Endpoint`（`internal/tir2/endpoint.go:5-109`）**无任何受众/可见性字段**
⇒ **IR 层根本没有「这个 API 给谁用」的概念**。

### 33.2 最强实证：`sync_erp_order` 不产生路由

`conformance/extensions/service.x6` 有一个名为「同步 ERP 订单」的 Declared Service，
名字听起来正是「预留给第三方系统的 API」。但 `internal/tir2/service.go:24-27`（lead 已读原文）：

> *"the backend lowering **generates no route, no endpoint, and no caller for a service**
> (L4 does not route services — RFC-0019 §6). The contract and the once implementation
> are the only products."*

⇒ **实测产物里零路由。** 它只产出「契约 + 一次性实现」，不产出 API。

⚠️ **`webhook`** 是唯一带 third-party 字样的 pattern，但它是**出站**且写入
`WebhookEndpoints`（**不是 `Endpoints`**），止步于 CapIR ⇒ **从不生成入站路由**。

⚠️ 「Integration Contract」概念**只存在于** `theory/DATA-PROJECTION.md:198-229`，
**无任何代码读取**。

### 33.3 端点的真实来源：**CapIR 能力，与 PS 无关**（lead 已从代码链路核实）

```
lower.go:152   backend.Endpoints = append(backend.Endpoints, endpoints...)
lower.go:141   endpoints, err := l.lowerEndpoint(ec, in, authz)
endpoint.go:25 func (l *lowering) lowerEndpoint(ec *capir.EntityCapabilities,
                                                 in *capir.EntityInput,
                                                 authz *entityAuthz) ([]tir2.Endpoint, error)
```

⚠️ **`lowerEndpoint` 的参数里没有 PS** ⇒ 端点**纯由 CapIR 能力派生**。
⇒ **依赖方向与 lead 此前的心智模型相反**：不是「PS 派生页面」，而是
**「端点动作派生页面」**（页面列来自 BIR / PS，但端点本身来自 CapIR）。

### 33.4 实测：删掉 PS 后端点**一个都不少**（agent 在 `/tmp/api-origin` @ `a2cc974` 实跑，lead 已复核方法）

| 观察 | 结果 |
|---|---|
| 删 PS 前后 `examples/crm` 端点计数 | **均 3**，页面**均 9** |
| `endpoints:` 段 | **254 行字节完全一致** |
| `frontend.ir` | 同 md5 |
| `backend.ir` | md5 不同，diff **46 行全是 `read_shape` 字段顺序变化，集合相同** |
| `quote-to-cash`（无 PS） | 7 端点，`capability.ir` 显示 patterns **全为 crud**，形态与 crm **完全同构** |

⇒ **删 PS 不删端点、不删动作，只改字段顺序。**

### 33.5 ⚠️ lead 修正 agent 的一处误判

agent 称「attachment pattern 产出 3 个端点却零页面，且确实渲染成真实 Laravel 路由」。
⚠️ **lead 复核不成立**：
- v2 侧 `internal/lower/lower.go:510-513` 明写 attachment 是
  **`pattern:attachment` pending**，*"no file behavior exists"* ⇒ **不产出端点**
- v1 侧 `internal/pass/` 中 grep `Attachment` 与 `endpoint|route` **零命中** ⇒ **也不产出端点**

⇒ **该「attachment 产出 3 个端点」的论断无代码支撑**，很可能是把 v1 侧的某个测试 fixture
误当成产物。**连同它附带的 Q-d「路由渲染异常」一并撤回，不作为 owner 决策依据。**
⚠️ 这是本项目纪律「**断言里提到某对象先确认它存在**」的又一实例。

### 33.6 ⚠️ owner 问二的前提需要修正

owner 问：「有些 API 是由于 PS 需求引起的，也有些 API 是预留给第三方系统的，
**这两者是否都应该保留？处理上有什么区别？**」

**实测结论：这两类目前都不存在。**

| owner 假设 | 实测 |
|---|---|
| 「有 API 由 PS 需求引起」 | ⛔ **端点全部来自 CapIR 能力**，`lowerEndpoint` 不吃 PS（§33.3） |
| 「有 API 预留给第三方系统」 | ⛔ **代码里零痕迹**，且 IR 层无「受众」概念（§33.1）；最像的 `sync_erp_order` 明文不产路由（§33.2） |

⇒ **现无可取舍的对象。** 在下面 Q-a 得到回答前，
**不建议对任何现有端点做保留/删除决策。**

### 33.7 ⏳ 需 owner 回答的 4 个问题（agent 已列，lead 补充第 1 项为最关键）

| # | 问题 |
|---|---|
| **Q-a** | 🔴 **你所说的「预留给第三方系统的 API」，是已存在的哪几条，还是尚未实现的 Integration Contract？** 若指后者，则问题是「要不要实现」而非「要不要保留」 |
| Q-b | 「API 给谁用」是否需要成为**显式声明**（而非隐含推断）？若需要，IR 需要加受众/可见性字段 |
| Q-c | 若将来有非 PS 驱动的 API，它的 L2 读形状**由谁声明**？（现在只能落回 `DeriveV2` 的宽基线兜底） |
| Q-d | 非 PS 的读端点是否**应当退役**？退役判据是什么（无人调用即退役？） |

### 33.8 顺带澄清：当前「两类」的分界其实是有的，只是与 owner 的命名不同

| 实际存在的分类 | 内容 | 位置 |
|---|---|---|
| **PS 驱动的读形状** | L2 = PS 授予并集（窄） | `DeriveV2FromPS`（R12 已接线） |
| **无 PS 的读形状** | L2 = 输入契约基线（宽），对应 sc-mini *"outlives its screens"* 兜底 | `DeriveV2` |
| **分析轨** | 独立声明消费集合，不复用 PS | `00-decisions.md:51` + `tasks/S7a:20` |

⚠️ **所以 L2 的两分支是「有 PS / 无 PS」，不是「PS 驱动 / 第三方驱动」。**
⇒ 这个区分**已在代码里成立**，缺的只是「无 PS 的那些端点具体是谁」这一事实性说明。

---

## 34. R13 两份报告交叉验证后的澄清（2026-10-12 06:3x）

### 34.1 🔴 防误读纪律：**「字节一致」≠「窄规则无效」也≠「窄规则已验证」**

`plan-audit` 提出的这条澄清（lead 已复核，**成立**）：

| 事实（lead 已实测） | 位置 |
|---|---|
| x6 的 `presentation.yaml` 的 `columns:` **仅 1 处** | `conformance/extensions/presentation.x6/input/` |
| crm 的 `presentation.yaml` 的 `columns:` **仅 2 处** | `examples/crm/` |
| ⇒ **两个 PS 样例都授予几乎全部字段** | ⇒ **窄规则在它们身上与宽基线等价** |

⚠️ **因此 §33.4 的「字节一致」有两种读法，只有一种对**：

| ❌ 错误读法 | ✅ 正确读法 |
|---|---|
| 「删 PS 前后 backend 一致 ⇒ **窄规则没生效**」 | 删 PS 走了 `DeriveV2` 兜底 ⇒ 一致是**预期**的 |
| 「两个 golden 一致 ⇒ **窄规则已验证**」 | ⛔ **不成立**。二者都能被「完全忽略 PS 的编译器」骗过 |

⇒ **只有 R12 自建的 `TestV2NarrowsToTheDeclaredKeys` 能证伪窄规则**
（两视图授予不同子集，`tier` 未裁剪却不在 form 授予里）。
⇒ **推广（新增 MEMORY 判据八）：报告「产物字节一致」时必须写明「一致是因为规则不敏感
还是因为规则等效」。这两者的含义完全相反。**

### 34.2 路径澄清：agent 报的 `crud.go:144` 在 **pattern 层**（lead 已核实）

两个 agent 均报「端点产出在 `crud.go:144` / `search.go:160` / `attachment.go:150`」。
⚠️ **lead 核实：这三个文件在 `internal/pattern/`，不是 `internal/lower/`**
（`internal/lower/` 下无这三个文件；我先前一次 `sed` 就已踩到「No such file」）。

**完整链路（lead 串联，两端均已核实）**：

```
Pattern 层（internal/pattern/crud.go:144）
    └─ 声明 capir.EndpointCap{Restyle:"rest_resource", ...}   ← 生产者：Pattern 声明能力
        └─ CapIR（capir.EntityCapabilities.Endpoints）
            └─ lower 层（internal/lower/lower.go:141 → endpoint.go:25 lowerEndpoint(ec, in, authz)）
                └─ tir2.Endpoint                                        ← 消费者：lower 渲染
```

⚠️ **`lowerEndpoint` 的参数里没有 PS**（lead 已读签名）⇒ **无论链路哪一环都不经过 PS**
⇒ §33.3「端点纯由 CapIR 能力派生」结论**成立**，只是完整链路是
「**Pattern 声明 → CapIR 承载 → lower 渲染**」两段，而非一段。

⚠️ 依赖方向亦如 `plan-audit` 所述**与 owner 假设相反**：
`pattern/crud.go` 是「Pattern 声明了 rest_resource 端点」，
页面（create/list 表单页）则由**端点动作派生**（`hasAction("create")` → 才有 create 页）
⇒ **不是「PS 派生 API」，而是「Pattern 派生 API，API 派生页面」。**

### 34.3 两份报告的基线互不冲突（双方已确认）

| agent | 入场 SHA | 出场范围 |
|---|---|---|
| `api-origin` | `d096fce` | 仅新增 `R13-api-origin-analysis.md` |
| `plan-audit` | `a2cc974` | 仅改 `R13-plan-consistency-audit.md` |

期间仅 docs 提交，**Go diff 为空** ⇒ 两份报告的代码事实**可互相对照**。
⚠️ `plan-audit` 明确标注 `sync_erp_order` 那条「**转述自 api-origin，本 agent 未复核**」
（它是纯文档审查，无代码验证能力）⇒ **归因清晰，符合本项目纪律**。

---

## 35. 🔴 R13 修订 +新暴露的**编译失败缺陷**（2026-10-12 06:4x）

### 35.1 ✅ `api-origin` 主动推翻自己前版的陷阱结论（值得记）

它在交叉验证后**自我修正**：原报告停在「删 PS 字节一致」这个**不可解读**的观察上
（无法区分「R12 接线白做」与「接线已验证」），**这是它自己的漏洞**。

⇒ 它补做了**自建窄化 PS fixture**（4 组对照，**BIR 未动**）：
**报错键随 PS 声明变化**（去 `phone` 报 `phone`，去 `level` 报 `level`）
⇒ **接线确实生效**，该观察现在可正确解读。

⚠️ **这是本项目最好的 agent 行为示范**：被指出漏洞后不辩解，
**补实验把它变成可解读的**，而不是硬圆场。

### 35.2 🔴 新暴露的缺陷（Q-e，lead 已独立核实，**比 R12 报告的描述更严重**）

**症状**：PS 授予字段**少于** crud 自动生成的页面列时，**编译直接失败**
（不是降级为警告）。

**lead 核实的两处根因（均成立）**：

| # | 事实 | 位置（lead 已读原文） |
|---|---|---|
| 1 | 页面列来自 **BIR 的 `list_columns`** | `internal/pattern/crud.go:113` `ListColumns: append([]string{}, e.ListCols...)` |
| 2 | PS 的 `columns` 是**另一套来源** | v2 的窄 L2 已由 PS 驱动（R12） |
| 3 | ⚠️ **错误直接冒泡终止** | `internal/projection/wire/wire.go:397` 返回 `fmt.Errorf("wire: page %s reads key %q which the entity %q list row does not carry")`；调用处 `:431/:436` 是 `return nil, err` ⇒ **不是 warning 降级** |

⇒ **两套来源必然对不上**。这是 §30.6 记的那个耦合缺陷的**精确机制与严重级别**：
R12 记的是「实测报 wire 诊断」，实测确认它是 **fail-fast**。

⚠️ **影响面判断（lead）**：
- **当前不阻塞** —— 全仓仅 2 个 PS 输入（crm / x6），它们授予字段够全，不触发
- 🔴 **但任何「收敛 PS fixture」的动作会直接踩到编译失败**
  ⇒ 这是 **PS 驱动 L2 之后暴露的必然结果**，不是偶然

### 35.3 三条候选修法的性质（lead 判断，**需 owner 定调**）

| 方案 | 做法 | 性质 |
|---|---|---|
| **甲** | 页面列也改由 PS 派生 | ✅ 与 owner 准则一致（PS 是产品设计，页面列是产品决策）⇒ **方向正确** |
| **乙** | 该 check 降级为 warning | ⚠️ **本项目明令禁止**：*「一个不报错的错误更贵」* |
| **丙** | 维持 BIR 驱动页面列，但把「PS 授予少于页面列」定义为**合法**（裁剪页面列） | 🟡 需判断「页面列被 PS 收窄」是否符合产品语义 |

⇒ **lead 倾向甲**，理由：它同时解掉 §30.6 的耦合，
且与 owner 的核心准则同源（页面呈现由 PS 决定）。
⚠️ 但甲的实现成本**尚未评估**（`crud.go` 是 Pattern 层，改它影响所有 target）。

### 35.4 Q-d 附件路由异常（agent 观察但**未定性**，lead 已撤回过一次）

agent 在 §3.4 观察到附件路由渲染异常（`apiResource` + 残留 `:id` + 双 `{id}`），
列为 Q-d 待 owner 定性。
⚠️ **但它的同批报告中「attachment 产出 3 个端点」已被 lead 核实不成立**（§33.5），
而 v2 的 `pattern:attachment` 是 **pending「无文件行为」**（`lower.go:510-513`）
⇒ **该异常很可能是在已撤回的错误前提下观察到的**。
⇒ **建议：Q-d 连同 §33.5 一并搁置，不要在此基础上做决策。**

### 35.5 待 owner 回答（合并 Q-a/Q-d/Q-e）

| # | 问题 |
|---|---|
| **Q-a** | 🔴 「预留给第三方的 API」指已存在的，还是尚未实现的 Integration Contract？ |
| **Q-e** | 🔴 PS 授予少于页面列时**应编译失败**吗？若否，页面列该由谁派生（lead 倾向甲：也由 PS） |
| Q-d | ⏸ **建议搁置**（前提已被推翻，见 §35.4） |

---

## 36. ⚠️ 更正：Q-e **不是新缺陷，是重复登记**（lead 自纠，2026-10-12 06:5x）

### 36.1 lead 核实结论：`plan-audit` 的质疑**成立**

`api-origin` 把「PS 授予少于页面列时编译失败」列为**此前未登记的新问题 Q-e**。
⚠️ **不成立 —— 计划已登记两处，报错文本与失败位置全一致**：

| 已登记位置 | 原文（lead 已读） |
|---|---|
| `reports/R12-l2-wiring.md:187` | 同一报错原文 `wire: page /customers reads key "tier" which the entity "Customer" list row does not carry` |
| `reports/R12-l2-wiring.md:193` | ⚠️ **已逐字预告**：*"**建议下一批**：前端页面列接 PS 时一并处置，否则任何收窄的 PS 都会编译失败"* |
| `PROGRESS.md:1190` | 未完成项 1「页面列也接 PS」标注 🔴 **应优先** |

⇒ **Q-e 应从待裁决清单撤下**，否则会让 owner 重复裁决已定性事项。
⚠️ **`api-origin` 的真正新增量**只有「根因更上游」：
`crud.go:113` 用 BIR `list_columns` 填页面列、PS `columns` 是另一套来源，
**二者从未在同一处被一起裁决** ⇒ 属对 §30.6 的**精化**，应直接补进 §30.6 而非另立 Q-e。

### 36.2 ⚠️ lead 自纠：这是本轮的**又一次**「先确认对象存在」失手

⚠️ §35 我把 `api-origin` 的 Q-e 当新缺陷上报并建议你裁决 ——
**我没先查它是否已登记**。而 R12 报告的 `:193` 就写在**我上一轮读过的那份报告里**。

⇒ **推广（MEMORY 判据九）：agent 报「新问题」时，lead 必须先反问「它真的未被登记吗」。
上两轮刚因「断言里提到某对象先确认它存在」踩过坑，本轮又踩「对象存在但已被登记」。**
⚠️ **两类错误的共同点**：都是**没有做一次廉价的 grep 确认**。

### 36.3 `plan-audit` 的第三条提醒（lead 采纳）

它指出：窄化实验证明的是「**PS 会影响 L2 键集**」，⛔ **不等于「窄规则可用」** ——
**收窄恰恰触发编译失败**。

⚠️ ⇒ **不要把「接线生效」读成「能力就绪」**。
正确表述：「删 PS 后字节一致」= **PS 影响字段顺序/键集，不影响端点**。
（此前这个观察两种读法都成立、无法判别；窄化实验补上了判别力。）

### 36.4 修正后的待裁决清单（去重后）

| # | 问题 | 状态 |
|---|---|---|
| **Q-a** | 🔴 「预留给第三方的 API」指已存在的，还是尚未实现的 Integration Contract？ | **唯一真正待裁决** |
| Q-e | ~~PS 授予少于页面列时编译失败~~ | ❌ **撤下**（已登记，见 §30.6 / R12 `:193`） |
| Q-d | 附件路由异常 | ⏸ **搁置**（前提已被推翻，见 §35.4） |
| — | `00-decisions.md` 🔴 表述失真 + 2 条陈旧项 | ⬜ 待你批准修正（不涉及未决问题） |

---

## 37. 交叉确认：Q-e 撤回，`api-origin` 的「第二根因」修正（2026-10-12 07:0x）

### 37.1 ✅ 两条线独立撤回 Q-e ⇒ 判定确定

| agent | 动作 |
|---|---|
| `plan-audit` | 指出 Q-e 重复登记（引用 `R12-l2-wiring.md:184-193` + `PROGRESS.md:1190`） |
| `api-origin` | **独立**核实后自行撤回，并加纠正节写入报告 |
| **lead** | 已复核**两方引用的原文**（`R12:184-187` 标题、`:193` 预告、`PROGRESS:1190`）⇒ **判定确定：非新问题** |

⚠️ `R12-l2-wiring.md:184` 的标题原文即为：
*"🔴 窄 L2 与 BIR 驱动的页面列会相撞（**实测撞到，已绕开并登记**）"*
⇒ 当时**已实测撞到并绕开**，Q-e 无任何新增量。

### 37.2 ⚠️ lead 修正采纳 `api-origin` 时的第二个错误

`api-origin` 曾提出「真正的根因更上游，是 `crud.go:113` 而非 `frontend.go:56-67`」，
⚠️ **lead 在 §36.1 采纳了这个说法**（写成「api-origin 的真正新增量」）。
**该说法已撤回**：`crud.go:113` 的 `ListColumns: e.ListCols` 与
`frontend.go:57` 的 `page.ListColumns` 是**同一事实的上下游两跳**
（BIR `list_columns` 一路传到页面列），**不是两个独立根因**。

⚠️ ⇒ **lead 在 §36 同时犯了两个错**：① 把已登记当新问题（已修正）
② 采纳了一个「更上游根因」的说法而未核实（本次修正）。
**共同成因仍是：agent 的结论无论看起来多合理，lead 都要自己读一遍原文。**

### 37.3 `api-origin` 实验的真实增量（唯一一条，且不是新问题）

| R12 当轮 | `api-origin` 本轮 |
|---|---|
| 撞 `tier` **一个键**并**绕开** | 撞 `phone` 与 `level` **两个不同的键**，且证明**报错键随 PS 声明联动** |

⇒ **覆盖度更强的独立复现**，但**不构成新问题**。

⚠️ `api-origin` 自加的边界声明（lead 采纳）：
**实验证明的是「PS 影响 L2 键集」，⛔ 不是「任意收窄都能编译通过」** ——
四组对照里**只有授予全集那组能成功编译**。

### 37.4 📌 给后续批次的实操硬约束（既有结论的落地含义，非新裁决）

> **页面列接 PS（`PROGRESS.md:1190` 未完成项 1）落地前，
> 不要新建「授予字段子集」的 PS fixture —— 会直接让编译中断。**

⚠️ 这解释了为什么 R12 必须自建 fixture 才能证伪窄规则：
**一旦 PS 授予子集，编译就先失败了** ⇒ 「能跑通的 PS fixture」只能是授予全集的那种。
⇒ **这是「窄规则不可用」与「窄规则已生效」并存的根因**，也是本项目最微妙的一处状态。

### 37.5 待 owner 回答（最终版，只剩 2 项）

| # | 问题 | 备注 |
|---|---|---|
| **Q-a** | 🔴 「预留给第三方的 API」指已存在的，还是尚未实现的 Integration Contract？ | 唯一真正待裁决 |
| **修文档** | `00-decisions.md:49` 🔴 表述失真 + `PROGRESS.md:983` §28 无作废标记 + `gap.md:763/884` 跨目录矛盾 | ⬜ **纯表述修正，不涉及未决问题，待批准** |

---

## 38. 🔴 owner 裁决 Q-a：**「预留第三方的 API」也在 PS 中声明，只是没有页面**（2026-10-12 07:0x）

### 38.1 裁决内容（Q-a 关闭）

> **预留第三方的 API，也可以在 PS 中声明。只是没有页面，仅仅 API 声明。**

⇒ **Q-a 已裁决**（§37.5 的唯一真正待裁决项，**至此全部待裁决项清零**）。

### 38.2 ⚠️ 裁决**修正了 §33.6 的二分**（lead 的定性需要更新）

| | §33.6 lead 的说法（已过时） | 裁决后的正确二分 |
|---|---|---|
| 分界 | 「**有 PS / 无 PS**」（读形状兜底） | **「PS 声明且配页面 / PS 声明但仅 API」** |
| 无 PS 的端点 | 落回 `DeriveV2` 宽基线兜底 | ⚠️ **不再是一个「无 PS」类别** —— 它属于「无声明」，是第三种情况 |

⇒ **三类而非两类**：
| 类 | 声明 | 页面 | L2 读形状来源 |
|---|---|---|---|
| 1 | PS | 有 | `DeriveV2FromPS`（窄，授予并集） |
| 2 | PS | **无**（仅 API） | **应仍是 `DeriveV2FromPS`（窄）** —— 因为声明在 PS 里 |
| 3 | **无 PS** | — | `DeriveV2`（宽兜底，对应 sc-mini *"outlives its screens"*） |

⚠️ **裁决的实质是把「第三方 API」纳入 PS 管辖**，从而让它享受「PS 决定 API 返回什么」
这条准则 —— **而这正是 owner 核心准则的直接推论**：
若第三方 API 不在 PS 声明，它的返回字段就无人决定，只能落回宽基线兜底，
**那等于让「API 返回什么」由实现便利决定**，违背准则。

### 38.3 ✅ lead 实测：当前结构**天然支持**，缺的只是显式标记

| 事实（lead 实测） | 位置 |
|---|---|
| ⚠️ **v2 的 lower 层完全不消费 PS** | `internal/lower/*.go` 中 `presentation.` **零调用**（只有注释提及）⇒ PS 只在 `projection.DeriveV2FromPS` 处影响 L2 |
| ⇒ **页面由 CapIR/Pattern 派生，与 PS 无关** | `pattern/crud.go:113` 用 BIR `list_columns` |
| ⇒ **PS 的 view 结构里本来就没有「页面」字段** | `schemas/presentation.spec.schema.yaml:36-45`：只有 `id` / `entity` / `kind` / `columns` |

⚠️ **重要推论**：**PS 声明本来就是「仅声明」，页面是另一条独立链路。**
⇒ 裁决**不需要新增一条链路**，只需**给 PS 声明加一个「此声明不配页面」的显式标记**，
让 L2 派生知道它是「API-only 声明」。

⇒ **这与 §38.2 的第 2 类完全对应**：API-only 声明**照样走 `DeriveV2FromPS`**，
L2 仍是窄的授予并集 —— **这正是裁决的要点**。

### 38.4 待实现项（下一批）

| # | 事项 | 性质 |
|---|---|---|
| 1 | PS schema 加「API-only 声明」标记（如 `page: false` 或 `kind: api`） | 🟡 需先定形态 |
| 2 | `DeriveV2FromPS` 识别该标记 ⇒ 参与 L2 但不参与页面派生 | ✅ 当前 lower 不消费 PS，**可能只需改 projection 侧** |
| 3 | 与 §30.6 的「页面列接 PS」**解耦** —— 两者都会改 `crud.go`，⚠️ **建议同一批做，否则会互相干扰** | 🔴 排期约束 |
| 4 | 跨检：`wire.go:397` 的 `fail-fast` 在「无页面」情形下**不应触发** | ⚠️ 需核实（它检查的是「页面读的键不在行集里」，无页面则不触发） |

⚠️ **第 3 项是排期硬约束**：「API-only 声明」与「页面列接 PS」都要改
`internal/pattern/crud.go` 的页面列来源 ⇒ **分两批做会互相覆盖**。
⇒ **建议合并为同一批**，或明确先后顺序并在 commit message 写明边界。

### 38.5 ⚠️ 本裁决**未**回答的（不阻塞，但需登记）

| # | 问题 |
|---|---|
| 1 | API-only 声明**退役判据**：声明了但无人调用，是否自动退役？（sc-mini 的 *"outlives its screens"* 是「保留」，不是「退役」） |
| 2 | API-only 声明的**授权语义**：它没有页面，其字段授权由谁声明？（当前落回 `AuthorizationFromCapIR`） |
| 3 | 「面向第三方」是否需要**显式受众标记**（如 `audience: third-party`）？还是「无页面」即隐含对外？ |

⇒ 这三项**都不阻塞第 38.4 的实现**，但会影响其 schema 形态 ⇒ **建议实现前先定第 3 项**
（受众标记会改 schema，不定就可能返工）。

---

## 39. 🔴 R14 完成 + **工具级假绿被修复**（2026-10-12 08:5x）

> R14 提交 `ba649c1`（6 文件 +697 行）+ 报告 `57d17c2`。
> ⚠️ **但本节最重要的不是 R14，而是 agent 揭穿的一个工具级假绿 —— lead 已复核并修复。**

### 39.1 🔴🔴 `regress.sh test ./...` 是**假绿**（lead 长期在用）

**症状**：`regress.sh test ./...` 输出 `SKIP ./... (no test files)` 且 **exit 0**。

**根因（lead 已定位）**：`scripts/regress.sh` 的 `cmd_test` 把 `./...` 交给
`run_one_pkg`（它只对**单个包**跑 `go test`），而 `:227` 的归一化又给
`./...` 补上 `./` 前缀 ⇒ 变成**非法路径 `././...`** ⇒ Go 报 "no test files" ⇒
被 `:130` 判为 SKIP 并 exit 0。

⚠️ **lead 已用这条命令在 §30 声称过「`regress.sh test ./...` 全量零 FAIL」——
那个结论是无效的。**（真实的 19 包全绿是 `apionly` 用直接 `go test ./...` 得到的。）

**修复**：
1. 新增 `run_all_pkgs()`：一次跑 `go test ./...`，**打印 ok 包数**；
   ⛔ 若 ok 包数为 0（模式未展开）则判 FAIL
2. `cmd_test` 把 `./...` / `internal/...` 等**模式路径路由**到 `run_all_pkgs`，
   不再当包名处理
3. `run_one_pkg` 增加**模式路径守卫**：命中即报 FAIL，附「pattern must go through
   run_all_pkgs」—— 防止同类路径再被误当包名

**修复经反向证验证（lead 亲跑）**：

| 场景 | 修复前 | 修复后 |
|---|---|---|
| 正常全仓 | `SKIP (no test files)` + exit 0（**假绿**） | ✅ `PASS ./... (19 packages ok, 0 FAIL)` |
| 注入编译错误（`undefinedSymbolXYZ`） | —— | ✅ **报 FAIL**（4 个 `[build failed]`） |

⇒ 垃圾已还原，`go build ./...` 绿，`git diff --stat -- internal/tir2/tir2.go` 为空。

### 39.2 ⚠️ 新增 MEMORY 判据十一：**「命令成功」不等于「命令做了你以为的事」**

`regress.sh` **exit 0、日志写着 SKIP**，看起来完全正常 —— 但它**一个测试都没跑**。
⚠️ 这是本项目「一个不报错的错误更贵」的**工具层实例**。
⇒ **推广：验收命令必须能自证「它确实跑了目标规模」。**
- 判据：**输出里必须含目标数量**（如「19 packages ok」），
  而不是只有 PASS/exit 0
- ⛔ **禁止**把「无输出的 SKIP」当作通过

### 39.3 ✅ R14 交付：`kind: api`（形态选择与理由）

**形态**：`schemas/presentation.spec.schema.yaml:53` 的 `kind` 枚举
`[list, form]` → **`[list, form, api]`**。

**agent 否掉另两个方案的理由（lead 复核认可）**：

| 方案 | 否掉理由 |
|---|---|
| `page: false` 布尔 | 让 `kind`（消费什么）与 `page`（有没有页面）成**两个正交维度**；且 `findView` 按 `(entity,kind)` 命中第一个 ⇒ `page:false` 的声明会被**静默误投**到真页面，**无诊断** |
| 顶层另开 `apis:` | 「字段清单」会有**两套载体**，违反单一事实源 |

**采纳理由**：`kind` 本就回答「消费哪个读契约」（`ReadMode` 把 list 映列表、其余映实体读），
加第三个值**不引入新概念**。

### 39.4 ⚠️ wire.go 陷阱**属实**，agent 的解法经得起检验

**陷阱复现**：api 授予 `name` 而页面列含 `tier` ⇒ `wire.go:397` **fail-fast** ⇒
编译直接失败，**到不了 L2 断言**。

**agent 的解法（lead 认可其设计）**：让 BIR `list_columns` **也**只有 `name`
（实体仍声明 4 字段）⇒
- ⛔ **没有为让测试通过而授予全集** —— `tier` 仍被证明要掉出去
- 对照实测：**无 PS 时 L2 含 `tier`；加 api 声明后不含** ⇒ 判别力成立

### 39.5 ✅ 反向证变红且红在预期位置

临时把 `case "api"` 改成不计入 ⇒ **6 个测试中 4 红**，红在预期断言
（`psapionly_test.go:86/:133`）；另 2 个 PASS 是**正确的** ——
它们防「为新形态开绕过授权的口子」，本就该改动前后都成立。

⚠️ 这是「红不等于对」的正面实例：**PASS 的 2 个也要解释**，否则无法区分
「本该通过」与「漏测」。

### 39.6 ⭐ 一个值得记的设计判断（agent 主动说明）

**API-only 声明刻意同时计入 `ListKeys` 与 `GetKeys`。**
⚠️ 若只计一个，**无 form 视图的实体会从 `GetKeys` 退回全字段基线**，
与裁决 1「API-only 的 L2 仍是窄的」**直接冲突**。

⇒ 这正是本项目记忆里的**反向证逻辑在设计阶段的应用**：
不是「测完看绿不绿」，而是「先推演哪种实现会违反已裁决的原则」。

### 39.7 ✅ 未加受众字段（严守裁决 4）

无 `audience: third-party` 之类；鉴权仍统一走 `AuthorizationFromCapIR`，
且有**专门测试钉住**。

### 39.8 ⚠️ agent **主动回退**了一次（值得肯定）

它写了 conformance manifest 用例并实跑后**回退**，理由（lead 复核成立）：
- v1 走 `deriveProjection`，而本批改动点 `DeriveV2FromPS` **只被 runV2 调用** ⇒ **恒真假绿**
- v2 的 `positive_patch` 在 `assertEntityReadKeys` **之前**就 return ⇒ 断言**根本不被求值**

⇒ 要进套件需先扩 runner（超文件域，未擅动）。判别力放在**实测能红的 projection 单测**里。
⚠️ **这是「恒真断言」的识别与规避**，正是本项目反复强调的模式。

### 39.9 验收与未完成项

| 项 | 结果 |
|---|---|
| `go build ./...` | ✅ 绿 |
| `go test ./...` | ✅ **19 包全 ok、0 FAIL**（直接 `go test`，非 regress.sh） |
| conformance 计数 | 单跑 **50** / 聚合 **77**，与基线一致 |
| **未完成** | `mode`(create/edit form) 仍缺（R12 旧缺口）；未碰 `internal/pattern/crud.go`（守住了文件域） |

---

## 40. 工具修复入库 + R15 派发（form mode 投影）（2026-10-12 09:1x）

### 40.1 ✅ 工具假绿修复已入库（`3945d34`）

见 §39.1。⚠️ **后续批次一律用 `go test ./...` 直接跑**，不要用 `regress.sh test ./...`
（修复已验证，但为稳妥直接用原生命令）。

### 40.2 ✅ 已派发 R15：`mode` 投影（**唯一不碰 `crud.go` 的缺口**）

**当前三个剩余缺口及其文件域**：

| 缺口 | 碰 `pattern/crud.go`？ | 可否立即做 |
|---|---|---|
| **R15 form mode 投影** | ❌ 不碰（PS schema + psdriven） | ✅ **已派发** |
| 「页面列接 PS」（§30.6 / `:1190`） | ✅ **碰**（页面列来源） | ⏸ 等 R15 |
| B-3b（删 v1 最后 3 处） | ✅ 碰 | ⏸ 等上面两个 |

⇒ **R15 先行**，因其文件域独占。

### 40.3 ⚠️ lead 已为「页面列接 PS」定好方向（避免下一轮又走偏）

核实 `internal/projection/wire/wire.go:378-386` 的注释原文（lead 已读）：

> *"Every key is checked against the DP's L2 list key set — a column whose keys
> the row does not carry is an error (**the construction guarantee that replaces
> sc-mini's WIRE-003 cross-check**)"*

⚠️ ⇒ **`wire.go:397` 的 fail-fast 是「构造性保证」，不是可选诊断。**
⇒ **正确解法不是绕过/降级它，而是让页面列与 L2 同源**（都来自 PS），
这样断言自然恒成立。

⛔ **明确否决两条偷懒路径**（本项目记忆：「一个不报错的错误更贵」）：
- 降级为 warning ⇒ 破坏构造性保证
- 让 `add()` 跳过未知键 ⇒ 等于取消该检查

⇒ 下一批的判据应是「**页面列改为 PS 派生后，wire 跨检自然通过**」，
**不是「让 wire 跨检不再报错」**。

### 40.4 ⚠️ R15 的一个待你裁决点（agent 被要求停下报告而非自决）

我方现有 PS fixture **都没有 `mode` 字段**。若采用 sc-mini 的「非 edit 就 continue」，
则**缺省 = create ⇒ 不计入 `GetKeys`** ⇒ **现有 fixture 的 `GetKeys` 会变窄** ⇒ 行为变更。

⚠️ 这属于**语义决策**（现有无 mode 的 form 该按 create 还是 edit 处理），
已要求 agent **停下报告，不要自行决断**。

⇒ 可选口径（供 owner 提前考虑）：
| 方案 | 语义 | 代价 |
|---|---|---|
| 甲 | 缺省 = `create`（严格对齐 sc-mini） | ⚠️ 现有 fixture 的 `GetKeys` 变窄，需评估影响 |
| 乙 | 缺省 = `edit`（保持现有行为，向后兼容） | 与 sc-mini 相反，需在文档说明差异 |
| 丙 | **缺省即报错**，强制显式声明 | 最严格，但会使既有 fixture 全部编译失败 |

---

## 41. R15 完成：form `mode` 已接入 L2（第 11 处 lead 前提错误）（2026-10-12 09:3x）

> 提交 `8a85388`（6 文件 +583 行）+ 报告 `d0a4819`。
> **lead 已独立复核：`go build ./...` 绿 · `go test ./...` 零 FAIL · golden 完全未动。**

### 41.1 🔴 agent 纠正 lead 转述偏差（**第 11 处 lead 前提错误**）

lead 在派发单里说「sc-mini 的规则是『非 edit 就 continue`，所以**缺省 = create**」。

⚠️ **lead 的转述有偏差，agent 读原文后纠正**：
sc-mini **强制要求** form 声明 mode（`~/Projects/sc-mini/internal/presentation/validate.go:82-84`
的 **PRES006**：`"a form view must declare mode: create|edit"` —— lead 已读原文复核）

⇒ 因此 `wire_readshape.go:106` 的 `if modeByID[...] != ModeEdit { continue }`
**永远遇不到空 mode** ⇒ 「缺省 = create」是**对一个 sc-mini 里不可能发生的状态的推导**。

⚠️ 同时我方两份 PS fixture 的 form **都没有 mode** ⇒ 若按「缺省 = create」
会**改动从未被声明过的产物**。

### 41.2 ⚠️ mode 缺省语义：**agent 选了 `edit`（= 方案乙），需 owner 确认**

| 项 | 内容 |
|---|---|
| 选择 | **缺省 = `edit`**（保持现有行为，向后兼容） |
| 理由 | 严格对齐 sc-mini 的做法是**强制显式声明**（PRES006），但我方 schema 改强制会让**既有 fixture 全部编译失败** |
| ⚠️ **代价（agent 未隐瞒，已写进 schema 注释与报告）** | **漏写 mode 的 create form 仍会撑宽 `GetKeys`** |
| 与 sc-mini 的差异 | sc-mini 靠 PRES006 保证不可能漏写；我方选了向后兼容 ⇒ **两者的「不可能漏写」不变量不同** |

⇒ ⚠️ **这是语义决策，owner 尚未拍板。** 若 owner 更倾向严格（丙：缺省即报错），
需一并处理既有 fixture 的 mode 补齐。

### 41.3 ✅ 形态与两道防御

- **形态**：`mode` 为 **form 视图的可选字段**，枚举 `[create, edit]`
- ⚠️ **双重禁止 `list`/`api` 携带 mode**：schema 条件分支 + `validateStructure`。
  agent 的理由：**被忽略的字面量比被拒绝更危险**（防「以为生效了」）

### 41.4 ✅ 一个刻意的「不」：pass 2 lookup **不**按 mode 过滤

agent 选择 **create 表单照样渲染 reference 下拉**，与 sc-mini `wire.go:108` 一致。
⇒ **mode 只管「是否计入 `GetKeys`（prefill 语义）」，不管「是否渲染 lookup」**。

### 41.5 ✅ 反向证：11 测试全过 + **判别力注入**

⚠️ 不止「全过」—— agent 做了**判别力注入**（把门控改成 `&& false`）
⇒ 确认 **4 红且红在预期行**，随后还原。
⇒ 这是「只有能变红的东西才算接活」的**升级版做法**：
不只证明「它绿」，还证明「它会因为该门控而红」。

⚠️ 同时踩到并绕开了 `wire.go:397` fail-fast（沿用 R14 的办法收窄 BIR `list_columns`，
**未为过测试而授予全集**）。

### 41.6 ✅ 零回归的硬证据

| 项 | 结果 |
|---|---|
| `go test ./...` | ✅ **零 FAIL**（lead 亲跑，非 regress.sh） |
| **既有 fixture 产物** | ✅ **byte-identical**（`git show --stat` 中 testdata 命中数 = **0** ⇒ 未动任何 golden） |
| conformance 计数 | 单跑 **50** / 聚合 **77**，与基线一致，**未 regen** |

### 41.7 ⚠️ 有意**未做** `tir2.Page.Mode` 投影（agent 的判断，lead 认可）

**三条硬阻塞**（agent 已核实）：
1. `PageCap`（CapIR 侧）**无 `Mode` 字段**
2. `crud.go` 禁止改（文件域，属「页面列接 PS」批次）
3. v2 **不调** `presentation.Project` ⇒ 只能靠路径猜测

⚠️ ⇒ 若强行做，会造出**第二个 `mode` 载体** ⇒ 正是本项目判据七「同名不等于同源」。

⚠️ **（校准，2026-10-12）** 曾有读者据此以为阻塞①被推翻，理由是
`tir2.Page.Mode` 字段早已存在（`tir2/frontend.go:26-27`，注释 `Not emitted yet`）。
⛔ **那是产物端，不是来源端**：阻塞①问的是 `capir.PageCap` 有没有 `Mode`
——实测**仍无**（`capir/types.go:843-853`），而 `mode` 只能从 PS 的视图声明来
⇒ **「字段已存在」只说明产物端就绪，不说明链路已通，三条阻塞均未被推翻。**
⚠️ `crud.go` 的实际路径是 `internal/pattern/crud.go`（其 `PageCap` 构造点 `:104/:120/:130` 都不带 `mode`）。

### 41.8 🔴⚠️ agent 顺带发现的**第二个 mode 载体**（已登记，未动）

`internal/projection/wire/wire.go:536` 的 `isEditForm` **按页面路径判定**：

```go
// isEditForm tells the create form from the edit form by the structural fact
// the lowering writes into the path (the same rule the v2 renderer applies):
// an edit route carries the :id parameter.
func isEditForm(page *tir2.Page) bool { return strings.Contains(page.Path, ":id") }
```

⇒ **现在有两个 mode 判定来源**：① PS 的 `mode` 字段（管 `GetKeys`）
② 路径是否含 `:id`（管 wire 的 form 判定）。
⚠️ **当前两者恒一致**（因为 lower 生成的路径与 PS 无关联），
但**一旦 PS 声明的 mode 与路径推导不一致，就会静默分歧**。

⇒ **建议**：在「页面列接 PS」批次里一并收敛为**单一来源**，
否则这正是「同名不同源」的定时炸弹。

### 41.9 文件域纪律：严守

未碰 `crud.go` / `runner.go` / `wire.go`；未 `git add -A`；未 `--amend`。
⚠️ 附带修正了 R14 遗留的 `psdriven.go` gofmt 缺陷（switch 缩进 + 文件末缺换行）。

### 41.10 ⏳ 待 owner 确认（2 项）

| # | 事项 |
|---|---|
| 1 | **mode 缺省 = `edit`** 是否认可？（代价：漏写 mode 的 create form 仍撑宽 `GetKeys`） |
| 2 | **`tir2.Page.Mode` 投影**何时做？（需 `PageCap` 加字段 + 解冻 `crud.go` + v2 接 `presentation.Project`） |

---

## 42. R16 派发：页面列接 PS + §41.10 两项裁决取证（2026-10-12 16:3x）

> **新会话恢复点**：R16 两个 agent 在途（`r16-pagecol` 代码批 / `r16-dossier` 只读取证批）。
> 本节只记**断点 + 在途 + 已做的核实**；R16 的结论由 agent 写进
> `reports/R16-page-columns-from-ps.md` 与 `reports/R16-decision-dossier.md`，lead 复核后再开 §43。

### 42.1 ✅ lead 派发前的三项核实（**拦下 2 个幽灵任务**）

**派发前先核实「待派发表」里的项是否仍真实存在** —— 结果发现该表已腐化：

| 原列项 | 核实结论 | 手段 |
|---|---|---|
| `PAT-WARN-004/005` + `KERN-026` | 🔴 **早已处置完毕**（code-drift 批三条全判「暂不迁移」，未注册任何码）⇒ 派发它是**重复劳动** | Grep 工具零命中 · `/usr/bin/grep -rn` · `git log --grep` |
| i18n §3.2 悬空链接 | 🟡 **仍存在，但改法已被 RFC 指定**（`i18n.md:43` → 应指 `RFC-0007 §11.6`，该节已存在且原文自注）⇒ **纯文档一行改，不值得单开批次** | 读 `i18n.md:43` · 读 `RFC-0007:394-396` · `grep -nE '^#+ '` 枚举全部标题确认无 A.1 |
| S7a-2/3 | ⚠️ **应改称 S7a-2b**：S7a-2a 已交付（`db6f294`），余下是 `catalog.json` 投影 + `cmd/agui-emit` + `SKILL.md`（`reports/S7a-1.md:161-170`）。lead 已核实 `cmd/` 下**只有 `scc` 与 `sra-golden`，无 `agui-emit`** ⇒ 确为真实待办 | 读 `S7a-1.md` pending 清单 · `ls cmd/` · `grep -rn 'catalog.json'` |

⇒ **教训（已写入 §2 表下方）**：「待派发表」本身会腐化，**开新批次前必须逐项复验**。
⚠️ 本项目历史上已多次把过时摘要当待证声明（判据三第 1 条），本节是它在**派发侧**的体现。

### 42.2 ✅ lead 已核实的实现线索（R16 prompt 的事实基础，非 agent 转述）

| # | 事实（lead 亲读原文） | 意义 |
|---|---|---|
| 1 | `internal/lower/frontend.go:56-67` `out.Columns` 来自 `page.ListColumns`（**BIR 驱动**） | §30.6 耦合的生产端 |
| 2 | `internal/projection/wire/wire.go:397` fail-fast；调用处 `:431/:436` 是 `return nil, err` | **不是 warning** |
| 3 | `internal/presentation/spec.go:411-441` `projectListColumns` **只追加 `compose` 列 + 改 Label/Emphasis，不删除 PS 未授予的列** | **BIR 列穿透 PS 页面的精确机制** |
| 4 | 对比 `projectForm`（`:444`）用 `EffectiveFormFields` **重排并收窄** `page.Fields` | **form 侧已是正确形态，list 侧不是** ⇒ 直接参照物 |
| 5 | `internal/capir/types.go:843-853` `PageCap` **确认无 `Mode` 字段** | 复核了 §41.7 阻塞 1，成立 |
| 6 | `presentation.Project`（`spec.go:327`）仅被 `compile.go:641` 在 **`runPasses`（v1）** 内调用；v2 的 `runV2`（`:239`）走 `:324` 的 `lower.Lower` ⇒ **v2 不经过 Project** | 复核了 §41.7 阻塞 3，成立。⚠️ 且 `Project` 改 `tir.Page`、v2 用 `tir2.Page`（`tir2/frontend.go:58`），**类型不同不能直接复用** |
| 7 | `internal/pattern/merge.go:115` 也搬运 `ListColumns`；`pass/lower.go:217` 是 **v1** 的同形状遍历 | 划清 v1/v2 边界：**本批不动 v1** |

⇒ **派发前 lead 亲核 7 条事实**（而非转述 §30.6/§41.7 的旧结论），
目的是让 agent 的起步点准确、且能判断「我的修法会不会破坏现在能跑的东西」。

### 42.3 ✅ 本轮两条明确的否决（已写进 R16 prompt）

⛔ **否决 1**：把 `wire.go:397` 的 check **降级为 warning** —— 破坏构造性保证。
⛔ **否决 2**：让 `listRowFields` 的 `add()` **跳过未知键** —— 等于取消该检查。

⇒ **验收判据是「页面列改为 PS 派生后，wire 跨检自然通过」，
不是「让 wire 跨检不再报错」。** 若实现需要削弱跨检才能过，即为走错路。

### 42.5 🔴 lead 新发现（派发后）：**§41.10 决策点① 可能是伪选择**

> **已同步给 `r16-dossier` 要求优先核实**（⛔ 已明确告知「若不成立请直接推翻」）。
> ⚠️ **本节的「事实 2」已被实测推翻、「推论」已被实测收窄 —— 见 §43.8。**
> 保留原文以记录**lead 的判断过程与失误**（判据三第1 条：摘要里的声明一律当待证）。

| # | 事实（lead 亲读） | 位置 |
|---|---|---|
| 1 | `patterns: [crud]` 同时生成**两个 `Kind:"form"` 的页面**：`/create` 与 `/:id/edit` | `internal/pattern/crud.go:118-138`（`hasAction("create")` / `hasAction("update")` 两块） |
| 2 | PS侧每实体**只有 1 个 form 视图**，且**零 mode 声明** | 🔴 **「全仓仅此2 处 PS 输入」已被推翻** —— 实为 **11 处 / 7 文件**（见 §43.2#2）。视图数「每实体 1 个」本身成立 |
| 3 | 🔴 **`findView` 按 `(entity, kind)` 匹配，完全忽略 `path`** ⇒ create 页与 edit 页**拿到同一个 `View` 对象** | `internal/presentation/spec.go:486-493`（唯一调用点 `:408`）。✅ 实测成立，**且比 lead 说的更严重**（见 §43.8） |

**⇒ 推论（已被实测收窄，勿再引用原句）**：lead 原写「缺省取 `create` 或 `edit`
**都必然**对其中一页是错的」⇒ **实测不成立**（§43.8）。
**但方向判断成立且重要**：一个 PS form 视图服务两个页面，
**`mode` 在本仓是页面属性、不是视图属性** ⇒ **表达力确实缺失、层次确实选错**。

⚠️ ⇒ **真正缺的不是「缺省取什么」，而是「PS 视图能否区分 create/edit 两页」这个表达能力。**

**⇒ 判据意义**：这正是判据一（「换个 target / 换个业务会变吗」）的变体应用——
**`mode` 放在视图层而非页面层，是层次选错，不是取值选错。**
⚠️ 也与 §41.8 的第二个 mode 载体同源：**根因是「mode 有两个层级」，
在收敛成单一来源之前，应先确认它该属于哪一层。**

> ✅ **上节推论已被 `r16-dossier` 实测证实并加强**，见 §43。

### 42.6 📋 在途 agent（2 个，文件域不重叠）

| agent | 性质 | 文件域 | 产出 |
|---|---|---|---|
| `r16-pagecol` | 代码批 | `internal/lower/frontend.go`、`internal/pattern/crud.go`、`internal/presentation/**` + 测试。⛔ 不动 `wire.go` 检查逻辑 / `runner.go` / `merge.go` | `reports/R16-page-columns-from-ps.md` + 提交 |
| `r16-dossier` | **只读取证** | ⛔ 不改 `internal/`、`cmd/`、`templates/` 产品代码；实验全在 `/tmp` 隔离 worktree | `reports/R16-decision-dossier.md` + 提交 |

⚠️ **两条防无效循环措施**（针对「agent 完成 ≠ agent 会停」）：
① prompt 内置**停止条件**（同一命令连续失败 3 次即停；需解冻 `crud.go` 之外大改即停；遇语义决策即停）；
② prompt 明确告知 **SIGTERM（exit 137）是本机环境问题而非实现失败**，
并给出三条判据（进程存在 / 日志 mtime / 非 shell 工具核实），
⛔ 明令「不要反复重试 shell」—— 防止把环境失败误报成实现失败并硬跑。

### 42.7 ⏳ 下一轮建议（lead 判断，待 R16 回来后定）

1. **先复核 R16 两份产出**，再决定后续批次。
2. R16 若成功 ⇒ `§30.6` 耦合解除 ⇒ **B-3b（删 v1 最后 3 处）的阻塞消失**，
   且 §41.8 的第二个 mode 载体**应在本批一并收敛为单一来源**（否则是定时炸弹）。
3. R16 若受阻 ⇒ 大概率卡在事实 6（v2 不经 `Project` + `tir.Page`/`tir2.Page` 类型不同）
   ⇒ 那是**设计决策**，需 owner 定调，**不要让 agent 自行造第二个列来源**。

---

## 43. ✅ `r16-dossier` 交付：**推翻 lead 4 条前提**，§42.5 推论被证实

> 提交 `69d0823`（报告 `reports/R16-decision-dossier.md`，30KB）。
> 取证于隔离副本 `/tmp/r16-dossier` @ `c948f53`（lead 已清理该 worktree）。
> ⚠️ **lead 已独立复核其关键论断，未全盘照收**（见 §43.3）。

### 43.1 ✅ 两决策点的推荐（附实测，非推测）

| 决策点 | 推荐 | 关键实测证据 |
|---|---|---|
| **① `mode` 缺省** | **方案丙（缺省即报错，强制声明）** | 代价=11 处 form 视图补 `mode`（**7 个文件**）+ 4 行校验 + 1 断言反转；**产物零golden 改动**、`go test ./...` exit=0、聚合 conformance **194/3/13** 与基线逐项相同。**闸门已用「塞垃圾」验过**：抽掉任一 mode 后 `scc conformance` 真报 `PRES-001: a form view must declare mode: create\|edit` |
| **② `tir2.Page.Mode` 投影** | **本批不做**（维持 R15 不作为），但**从「阻塞」降级为「已知分歧」** | ⚠️ **降级依据是「产物端载体已存在」，不是「链路已通」**：`tir2.Page.Mode` 字段确实早已存在（`tir2/frontend.go:26-27`，注释 `Not emitted yet`），且生产代码里 `tir2.Page{}` **只有一个构造点**（`lower/frontend.go:51`；其余 5 处命中全在 `*_test.go`）⇒ 产物端只需赋值。⛔ **但 §41.7 阻塞①（`capir.PageCap` 无 `Mode` 字段，`capir/types.go:843-853`）仍然成立** ⇒ `mode` 的**来源**仍无处可取 ⇒ 阻塞②（`crud.go` 禁改）与阻塞③（v2 不调 `presentation.Project`）也仍在。⇒ **准确表述是「产物端就绪、来源端缺失」，整条链路仍断** |

**方案甲（缺省=create）的实测真相**（lead 特别指出此点易被误读为「甲无害」）：
-树上两处fixture **键集合完全不变、只有顺序变**（agent 用**集合级脚本比对**，非看 diff 加减号）
- **但 `TestV2NarrowsToTheDeclaredKeys` 在甲下真的红了**：`want [id name created_at updated_at], got [id name tier created_at updated_at]` ⇒ **tier 泄漏进 GetKeys**
- ⚠️ **该测试自己的注释（`:132-141`）早就写明**：树上的 golden 无法证伪接线，因为它需要「form 只授权部分字段」的夹具
⇒ **甲的真实代价 = 7 条红（6 条排序/契约噪音 + 1 条真实撑宽），且恰好放弃了 PRES006 这道唯一闸门。**

### 43.2 🔴 agent 推翻的 lead 4 条前提（**lead 已复核，4 条全部成立**）

| # | lead 原判 | 实测（成立） | lead 复核方式 |
|---|---|---|---|
| 1 | 闸门在 `wire_readshape.go:106` | 🔴 **该文件不存在**。真实闸门在 `psdriven.go:164`（`v.PrefillsEntity()`）+ `prespec/types.go:57-62`（`EffectiveMode`） | lead亲跑 `ls internal/presentation/wire_readshape.go` → `No such file`；并读 `EffectiveMode` 原文确认 |
| 2 | 「全仓 PS 输入只有 crm 与 x6 两处」 | ⚠️ **目录对，数量错**：form 视图实为**11 处 / 7 个文件**（x6 另有 **10 个 negative 夹具** + manifest 里**4 个内联 patch 视图**） | lead 亲跑 `grep -rln 'kind: *form'` + `find conformance/extensions/presentation.x6` ⇒ 确认 `manifest.yaml` 含 4 处、`negative/` 有 10 个夹具。**lead 的 `find` 排除了这些路径** |
| 3 | 决策点②阻塞①「`PageCap` 无 `Mode` 字段」 | ⚠️ **对象错了一层**：`PageCap`（capir）确实无，但 **`tir2.Page.Mode` 早已存在**（注释 `Not emitted yet`）⇒ 缺的只是赋值，**不是加字段** | lead 亲读 `tir2/frontend.go:18-31` 原文确认 |
| 4 | 「有两个 mode 载体」 | 🔴 **有四个**。新发现 **`ProjectedView.Mode`**（`projection.go:67`），语义是 **`list\|get`**（**与 create\|edit 完全不同**），YAML key 也叫 `mode` | lead 采信并已记入下方 ⚠️ |

⚠️ **判据七的加强**：`ProjectedView.Mode`（list|get）与 `prespec.View.Mode`（create|edit）
**同名、不同义、不同层** ⇒ **「让 `isEditForm` 读 `page.Mode`」若不加区分，极易把两者混用。**

### 43.3 ✅ lead 独立复核的一处**保留意见**

agent 报告 §2.2 称「方案 A（`isEditForm` 改读 `page.Mode`）的产物应逐字节不变」——
agent **自己标注为「推断不是结论」**。⇒ **lead 维持此为未实测项**，不作为决策依据。
（这与本项目判据三第 2 条一致：agent 自报的「推断」不能升格为证据。）

### 43.4 🔴 更硬的发现：分歧**不可表达**，且**静默**

| 项 | 实测结论 |
|---|---|
| **一个 PS form 视图 ⇒ 两个页面** | `crud.go:119-138` 生成 `/create` 与 `/:id/edit` 两个 `kind:form` 的 `PageCap`，PS 只声明一个 form 视图（crm 产物已证实）⇒ **`mode` 是页面属性，不是视图属性**，一个值描述不了两个页面 |
| **⇒ 对§42.5 推论的加强** | lead §42.5 说「缺省取谁都对一页错」；agent 进一步指出：**投影到 `tir2.Page` 在语义上就是错的**，除非先裁决 mode 挂哪一层。**这不是工程量问题** |
| **分歧可观测性** | 🔴 **静默**。三条独立依据：① `codes.go:241-328` 的 `PRES-PROJ-001..008` **无一覆盖** mode/path 不一致；② wire 包**完全不 import prespec**（结构上不可能发现）；③ `isEditForm(page *tir2.Page)` 签名里没有 spec |
| **分歧夹具** | **能造但造不出有用的**（把 crm form 改成 `mode: create`）——结果是**编译不报错、GetKeys 照常产出**，因为一个视图服务两个页面、**没有第二个维度可比**。⇒ **「mode 与路径不一致」在当前数据模型下不可表达，不是检查漏了** |

### 43.5⚠️ **conformance 基线口径：lead 给错了，已更正**

| 口径 | lead 原派发值 | agent 实测（`c948f53`） |
|---|---|---|
| 单跑 `--extension presentation.x6` | 50 | **T0 77** |
| 聚合六扩展 | 77 | **T0 194 / T1 3 / T2 13** |

⚠️ **agent 明确报告「单跑 50 这个数我没有复现出来（未找到能得出 50 的口径）」。**
⇒ **后续派发一律用agent 实测值**（单跑 77 / 聚合 194/3/13），**lead 原值作废**。
⇒ **方法论**：「基线数字」与「实现线索」一样，**必须写明取样扩展 + 单跑/聚合**，
否则就是本项目记忆 §8 记的「混用口径造出假回归」的**另一种形态——口径缺失**。

### 43.6 🔴 agent 主动登记的**覆盖缺口**（值得 owner 知道）

> **聚合 `scc conformance` 全绿 ≠ mode 语义没变。**
> `TestV2NarrowsToTheDeclaredKeys` **只在 `go test` 路径跑，未被 conformance 覆盖**
>（agent 未查清原因，已如实登记）。

⚠️ ⇒ **又一个「闸门绿但覆盖不到」的实例**——与项目记忆 §3 第4 条同型。
⇒ **待查**：该测试为何不在 conformance 路径？是漏接线还是设计上只走单测？

### 43.7 📋 `r16-dossier` 未完成项（如实登记）

1. **阻塞②（`crud.go`）的解除成本拒绝估算** —— 需先定mode 归属层，agent 按停止条件**没有为给数字而动手实现**（判断正确）
2. **方案 A 的产物影响未实测**（见 §43.3）
3. **覆盖缺口未查清**（见 §43.6）
4. ⚠️ **收尾阶段本机 shell 持续 SIGTERM（exit 137）**，agent 按判据核实后判为**环境问题非其失败**，
   改用 Read/Grep 完成取证且**未反复重试 shell** ⇒ **防循环措施生效**
   ⇒ **lead 代为提交**报告 + 清理 worktree（已做）

### 43.8 🔴 **lead §42.5 推论被实测推翻/收窄**（agent 二次交付 `c848a58` 报告 §5）

> ⚠️ **本节记录 lead 的一次过度断言**。核实环境 `/tmp/r16-verify` @ `69d0823`（已清理）。

**三条事实的核实结论**：

| # | lead 的事实 | 结论 |
|---|---|---|
| 1 | crud 生成两个 form 页 | ✅ 成立 |
| 2 | PS 每实体 1 个 form 视图、零 mode | ⚠️ **视图数成立，「全仓仅 2 处」不成立**（实为 11 处/7 文件） |
| 3 | `findView` 按 `(entity,kind)` 忽略 path | ✅ **成立，且比 lead 说的更严重** |

**🔴 事实③ 的实测更强结论**：直接传两个并存视图给 `findView` ——
`customer.form.edit` **被静默丢弃，无诊断无告警**。
⚠️ **根因比「忽略 path」更硬**：**`prespec.View` 连 `Path` 字段都没有**
（lead 已复核 `prespec/types.go:19-31`：只有 `ID/Entity/Kind/Mode/Columns/Fields/Groups/Blocks/Includes`）
⇒ **per-page mode 在当前 schema 下不是「没实现」，是「无法表达」。**

#### ❌ lead 推论被推翻的部分

lead 原写：「缺省取 `create` 或 `edit` **都必然**对其中一页是错的」⇒ **实测不成立**。

**原因是两条路径消费 `ps.Views` 的方式不同**：

| 路径 | 怎么读视图 | 两个 form 视图并存时 |
|---|---|---|
| **L2 `GetKeys` 聚合** | `psdriven.go:116,205` `for _, v := range ps.Views` ⇒**遍历全部** | 两个都参与并集 ⇒ 实测 `GetKeys` **与单视图完全相同** |
| **页面投影** | `spec.go:394` 在 `Project` 内经 `findView` 取**第一个** | 只有第一个生效 ⇒ 第二个**静默不可达** |

**端到端实测**（crm 插一个排在前面的 `customer.form.create` 后编译）：
`Customer GetKeys` 与 `CustomerForm.vue` 字段**都与对照完全相同**。

⇒ **在这个输入上，加第二个视图对产物没有任何影响。**
⚠️ ⇒ **「三个选项没有一个能真正正确」这句过强**，应收窄为
**「两个选项在树上都不产生错产物」**（原因：一个视图服务两页时，取 `edit` 在**聚合意义上**是对的）。

#### ✅ 仍然成立的部分（方向判断）

**表达力确实缺失、`mode` 层次确实选错**——这两条lead 的判断是对的，且更重要。

**⇒ 方案丙推荐不变，但理由换一条更硬的**：
`View` 无 `Path` + `findView` 取第一个 ⇒ **在 PS 能表达 per-page mode 之前，
缺省值无论取什么都不可能对两页同时正确**。
⇒ 方案丙的价值是把这个缺口**从「被默认值静默抹平」变成「作者必须显式声明意图」**，
**落差成为owner 可见的事实**。

#### ⛔ agent 明确拒绝估算的部分

**`prespec.View` 加 `Path`、`mode` 改 per-page 这个更根本的修复方向，成本未估**
—— 按停止条件（语义决策不自决），**没有为给数字而动手实现**。判断正确。

#### ⚠️ lead 对自身失误的归因（方法论）

我原句用了「**都必然**」这种**绝对量化词**，却只有静态阅读支撑。
⚠️ **这与 agent 那句「未找到能得出 50 的口径」是同一类错误**：
**用比证据更强的措辞陈述结论**。
⇒ 已写入长期记忆（§14）：**给结论的强度不得超过证据的强度**。
⚠️ 反面价值同样要记：**agent 敢直接推翻 lead 的措辞、且给出反证数据，这是要保住的行为。**

---

## 44. ✅ `r16-pagecol` 交付：v2 list 列改由 PS 派生 + 第二个既有缺陷（2026-10-12 18:xx）

> 提交 `1c16e03`（代码）+ `3bada87`（报告 `reports/R16-page-columns-from-ps.md`）。
> **lead 已独立复核**：`go build ./...` 绿 · `go test -count=1 ./...` **19 ok / 0 FAIL / exit 0** ·
> `wire.go` **生产代码零diff**（跨检逐字未动）· 工作区干净。

### 44.1✅ 验收判据达成：**跨检按构造通过，且校验方零改动**

| 项 | lead 复核结果 |
|---|---|
| `wire.go` 生产代码 | ✅ **`git diff c948f53..HEAD -- internal/projection/wire/wire.go` 完全为空** |
| `wire.go:397` 的 fail-fast | ✅ 原样在位（`does not carry` 仍在） |
| `wire/:397` 禁改面 | ✅ 只**新增** `list_row_crosscheck_test.go`（常驻测试，覆盖跨检两个分支），未改逻辑 |
| `runner.go` / `merge.go` | ✅ 零改动 |

⇒ **「让跨检不再报错」这条偷懒路径被证据排除**：agent 另做「把列门控改成 `&& false` 后
跑真实编译器，`wire.go:397` 照常报错」，证明**跨检仍会因该门控而红**。
⚠️ 这正是本项目要的**升级版判别力**：不只证明「它绿」，还证明「它会因为该门控而红」。

### 44.2 ✅ 采纳的方案：**在 lowering 处按 L2 收窄**，不把 `Project` 接进 v2

agent 否掉三条备选，理由（lead 认可）：
- 复用 `Project` 需给 `tir2.PageCol` 加字段（触停止条件；且 `tir2.PageCol` 无 Format/Parts/Emphasis）
- 新增 `ProjectV2` 会把 `projectListColumns` **「只追加不收窄」的形态照抄一遍**
  ⇒ **那个形态本身就是缺陷成因**（这正是 §42 事实 4）
- ⇒ **采纳方案让列与 `read_shape` 读同一个载体**，满足判据七（无第二套列来源）

⚠️ **两个设计细节值得记**：
1. **判定跑在 `responseKeys` 展开上而非逻辑名**——地址列须带全部 subfield、money 须带卫星键；
   否则**部分携带**的复合列会过了收窄再死在跨检上。
2. **`page.ListColumns` 保留为「顺序与候选集」来源**——收窄是**过滤不是替换**
   （替换会改顺序 ⇒ golden 变动而归因不清）。

### 44.3 ⚠️ agent **自决**修的第二个缺陷 —— lead 复核后**认可**

`internal/lower/fields.go` 的 `readShape` 曾把 `GetKeys` **别名到 `ListKeys`**：

**lead 已逐字复核其正当性**——该函数头注释原文自称：
> *"The DP owns which keys exist and in what order … the lowering owns what each key physically is
> (column, type, computed expression) and **never decides membership**."*

⇒ **旧代码用 `GetKeys: append(nil, joined...)`（`joined` 来自 `dp.ListKeys`），
正是「lowering 自己决定 membership」——代码违反了它自己声明的规则。**
⚠️ 且 PS 驱动推导**首次让两个键集分叉**（edit form 可授予 list view 未授予的字段）
⇒ 别名会**静默丢字段**。

**改法**：各自join `dp.GetKeys` / `dp.ListKeys`（同一份`byName` 物理索引），**不互相派生**。

⚠️ **lead 认可自决的三点依据**：① 注释自证违约 ② 改动面在 `internal/lower/` 内
③ 不触三个停止条件、判据确定、不属 §41.10 语义裁决。
⇒ **但这条判据值得推广**：**「代码违反了自己注释里声明的契约」是一个可判定的客观依据，
比「我觉得应该这样」强得多**——它不依赖 lead 猜作者意图。

### 44.4 🔴 **lead 第 16 处前提错误：conformance 口径被我派发反了**（**lead 已实测裁决**）

⚠️ **两个 agent 各自独立测出「lead 给反了」，但报的「聚合」值不同**
（`r16-dossier` 报 194/3/13，`r16-pagecol` 报 50）⇒ **lead 用自己的二进制实测裁决**：

| 口径 | 命令 | lead 实测（`1c16e03` 之后） |
|---|---|---|
| **单跑** | `scc conformance --extension presentation.x6` | **T0 77** |
| **聚合（裸，不带 `--extension`）** | `scc conformance` | **T0 50** |
| 聚合 + level | `scc conformance --level all` | **T0 50** |

⇒ **「单跑 77 / 聚合（裸）50」为权威值。**
⚠️ **差异根源**：dossier 跑的是**重复 `--extension` 六扩展的聚合**（那是另一种口径，
见记忆 §8 的式子），pagecol 跑的是**裸 `scc conformance`** ⇒ **两个数都对，但口径不同**。
⇒ **本项目至今有 4 种 conformance 口径**，引用数字**必须同时写「取样扩展 + 单跑/聚合 + 是否带 level」**。

⚠️⚠️ **另发现一个陷阱**：仓库根目录的 `./scc` 二进制是**陈旧的**（`2026-10-11 08:58`，
早于 R14/R15/R16）⇒ 直接跑它会得到 **`CONF-001 golden mismatch`假红**。
⇒ **必须用 `regress.sh build` 产出的 `/tmp/scc-regress/<repo>-<uid>/scc`**，
⛔ 不要跑仓库根的 `./scc`。**（这是「拿旧证据当现状」的又一例。）**

### 44.5 ⚠️ agent 主动登记的**最要紧一条**（建议下一批优先处理）

> **probe1/probe3 只存在于报告里，未固化成 testdata 夹具。**
> 现有 x6 夹具的 PS 授予**恰好覆盖全部 BIR 列** ⇒ 收窄在其上是**恒等变换**
⇒ **「列由 PS 派生」目前只有单元测试证据，缺一条 CI 级的产物证据链。**

⚠️⇒ **golden 零变化不是「没影响」，而是「夹具不敏感」**——这正是本项目
「闸门绿但覆盖不到」的又一例（与 §43.6 同型）。
⇒ **下一批第一优先**：把 probe1/probe3 固化为 testdata 夹具，
**并用「塞垃圾」证明新夹具会因该门控而红**。

### 44.6 ✅ agent 自查出的**一个「采到了 ≠ 采对了」**（值得记）

>第一次扫描 `data.projection*.yaml` 判断哪些实体 `GetKeys ≠ ListKeys` 时，
> **正则截断了每个键集末项**，误报 7 个文件；修正后才是 **0**。
> ⇒ **「采到了」不等于「采对了」**：一个 off-by-one 的正则会给出**看似合理的错误答案**，
> 而这个错误恰好支持「有 7 个文件受影响」的有利结论 ⇒ **必须归因后再落盘**。

### 44.7 📋 `r16-pagecol` 未完成项（如实登记）

| # | 事项 | 性质 |
|---|---|---|
| 1 | **§41.7 未闭合**：v2 仍不过 `presentation.Project`；`ps:*` **七条 pending 一条未删** | 与 lead 派发预期一致（触停止条件） |
| 2 | 列的**顺序**与 **Label 覆盖**仍是 BIR 的 | 后续 |
| 3 | `projection.go:58-60` 注释「GetKeys ≡ ListKeys」**已过时未改**（`projection/**` 不在本批面） | ⚠️ **agent 明确警告：下一个人会照它重新引入这个别名** ⇒ **建议紧随本批处理** |
| 4 | probe1/probe3 未固化夹具 | 见 §44.5，**最高优先** |
| 5 | 未跑容器级 PHP/MySQL 验收 | 合理（未触碰运行时行为/模板，产物是 IR） |

---

## 45. 🔴 owner 裁决 ①落地：`mode` 强制声明 + **一个 mode 一个 view**

> **裁决时间** 2026-10-12 19:4x。**裁决内容**：
> **采纳方案丙（缺省即报错，强制显式声明）**，
> **并追加一条 owner 补充设计**：**允许一个 mode 下有多个 form view，
> 但「一个 mode 对应一个 view 模板」**。

### 45.1 ✅ owner 裁决与证据的对应关系

| 裁决要素 | 对应证据 | 出处 |
|---|---|---|
| 强制声明（方案丙） | 闸门已用塞垃圾验过：抽掉任一 `mode` 后真报 `PRES-001`；产物零 golden 改动、`go test` exit=0、conformance 与基线逐项相同 | §43.1 |
| **一个 mode 一个 view** |🔴 **这正是修复 §43.4 那个「无法表达」缺口的最小手段** | §43.4 |

⚠️ ⇒ **owner 的补充不是新功能，而是把「静默不可达」变成「可表达且可校验」。**
理由链（三条均为实测）：
1. 一个 form 视图 ⇒ 两个页面（`/create` 与 `/:id/edit`），**一个 `mode` 值描述不了两个页面**
2. `prespec.View` **无 `Path` 字段** ⇒ per-page mode **当前无法表达**
3. `findView` 取**第一个** ⇒ 第二个并存视图**被静默丢弃，无诊断无告警**

⇒ 引入「一个 mode 一个 view」后：`(entity, kind, mode)` 成为视图的**完整键**，
`create` 页与 `edit` 页各自命中自己的视图 ⇒ **缺口从「静默」变成「可声明、可校验」。**

🔴⚠️ **（原文推断的收窄，§47.2）** 上面第 3 条理由**只覆盖了 `findView` 一个消费者**，
由此推出「`(entity,kind,mode)` 是完整键 ⇒ 应当唯一」**不成立**：
`DeriveV2FromPS` 对同 key 的多个视图**取并集** ⇒ **多个视图是合法输入**
（`manifest.yaml:330` 依赖此行为）。⇒ **「一个 mode 一个 view」不能作为唯一性约束实施。**
⚠️ 上面第 1、2 条（`mode` 表达不了两个页面、`prespec.View` 无 `Path`）**仍成立**。

### 45.2 ✅ lead 派发前的可行性核实（**三条均成立，裁决可落地**）

| # | 核实项 | 结果 |
|---|---|---|
| 1 | schema 是否有「`(entity,kind)` 唯一」约束会阻碍「一个 mode 一个 view」？ | ✅ **无此约束**。唯一性只作用于 `view.ID`（`spec.go:94` `duplicate presentation view id`）⇒ **新增 `(entity,kind,mode)` 维度的视图不需要放宽任何既有守卫** |
| 2 | `findView` 的调用面有多大？ | ✅ **只有 1 个调用点**（`spec.go:408`；函数体 `spec.go:486`）⇒ 改键的影响面封闭 |
| 3 | L2 聚合侧是否已按 mode 分流？ | ✅ **已按视图各自判定**（`psdriven.go:164` `if !v.PrefillsEntity() { continue }`）⇒ **两个 mode 视图会各自贡献/不贡献，聚合语义天然正确**，不需要为裁决新���L2 逻辑 |

⇒ **裁决的三个要素都有落点，且都不需要拆既有守卫。**

### 45.3 🔴⚠️ 本节曾断言「唯一性约束」，**该断言已被 §47.2 实测证伪**（保留原文以存判断过程）

> **读本节前先读 §47.2。** ⛔ 下面「双向唯一」那两条断言**不可实现**：
> 实施它们会禁用一条已被 golden 钉住的正确行为。原文按 committed 记录保留，
> 判词见 §47.2。

⚠️ **（原文断言，已被证伪，勿照此实施）** 「一个 mode 一个 view」是**双向唯一**：
- 正向：**一个 `(entity, kind, mode)` 最多一个 view**
- ⚠️ **反向（更易漏）**：**一个 view 只能属于一个 mode** —— 而 `mode` 是 `prespec.View` 的必填字段后，
  这条由必填性自动保证；但**「同一 mode 下不得声明两个 view」需要新增显式校验**，
  ⛔ 否则 `findView` 的「取第一个」会**再次静默丢弃**一个合法声明
  ⇒ **这是本裁决最容易被漏掉的一半**（与 §43.4 同型：静默丢弃）。

🔴 **推翻理由（§47.2 有完整证据链）**：原文**只从 `findView` 一个消费者单向推出**「该输入非法」，
漏了 PS 视图的**第二个消费者**。两者对「同 key 两个视图」的行为相反：

| 消费者 | 对「同 key 两个视图」的行为 | 合法性 |
|---|---|---|
| `findView`（页面投影 `spec.go:486`，唯一调用点 `spec.go:408`） | **取第一个** ⇒ 第二个**静默不可达** | 🔴 **确实静默**（§43.4 成立）⇒ **已知缺口，未修** |
| `DeriveV2FromPS`（L2 聚合 `psdriven.go:116/203`） | **取并集** ⇒ 两个都贡献 | ✅ **合法输入**，`manifest.yaml:330` 那条用例**依赖此行为** |

⇒ **同一 `entity+kind` 的第二个视图**：页面投影侧**静默不可达**（缺口），
聚合侧**被正确计入**（合法）⇒ **不可用同一条唯一性约束概括两者。**
⚠️ **方法论**：「消费者 A 丢弃了输入」**不能推出**「该输入非法」——**必须先穷举消费者集合**。

⚠️ **另一个必须同时定的语义**：`kind: form` 且 `mode: create` 的视图，
在 `psdriven` 的 **lookup 分支**（`psdriven.go:203-212`）是否仍算「form 消费者」？
⚠️ 现有注释写明 **lookup 不按 mode 分流**（"Only the entity read itself (GetKeys) is mode-gated; the lookup is not"）
⇒ **裁决不应顺带改lookup 语义**，否则就是第二处行为变更。

### 45.4 📋 R17 批次已派发（2 个agent，文件域不重叠）

| agent | 性质 | 文件域 |
|---|---|---|
| `r17-modemandatory` | 实现裁决①：**强制声明**（`mode` 必填）。⛔ 原派发还含「一个 mode 一个 view + 反向唯一校验」，**该部分已被 §47.2 证伪并回退** ⇒ 实际交付不含唯一性校验 | `schemas/presentation.spec.schema.yaml`、`internal/prespec/types.go`、`internal/presentation/spec.go`、`internal/projection/psdriven.go` + 夹具补 `mode` |
| `r17-evidence` | 补 §44.5 的**CI 级证据链**（把 probe1/probe3 固化成 testdata + 塞垃圾证明会红） | `testdata/**`、`conformance/extensions/presentation.x6/**`、`internal/lower/*_test.go` |

⚠️ **两批的文件域刻意错开**：前者改「声明与校验」，后者改「夹具与证据」，
⛔ 避免同时动 `testdata/` 与 schema 导致归因不清。
⚠️ **`r17-evidence` 的判据来自 §44.5 的既有缺口**（x6 夹具下收窄是恒等变换），
**不是为了「再做一遍」**——见 prompt 内写明的区分。

---

## 46. ✅ `r17-evidence` 交付：**列由 PS 派生有了 CI 级 golden 证据**（4 次塞垃圾全红）

> 提交 `1c12cfb`（夹具+测试）+ `3b0316e`（报告 `reports/R17-column-evidence.md`）。
> **lead 已独立复现其核心注入**（不是采信报告，见 §46.3）。改动面 6 文件，全在
> `testdata/**` + `internal/lower/*_test.go` ⇒ **与 `r17-modemandatory` 文件域零重叠**（lead 已核）。

### 46.1 ✅ 夹具设计：**判别列 + 对照组**（这是能「变红」的关键）

`internal/lower/testdata/ps-narrow-list-columns/`（采 R16 probe1 形状）：

| 实体 | BIR `list_columns` | PS 授予 | 作用 |
|---|---|---|---|
| **`Order`** | `[code, note, channel]` | **`[code, note]`**（严格子集） | **判别列 `channel`** |
| **`Customer`** | `[name, phone]` | `[name, phone]`（全授予） | **对照组** |

⚠️ **对照组不可省**：没有它，「删光所有列」这种实现也能让夹具通过
⇒ **lead 已复核该设计成立**（这是本批最有价值的设计决定，不是随手加的）。

**实测产物**：`Order` 页 `columns: [code, note]`、`row_fields: [id, code, note]`，
**`channel` 两处都不在**。而 `search_fields` **仍含 `channel`**
⇒ **收窄只作用于 `columns`，`search_fields` 仍是 BIR 驱动**
（与 R16 自述的 "narrowing, not a replacement" 一致，**非回归**）。

### 46.2✅ 4 次塞垃圾**全部变红**，其中注入④最有价值

| 注入 | 结果（agent 实测） |
|---|---|
| ① 门控加 `&& false`（`frontend.go:77`） | 编译失败 `wire: page /orders reads key "channel" …`，3 测试全红 |
| ② `GetKeys` 别名回 `ListKeys`（`fields.go:147`） | `backend.ir.v2.yaml` golden 漂移 |
| ③ golden 塞 `junk_column_probe: true` | `golden drifted` |
| ④ **把 PS 加宽到授予 `channel`** | 3 测试全红，含夹具自检 `no entity … discriminates` |

⚠️ **注入④ 是本批最高价值的一条**：它挡的是
**「有人把 PS 改宽 ⇒ 夹具重新变不敏感 ⇒ 闸门悄悄变空」**这个**失效模式本身**。
且 `TestPSNarrowFixtureStaysDiscriminating` **读夹具自己的 BIR 声明 + 编译产物**，
⛔ **不读重述的常量**（常量会随夹具漂移、就不再是断言）——**这是防「闸门空转」的正解**。

### 46.3 ✅ **lead 独立复现注入①**（不信报告，自己跑）

在隔离副本 `/tmp/r17-verify` @ `3b0316e`：
- 基线：`go test -count=1 ./internal/lower/` ✅ **ok**
- 注入 `&& false`（`frontend.go:77`）后：
  ```
  v2 compile of testdata/ps-narrow-list-columns: wire: page /orders reads key "channel"
    which the entity "Order" list row does not carry
  FAIL: TestPSNarrowListColumnsAreDerivedFromL2 / TestPSNarrowFixtureStaysDiscriminating
  ```
- 还原后重新 ✅ **ok**；隔离副本已 `worktree remove --force` 清理

⇒ **证据成立**：闸门确实会因为门控被破坏而变红，且**红在预期行**。

### 46.4 🔴 agent 对lead 预期的**一处重要修正**（值得 owner 知情）

lead 在派发时写「**新夹具下golden 必须变红**」⇒ **实际形态不同**：

| lead 预期 | 实测 |
|---|---|
| 破坏列门控 ⇒ **golden 字节漂移** | **不会**，而是**编译在 wire 跨检处直接失败** |

**根因**：门控与跨检读**同一个载体** `dp.ListKeys`
⇒ **「门控失效」结构上必然表现为「跨检报错」**，不可能表现为 golden 漂移。

⚠️ ⇒ agent 明确拒绝声称「证明了 golden 会因门控回归而漂移」，只声称
**「闸门会因门控回归而变红且红在预期行」**。
⇒ **判据意义**：**lead 的预期错了，但 agent 的收敛才是正确的**——
**证据形式与预期不符时，收敛到能证明的那句话，比硬凑符合预期更重要。**
（字节漂移证据实际来自注入②③，那是另外两处改动。）

### 46.5 ⚠️ agent 补正的 lead 事实错误

**`crud.go:113` 的 `e.ListCols` 来自实体级 `list_columns`**（`internal/pass/expand.go:136` → `HostEntityFrom`），
⛔ **不是 `crud` pattern 的 params**；**实体不声明时它为空**。
⇒ **这是设计夹具的关键前提**——若按 lead 的错误理解造夹具，会造出「BIR 列为空 ⇒ 无判别列」的废夹具。

### 46.6 ✅ conformance 计数**不变**，且理由逐条可核

| 口径 | 基线 | 本批 | 差 |
|---|---|---|---|
| `--extension presentation.x6`（不带 `--level`） | T0 77 | T0 77 | **0** |
| 裸 `conformance` | T0 50 | T0 50 | **0** |

⚠️ **不变是「可核的」而非「碰巧」**：本批未新增 conformance 扩展/断言、未动任何既有 golden；
新夹具是 **Go 测试级 testdata，不经过 `conformance.Run`**
（`git status --short internal/compile/testdata/ conformance/ examples/` 为空）。
⇒ **这正是派发时要求的「逐条可核」**，不是「跑出来没变就报没变」。

### 46.7 📋 `r17-evidence` 未完成项（如实登记）

| # | 事项 | lead 判断 |
|---|---|---|
| 1 | **probe3 形状未固化**（只做 probe1） | ✅ **合理的范围裁剪**。agent 说明 probe3 测的是**声明层**收窄（`kind: api`、无 list 视图 ⇒ 根本不产页），**与本批目标（产物级列证据）不同**⇒ 不是「漏做」，是「不同目标」 |
| 2 | 7 条 `ps:*` pending 一条未删 | 与 R16 §8.1 一致（不触停止条件） |
| 3 | `projection.go:58-60` 过时注释未动 | 沿用 R16 §8.2 登记，**建议紧随其后处理** |

⚠️ **一项值得注意的过程事实**：agent 报告时**主 worktree 有 7 个 FAIL**，
它正确判定为**并行 agent 的在途未提交改动**所致，并**在干净树复跑确证 exit 0**，
且失败项「零处提及它的夹具」。
⇒ **这是「测试红先问是被测物的错还是测试的错」的正确应用**，且它**没有把自己的批次误报成失败**。
（lead 后续复查：`internal/presentation` 已恢复 ✅ ok。）

---

## 47. ✅ `r17-modemandatory` 交付裁决①前半；**agent 推翻 lead 的约束 A**（+ lead 实测升级）

> 提交 `51f3312`（10 文件）+ 报告 `reports/R17-mode-mandatory.md`。
> **lead 独立复核**：`go build ./...` exit 0 · `go test -count=1 ./...` **19 ok / 0 FAIL / exit 0** ·
> **无任何 `expected/` golden 被改** · 文件域与 `r17-evidence` 零重叠 · `zz_probe_test.go` 已自行删除。

### 47.1 ✅ 裁决①前半已落地

| 项 | 实现 |
|---|---|
| schema | `required:[mode]` + **移除 `default: edit`** |
| `validateStructure` | 新增缺 `mode` 报错，**复用 `PRES-001`，未新注册码** |
| 夹具 | **11 处 form 视图补 `mode`**，取值**一律 `edit`** |
| 负例 | `negative/` 下 **4 个夹具必须补**——否则它们改因「缺 mode」而红、**掩盖各自本来的失败原因** |

⚠️ **取值一律 `edit` 的依据**：`EffectiveMode` 旧缺省本就是 `edit` ⇒ **零语义变化、golden 零 diff**。
⚠️ **最后一条是塞垃圾纪律抓到的真问题**，不是顺手做的。

**`EffectiveMode` 保留**（agent 判断，lead 认可）：强制声明后空值分支对**已校验**规格不可达，
但 `prespec` 是**无 IR 依赖的可移植包**，projection 与 v2 直调构造 `View{}`
⇒ 删它会让**任何跳过校验的调用方** `PrefillsEntity` **静默翻转为 false**（比现在更危险）。

### 47.2 🔴 **agent 推翻 lead 的约束 A —— lead 前提漏了一个消费者**

⚠️ **lead 在 §45.3 断言「约束 A 必须实现」，且写进了prompt。agent 实测该约束会禁用一条已被测试钉住的正确行为，已回退。**

**失败证据**：`CONF-001 ...pres_proj_001: expected PRES-PROJ-001, got PRES-001`
⇒ 追到 `manifest.yaml:330` 的 `data_projection.p3_l2_read_keys_and_view_modes`。

**lead 已复核该manifest 原文**（`manifest.yaml:325-350`），注释逐字写着：
> *"The second view exists to make the answer a **union** rather than a copy —
> an implementation that took the first view's set and stopped would emit [level, name] and fail."*
> 且该 patch 声明的两个视图 **`entity: Customer` / `kind: form` / `mode: edit` 完全相同**
> （`customer.form.default` 与 `customer.form.level`），golden `expect_entity_read_keys: [level, name, tier]`
> **要求并集**。

**⇒ lead 的前提错在：把「PS 视图」当成了只有一种消费语义。实际上有两个语义不同的消费者：**

| 消费者 | 对「同 key 两个视图」的行为 | 合法性 |
|---|---|---|
| `findView`（页面投影 `spec.go:486`，唯一调用点 `:408`） | **取第一个** ⇒ 丢弃 | 🔴 **确实静默**（§43.4 成立） |
| `DeriveV2FromPS`（L2 聚合 `psdriven.go:116/203`） | **取并集** ⇒ 两个都贡献 | ✅ **合法输入，且被 golden 钉住** |

⇒ **约束 A 把二者混为一谈，等于禁止一条正确的既有行为。**
⚠️ **落定表述（勿再简化为唯一性约束）**：
- `findView`（页面投影）**取第一个** ⇒ 同一 `entity+kind` 的第二个视图**静默不可达**
  ⇒ 🔴 **已知缺口，未修**（修法须不伤下面的并集语义）
- `DeriveV2FromPS`（L2 聚合）**取并集** ⇒ **多个视图是合法输入**，
  `manifest.yaml:330` 那条用例**依赖此行为**
⇒ **两者语义不同，不可用同一条唯一性约束概括。**
⚠️ **这直接证伪了 §45.3 的「必须新增三元组唯一校验」** —— 那个判据是我从 §43.4
「`findView` 静默丢弃」**单向推出**的，漏了「并集也是合法消费」这一面。

⇒ **方法论**：「观察到消费者 A 丢弃了输入」**不能推出**「该输入非法」——
**必须先穷举消费者集合**。这与记忆 §14「数载体要穷举定义处」同型，
但方向相反：**这次是漏了一个「消费者」维度。**

### 47.3 🔴 lead 实测**升级**了 agent 的第4 项：门控在**默认管线上是空的**

agent 报告「v2 丢弃 PS 校验诊断 ⇒ 本门控只在 v1 生效」。**lead 独立实测并确认，且发现它更严重**：

**实测**（隔离副本 @ `51f3312`，已清理；用一个 form 无 `mode` 的 PS）：

| 管线 | 结果 |
|---|---|
| `scc compile --pipeline v1` | ✅ **失败**：`PRES-001 ...form view requires mode (create\|edit)` |
| `scc compile`（**默认**） | 🔴 **成功 exit 0** —— 无 mode 的 form **被接受** |

⚠️ **为什么更严重**：`cmd/scc/main.go:33` 是 `pipeline := compile.PipelineV2`
⇒ **v2 是默认值**，**不是可选路径**。

⚠️ **另发现一处文档漂移**（lead 顺带核实）：
`main.go:33` 默认 `PipelineV2`，但 `main.go:244` 的帮助文本写
`--pipeline  Compiler pipeline: v1 (default, full compile + render) or v2`
⇒ **help 说 v1 是默认，代码是 v2。**
（本项目已登记「`runner.go:756-781` 注释过时」的同类问题，**这是第二处**。）

⇒ **裁决①的落地效果须如实表述**：
**门控在 v1 上真实生效；在默认的 v2 上形同虚设。**
⛔ **不是「本批引入的缺陷」**（agent 已注明是既有缺口，`compile.go:303-308` 注释自陈）
⇒ **但它使 owner 的裁决在默认路径上暂不生效**，**需要单独一批处置**。

### 47.4⚠️ agent 拒绝留下**假闸门**（判断正确，lead 认可）

它写好的负例 `negative/duplicate-view-key.yaml` **因无法接线已删除**，理由：
> 「留在 `negative/` 下无人读取会**看起来像闸门实际不是**，**留假闸门比留缺口更糟**。」

⚠️ **接线为何做不到**：负例需注册进 `internal/conformance/runner.go:869` 的**字面量切片**，
⛔ 而 lead 在 prompt 里禁止动 `runner.go`；改用 manifest 新用例又属「重构夹具结构」，也被禁。
⇒ **两扇门都被 lead 的文件域约束关上了** ⇒ **这是 lead 的约束设计有缺口，不是 agent 的问题。**
⇒ **下批必须给它一条授权路径**（见 §47.6）。

### 47.5 ✅ 过程质量

- **判别力注入 3 轮**（含回退后复验），每次红在预期行；还原后 `grep -c '&& false'` = **0**。
- conformance 计数**与基线逐一致**（单跑 77 / 聚合裸 50），口径写明、未跑陈旧 `./scc`、未用 `--level 2`。
- **扫描脚本自证**：用 `find -name presentation.yaml` 确认真规格只有 3 份；
  ⚠️ 第一版脚本**漏了单行流式写法的 `wrong-bir-field.yaml`**，
  用 `grep -rEn 'id:.*kind:\s*form'` 独立复现该漏报并修正
  ⇒ **与 §46 同一个陷阱（「采到了 ≠ 采对了」），第二次出现**。
- ⛔ **没有为约束 A 发明替代语义**（发现约束错就回退，不硬凑）——判断正确。

### 47.6 📋 R18 建议派发（lead 判断，待 owner 拍板后执行）

| # | 事项 | 为什么 |
|---|---|---|
| 1 | 🔴 **v2 接上 PS 校验诊断**（`compile.go:309` 的 `_` 改为收集并 fail-fast） | **使裁决①在默认管线上真实生效**；否则 owner 的裁决只在一半路径上成立 |
| 2 | ⚠️ **约束 A 重提前必须拆表述** | 「页面投影取第一个」与「L2 聚合取并集」**必须分开表述**；若仍要唯一性，只能约束**前者**，且需先处理 `manifest.yaml:330` 那条 union 用例 |
| 3 | ⚠️ **`main.go:244` help 文本漂移**（说 v1 默认，实为 v2） | 一行改，但**会误导每个读 help 的人** |
| 4 | `internal/lower/testdata/ps-narrow-list-columns` 的 form 视图**仍无 `mode`** | 正因第 1 项；修好第 1 项后它会开始报错 ⇒ **需与第 1 项同批处理** |

---

## 48. ✅ owner 批准：v2 接上 PS 校验诊断 + 其余按lead 建议（2026-10-12 20:19）

> **裁决**：① **接上**（R18 派发中）；② **约束 A 不重提**，改为**拆分表述**；
> ③ **修** help 文本漂移；④ **与① 同批**处理。

### 48.1 ⚠️ lead 派发前的关键发现：`:309` 的丢弃是**有意设计**，注释有完整理由

`internal/compile/compile.go:288-308` 原文（lead 已逐字读）：

> *"Two things this wiring **deliberately does NOT do**, both because they are
> **separate decisions with their own blast radius** rather than part of 'make L2 read the PS':
> - It does not make the PS a build-fatal gate on the v2 path. The ten x6 presentation
> negative fixtures assert PRES-* codes through the **v1 path**
> (`runner.go:956-964` pins `PipelineV1` there explicitly), and turning them fatal
> under v2 would **change exit codes the conformance suite records as measured**."*

⚠️ ⇒ **这不是「忘记处理」，是「当时判断为超范围」。**
⇒ 且注释自陈：*"it IS a hole, and it is now the one that matters, so it is recorded
rather than left to be rediscovered."*

**⇒ R18 的性质：owner 已裁决「在范围内」，因此该批的判据要包含
「证明它不会真的改动 conformance 已记录的 exit code」。**
（若证明它**确实会改**，那是**新事实**，应如实报告而不是硬改。）

### 48.2 ✅ lead 已核实的两组事实

| # | 事实（lead 亲读） | 对 R18 的意义 |
|---|---|---|
| 1 | `runner.go:950-964` 确认：x6 的 presentation 负例**显式钉住 `PipelineV1`**，注释写明 *"the default is v2 since the A batch, and this family is the v1 presentation gate"* | ⇒ **R17 新增的 `mode` 门控不会让这批负例失效**（它们走 v1）⇒ R18 改 v2 **不直接触碰**它们 |
| 2 | `LoadFromDir` 只有两个调用点：**`:309`（`runV2`，丢弃 `_`）** 与 **`:607`（v1，捕获 `pdiags`）**；`LoadFromDir` 本身**返回 `validateStructure` 的诊断**（`spec.go:69-70`） | ⇒ **R18 的改动面极小**：只需让 `:309` 像 `:607` 那样收集诊断。⚠️ 但 `:315` 起`pdiags` 已被**另一个变量名占用**（`DeriveV2FromPS` 的返回），**命名需小心** |
| 3 | `main.go:33` `pipeline := compile.PipelineV2` vs `main.go:244` help 写`v1 (default, full compile + render)` | ⇒ help 漂移确认，**一行改** |

⚠️ **第2 条是 lead 派发前新发现的实现细节**（`:315` 变量名冲突）——
若不提前说，agent 很可能在改`:309` 时踩到重定义或误用。

### 48.3 📋 R18 派发（2 个 agent，文件域不重叠）

| agent | 性质 | 文件域 |
|---|---|---|
| `r18-v2gate` | 让 v2 收集并 fail-fast PS 校验诊断 + 修 help 文本 + 处理随之报错的夹具 | `internal/compile/compile.go`、`cmd/scc/main.go`、受影响的 `testdata/**` 与 PS 夹具 |
| `r18-constraintdoc` | **只改文档**：把「findView 取第一个」与「L2 聚合取并集」**拆开表述**，并登记已知缺口 | `docs/**`（⛔ 不碰任何代码） |

⚠️ **拆表述的准确写法**（lead 已定，勿含糊）：
- ⛔ **不说**「同一 `(entity,kind,mode)` 不得声明两个视图」——**这条被 manifest union 用例证伪**
- ✅ **说**：`findView`（页面投影）**取第一个**⇒ 同`entity+kind` 的第二个视图**静默不可达**；
  而 `DeriveV2FromPS`（L2 聚合）**取并集**⇒ 多个视图是**合法输入**。
⇒ **两者语义不同，不可用同一条唯一性约束概括。**

### 48.4 ⏳ R18 之后的关键路径（lead 判断）

R18 落地后，**裁决① 将在默认管线真实生效** ⇒ 此时
`internal/lower/testdata/ps-narrow-list-columns` 的 form 视图（无 `mode`）**会开始报错**
⇒ **必须与① 同批修**（§47.6 #4），否则 CI 会红。
⚠️ 这条**已写进 `r18-v2gate` 的 prompt**，并要求它**如实报告哪些夹具因本批而红**。

---

## 49. ✅ `r18-v2gate` 交付：**裁决① 已在默认管线真实生效**（缺口关闭）

> 提交 `3688006`（5 文件）。报告 `reports/R18-v2-ps-gate.md`。
> **lead 已独立实测复核**（非采信报告）：build exit 0 · `go test -count=1 ./...`
> **19 ok / 0 FAIL / exit 0** · conformance **两条口径均与基线逐项一致** · 工作区干净。

### 49.1 🔴 **lead 独立复现：缺口真的关上了**（同Earlier我实测为「坏」的那个输入）

在隔离副本 `/tmp/r18-verify` @ `3688006`（已清理），用**同一个 mode-less form 的 PS**：

| 时点 | 默认管线（`scc compile`，无 flag） |
|---|---|
| **R18 之前**（§47.3 lead 实测） | 🔴 **exit 0，静默接受无 mode 的 form** |
| **R18 之后**（本次复现） | ✅ **exit 1** `PRES-001 …form view requires mode (create\|edit)` |

⚠️ **两个边界都验了**（这是「门控不是空转」的另一半）：
- 无 `mode` ⇒ **拒绝** ✅
- **整个 `presentation.yaml` 不存在** ⇒ **仍 exit 0** ✅ ⇒ **「无 PS 不算错」未被破坏**

⇒ **裁决① 现在在默认管线上真实生效。** 这是本轮最重要的结果。

### 49.2 ✅ exit code 理由**实测不成立**（§48.1 那条「当时判为超范围」的顾虑）

agent 实测 + **lead 独立复核两条口径**：

| 口径 | 基线 | R18 后 | lead 独立复核 |
|---|---|---|---|
| 单跑 `--extension presentation.x6` | T0 77 | T0 77 | ✅ **实测 77 / 0 skipped** |
| 聚合裸跑 `scc conformance` | T0 50 | T0 50 | ✅ **实测 50 / 0 skipped / exit 0** |

**机制**：`runner.go:950-964` 的 `runInvalidInputNoPublish` 显式钉 `Pipeline: PipelineV1`
⇒ **那批负例从不经过 `runV2`** ⇒ v2 门控对其退出码**物理上不可能有影响**。
⇒ 当年那条「会改动 conformance 已记录的 exit code」的顾虑**在当前代码状态下不成立**。

⚠️ **agent 的结论强度自我限定正确**（值得肯定）：它明确写
**「仅覆盖本次实测的两条 T0 口径，未跑 `--level 2`」**，
并指出**若将来负例改走 v2（如 B batch 摘掉 v1 钉子），计数「会」变，且那是预期的**
⇒ ⛔ **没有把「实测不变」吹成「任何配置下都不变」**（正是记忆 §15 要的纪律）。

### 49.3 ✅ 实现质量：命名冲突已规避 + 注释未被留成矛盾

- ⚠️ **§48.2预警的命名冲突已避开**：用 **`psDiags`**，
  `:312` 那个 **`pdiags`**（`DeriveV2FromPS` 的返回）**未被复用/覆盖**（lead 已读 diff 确认）。
- **旧注释被同步更新**：`:288-308` 那段「deliberately does NOT do / consequence of not gating… it IS a hole」
  ⛔ **没有被删了留矛盾**，而是改写为「PS **is** a build-fatal gate on the v2 path（owner's R18 ruling）」
  并说明「无 PS 仍非致命」的理由。⇒ **代码与注释一致**，
  避免下一个人读到旧结论以为还没做（这与 `runner.go:956-963` 的残留问题不同，见 §49.5）。

### 49.4 ✅ 受影响夹具 **2 处**（agent 补正 lead 的「已知至少一处」）

| # | 位置 | 取值 | 依据 |
|---|---|---|---|
| 1 | `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` 的 `order.form.default` | **`edit`** |夹具**自身注释**即写「the **edit** form grants `channel`…实体读带 channel 而列表读不带」；取 `create` 会让 `channel` 从 `get_keys` 消失、**夹具失去区分力** |
| 2 | 🔴 `internal/conformance/presentation_x6_ps_independence_test.go` **内联 PS** 的 `customer.form.default` | **`edit`** | 测试断言 `wantGet="[id name created_at updated_at]"` 且注释写 form 的 grants 必须进 `get_keys` |

⚠️ **第 2 处不在 `testdata/` 目录** ⇒ **lead 只按 testdata 排查会漏掉它**（agent 补正）。
✅ 两处 `EffectiveMode()` 本就返回 `ModeEdit` ⇒ **属「声明既有行为」而非新语义**，
且**人工核对 `get_keys` 含 `channel` 而 `list_keys` 不含、区分力完好** ⇒ **golden 零改动**，
未触发「补 mode 改 golden」的停止条件。

### 49.5 ⚠️ 两项残留（agent 正确地没越界，已登记待裁决）

| # | 事项 | 为什么 agent 不能动 |
|---|---|---|
| 1 | 🔴 **`runner.go:956-963` 注释现已过期**：写着 *「runV2 consumes no `presentation.yaml` at all」*，接上门控后**字面不准确** | `runner.go` 在 lead 的**禁改文件域** ⇒ 未动。⚠️ **这是本批唯一需要 lead 决策的残留**：注释与代码矛盾，下一个人会照它重新得出「v2 不读 PS」的错误结论 |
| 2 | `prespec.EffectiveMode()` 的缺省分支已成**死路径**（form 的 mode 经校验后必非空） | 该文件在禁改域；且它**仍被 v1 DP 派生等路径使用**，删除需另评估 |

⚠️ **两项性质不同**：#1 是**必须修的**（注释与代码矛盾，判据三第 1 条），
#2 是**可延后的**（死代码，非矛盾）⇒ 不应混为一批。

### 49.6 ✅ 过程质量

- **判别力注入**：门控改 `&& false` ⇒ **4 个测试红且红在预期行**（全是 `PRES-001` 缺 mode）；还原已确认。
- **塞垃圾（端到端、默认管线）**：合法 PS → exit 0；删 `mode` → **exit 1 + PRES-001 且不发布输出目录**；
  删整个 PS → exit 0。**三态齐全**。
- **调用点否定性结论双手段**：`LoadFromDir` 非测试调用点**恰好 2 处**，Grep 工具与 `/usr/bin/grep` 一致。
- ⚠️ **一次踩坑被正确归因**：在 Go **反引号原始字符串**里写反引号注释会**截断字符串**，
  一度伪装成「门控引入新失败」（连带 2 个测试变红）⇒ agent 按纪律判为**测试侧编辑错误**（非被测物），
  改用双引号修复。⇒ **这正是判据三第 3 条「测试红先问是被测物的错还是测试的错」的正确应用**。
- ⛔ 未触发任何停止条件；⛔ **未为保基线弱化门控**；⛔ 未碰 `wire.go`/`pattern/crud.go`/`spec.go`/`schemas/`。

### 49.7 ⏳ R18 剩余（`r18-constraintdoc` 在途）+ 建议下一批

1. 🔴 **修 `runner.go:956-963` 的过期注释**（§49.5 #1）——**优先级高于任何新功能**，
   因为它是**代码与注释矛盾**，会误导下一个人的判断。
2. ⚠️ **决策点②仍阻塞**：`tir.Page` 与 `capir.PageCap` **都无 `Mode` 字段**
   （lead 已复核），需 owner 定「mode 挂CapIR/PageCap 还是继续只挂 PS 视图」；
   若挂页面，需授权改 `internal/pattern/crud.go` + `internal/tir/types.go`。
3. `projection.go:58-60` 的 `GetKeys ≡ ListKeys` 过时注释（R16 §8.2 起连续登记，**至今未处理**）⇒ 建议与 #1 合并为「注释一致性」小批。

---

## 50. ✅ `r18-constraintdoc` 交付：**零代码**，并挖出**一处活误导注释**（§50.2 是本轮最重要）

> 提交 `2a75a7f`（**3 个 `.md`，零代码**——agent 用
> `git show --name-only | grep -E "\.(go|yaml)$"` 反查确认无命中，lead 已复核）。
> 报告 `reports/R18-constraint-wording.md`。

### 50.1 ✅ 修正位置（6 处，原文逐字保留以存判断过程）

| 位置 | 处置 |
|---|---|
| `PROGRESS.md` **§45.3**（`:2399-2418`） | 标题改为「🔴⚠️ 本节曾断言『唯一性约束』，已被 §47.2 证伪」；原断言加 `（原文断言，已被证伪，勿照此实施）` 前缀；新增两消费者对照表 + 落定表述 |
| `PROGRESS.md` **§45.1**（`:2386-2389`） | 加收窄段：**同时声明第 1、2 条理由仍成立**（防读者误以为整节作废） |
| `PROGRESS.md` **§45.4**（`:2433`）派发表 | ⛔ 明示唯一校验**已回退**（否则读者会从派发表以为该校验已落地） |
| `PROGRESS.md` **§47.2**（`:2585-2594`） | 表下新增**落定表述**（缺口标为「已知缺口，未修」） |
| `.workbuddy/memory/2026-10-12.md:165` |同一条错误断言（**tracked 文件，lead 的 prompt 只写了 `docs/**` ⇒ 差点漏掉**） |

⚠️ **双手段检索一致**（Grep 工具 + `/usr/bin/grep -rn -E`），且**做了「已知位置反查」自证手段能采到**。
agent 另诚实区分了 `corpus/*`、`theory/*`、`docs/rfcs/*` 里的**同形词无关命中**。

### 50.2 🔴🔴 **本轮最重要的发现：schema 里有一处「活误导注释」，且源于 lead 的指令**

**`schemas/presentation.spec.schema.yaml:179-183`** 注释**逐字**写着：

> *"The one (entity, kind, mode) is the view's **complete lookup key** — **the finder matches on all three**,
> so a pair of form views for one entity that differs only by mode is two declarations competing for
> one screen, and the loser would be read and then **discarded silently**.
> **Rejecting the pair makes the collision loud.**"*

**lead 已逐条核实，这段注释有两处硬错误**：

| 注释的断言 | 实测 |
|---|---|
| 「the finder **matches on all three**」 | 🔴 **假**。`spec.go:486` 的 `findView(spec *Spec, entity, kind string)`——**只有两个参数，根本不读 `mode`** |
| 「Rejecting the pair makes the collision loud」 | 🔴 **已被实测证伪**。`manifest.yaml:330` 那条 union 用例**要求两个同 mode 视图取并集**；拒绝它们会让**已被 golden 钉住的正确行为**失败 |

⚠️⚠️ **来源是我自己的指令**：`git log -S "complete lookup key" -- schemas/` ⇒
该注释由 **`51f3312`（R17 那批）** 引入，而 **`51f3312` 正是照我的 §45.3 断言执行的**。
⇒ **lead 写错 → 写进 prompt → agent 忠实实现 → 断言被证伪后代码回退了，但注释留在 schema 里。**
⇒ **这是「lead 的错误断言一旦进了代码注释，就会比代码活得久」的实例。**
⚠️ **代码回退了，注释没回退**——因为它**不在那批的改动清单里**（它在 `schemas/`，我只禁改了 `spec.go`）。

**⇒ 判断**：这是**活误导**，比过时代码注释更坏——
它位于**可执行的 spec 文件**里，且**读起来像已实施的设计**，
下一个人照它实施就会**重新引入被证伪的约束**。**建议最高优先级处置。**

### 50.3 ⚠️ agent 修正了 lead prompt 里**第 C 条**前提（lead 采纳）

lead 在 R18 prompt 里写「§41.7 阻塞①被推翻（`tir2.Page.Mode` 早已存在）」⇒ **agent 指出这是**误读**：

| lead 的说法 | agent 实测（lead 认可） |
|---|---|
| 阻塞①「`capir.PageCap` 无 `Mode`」已被推翻 | 🔴 **未推翻**：`capir/types.go:843-853` **仍无 `Mode`**；且 `internal/pattern/crud.go:104/120/130` **三个 `PageCap` 构造点都不带 mode** |
| （隐含）链路问题已解| ⚠️ `tir2.Page.Mode` 存在只说明**产物端就绪**，**来源端仍无处可取 ⇒ 链路仍断** |

⇒ **准确表述：「产物端就绪、来源端缺失」。**
⚠️ **这也是本项目第 N 次「同名不同物/分层混淆」**：`PageCap`（来源端 CapIR）
vs `tir2.Page`（产物端 TIR2）是**两个层次的东西**，
**「一个层次有字段」不能推出「另一个层次也有」。**
（另注：`crud.go` 在 `internal/pattern/` 而非 `internal/lower/`——lead 此前也归错过层。）

### 50.4 ✅ agent 校正 3 处行号漂移（本节论证全靠行号定位）

`spec.go:472`→**`:486`**、`spec.go:394`→**`:408`**、`lower/frontend.go:41`→**`:51`**
（源码已被后续批次改动 ⇒ 文档里的行号失准，**留着会让复核者查不到**。）

### 50.5 📋 R19 建议派发（**注释一致性小批**，lead 判断）

**理由**：连续多批都撞到「注释与代码矛盾」——`runner.go:956-963`（§49.5 #1）、
`schemas:179-183`（§50.2）、`projection.go:58-60`（R16 §8.2起）。
⇒ **它们性质相同、风险相同、且都很便宜** ⇒ **合并成一批，而不是每批顺手带一个**。

| # | 位置 | 性质 |
|---|---|---|
| 1 | 🔴 `schemas/presentation.spec.schema.yaml:179-183` | **活误导**（据称已实施的设计，实为被证伪的断言）⇒ **最高优先** |
| 2 | 🔴 `internal/conformance/runner.go:956-963` | 过期（写「runV2 consumes no presentation.yaml at all」，接上门控后不成立） |
| 3 | ⚠️ `internal/projection/projection.go:58-60` | 过期（`GetKeys ≡ ListKeys`，R16 后已拆分且R17 agent 修了别名） |

⚠️ **本批的判据不是「删掉过期注释」，而是「让每条注释与当前代码一致」**：
若某条注释描述的是**仍然成立的设计**，**保留**；若描述的是**已推翻的断言**，**改写为已推翻+ 出处**。
⛔ **不得借机改行为**（只改注释与文档）。

### 50.6 ⏳ 仍待 owner 拍板

**决策点②**：`mode` 的**来源端**缺失（§50.3 已精确化）——
`tir.Page` 与 `capir.PageCap` **都无 `Mode`**，且 `crud.go` 三个 `PageCap` 构造点都不带 mode
⇒ 需owner 定「mode 挂 CapIR/PageCap 还是继续只挂 PS 视图」；
若挂页面，需授权改 `internal/pattern/crud.go` + `internal/tir/types.go`。

---

## 51. ✅ `r19-commentfix` 交付：三处注释恢复一致（**零行为变更**），并纠正 lead 一处前提

> 提交 `e517f7c`（4 文件）。报告 `reports/R19-comment-consistency.md`。
> **lead 独立复核**：**每一行 diff 都是注释行**（`git diff | grep -vE '^[+-][[:space:]]*(//|#)'` **输出为空**）·
> `go build` exit 0 · `go test -count=1 ./...` **19 ok / 0 FAIL / exit 0** ·
> conformance 单跑 **T0 77 = 基线** · `required: [mode]` **保留未动**。

### 51.1 ✅ 缺陷 1（活误导）已按「记录而非删除」修正

`schemas/presentation.spec.schema.yaml:178+` 现在写的是（lead 已读原文）：

> *"⚠️ This comment **once asserted** that (entity, kind, mode) is the view's complete lookup key,
> that "the finder matches on all three", and that a pair of form views … should be rejected …
> **Both halves were checked against the tree and are false.** They are **recorded rather than deleted**,
> because it is that reasoning which makes this requirement read as a uniqueness constraint — and it is not one"*

⇒ **这个处理方式正是本项目要的**：不是删掉错误推理（删了下一个人会重新发明它），
而是**保留它 + 标注已证伪 + 说明它为什么会误导**。
lead 已核实：三处误导短语**仅出现在这段「已证伪」记录里**，不再作为断言存在。

### 51.2 ⚠️ **agent 纠正 lead 对缺陷 3 的前提**（lead 采纳，**本批最有价值的一条**）

lead 在 prompt 里写 `projection.go:58-60` 的注释「**现已不成立**」⇒ **agent 指出这过强**：

**lead 已复核 `internal/projection/entities.go:265-276`**，`AggregateViews` **至今仍是**：
```go
// S1 invariant: one set, two names. Computing them from one slice is
// what makes the equality structural rather than a coincidence ...
ep.ListKeys = keys
ep.GetKeys = append([]string(nil), keys...)      // ← 复制，不是别名
```

⇒ **精确结论**：`1c16e03` 修掉的是**下游 Lower 侧**的别名（`fields.go:147-154`），
**不是这个不变量**；且此处是**复制**而非别名。
⚠️ **原注释对「基线聚合路径」仍然成立，只对「PS 驱动路径」不成立**
⇒ 问题是**它把基线性质当成了全局性质**。

**⇒ 方法论**：这与 §47.2 是**同一个错误的镜像**——
那次**漏了一个消费者**（把并集当非法），这次**漏了一个路径**（把局部当全局）。
⇒ **推广：断言「某注释/契约已不成立」时，必须确认它在**所有**路径上都失效，
而不是找到一个失效的路径就够了。**

### 51.3 ⚠️ agent 主动登记的**待裁决项**（未越界，判断正确）

**`entities.go:271-275` 的「S1 invariant: one set, two names」是否已过期？**
⚠️ 该不变量**对 PS 驱动路径是假的**（`DeriveV2FromPS` 按 mode 门控拆分），
**对基线路径仍为真** ⇒ 它是**「随输入形态而变」的不变量，不是恒真的**。
⇒ **代码语义决策**，⛔ 不在「只改注释」范围，未动。

### 51.4 ✅ 一处**有意未改**（「仍成立的表述保留」）

`internal/conformance/runner.go:775` 也含 "consumes no PS"，但它说的是
**v2 的 L1 `views:` 段为空**（由 `compile.go:289-291` 支持）⇒ **该断言仍为真**，未动。

⚠️ ⇒ **这是「不要用关键词匹配批量清理注释」的正确示范**：
缺陷 2 与 `:775` **都含 "consumes no PS"，但只有前者失效**
⇒ 按关键词批量替换会**把仍为真的表述一起改错**。

### 51.5 📋 待裁决清单（§50.5 的更新）

| # | 事项 | 性质 | 优先级 |
|---|---|---|---|
| 1 | **`entities.go:271-275` 的「one set, two names」不变量** | 🔴 代码语义决策（随输入形态而变，非恒真） | **高**（会误导人认为 `GetKeys≡ListKeys` 恒成立） |
| 2 | **决策点②**：`mode` **来源端**缺失 | 🔴 架构裁决（`mode` 挂 CapIR/PageCap 还是只挂 PS 视图） | **阻塞中** |
| 3 | `--level 2` /聚合裸跑 conformance 未覆盖 | 低（本批只改注释，行为零变更） | 低 |

⚠️ **第 1 项依赖第 2 项**：若② 决定让 `mode` 挂页面，
则「一个视图集合同时服务两种键集」的前提会改变
⇒ **第 1 项应等② 裁决后一起处理**，⛔ **不要先改 `entities.go` 的不变量**（可能白改）。

---

## 52. 📋 决策点② 深度说明：`mode` 挂 CapIR/PageCap 还是只挂 PS 视图

> lead 于 2026-10-12 21:0x 为 owner 展开三层证据。**所有事实均 lead 亲读 sc-mini 与本仓源码**。
> ⚠️ **这是给裁决用的分析，不是执行记录。**

### 52.1 一句话结论

**推荐：挂页面（CapIR/PageCap → tir2.Page）。** 三条硬依据：
① **sc-mini 就是挂在页面上**（`tir.Page.Mode` 存在，**6+ 处消费**）⇒ v1 等价要求如此；
② **PS 视图侧已经无能为力**——一个视图服务两页，**视图层根本没有「哪一页」的概念**；
③ **`tir2.Page.Mode` 字段已存在**（注释 `Not emitted yet`）⇒ **产物端就绪，只缺来源端赋值**。

### 52.2 🔴 决定性证据：sc-mini 把 `mode` 挂在**页面**上，且被 6+ 处消费

| # | sc-mini 消费点 | 用法 |
|---|---|---|
| 1 | `internal/pass/wire_readshape.go:106` | `if modeByID[v.ViewID] != capir.ModeEdit` ⇒ **决定是否计入实体读** |
| 2 | `internal/pass/crosscheck.go:251` | `if page.Mode != capir.ModeEdit` ⇒ **crosscheck 分流** |
| 3 | `internal/pass/crosscheck.go:306` | `v.Kind == capir.ViewForm && v.Mode == capir.ModeCreate` ⇒ **write_only 语义** |
| 4 | `internal/pass/wire.go:110` | `p.Mode == ModeEdit && hasAction(be, p.Entity, bir.KindGet)` ⇒ **按页决定是否要 get 端点** |
| 5 | `internal/pass/wire.go:357/364/371` | 三处按 `p.Mode` 分流 |
| 6 | `internal/pass/expand.go:191`、`lower_frontend.go:255/332` | `pi.Mode` / `mode != ModeCreate` ⇒ **write_only 字段投影** |

⚠️ **关键**：常量 `capir.ModeCreate/ModeEdit` 定义在
**`sc-mini/internal/capir/types.go:27-28`** ⇒ **常量本身就属于 CapIR 层**；
而 `sc-mini/internal/tir/frontend.go:43` 的 `Page.Mode` 是它在页面上的落点。

### 52.3 ✅ sc-mini 的完整数据流（lead 逐环核实，**方向是 view → page**）

```
PS 视图（带 mode）
  → expand.go:179          v := capir.View{ …, Mode: pi.Mode, …}     ← 建 View
  → lower_frontend.go:52   Mode: cv.Mode                             ← **页面从视图继承 mode**
  → tir/frontend.go:43     Page{ Mode string `json:"mode"` }         ← 落到 Page
  → wire.go / crosscheck.go / wire_readshape.go 按 page.Mode 分流    ← 被消费
```

⚠️ **含义**：`mode` **本来是页面级事实**，只是**由视图声明、经 lowering 传递到页面**。
⇒ **「一个 mode 一个 view」的真正含义应是：一个 view 只展开成一个页面。**
⇒⚠️ 而本仓 `crud.go:104/120/130` 一个实体生成**两个 form 页**
⇒ **这才是要解决的结构性问题**（见 §52.5）。

### 52.4 🔴 为什么「继续只挂 PS 视图」走不通（**表达能力问题，不是偏好**）

| # | 障碍 | 证据 |
|---|---|---|
| 1 | **视图层没有「哪一页」的概念** | `prespec.View`（`types.go:19-31`）**连 `Path` 字段都没有** ⇒ 无法表达「我服务 create 页」 |
| 2 | `findView` **按 `(entity,kind)` 取第一个** | `spec.go:486` `findView(spec, entity, kind)`——**只有两个参数** ⇒ 两个视图时第二个**静默不可达** |
| 3 | **不能用唯一性约束绕开** | `manifest.yaml:325-350` 的 union 用例**刻意声明两个同 mode 视图并要求取并集** ⇒ 加约束会破坏已被 golden 钉住的行为 |
| 4 | **wire 侧根本看不到 PS** | `internal/projection/wire` **完全不 import prespec**；`isEditForm(page *tir2.Page)` 签名里**没有 spec** ⇒ 页面侧要判 mode **只能读 `page.Mode`** |

⚠️ **第 4 条是决定性的**：`wire` 包**结构上不可能**知道 PS 存在
⇒ **mode 只挂 PS 视图的话，wire 永远拿不到它** ⇒ `isEditForm` 只能继续靠路径猜。

### 52.5 ⚠️ 挂页面**不会**立刻解决「一视图两页」——但**会暴露它**

⚠️ **必须说清（避免误以为这是终点）**：即使 `mode` 挂上页面，
`crud.go` 一个实体仍生成 **2 个 form 页**（`/create` 与 `/:id/edit`），而 PS 只有 1 个 form 视图
⇒ **两页仍会命中同一个视图**（`findView` 仍取第一个）。

⇒ **挂页面的直接收益**：让「页面 mode」成为**可表达、可校验的事实**。
但若两页仍从同一视图继承 `mode`，**它们会同值——而这本身就暴露了「视图粒度过粗」**
⇒ **它是「看见问题」的前提，不是「修好问题」。**

⚠️ **真修法需要第二个决策**（建议与本裁决一起定，否则做完仍不对）：

| 方案 | 做法 | 代价 |
|---|---|---|
| **丙** | PS 允许**同一 `(entity,kind)` 下两个视图**（create 一个、edit 一个），`findView` 改按 `(entity,kind,mode)` 取 | ⚠️ **必须先解决 §52.4#3**（否则与 union 用例冲突） |
| **丁** | PS 增加 `path` 维度，`findView` 按 `(entity,kind,path)` 匹配 | 改动更大但更通用 |

### 52.6 ✅ 本仓「产物端已就绪」的证据（lead 已复核）

`internal/tir2/frontend.go:18-31`：
```go
// set is list | form — the crud pattern's only emissions. detail/dashboard
// and mode have no producer until DP L1 detail views exist (constraint 4),
// so they are neither declared nor registered yet …
type Page struct {
    …
    // Mode is create | edit, only on form pages. Not emitted yet (see Kind).
    Mode   string `yaml:"mode,omitempty"`
```
⚠️ **`Mode` 字段与 `yaml` tag 已在** ⇒ **产物端零改动**。
⛔ **但「来源端」缺**（§50.3）：`capir.PageCap`（`capir/types.go:843-853`）**仍无 `Mode`**，
`crud.go:104/120/130` 三个 `PageCap` 构造点**都不带 mode**。

### 52.7 📋 两方案对比（供裁决）

| 维度 | **甲：挂页面**（lead 推荐） | **乙：只挂 PS 视图** |
|---|---|---|
| sc-mini 一致性 | ✅ **同构**（§52.2） | ❌ 不一致（sc-mini 挂页面） |
| wire 能否拿到 mode | ✅ 能（读 `page.Mode`） | ❌ **结构上不可能** |
| 改动面 | `capir.PageCap` 加字段 + `crud.go` 三构造点 + lowering 一行赋值 + `isEditForm` 改读 `page.Mode` | **看似只改 PS**，但**换不来任何能力** |
| 产物端 | ✅ 字段已存在，零改动 | — |
| 解决「一视图两页」 | ⚠️ **不解决**，但**暴露**（需配 §52.5 丙/丁） | ❌ 连暴露都做不到 |
| 新增载体风险 | 无（**沿用既有 `tir2.Page.Mode`**，非新造） | ⚠️ `isEditForm` 继续按路径推断 = 保留定时炸弹 |
| 是否需解冻 | `crud.go` + `capir/types.go`（**需 owner 授权**） | 无 |

⚠️ **判据七「同名不等于同源」**：`isEditForm`（按路径含 `:id` 判定）是**第二个 mode 载体**；
挂页面后应**改读 `page.Mode`** ⇒ **收敛为单一来源**。
⚠️ 但 `ProjectedView.Mode`（`projection.go:67`）语义是 **`list|get`**，
与 `create|edit` **同名不同义** ⇒ **不得混用**（§43.2#4）。

### 52.8 ⚠️ 裁决时需一并明确的三个子问题

1. **`capir.PageCap.Mode` 的取值来源**：`crud.go` 生成 `/create` 页填 `create`、
`/:id/edit` 页填 `edit` ⇒ **这是 Pattern层的结构事实，不是产品决策**
⇒ 与「页面列是否由 PS 派生」那类问题**性质不同**（那个是产品决策）。
2. **PS 视图与页面 mode 不一致时怎么办**：若 `Mode` 最终仍从 PS 视图继承，
则「一视图两页」下两页同值 ⇒ **需不需要报错？**
⚠️ lead 倾向**先不报**（如实表达结构现状），**但需 owner 确认**。
3. **`isEditForm` 何时改读 `page.Mode`**：改了会**依赖 CapIR 的新字段**
⇒ ⛔ **必须与 CapIR 改动同批**，否则出现「wire 读一个还不存在的字段」。

⚠️ **若裁决「挂页面」，建议的批次顺序**（供后续派发参考）：

| 步 | 内容 | 性质 |
|---|---|---|
| 1 | **CapIR 加字段**（`PageCap.Mode`）+ `crud.go` 三构造点赋值 | **纯结构事实，无产品语义** |
| 2 | **lowering 一行赋值**（`tir2.Page.Mode` 已有字段） | 机械接线 |
| 3 | **`isEditForm` 改读 `page.Mode`** | ⛔ 必须与第 1 步同批或紧随 |
| 4 | ⚠️ **第 3 步之后**才处理 §52.5 的丙/丁（一视图两页的真修法） | 需产品语义裁决 |
| 5 | **最后**才是 `entities.go:271-275` 的不变量（§51.3，**依赖本裁决**） | 语义决策 |

### 52.9 lead 的判断（**不代替裁决**）

**推荐甲（挂页面）**，三条理由：
1. **sc-mini 同构**（§52.2）⇒ `00-decisions.md:200` 的「v1 等价要求」已明列，**不挂页面就是主动偏离**
2. **乙换不来任何能力**（§52.4#4）—— wire 结构上拿不到，只挂 PS 等于**维持现状 + 多一处不一致**
3. **产物端零改动**（§52.6）⇒ 成本低于表面看起来

⚠️ **但必须同时接受 §52.5 的结论**：甲**不解决**「一视图两页」，只让它**变得可见**
⇒ **若期望「裁决②完成后 create/edit 各自拿到正确 mode」，那是不够的**，
必须连带裁 §52.5 的**丙**或**丁**。
