# R61 — 「整合计划」剩余任务真实状态盘点（只读）

> 性质：**只读盘点**。本报告未改任何代码；唯一新增文件 = 本报告。
> 手法：一切 `文件:行号` 均以 `git show HEAD:<file> | grep -n` 或 committed 版本核实，**未读工作区**（兄弟会话在途会改文件）。
> 否定性结论均以**两种以上独立手段**复验并报命中总数；凡被 `head` 截断的输出不作否定依据。

## 0. 基线与在途变更（必读）

| 项 | 值 |
|---|---|
| **起测基线 SHA** | `b71f9ea0202443be97043090389fd9832ee07cd3` |
| **盘点中途 HEAD** | `b18282f4bc344b64eb169b7d68dd04cde3495a00`（兄弟会话提交 `cmd/decisionfmt` + `internal/decisionbrief` + AGENTS-02 追加） |
| 该提交是否影响本报告 | **否**。`git diff b71f9ea HEAD -- README.md PROGRESS.md` 为空；AGENTS-02 的改动全部落在 **line 202 之后**（§6.4/§6.7/§7），故本报告引用的 §4(64–95)/§5(99–118)/§6.1(148) 行号在两 SHA 下一致。 |

⚠️ 兄弟会话仍在途（`internal/conformance/targetlayer.go` 脏；`PROGRESS.md` 在其提交后被工作区改写，且出现未跟踪的 `PROGRESS-ARCHIVE-R48-R60.md`）。本报告**不读**这些工作区版本。

---

## 1. 两份状态声明冲突裁定

**裁定：`PROGRESS.md`（声明 B）与仓库事实一致；`README.md`（声明 A）过期。**

判据：README 头部自述 `As-of 2026-10-09`（`README.md:3`），PROGRESS 更新时间戳为 2026-10-14/15（`PROGRESS.md` 正文至 §86，落 `2026-10-15`）。README **未随后续 40+ 轮交付回流**，其 §3「当前状态与人工检查点」表仍停在 10-09 断点。

**错点逐行点名（README.md，committed `b71f9ea`）**

| 行 | 原文（节选） | 错在何处 | 事实 |
|---|---|---|---|
| `README.md:133` | `\| S5b / S6a / S6b / S6c / S7a / S7b / S7c \| ⏳ 待执行 \|` | 把 7 个 ID 整体标「待执行」 | `S5b`（含 S5b-B B-1..B-6）、`S6a`（首批）、`S7c` 均已交付；`S6b-A` 已交付；`S7a-1`/`S7a-2a` 已交付。见 §2 |
| `README.md:135` | `\| T12b \| ⏳ 待执行 \|` | T12b 未交付 | T12b 已交付（`4a2180c`，报告 `reports/T12b.md`） |
| `README.md:136` | `\| S3d \| ⏳ 待 owner 人审（前置收尾已清偿） \|` | 仍写「待 owner 人审」 | owner 已于 2026-10-14 裁决（`PROGRESS.md:30`/`:102`）；B 批（删 v1）已合主线 `5a6c19b`，C1 改名已合主线 `a589e9d`+`fc6c2d3` |
| `README.md:148` | `\| 尚未交付 \| 9：S3d、S5b、T12b、S6a/b/c、S7a/b/c \|` | 计数与名单过期 | 该 9 项中 `S5b`/`T12b`/`S7c` 全额交付，`S6a`(首批)/`S6b-A`/`S7a-1`/`S7a-2a` 已交付，`S3d` B 批+C1 已交付 |

`README.md:133` 一行把 S5b/S6a/S6b/S6c/S7a/S7b/S7c **七个 ID 打成一格**，无法逐 ID 追责——这是过期能被长期隐藏的结构性原因，建议拆分（见 §4 批次建议）。

---

## 2. 主表：逐 ID 事实核对

图例：证据列凡给 `SHA` 的，均已 `git show --stat <SHA>` 核对文件名。级别列按 `AGENTS-02-decision-model.md` §4（**§4 三条须全满足**才判 A）。

| ID | README 声明 | PROGRESS 声明 | 代码/提交事实（证据） | 结论 | AGENTS-02 级别 |
|---|---|---|---|---|---|
| **S6a**（presentation interaction） | `:133` 待执行 | `:64` ✅ 已交付 | `1cec514`（`context_frontend_action.go`+`registry.go`+`vue.v2`/`vue-cap.v2` registry；`git show --stat` 10 文件）+ 报告 `reports/S6a.md` | **首批已交付**；余项（阶段 A 理论 / interact·layout·blocks 三批 / dashboard）见 `S6a.md:119-126`；`ps:interaction`/`ps:overlay` 经 owner 裁 **doc-only 退休**（`PROGRESS.md:107`） | 余项已在 owner 裁决轨道内，无独立新批；**S1 文档对齐**见 §4 |
| **S6b-A**（i18n RFC） | `:133` 待执行 | `:67` 视为 S6b-B 前置 | 报告 `reports/S6b-A.md`（纯文档）；`RFC-0007` `Status: draft`（`docs/rfcs/RFC-0007-i18n-localization.md:5`） | **已交付（文档）**；RFC-0007 仍 `draft`，待 owner 人审 | 交付已完成 → 后续=S6b-B |
| **S6b-B**（i18n 实现） | `:133` 待执行 | `:67` 🔒 阻塞在 owner | 无报告（`ls-tree reports/ | grep -iE 'S6b'` 仅 `S6b-A.md`）；`git log --all | grep -iE 's6b-b'` = **0**；i18n 代码 `localized_string` 命中 4 处**全在** `internal/capir/types.go:63` / `internal/pattern/lookup.go:75,83,85`（属既有 lookup `display_i18n`，非 S6b-B 载体） | **未交付 · 阻塞** | **C**（放行；RFC 对外契约未批） |
| **S6c**（remaining BIR concepts，仅 RFC） | `:133` 待执行 | `:67` 🔒 阻塞在 owner | `RFC-0022` `Status: proposed`（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:5`）；报告 `reports/R22-s6c.md` | **RFC 交付物已写完**（proposed，待 owner 审阅）；后续**代码**任务须获批 | 交付已完成；代码后续 = **C**（放行） |
| **S7a-1** | `:133` 待执行 | `:65` ✅ S7a-1 全交付 | `922a4ce`/`ca4d467`/`db1d818` 等 + 报告 `reports/S7a-1.md` | **已交付** | — |
| **S7a-2a** | `:133` 待执行 | `:65` ✅ 落地 | 报告 `reports/S7a-2a.md`；代码 `internal/analytics/sqlgen.go` 等（`R45–R48` 系列提交） | **已交付** | — |
| **S7a-2b**（余项） | `:133` 待执行 | `:67` 🔒 阻塞在 owner | **切片1 已交付**：`21903f4`（`internal/analytics/catalog.go`+`expected/catalog.json`+`R22-s7a2b-catalog.md`）；余项见 `R22-s7a2b-catalog.md:90-94`（`SKILL.md` once 策略 / catalog 字段表语义） | **部分交付 · 余项阻塞** | **C**（`SKILL.md` once 策略与 catalog 语义均为对外契约，`R22-s7a2b-catalog.md:91,94` 明写「需 owner 确认」） |
| **S7b**（analytics laravel runtime） | `:133` 待执行 | `:67` 🔒 阻塞在 owner | **无任何载体**：`ls-tree reports | grep -E 'S7b-A'` 唯一命中为**任务文件名** `tasks/S7b-analytics-laravel-runtime.md`（非报告）；`packages/` 下仅 `sra-laravel`/`sra-schema`（无 `analytics-laravel`）；`.agents/` 全仓 0 条目 | **未交付 · 未开工** | **C**（任务书 `tasks/S7b-analytics-laravel-runtime.md:32,46` 规定阶段 A「写完停下等人审」⇒ 派发属排期/放行） |
| **S7c**（gin target） | `:133` 待执行 | `:64` ✅ 已交付 | `b56ef72`（`templates/gin.v2/target.v2.yaml` 等 54 文件）+ `794cb36` + 报告 `reports/S7c.md` | **已交付** | — |
| **T12a** | `:134` ✅ 已交付 | `:64` ✅ | 报告 `reports/T12a.md` | **已交付** | — |
| **T12b** | `:135` ⏳ 待执行 | `:64` ✅ 已交付 | `4a2180c`（`actions.x6/scenarios/*` + `reports/T12b.md`）+ `reports/T12b-selection-binding.md` | **已交付** | — |
| **S3d 本体** | `:136` ⏳ 待 owner 人审 | `:30`/`:64`/`:102` owner 已裁；B 批+C1 已合 | **B 批（删 v1）**：`5a6c19b`（368 文件，+108/−38233；`PROGRESS.md:1300` 复核）+ 报告 `088fd0f`；**C1 改名**：`a589e9d`+`fc6c2d3`（`internal/tir2`→`internal/tir`、`*.ir.v2.yaml`→`*.ir.yaml`；报告 `reports/C1-rename-tir2-to-tir.md:3`）；**C2 未做** | **B 批 ✅ 已合主线；C1 ✅ 已合主线；C2 未做** | C2 = **B**（`OPEN-QUESTIONS.md:262,274-276` 已登记；由「硬阻塞」降为「弱协调」） |
| **S4** | `:43`/`:131` ✅ | `:64` ✅ | `reports/S4-A.md`+`S4-B.md` | **已交付** | — |
| **S5** | `:130` ✅ A+B | `:64` ✅ | `reports/S5-A.md`+`S5-B.md` | **已交付** | — |
| **S5b** | `:133` 待执行 | `:64` ✅ S5b-B (B-1..B-6) | `RFC-0020` `Status: accepted`（`docs/rfcs/RFC-0020-action-contract.md:5`）；`d6a6f6d`/`8455915`/`ea9b6b1` 等 + `reports/S5b-B.md` | **已交付** | — |
| **S3c** | `:132` ✅ | `:64` ✅ | 报告 `reports/S3c.md` | **已交付** | — |
| **S3b** | `:127` 四套 target ✅ | `:64` ✅（部分口径） | 报告 `S3b-laravel/vue/laravel-cap/vue-cap.md` | **已交付** | — |

**计数（对照 README `:133`/`:135`/`:136` 声称待办的 9 项 `S5b, S6a, S6b, S6c, S7a, S7b, S7c, T12b, S3d`）**

- **全额已交付 3**：S5b、S7c、T12b
- **部分/主体已交付 4**：S6a（首批，余项退休）、S6b（仅 A，B 未做）、S7a（1/2a/2b 切片1）、S3d（B 批+C1，C2 未做）
- **未交付 5**：S6b-B、S6c（代码后续）、S7a-2b（余项）、S7b、S3d-C2
- **其中阻塞在 owner 4**：S6b-B、S6c（审阅）、S7a-2b（once/语义）、S7b（排期）；S3d-C2 为 B 级攒批（弱协调）

---

## 3. 阻塞项逐条：条件 + 今日是否仍成立

| 项 | PROGRESS 声明的阻塞条件（`PROGRESS.md:67` 等） | 今日是否仍成立 | 证据 |
|---|---|---|---|
| **S6b-B** | 「须先批 S6b-A；`RFC-0007` 仍 `draft`」 | **成立** | `docs/rfcs/RFC-0007-i18n-localization.md:5` `Status: draft`（两手段：读 front-matter + `git grep '\*\*Status\*\*'`）。S6b-A 已交付但 RFC 未转 `accepted` ⇒ 阶段 B 未解锁 |
| **S6c** | 「仅写 RFC，写完停」 | **条件二义，需更正表述** | ①S6c 的任务书 `tasks/S6c-remaining-bir-concepts.md:4` 原文 =「只写 RFC，**写完停下等人审**」⇒ 写 draft RFC **不需要 owner 先放行**；②RFC **已写完**（`RFC-0022...:5` `Status: proposed`）。⇒ 真正的「阻塞」不在写，而在**owner 审阅 RFC-0022**（属放行），且后续代码是**另一个未来任务**，非 S6c 本体。**结论：S6c 本体（RFC）已闭合；"🔒 阻塞在 owner" 措辞误导（把「等审阅」写成了「不能开工」）。** |
| **S7a-2b / S7b** | 「`cmd/agui-emit` 其余部分 + `catalog.json` + `SKILL.md` once 策略」 | **部分失效** | `catalog.json` **已交付**（`21903f4`，`expected/catalog.json`）⇒ 该子项**过期，不成立**。仍成立的两项：①`SKILL.md` once 策略（`R22-s7a2b-catalog.md:91` 明写「需 owner 确认」；`.agents/` 全仓 0 条目）；②catalog 字段表语义（`R22-s7a2b-catalog.md:94`「请裁」）。`AGENTS-02` §5 S8/§2.3 的代价再现了一次 |
| **S3d-C2** | `OPEN-QUESTIONS.md:266`「兄弟合入/释放 `targetlayer.go` 前无法独立完成」 | **降级为弱协调，非机制性阻塞** | `OPEN-QUESTIONS.md:274-276`（2026-10-15 复核）：`targetlayer.go` **仅 line 27 注释**引用 `target.v2.yaml`，兄弟在途 +30 行是 SIGKILL/OOM 处理，不触该注释 ⇒ 冲突面极小 |
| **GAP-008（`crm-gin` T2 空洞）** | 已登记、不阻断 S3d | **成立（已知缺口）** | `PROGRESS.md:1370-1379`：实跑 `grep -c 't2.behavior.crm-gin' = 0`；机制链 `conformance/targets.yaml:76` `scenarios: false` → `internal/conformance/targetlayer.go:181` 条件假。属**覆盖信心**问题，非删除阻断 |

**「你怎么知道的」对照**：S6b-B 未交付 = 无 `S6b-B` 报告 + `git log` 零命中 + RFC-0007 Status 仍 draft（三独立手段）；S7b 未开工 = 无 S7b-A 报告（命中为任务文件名）+ `packages/` 无 `analytics-laravel` + `.agents/` 零条目（三独立手段）。

---

## 4. 可直接派发的批次建议（≤3）

> 说明：真正剩余的**实现类**工作几乎都压在 owner 闸门后（§3），因此「现在就能不动 owner 派发」的批次有限。以下按可执行性排序。

**批次 1 — README §3 状态表对齐** `[A·自决，依据 §5 S1「文档与实现冲突 ⇒ 以代码为准，改文档」+ §5 S7「修索引与状态行」]`
- 目标：把 `README.md:133` 那一行拆成逐 ID 状态行；更新 `:135`（T12b 已交付）、`:136`（S3d owner 已裁 + B 批/C1 已合）、`:148`（计数与名单）与头部 `As-of`。
- 文件域：`docs/planning/integrate-sc-mini/README.md`（单文件）。
- 闸门：**无测试闸门**——⚠️ 这正是 §0 硬结论 #3 与 §5 S1 的**已知张力**：纯文档改动无闸门兜底，严格按 §4 三条不满足 A。故本条建议按 §5 S1 的**成文先例**（D-08→D-11）执行，并在报告中标 `[自决]` 留痕，供 owner 事后否决。
- 预估规模：**XS**（1 文件，纯状态行/链接）。

**批次 2 — S3d C2 改名（`target.v2.yaml`/模板目录去 `.v2`）** `[B·攒批，`OPEN-QUESTIONS.md:262`]`
- 目标：`target.v2.yaml`→`target.yaml`；`templates/<name>.v2`→`templates/<name>`；同步 `internal/render/v2/discover.go:29`、`target.go:60`、`action_vocab.go` 的 `.v2` 拼接、`internal/conformance/targetlayer.go:27` 注释引用。
- 文件域：`templates/**`、`internal/render/v2/{discover,target,action_vocab}.go`、`internal/conformance/targetlayer.go`（仅注释）。
- 闸门：`go build ./...` + `TestPresentationExtensionSuite`（67/0）+ `TestValueGate.*`；**须补真实模板渲染测试**兜底「编译过但运行时全灭」陷阱（`discover.go:29`/`target.go:60`，`OPEN-QUESTIONS.md:276`）。
- 预估规模：**M**（隔离 worktree；建议兄弟释放 `targetlayer.go` 后派，免工作区噪声）。

**批次 3 — S7a-2b 收尾（`SKILL.md` once + `cmd/agui-emit` 其余）** `[C·升级：须先解两处 owner 裁决（§5.2/§5.3）]`
- 目标：产出 `.agents/skills/<app>-analytics/SKILL.md`（once vs 每次重写的策略待裁）+ 补齐 `cmd/agui-emit` 对应面。
- 文件域：`.agents/skills/**`、`cmd/agui-emit/**`、`internal/analytics/**`。
- 闸门：`analytics.x6` conformance（现 T0 88/0）+ `internal/conformance/agui_e2e_test.go`。
- 预估规模：**M**。**开工前置**：owner 先裁 §3 中 S7a-2b 的两项（once 策略 + catalog 字段表语义）。

> ⛔ 无「纯 §4 A 级 + 有闸门」的实现批可直接派发：余下实现项一律压在 owner 放行（S6b-B / S6c 代码 / S7b / S7a-2b）或 B 级攒批（C2）之后。

---

## 5. 需 owner 裁决项（按 `AGENTS-02` §6.1 的 D1 一句话形态）

1. 裁定是否将 `RFC-0007`（i18n）从 `draft` 转 `accepted`，以放行 S6b-B 实现。
2. 裁定是否将 `RFC-0022`（剩余 BIR 概念）从 `proposed` 转 `accepted`，以放行其后续代码任务。
3. 裁定 `.agents/skills/<app>-analytics/SKILL.md` 采「once」还是「每次重写」（并对 `--subject` 是否编入 skill 表态）。
4. 裁定 `catalog.json` 字段表语义：只列可查询字段（现实现）还是照 sc-mini 的「全列 + auth 标记」。
5. 裁定 S3d C2 改名是否放行（解锁时点 = 兄弟会话合入/释放 `targetlayer.go` 之后）。
6. （既有、已登记不阻断）确认 `GAP-008`（`crm-gin` T2 空洞）按「已知缺口、不阻断删除」归档，抑或要求补 gin T2 行为层。

> 以上每条如需成文升级，按 §6.7 用 `go run ./cmd/decisionfmt -template -name R61-xxx` 生成七段骨架（该工具已由 `b18282f` 落地）。

---

## 6. 未核实 / 存疑项（如实列，不猜）

1. **S6a 是否应算「整体已交付」**：`PROGRESS.md:64` 列为 ✅ 已交付，但 `reports/S6a.md:119-126` 自陈 4 项 pending（dashboard 呈现 / PAT-WARN-004·005·KERN-026 / 呈现形状断言入 `presentation.x6` / 阶段 A 与 interact·layout·blocks 三批）；`PROGRESS.md:107`（#18）仅把 `ps:interaction`/`ps:overlay` 列 doc-only 退休，并注明真要落地 = 规模 L（S6a）。⇒ **两种口径并存**，「已交付」与「首批已交付、余项另计」不等价，建议随批次 1 一并厘清。
2. **S7b 的「阻塞在 owner」定性**：其自身任务书依赖 = `S7a`+`T12a`（`tasks/S7b-analytics-laravel-runtime.md:3`）；S7a 尚余 S7a-2b。故 S7b 未开工既可能是「等 owner 排期」，也可能是「等 S7a 收尾」，两因未在文档中显式分离——本报告只报「未交付 + 未开工」，**不裁定**其唯一主因。
3. **`cmd/agui-emit`「其余部分」的确切范围**未核实：仓内已有 `cmd/agui-emit/{main.go,analytics.schema.json,...}`，但「其余」对应哪些文件/能力无权威清单（`R22-s7a2b-catalog.md:90` 仅指向 `.agents/.../SKILL.md` once 策略）。**存疑**。
4. **AGENTS-02 与 §4/§5 的规则张力**：§0 硬结论 #3／§4 要求 A 级须「有闸门兜底」，但 §5 S1（改文档）无测试闸门却列为自决先例。本报告在 §4 批次 1 已显式标注该张力，**未擅自消除**——建议 owner 或 lead 明确「文档类改动」是否豁免闸门要求。
5. **兄弟会话在途状态**：`internal/conformance/targetlayer.go` 脏、`PROGRESS.md` 工作区被改写、`PROGRESS-ARCHIVE-R48-R60.md` 未跟踪。本报告一律以 committed 版本为准，**未采信**工作区内容。

---

## 7. S6a 完成度复核（2026-10-15，回应 lead 质疑）

**触发**：`README.md` 既写 S6a「✅ 首批已交付 + 余项」，又把它计入「全部交付」计数 ⇒ 两处不可同真。本节用 committed 版逐条核实。

### 7.1 S6a 任务书的定义交付物（`tasks/S6a-presentation-interaction.md`）

- 阶段 A：修订 `theory/INTERACTION.md` 五点（`tasks/S6a-presentation-interaction.md:30-42`）。
- 阶段 B：批次 1 interact（`:46-55`）· 批次 2 layout（`:57-61`）· 批次 3 blocks（`:63-67`）。
- 交付物含 `reports/S6a-A.md` 与 `reports/S6a-B<批次>.md`（`:88`）。

### 7.2 余项清单（`reports/S6a.md` §6，committed 行号）

| # | 项（行号） |
|---|---|
| 6.1 | dashboard 呈现（stat-bar / breakdown / filter-bar 挂载、PRES-059）— `reports/S6a.md:123` |
| 6.2 | PAT-WARN-004 / PAT-WARN-005 / KERN-026 — `reports/S6a.md:124` |
| 6.3 | 呈现形状断言进 `presentation.x6` — `reports/S6a.md:125` |
| 6.4 | 阶段 A（理论修订）与批次 1–3（interact / layout / blocks）— `reports/S6a.md:126` |

### 7.3 逐条对照仓库实际（证据）

| 项 | 状态 | 证据（「你怎么知道的」） |
|---|---|---|
| 阶段 A 理论修订 | **未完成** | `theory/INTERACTION.md` 历史提交仅 3 条（最新 `92e3cad`，**2026-08-11**，早于 S6a 的 2026-10-10）；文内 `三分 / 规则绑定 / advisory` grep **0 命中**；无 `reports/S6a-A.md`（`git ls-tree | grep S6a-A` = 0） |
| 批次 1 interact | **未完成** | `InteractionRule` 仅剩 1 处历史注释 `internal/pattern/interaction.go:23`（改名已于 **2026-10-03 由 ADR-0001 §9 D-pres-8** 完成，非 S6a）；`schemas/` 与 `internal/prespec/` 无 `interaction` 关键字；`reports/S6a-B1.md` 不存在 |
| 批次 2 layout | **未完成** | 无 `layout-showcase` 样例（`git ls-tree | grep -i layout-showcase` = 0）；`PageFrame` 全仓仅出现于**任务书**；`internal/pattern/` 无 layout 相关文件 |
| 批次 3 blocks | ⚠️ **部分接通**（原判「**未完成**」**已推翻**，见 §7.6）：`stat-bar` / `breakdown-table` **已接通**（由 S4-B）；`filter-bar` / `related-list` **未实现** | 生产 `internal/projection/wire/wire.go:673`/`:702`；消费 `templates/vue.v2/overlays/list.vue.jet:213`/`:242`（vue-cap 同）；门控 `internal/render/v2/pipeline_frontend_realtemplate_test.go:200`/`:228` |
| 6.1 dashboard | **未完成** | `PRES-059` 仅存在于 `code-mapping.md:363` 与报告；`internal/diagnostic/` **0 命中**；PS 视图 kind 闭集 = list / form（`internal/prespec/types.go:11-13`；`reports/S6a.md:123`） |
| 6.2 PAT-WARN/KERN-026 | **未完成** | `reports/S6a.md:124` 自陈号位在 `internal/diagnostic/codes.go` 零命中、触发层依赖未授权文件 |
| 6.3 呈现形状断言 | **未完成** | `reports/S6a.md:125` 自陈 `negativepatch.go` 无 `expect_frontend_artifact_contains`、该文件本批禁改 |

### 7.4 🔴 `blocks` 是否 = S3d 切片 C 的 `ps:blocks`？—— **否，同名不同物**

> ⚠️ 本节「S6a 批次 3 无实现」的**误读**已由 §7.6 推翻（保留备查）；「**同名不同物**」结论仍成立。

| 维度 | S6a 批次 3 blocks | S3d 切片 C `ps:blocks`（`81bc088`） |
|---|---|---|
| 语义 | dashboard 类块：stat-bar / breakdown-table / filter-bar / related-list（`tasks/S6a-presentation-interaction.md:65-67`；`reports/T12b.md:73` 记 dashboard 归属 S6a） | **form 页表单分组块** `field-group`（`reports/R53-sliceC-blocks.md:5`；`internal/prespec/types.go:80`「v0: field-group only」 |
| PS 闭集 | PS **语法层**无 stat-bar / filter-bar / related-list（⚠️ 该 grep **仅覆盖** `internal/prespec/`+`internal/presentation/`，**≠ 全仓无实现**，见 §7.6） | `internal/presentation/spec.go:232-233`「supported: field-group」= 闭集仅此一种 |

⇒ 两者共用「blocks」一词，但**载体与产物不同**（前者是 dashboard 块、后者是 form 分组块）。**S6a 批次 3 未被 S3d 切片 C 覆盖。**

补注：S3d 前置切片 A/B/D 落地的 `ps:emphasis`（`5f72249`）/ `ps:compose`（`b1e8c5c`）/ `ps:form-*`（`45cdc4e`）**均非** S6a 批次 1–3 的任何一项，不能用于「覆盖 S6a」。

### 7.5 结论

**S6a = 部分交付（结论不变，理由经 §7.6 更正）。** 四类主交付中：批次 3 的 `stat-bar` / `breakdown-table` **已由 S4-B 接通**；阶段 A 理论修订、批次 1 interact、批次 2 layout、批次 3 的 `filter-bar` / `related-list` **未接通**；另有正交「首批」（`1cec514`：labels 派生重构 + 行级命令/selection 绑定 UI + 呈现形状断言）交付。

**README 随之对齐**：`README.md` S6a 行改「🔄 部分交付」；计数行改 **全部 16 / 部分 5 / 未交付 1**，完成率 **≈73%**。

⚠️ 与 `PROGRESS.md` 口径的差异：`PROGRESS.md:64` 把 S6a 列入 ✅ 已交付 —— 该口径把「正交首批」等同于 S6a 整体；本节据任务书定义判为**部分交付**，提请 lead 在收口 `PROGRESS.md` 时一并校正。

---

*本节由 tasks-audit 于 2026-10-15 追加（回应 lead 对 README 计数自洽性的质疑）。*

---

### 7.6 更正（2026-10-15，lead 复核后）：推翻 §7.3/§7.4 的「批次 3 无实现」判定

**被推翻的错判**（⛔ 保留备查，不删除）：§7.3 记「批次 3 blocks **未完成**」、§7.4 记「PS 闭集无 stat-bar/filter-bar/related-list（grep 0 命中）」。**该表述不成立** —— 我的检索域被限在 `internal/prespec/` + `internal/presentation/`，**漏掉** `internal/projection/wire/` 与 `templates/`。

**实测（生产 / 消费 / 门控三点，逐块）**：

| 块 | 生产（`文件:行号` · 条件） | 消费（模板 · 变量来源） | 门控（**比较点**） | 判定 |
|---|---|---|---|---|
| `stat-bar` | `internal/projection/wire/wire.go:673`（`attachReporting` @`:662`；条件 = 该 entity 有 reporting 声明 **且** `view.Stats == nil`，`:670`） | `templates/vue.v2/overlays/list.vue.jet:213-217` + `templates/vue-cap.v2/overlays/list.vue.jet:165-169`（`{{ if .Stats }}` → `<div class="stat-bar">`；来源 `FrontendPageContext.Stats` @`internal/render/v2/context_frontend.go:168`） | `internal/render/v2/pipeline_frontend_realtemplate_test.go:200`（`:212` 断言**真实模板产物**含 `<div class="stat-bar">`）+ 单测 `internal/render/v2/context_reporting_test.go:187-198` | **已接通** |
| `breakdown-table` | `internal/projection/wire/wire.go:702`（同 `attachReporting`；条件 = `rep.Breakdowns` 非空，`:698`） | `templates/vue.v2/overlays/list.vue.jet:242-247` + `templates/vue-cap.v2/overlays/list.vue.jet:190-192`（`{{ range .Breakdowns }}` → `<div class="bd-section">`；来源 `FrontendPageContext.Breakdowns` @`context_frontend.go:170`） | `pipeline_frontend_realtemplate_test.go:228`（`:244` 断言真实模板产物含 `<div class="bd-section">`）+ 单测 `context_reporting_test.go:199-214` | **已接通** |
| `filter-bar` | **无**（`filter-bar` 全仓**仅文档**：`docs/extension-mechanism.md:369/391/396/405/410`、`00-decisions.md:170`、`code-mapping.md:336`） | **无** | **无**（`PRES-032` 在 `internal/diagnostic/` **无 raiser**） | **未实现** |
| `related-list` | **无**（仅 `00-decisions.md:171`、`00-decision-f7-nested-relation-2026-10-05.md:8/21`） | **无** | **无** | **未实现** |

**归因**：`stat-bar` / `breakdown-table` 由 **S4-B（reporting）** 落地，**非** S6a 批次。⇒ S6a 批次 3 四项中 **2 项已接通 / 2 项未实现**。

**遗留（⛔ 只报告不修，属 `.go`）**：`internal/projection/wire/wire.go:94-99` 注释仍写「the v2 compiler derives no stats data yet … **No v2 producer yet (S4)**」—— 已被 S4-B 证伪，属**过期注释**（本仓纪律应改写为「已推翻 + 出处」，⛔ 不删）。我不改 `.go`。

**教训（本仓惯例，记入本报告）**：判「某能力有无实现」**不得止于按名字检索**，且**检索域不得窄化** —— 必须追到**生产 / 消费 / 门控**三点；与本仓既有「**同名 ≠ 同载体**」「**加了字段 ≠ 接通**」「**golden 存在 ≠ 被比较**」同族。本次错判的直接成因 = 检索域被限在 `internal/prespec/`+`internal/presentation/`，漏掉 `internal/projection/wire/` 与 `templates/`。

**S6a 重新裁定：仍为「部分交付」**（**理由更正**：非「批次 3 全未实现」，而是「批次 3 的 stat-bar/breakdown-table 已由 S4-B 接通，filter-bar/related-list 及阶段A/批次1/批次2 未接通」）。**计数维持 16/5/1，≈73%**。`README.md` S6a 行已同步更正。

---

*报告负责人：tasks-audit（只读盘点）。未执行 `git add`/`git commit`。*
