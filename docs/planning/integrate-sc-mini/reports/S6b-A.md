# S6b-A 交付报告：i18n 阶段 A（修订 RFC-0007，仅文档）

- **日期**：2026-10-09
- **分支**：`integrate/sc-mini`（WT）
- **依据**：`tasks/S6b-i18n.md`「阶段 A：修订 RFC-0007」一节 + README §4 执行纪律 + lead 派发 prompt
- **性质**：**纯文档**。未改 `internal/**`、`templates/**`、`conformance/**`，未写任何实现代码
- **停止点**：任务文件第 54 行「写完后**停下等人审**」——本报告即为该停止点的交付物，阶段 B 待 owner 批准后由 lead 派发

---

## 1. RFC 文件位置与状态

| 项 | 内容 |
|---|---|
| 文件 | `docs/rfcs/RFC-0007-i18n-localization.md`（**修订既有 RFC，未新建**） |
| Status | 仍为 `draft`；表头新增 `Updated: 2026-10-09`，并在 Status 行写明「§11 为 S6b-A 阶段产出，**待 owner 人审**」 |
| 新增内容 | **§11 与 sc-mini 实现的整合**（11.0 归属裁决 / 11.1 key 体系 / 11.2 语料位置 / 11.3 `locales` 落点 / 11.4 两条 sc-mini 规则处置 / 11.5 语义契约 / 11.6 实现选型 / 11.7 诊断不做 i18n / 11.8 两个 target 产物形态 / 11.9 诊断码 / 11.10 阶段 B 前置条件 / 11.11 速览） |
| 连带改动 | 表头 `Spec impact` / `Conformance` 补 §11 影响面；§1 Summary 加一段指向 §11；§8 Diagnostics 表补两行（I18N 族） |
| 未改 | §2–§7、§9、§10 原样保留；**§1 的既有裁决（i18n 非 Pattern、内容 i18n 进 Kernel、结构标签进 PS）未推翻** |

**与既有 i18n RFC 的关系**：按任务文件正文「在 RFC-0007 中增加一节『与 sc-mini 实现的整合』」执行——**修订既有 RFC，不新建**。任务文件未授权扩大范围，故未改 `docs/patterns/i18n.md`、`spec/02-kernel.md`、`schemas/`。

---

## 2. i18n 存储归属结论与判据（lead 指定的先决问题）

**判据**（`00-decisions.md` §1 D-bir / D-target）：换 target 变 → target 词汇表；换业务变 → BIR 声明或 Pattern 参数；约定 → target，机制 → 编译器。

| # | 决定 | 换 target 变？ | 换业务变？ | 机制/约定 | **归属** |
|---|---|---|---|---|---|
| 1 | 动态轨**物理存储形态**（集中 JSON / 每字段 JSON / 翻译表 / 每 locale 真列） | **会** | 不会 | 约定 | **target 词汇表 `storage.i18n`**（机制留编译器） |
| 2 | **产物语料**的落盘位置与格式（`src/i18n/*.json` / `lang/<locale>/<group>.php`） | **会** | 不会 | 约定 | **target 词汇表 `paths.i18n_*`** |
| 3 | **输入语料**目录与文件命名（`<输入目录>/i18n/<locale>.yaml`） | 不会 | 不会 | 约定（编译器固定） | **编译器输入契约**，target 不得声明 |
| 4 | **key 体系** | **不会**（同一 key 须同时出现在前后端） | **会**（由 IR 坐标派生） | **机制** | **编译器**；target 只决定载体格式，不得重命名 key |
| 5 | **locale 集合与源语言** | 不会 | 不会 | 应用级声明 | **BIR 顶层应用级**（BIR 0.5，与 `app`/`units`/`currencies` 同级） |
| 6 | 语料的**写语义**（scaffold once / 产物 generated / 缺失报告 / 源语言锁） | — | — | 机制 | **编译器**（S2b once writer + manifest） |

**一句话结论**：**「怎么存、叫什么文件名、落在哪个目录」是 target 词汇表；「有哪些 key、如何发现/合并/校验/回退」是编译器机制；「这个应用支持哪些语言」是 BIR 顶层的一条应用级清单。**

混写的后果已在 RFC §11.0 逐条写明：存储进编译器 → 换引擎要改规范或静默降级（违反「显式诊断不降级」）；key 进 target → 前后端 key 分裂、I18N-002/005/006 失去统一判据；locale 进 target → 语言集分裂而语料无法按 target 分裂（违反「同一事实只应有一处权威声明」，RFC-0017 §4.1.3）。

**「薄 BIR」的正面论证**：薄 BIR 约束的是业务语义不进 BIR（D-bir）。`locales:` 不是任何实体的业务语义，而是应用级事实，与已在 BIR 顶层的 `app:`、`units:`、`currencies:` 同类；进 BIR 的只有**一行语言清单**，语料表与每条文案都不进 BIR。

**支撑这个结论的实测依据**（不是推断）：
- `templates/laravel.v2/target.v2.yaml` 已有 `storage.column_types` / `storage.aggregates` / `storage.buckets` 三段词汇 + 「缺条目即构建失败，不产空串」的覆盖契约 → `storage.i18n` 是同构的第 4 段；
- `templates/vue.v2/target.v2.yaml` 的注释明写「The Target IR carries the declared type and **never the spelling**」→ 路径与格式同理；
- `internal/tir2/` 与 `internal/` 全树**零** i18n 承载（Grep 工具与 `grep -E` 两种手段复验，命中仅 `capir.DisplayI18n` 与 `pattern/lookup.go` 的 `display_i18n` 参数）→ 归属结论不超前于代码。

---

## 3. 相对既有 i18n RFC 的差异摘要

| 主题 | RFC-0007 原稿（§1–§10） | §11 的追加/修订 |
|---|---|---|
| 存储 | 未涉及（只裁定内容 i18n 进 Kernel 类型） | **存储形态、产物路径与格式归 target 词汇表；BIR 不承载**（与 `docs/patterns/i18n.md` §3.2 一致，不重开） |
| key 体系 | 只说「结构标签 → 消息目录（locale→文本）」，未给 key 形态 | 给出**闭集生产者表**（12 行，逐条对到父项目实测 IR 坐标与落地状态） |
| 固定 chrome | 未涉及 | **改归 target**：`ui.*`/`err.*` 的 key 与源文本不进编译器（原样照搬会把中文 UI 文案写进 Go，违反 D-target） |
| `locales` 落点 | 只在 `localized_string` 的字段级参数里出现 | 新增**应用级 `locales:`**（BIR 0.5）；字段级 locales MUST 是其子集（否则 `I18N-008`） |
| 语料位置 | 未涉及 | 输入 = `<输入目录>/i18n/<locale>.yaml`（编译器输入契约）；产物 = target `paths.i18n_*` |
| 动态轨 | 只有 `localized_string ::= {locales, fallback}` | **先契约 C1–C11，后实现**；候选四维比较表；laravel-cap 选 A（每实体集中 JSON 列），**非默认非约束** |
| sc-mini 4e | 未涉及 | 明确**不沿用**「locale 不进 SQL」「PUT 全量替换」；做不到须 `I18N-011` 显式诊断 |
| 诊断 | 只有 PAT-002 / KERN-009 / PAT-CONFLICT-001 | 新增 I18N 族（见 §4） |
| Conformance / Spec impact | 表头原值 | 补 §11 影响面（BIR 应用级 `locales:`、I18N 码族、target `storage.i18n` / `paths.i18n_*`） |

**被推翻的既有事实：无。** 与任务文件「必读」核对未发现矛盾（唯一偏差见 §6 发现 2，任务文件用词是「例如」，按实测写，不构成停止条件）。

---

## 4. 新增 / 变更的诊断码

在 `code-mapping.md` 新增 **§3.2**（纯插入，未改既有行）：

| 码 | 级别 | 含义 | 状态 |
|---|---|---|---|
| `I18N-008` | error | 字段级 `localized_string.locales` 含应用级 `locales:` 之外的 locale | reserved（B 落地前） |
| `I18N-009` | error | `localized_string.fallback` 不在该字段的 `locales` 内 | reserved |
| `I18N-010` | error | BIR 声明了 `localized_string`，但 target 的 `storage.i18n` 未声明或策略不在支持闭集内（覆盖契约：缺条目即构建失败） | reserved |
| `I18N-011` | error | 声明的 locale 相关能力（查询/过滤/排序/搜索）超出 target 策略可支撑面；**禁止静默降级** | reserved |
| `I18N-012` | error | 应用级 `locales:` 声明非法（空表、重复项、tag 形态非法） | reserved |

**变更（既有号位，本批不改映射行，只在 RFC §11.9 记处置）**：

| 码 | 处置 |
|---|---|
| `I18N-001`（BIR 与 `i18n/locales.yaml` 双处声明） | **转 reserved**：§11.3 取消第二个声明位置，条件不可表达（先例 `PAT-RPT-006`） |
| `I18N-003`（inline `locale:` 与文件名不一致） | 语义不变，**优先级反转**：文件名权威，`locale:` 降级为可选断言 |
| `I18N-007`（源语言锁不一致） | **转 reserved**：源语言锁移到显式 scaffold，编译期不写输入、不比对 |
| `I18N-002` / `004` / `005` / `006` | 保留并启用；005/006 的「未知 key」判定须**显式排除 chrome 前缀** |

**不预留死号**：D2–D4、D5–D7 待审项在闭合时才登记号位。

**号位 drift（登记，需 owner 裁决）**：`code-mapping.md` §4.2 的 `BIR-033/034/035` → `KERN-023/024/025` 三条，前提是 sc-mini 的 `i18n: true` 作者面与「每实体一列名为 `i18n` 的 JSON」；父项目已裁决不采用该作者面、不声明 JSON 列名 → **三个条件不可表达**。与 §3.1 的 `KERN-015/016` 同类，处置（转 reserved 或修正映射行）须 owner 定调。**本批未改 §4.2 既有行。**

---

## 5. 阶段 B 的前置条件（owner 需批准什么）

| # | 需批准 / 需闭合 | 不批准的后果 |
|---|---|---|
| 1 | **§11.0 归属裁决**（存储 = target 词汇表；key = 编译器机制；locale 集 = BIR 顶层应用级） | 阶段 B 无处落地 |
| 2 | **BIR 版本位推进到 0.5**：`locales:` 顶层段需同步 `schemas/business.ir.schema.yaml` 的 version 枚举、`internal/bir/validate.go:41` 的 `supportedVersions`、`schema_consistency_test.go` 的 drift guard | `locales:` 无法声明，静态轨整体阻塞。**BIR 版本是跨任务共享的规范面（S6c 也在动 BIR 概念），时机需 owner 定** |
| 3 | **动态轨选型：laravel-cap 取 A（每实体集中 JSON 列）**，并确认它**不是默认、不是约束** | 无法写 `storage.i18n`；或把 A 误当统一约束（任务文件「不做」第 1 条） |
| 4 | **待审 D1（locale 是否参与查询/排序）与 D2（并发更新粒度）** | 契约 C7/C11 悬空，或被迫由存储方式反向决定（任务文件明令禁止） |
| 5 | **vue-cap 编译产物语料与 skeleton `src/lang` 的共存方案** | 与既有 shell 语料冲突；或因 D-output 清理契约误清 skeleton 资产 |
| 6 | **KERN-023/024/025 号位 drift 处置** | 码表出现三个永不发出的号位 |
| 7 | **§11.1 第 12 行（chrome 归 target）** | 编译器内置 UI 文案与中文源文本，违反 D-target |

---

## 6. 发现（任务外，仅记录）

1. **既有 RFC/文档有悬空引用**：`docs/patterns/i18n.md` §3.2 写「候选比较见 RFC-0007 §4 A.1」，而 RFC-0007 §4 只有 A/B/C，**无 A.1**。本批 §11.6 即其应指向的位置。修链接需改 `docs/patterns/i18n.md`——**不在本批文件归属内**，请 lead 路由。
2. **任务文件的 key 形态与 sc-mini 实测有偏差**：任务文件写 `Entity.field.label`、`ui.action.*`；实测是 `Entity.fields.<field>.label`（`internal/pass/i18n_keys.go:15-17`），而 `ui.action.*` 只是 22 条固定 chrome 的一部分，视图动作是 `<viewID>.actions.<id>.label`。任务文件用词为「例如」，按实测写，未触发停止条件。
3. **vue-cap 已有一套非编译驱动的 i18n**：`templates/vue-cap.v2/skeleton/src/lang/{zh_CN,en}.json` + `src/plugins/i18n.ts` 存在，locale 集与 key 前缀（`app.`/`auth.`/`common.`/`list.`）硬编码，locale tag 用 `zh_CN`（下划线，非 BCP-47 `zh-CN`）；`overlays/list.vue.jet` 已在调用 `t('common.actions')` / `t('common.confirm_delete')` / `t('list.keywords_placeholder')`。**这是本 RFC 把 chrome 判归 target 的直接依据**，也是阶段 B 必须处理的共存点。
4. **sc-mini 的固定 chrome 把中文源文本写死在 Go 里**（`lower_i18n.go:21-48`，22 条）。父项目若照搬即违反 D-target；本 RFC 已裁归 target（发现 3 证明父项目已有承载面）。
5. **sc-mini 的 i18n 输出全部绕过 `emit.Writer`**（S3-0 §7.6 已登记）。S2b 的 manifest 遍历全树，可自动覆盖产物语料；但**输入语料目录不在产物树内**，阶段 B 必须保证它不在 staging 内，否则被发布逻辑清掉。
6. **`internal/pass/i18n_source_lock.go` 在编译期写输入目录**（`i18n/.source`）。父项目不得照搬：移到显式 `scc i18n` 初始化/scaffold，`I18N-007` 因此转 reserved。与 `reports/S2b.md` §131 的移交结论一致。
7. **`laravel-cap.v2` skeleton 无任何 lang/i18n 目录**（Glob 与 Grep 两种手段复验均为零命中）→ laravel 侧产物语料无冲突，可新建 `lang/`。
8. **`MenuCap` 无 name 字段**（`capir/types.go:833-837`），`PS View` 无 `label` 字段（`prespec/types.go:12-21`），`ColSpec` 无 `Labels` → sc-mini 的三类 key（菜单标题、视图 label、列枚举值）在父项目**缺稳定坐标**，已列为待审 D5/D6。

---

## 7. 未完成项

| # | 项 | 归属 |
|---|---|---|
| 1 | 阶段 B 全部代码（i18n Pass、v2 TIR 承载、vue-cap/laravel-cap 产物、DP/SRA 接入、`scc i18n scaffold`） | S6b-B（**待本批获批**） |
| 2 | 待审 D1–D7 的闭合（locale 查询能力、并发粒度、schema 演化、导入导出列名、菜单/枚举/动作 key 坐标） | S6b-B 前由 owner 裁决 |
| 3 | BIR 0.5 版本位推进（schema + `validate.go` + drift guard） | 需 owner 定时机；与 S6c 共享规范面 |
| 4 | `docs/patterns/i18n.md` 的悬空引用修正 | 需 lead 路由到该文件的所有者 |
| 5 | `code-mapping.md` §4.2 的 `KERN-023/024/025` 映射行处置 | 需 owner 裁决（本批无权改既有行） |
| 6 | vue-cap skeleton `src/lang` 与编译产物语料的合并接线 | S6b-B（templates 改动） |

---

## 8. 改动文件清单

| 文件 | 改动 |
|---|---|
| `docs/rfcs/RFC-0007-i18n-localization.md` | 修订：表头（Status/Updated/Spec impact）+ §1 一段 + §8 两行 + **新增 §11**（11.0–11.11） |
| `docs/planning/integrate-sc-mini/code-mapping.md` | **纯插入**新 §3.2（S6b-A 新增码 + drift 登记），未改任何既有行 |
| `docs/planning/integrate-sc-mini/reports/S6b-A.md` | 新建（本报告） |

**未触碰**：`internal/**`、`templates/**`、`conformance/**`、`docs/planning/integrate-sc-mini/README.md`（lead 统一更新）、`PROGRESS.md`、`docs/patterns/i18n.md`、`spec/**`、`schemas/**`、SC 与 PARENT（只读）。

## 9. 验收自证（阶段 A 验收 4 点）

| 验收项 | 落地位置 |
|---|---|
| 静态轨：key 体系 / 语料位置 / `locales` 落点 / 两条 sc-mini 规则处置 | §11.1 / §11.2 / §11.3 / §11.4 |
| 动态轨：**先语义契约（C1–C11 + 待审 D1–D7），再独立评估物理实现**（四维候选比较 + 显式选择 + 配置归属） | §11.5 / §11.6 |
| 「编译器诊断不做 i18n」保持 | §11.7 |
| 两个 target 的产物形态（vue-cap / laravel-cap） | §11.8 |

**无 golden diff**：本批纯文档，不产出 IR/产物，不涉及 golden。硬闸门（`go build` / `conformance` / `go test`）无需重跑——未改任何 Go 或模板文件。
