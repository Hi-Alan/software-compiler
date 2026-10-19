---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-I18N-STATIC
title: i18n 静态轨（应用级 locales 声明 · 语料装载 · key 坐标代数 · 锁文件 · scaffold · 缺失报告）
scope_files: [internal/i18n/i18n.go, internal/i18n/i18n_test.go, internal/bir/locales.go, internal/compile/compile.go, internal/compile/i18n_target.go, internal/tir/i18n.go, internal/render/v2/context_i18n.go, internal/diagnostic/codes.go, cmd/scc/i18n.go, cmd/scc/main.go, schemas/business.ir.schema.yaml, docs/patterns/i18n.md, docs/rfcs/RFC-0007-i18n-localization.md]
capabilities_enumerated: 26
verdict: conforms-with-gaps
counts: {CONF: 0, GAP: 5, STALE: 4, OK: 17}
blocking: [GAP-CAP-I18N-STATIC-1]
decisions_checked: [D-33, D-35, D-39, D-43, D-45, D-46]
spec_checked: [spec/02-kernel.md#2.1, spec/02-kernel.md#2.4, spec/02-kernel.md#2.4.1, spec/02-kernel.md#5, spec/02-kernel.md#7, spec/06-processing-and-diagnostics.md#5.3, spec/07-conformance.md#4.1, spec/appendix-b-open-decisions.md#X8, spec/level-1-profile.md, spec/level-2-profile.md]
rfcs_checked: [RFC-0007#11.0-11.11, docs/rfcs/README.md 规范落点台账, docs/patterns/i18n.md]
scmini_source_confirmed: high
evidence_confidence: medium
---

# CAP-I18N-STATIC · i18n 静态轨

## 1. 一句话结论

- **Q1（冲突）**：本域**没有**一条代码行为与 `spec/` 正文或 `RFC-0007` §11（`accepted`，裁定正文即 §11，D-35）的规范性陈述正面矛盾——`Derive` 的 key 生产者集合与 §11.1 表 #1–#7、#9 逐行相符，chrome 前缀排除与 §11.1:267 的 MUST 相符，文件名权威/`I18N-004`/不写输入目录三条与 §11.4:346-353、§11.2:296 相符（17 行 OK，见 §2）；唯一两处「文档写了、代码不做」的正面落差（CLI 语料目录参数、FormRequest `messages()`）**已被 D-45 #28-⑤/⑦ 裁定消解**，按 §2 判读规则落 `STALE` 而非 `CONF`。
- **Q2（空白）**：静态轨的**坐标代数**——`<viewID>` 怎么从页面 path 拼出来、`I18N-005` 与 `I18N-006` 的「父坐标 / 顶层坐标」分界到底查哪一层、无名约束与枚举值 token 如何参与 key——**唯一事实来源是 `internal/i18n/i18n.go` 的三个函数**，`spec/` 与 `docs/rfcs/` 均无构成规则（`GAP-1`，blocking）；另有报告落点、跨轨契约引用、chrome 闭集、未声明 locale 静默跳过四条空白，与四处「文档在立法一个不存在或已废弃形态」的勘误。

---

## 2. 能力清单与立法映射

| # | 能力（作者可声明 / 可产出 / 可抛出） | 代码符号（文件:行） | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|---|
| 1 | BIR 顶层 `locales:` 应用级清单（BIR 0.6） | `internal/bir/locales.go:19 BIRVersion06`、`schemas/business.ir.schema.yaml:43` | 迁入后重设计（sc-mini 双源→单源） | `RFC-0007 §11.3:304-316`（accepted）；**`spec/02-kernel.md` §2.1:24-29 无该键** | OK-1（RFC 有法，spec 未吸收 → STALE-1 连带） |
| 2 | `locales:` 空表 / 重复 / tag 形态非法 | `locales.go:34 validateLocales` → `:47,:55,:60 I18N-012` | 重设计 | §11.9:475 一行「空表、重复项、tag 形态非法」；`spec/02` §5:285-298 无 I18N 行 | OK-2（判据与 §11.9 逐字相符） |
| 3 | tag 拼写形态（`zh_CN`/`zh-CN`/`en`，不判真实语言） | `locales.go:26 localeTagPattern` | 重设计（§11.3:316 owner 2026-10-15） | §11.3:316；schema `:52` pattern 与 Go 逐字一致 | OK-3 |
| 4 | `locales:` 的 `version < 0.6` 门控 | `locales.go:41 PROC-001` | 重设计 | §11.3:340 修订注记（族码，不新开号） | OK-4 |
| 5 | 输入语料布局 `<input>/i18n/<locale>.yaml` | `i18n.go:35 CorpusDir`、`:46 CorpusRelPath` | 迁入（sc-mini 同名） | §11.2:276-281 | OK-5 |
| 6 | 语料目录**不可**被 CLI 覆盖 | `cmd/scc/i18n.go`（未知 flag → `fatal`） | 重设计 | §11.2:283 写「可用 CLI 的语料目录参数覆盖」；D-45 #28-⑦:1303 裁定不做 | **STALE-2** |
| 7 | 语料文件形状：扁平 map + 保留 `locale:` 项 + 非字符串值 | `i18n.go:340 readCorpus`、`:354`、`:361`（→ `PROC-004`） | 迁入 | **无**（§11.4 只讲 `locale:` 的权威性，不讲形状；扁平/非扁平、`yml` 扩展名皆 Go 自定） | **GAP-2**（与报告契约合并陈述，见 §4） |
| 8 | 文件名权威 vs inline `locale:` 不一致 | `i18n.go:262-267 I18N-003` | 迁入后**反转优先级** | §11.4:350-355、§11.9:461 | OK-6（反转方向与原文一致） |
| 9 | 源语言不得有语料文件 | `i18n.go:269-274 I18N-004` | 迁入保留 | §11.4:344-348、§11.9:462 | OK-7 |
| 10 | 声明的 locale 无语料文件 | `i18n.go:296-303 I18N-002`(warning) + `Report.MissingCorpora` | 迁入 | §11.9:460、§11.2:295 | OK-8 |
| 11 | 语料缺派生 key | `i18n.go:305-327 I18N-002` + `Report.MissingKeys` | 迁入 | §11.9:460 | OK-9 |
| 12 | 空串译文 ≡ 缺 key（scaffold 种子不会渲染空白） | `i18n.go:316 TrimSpace` | 重设计 | §11.5 C3:365 —— 但 §11.5 标题是「**动态轨**」，无条款把 C3 扩展到静态轨 | **GAP-3** |
| 13 | 未声明 locale 的语料文件 | `i18n.go:283-289`（`continue`，无诊断） | 重设计（sc-mini 会读） | **无**：§11.9:477「不预留死号」；D-45 #28-③:1300 裁定不复用 `I18N-006`、不新开号 | **GAP-5** |
| 14 | key 生产者闭集 #1–#7、#9 | `i18n.go:134 Derive`（`add` #1:149 /#2:153 /#3:168 /#4:172 /#5:180 /#6:191 /#7:194 /#9:199） | 迁入重设计 | §11.1:246-259 表、:242 闭集 MUST | OK-10（逐行相符；#8/#10/#11 未产出 = D6/D7） |
| 15 | 被裁字段不产 #3/#4 key | `Derive(... cropped)` + `compile.go:304 proj.CroppedSet` | 重设计 | §11.5 C9:371（动态轨措辞）；§11.1 表 #3/#4 无减量条款 | **GAP-3** |
| 16 | `<viewID>` 构成规则 | `i18n.go:106 ViewID`（去首 `/`、`/`→`.`、去 `:`、空→`root`）；`render/v2/context_i18n.go:14 pageViewID` 单一委托 | **父项目新设计**（sc-mini 用 `page.ID`，见 `i18n_stamp.go`） | **无**：§11.1 行 #6/#7 只用 `<viewID>` 记号，从未定义其构成 | **GAP-1** |
| 17 | `menu.<path>` 构成规则 | `i18n.go:118 MenuKey` | 迁入重设计（sc-mini 为 `menu.<name>.title`） | §11.1 行 #9:256 + D5:383（拼法逐字成文） | OK-11 |
| 18 | 未知 key 分类器（父坐标存在 vs 顶层坐标不存在） | `i18n.go:371 checkUnknownKeys` → `:392 I18N-005`(error) / `:396 I18N-006`(warning) | 迁入 | §11.9:463-464 只给语义名，**判据（只比第一段）在 Go** | **GAP-1** |
| 19 | chrome 前缀显式排除 | `i18n.go:42 chromePrefixes = {ui., err., locale.}` | 重设计 | §11.1:267 是 MUST，但闭集本身未成文（行 #12:259 只列 `locale.label`） | **GAP-4**（排除动作本身相符） |
| 20 | key → laravel group 分类 | `internal/tir/i18n.go:16-21 I18NGroup{App,Entities,Views,Menu}` | 迁入重设计 | §11.8:447 组闭集 `{app,entities,views,menu,ui,errors}`、「无 key 的组不产文件」 | OK-12 |
| 21 | TIR 侧写 `tir.I18N` carrier（结构进 IR、译文不进） | `internal/tir/i18n.go:24-45`、`compile.go:315` | 重设计 | §11.0 表行 4/5（key = 编译器、locale 集 = BIR） | OK-13 |
| 22 | 缺失键报告 `<out>/ir/i18n.missing.json` | `compile.go:383 writeJSON`、`i18n.go:85-96 Report{source,missing_corpora,missing_keys}` | 迁入重设计 | §11.2:295 只说「generated，写进产物树」；**文件名、字段名、空报告也写的判据皆无**（`HasFindings` `i18n.go:94` 已成死符号） | **GAP-2** |
| 23 | `scc i18n scaffold`：once 种子、拒 `-o`、`--locale` 校验 | `cmd/scc/i18n.go runI18N`、`i18n.go:56 ScaffoldBytes`、`writeI18NScaffoldOnce` | 迁入重设计（替代 `.source` 锁） | §11.2:293/296 once 与「不隐式写输入」；CLI 面本身无界定 | OK-14 + 指针（GAP-INFRA-10） |
| 24 | compile / validate 零输入侧写 | `i18n.go:215 Load`（只读）、`i18n_test.go:TestLoadDoesNotWriteInputDir` | 重设计 | §11.2:296-298 | OK-15 |
| 25 | 前端产物 `src/i18n/<locale>.json` + `index.ts` + `i18n.ts`；后端 `lang/<locale>/<group>.php` + `config/scc_i18n.php` | `templates/vue-cap/target.yaml:102-104`、`templates/laravel-cap/target.yaml:239,243` | 重设计 | §11.8:428-451；§11.8:449「FormRequest `messages()`」与实现（`overlays/controller.php.jet:100` 控制器侧 `Lang::get`）不符，D-45 #28-⑤ 已接受 | OK-16 + **STALE-3** |
| 26 | `I18N-001` / `I18N-007` 号位保留（双源声明、`.source` 锁漂移） | `codes.go:529,539 StatusReserved`，非测试零抛点 | 迁入后构造掉 | §11.9:459/465（转 reserved）、§11.3:326 | OK-17（账实相符） |
| — | 边界：`storage.i18n` / `I18N-010` / `I18N-011`（`compile/i18n_target.go:92,97,142`）、`paths.i18n_catalog` / `I18N-013`（`:45-55`）、`localized_string` 参数（`locales.go:74`）、label key 前端消费 | — | — | RFC-0007 §11.5/§11.6 / D-46 | **不立案**，见 §5 指针 |

**码表账实（13 个 `I18N-*`，逐码核）**：`codes.go:529-551` 注册 13 码；`StatusActive` 11 个（002–006、008–013）**全部有非测试抛点**（002 `i18n.go:300,325`；003 `:265`；004 `:272`；005 `:392`；006 `:396`；008 `locales.go:92,108`；009 `:118`；010 `i18n_target.go:92,97`；011 `:142`；012 `locales.go:47,55,60`；013 `:50`），`StatusReserved` 2 个（001/007）**零抛点**且 `codes.go:518-528` 写明「条件已被构造掉、号位不挪用」——与 §11.9:459-477 的处置表逐行相符，**无「active 零抛出」也无「reserved 被当符合性要求」**（`spec/level-1-profile.md`、`spec/level-2-profile.md` 对 i18n / `locales` / `I18N` **零命中**，见 STALE-4）。

---

## 3. 冲突逐条（Q1）

本域 **CONF = 0**。取证过程与两处「差一点立案」的判读，按 BRIEF §4 第 5 步留痕：

1. **CLI 语料目录参数**（RFC-0007 `docs/rfcs/RFC-0007-i18n-localization.md:283`：「默认 `<输入目录>/i18n/`，**可用 CLI 的语料目录参数覆盖**」）vs `cmd/scc/i18n.go`（只接 `--locale`，其余未知 flag `fatal`）。表面是「作者可达路径上的行为与 accepted MUST 相反」，但 `DECISION-JOURNAL.md:1303`（D-45 #28-⑦）已裁「语料目录固定为 `<input>/i18n/`。不加 CLI 覆盖参数」，`:1317` 还把「实现语料目录参数」列为**重开条件** ⇒ 矛盾已被裁定消解 ⇒ 按 §2 判读规则转 `STALE-2`（文档需勘误），不重开。
2. **FormRequest `messages()`**（`:449`）vs 控制器侧 `Lang::get`（`overlays/controller.php.jet:100`）。`DECISION-JOURNAL.md:1301`（D-45 #28-⑤）接受该偏差，且 `:1318` 把「改回字面形态 / 扩大 §11.1 闭集」列为重开条件 ⇒ 转 `STALE-3`（minor 勘误）。
3. **静态轨裁剪 key**（`Derive` 对 cropped 字段不产 #3/#4）曾疑与 `§11.1` 行 #3/#4 的无条件生产者表矛盾。核实后不成立：`projection/entities.go:289 CroppedSet` 是 **D2 收窄集**（「仅当没有任何声明角色可读才裁」，`:282-285`），故被裁字段的 label 在任何响应里都不可观察，与 C9:371「原值与全部译文一并裁、授权以字段为单位」同粒度；§11.1 也无「无条件产出」的字面 MUST。缺的是**条款本身**（跨轨适用），落 `GAP-3`。

其余相符项抽查：§11.4 文件名权威的反转（`:352` 引 sc-mini `i18n_manifest.go:120-123` 的 inline 优先，父项目改为 `i18n.go:262` 文件名优先）方向正确；§11.1:267 的强制排除动作用 `chromePrefixes` 落实并有变异测试（`S6b-B.md:145`）。

---

## 4. 规范空白与勘误逐条（Q2）

### GAP-CAP-I18N-STATIC-1 · `blocking` · key 坐标代数从未成文

- **缺什么**：三条构成规则的唯一来源是 Go。（a）`ViewID`（`internal/i18n/i18n.go:106-114`）：去首 `/`、`/`→`.`、删 `:`、空 path → `root`——RFC-0007 §11.1 行 #6（`:253`）/ #7（`:254`）通篇使用 `<viewID>` 记号而**从未定义它**；该记号是 sc-mini 语义（sc-mini 用 `page.ID`，父项目改用 path），换实现即换产物文件名。（b）`I18N-005` / `I18N-006` 的分界（`checkUnknownKeys` `:371-398`）：判据是「key 的**第一个点段**是否出现在派生 key 的一级段集合里」，而 §11.9 行 #005 措辞是「**父坐标**在 IR 中存在」、#006 是「**顶层坐标**不在 IR」（`:463-464`），「父」与「顶层」是否同物、多段 key（`Customer.fields.ssn.label.typo`）算哪一类，**文档侧可合法写出两种解读**。（c）#5 的准入条件（`Derive` `:177` 对 `c.Name == ""` 或消息空白的约束**静默跳过，既不产 key 也不报错**）只存在于代码与 `S6b-B.md:95`。
- **该写在哪**：主落点 **RFC-0007 §11.1 后新增 §11.1.1「坐标代数」**（与 §11.1 的 #9/D5 拼法同级、同措辞精度）；spec 侧吸收进 `spec/02-kernel.md` 新 §2.4.3「应用级语言清单与结构标签坐标」并在 §5:285-298 补 `I18N-002…006/012` 行。若团队偏好独立编号，建议 **`RFC-0027《结构标签 i18n 的坐标代数》`**（现有最大号 RFC-0023；RFC-0024/0026 已被 CAP-INFRA-DIAG-CONF 的报告预约）。
- **最小 MUST 集合**：
  1. 视图坐标**必须**由页面 `path` 唯一决定，构成规则（去首分隔符、段分隔符替换为 `.`、路由参数标记剔除、根路径取固定哨兵）**必须**逐字成文；**禁止**以 PS `View` 的 id 作为坐标（该字段不存在）。
  2. 两个不同页面映射到同一视图坐标时，编译器**必须**报 error 并点名两个 path；**禁止**静默合并两个页面的 label。
  3. 「未知 key」判据**必须**写成单一算法：取 key 的第一段作顶层坐标，命中派生集 → `I18N-005`(error)，未命中且非 chrome 前缀 → `I18N-006`(warning)；措辞**必须**统一用「顶层坐标」，删去 §11.9 的「父坐标」。
  4. 约束的 key **必须**以 `constraints[].name` 为坐标；无名约束**应当**在 §11.1 #5 显式写成「不产出且**必须**给出作者可见的理由（warning 或 profile 要求 name）」，**禁止**只由 Go 的 `continue` 表达。
  5. 枚举值 token **可以**直接进入 key（D6 不动），但**必须**声明该 token 参与 key 时的字符集约束，与 §11.1 #4 同源。

### GAP-CAP-I18N-STATIC-2 · `major` · 语料文件格式与缺失报告契约只在 Go

- **缺什么**：`readCorpus`（`i18n.go:340-366`）单方面规定了作者面文件格式——扁平 `key: text` 映射、保留顶层 `locale:` 键且**必须**是字符串、任何非字符串值判 `PROC-004`、只认 `.yaml/.yml` 扩展名、目录内子目录被忽略、文件名后缀剥离即 locale。§11.2:276-284 只规定了**位置与命名**，未规定**形状**。报告侧同理：`Report` 的三段 JSON 形状与文件名 `ir/i18n.missing.json`（`compile.go:383`）无出处，且「只要 i18n 在用就写、空报告也写」（`compile.go:378-386` 注释）与已成死符号的 `Report.HasFindings`（`i18n.go:94`，非生产路径零调用）指向两种互斥意图。
- **该写在哪**：RFC-0007 §11.2 的三类写表（`:289-296`）之后新增「输入语料的形状」与「缺失报告的形状」两小段；报告字段名另可落到 CAP-TARGET-VOCAB 建议的 target 词汇 spec 文件的产物清单。
- **最小 MUST 集合**：
  1. 语料文件**必须**是单层扁平映射；**禁止**嵌套对象作为消息载体。
  2. 顶层 `locale` 键**必须**是保留键，其值**必须**是字符串；其余任何值类型非法即 `PROC-004`(error)。
  3. 语料目录内的子目录与非 `.yaml`/`.yml` 文件**应当**被忽略，且该忽略**必须**成文（否则译者会以为放进目录即生效）。
  4. 缺失报告**必须**有固定路径与固定字段名，且**必须**声明「声明了 `locales:` 即产出（含空报告）」或「仅有发现才产出」二者之一；`HasFindings` **禁止**留在既不接线也不成文的状态。

### GAP-CAP-I18N-STATIC-3 · `major` · 静态轨引用动态轨契约，但无跨轨适用条款

- **缺什么**：`Load` 用 §11.5 **C3**（`:365`）判空串等价缺失（`i18n.go:313-316` 的注释直接引 C3），`compile.go:299-306` 用 **C9**（`:371`）决定 #3/#4 是否产 key。而 §11.5 的标题是「**动态轨**：`localized_string` 的语义契约」，全表 11 行的对象都是字段值，无任何条款说它们同时管辖静态语料与 key 集。作者据 §11.5 读不出「空译文的后果」与「字段被授权裁掉后语料残留会 `I18N-005` 构建失败」（`S6b-B.md:128`）这两条静态轨后果。
- **该写在哪**：RFC-0007 §11.4（「两条 sc-mini 规则的处置」）**扩成三条**，新增规则三「空译文与裁剪在静态轨的后果」；或在 §11.5 表头增加「跨轨适用」列，逐条标注 C3/C9 亦为静态轨规则。
- **最小 MUST 集合**：
  1. 空白译文（纯空白或空串）**必须**与缺键等价，**禁止**渲染为空白文案；此规则**必须**声明适用于静态轨语料。
  2. 被字段授权裁掉的字段**必须**不产 #3/#4 key，因而其全部译文**必须**不出现在任何渲染目录。
  3. 字段被裁后语料中残留的该字段 key **必须**判 `I18N-005`(error) 并点名该 key；**禁止**静默忽略。
  4. 源语言文案的唯一权威**必须**保持在 BIR / PS 的 `label`（§11.4:346 已立法），静态轨**禁止**从语料读源文案（`Derive` 已如此，须回写为条款）。

### GAP-CAP-I18N-STATIC-4 · `minor` · chrome 前缀闭集未成文

- **缺什么**：`chromePrefixes = {"ui.", "err.", "locale."}`（`i18n.go:42`）是未知 key 排除的唯一执法点。§11.1:267 只说「对 **chrome 前缀**不适用」而未列举，行 #12（`:259`）列举的是 `ui.*` / `err.*` / `locale.label`（单个键，不是前缀）——代码的 `locale.` 严格大于文档。target 若新增第四个 shell 前缀，作者面没有登记处。
- **该写在哪**：RFC-0007 §11.1 行 #12 的处置段（`:261-267`）补一句闭集列举；target 侧词汇登记归 CAP-TARGET-VOCAB。
- **最小 MUST 集合**：(1) 排除集**必须**以「前缀闭集」成文并与 §11.1 行 #12 逐字一致；(2) 新增前缀**必须**改本表，**禁止**只改 Go；(3) 排除只作用于 `I18N-005/006`，**禁止**连带豁免其它校验；(4) 该集合**应当**由 target 侧声明、编译器只读取（与 §11.0 表行 4「target 不得重命名 key」的边界一致）。

### GAP-CAP-I18N-STATIC-5 · `major` · 未声明 locale 的语料文件：静默丢弃无条款（不重开 D-45）

- **缺什么**：`i18n.go:283-289` 对「文件名 locale 不在 `locales:` 清单」的文件读取后直接丢弃，既无诊断也不进报告；`S6b-B.md:171` 记为缺口，`DECISION-JOURNAL.md:1300`（D-45 #28-③）裁「继续跳过，不复用 `I18N-006`，不新开号」，`:1309` 自己写下后果：「文件名与声明的 locale 差一个字符时，整份语料被跳过，编译仍然成功」。**方向不重开**，但 §11.9 与 §11.4 都**没有一句把它定性为合法行为**。
- **该写在哪**：RFC-0007 §11.4 规则一之后补一句定性，或 §11.9 的「不预留死号」段（`:477`）追加一条「本形态为已裁定的合法忽略」。
- **最小 MUST 集合**：
  1. 未声明 locale 的语料文件**必须**被显式声明为「不参与渲染、不产诊断」，作者面文档**必须**说明其内容被忽略。
  2. 该忽略**必须**只按声明清单迭代目录，**禁止**因未声明文件的存在而改变已声明 locale 的产物。
  3. 若日后要改判级别，**必须**先撤销 D-45 #28-③，**禁止**以复用 `I18N-006` 的方式绕过。
  4. 缺失报告**应当**增加一个只读字段列出被忽略的文件（不新开诊断码，不改构建结果）。

### STALE-CAP-I18N-STATIC-1 · `major` · 三处台账仍写「§11 阶段 B 未派」，与已交付事实矛盾

- **现文**：`docs/rfcs/README.md:21`「accepted（D-35；裁定在 §11；**阶段 B 未派**）」、`:60` 落点行「…；§11 阶段 B 未派」、`spec/appendix-b-open-decisions.md:119`「RFC-0007 §11（应用级 `locales:`、I18N 诊断族等）**阶段 B 未派**」。
- **代码事实**：`DECISION-JOURNAL.md:1254` D-43 已解除 S6b 停派；相 0/1/2/4 全量落地（`internal/i18n/i18n.go`、`cmd/scc/i18n.go`、`templates/{vue-cap,laravel-cap}` 的 5 个 overlay），相 3 的 BIR 侧已落地、存储侧按 D-45 #28-① 有意不做。三行文本因此**低估了已生效的法律**，并把 §11.1/§11.2/§11.4 的 accepted 条款错标为「未启动」。
- **该写在哪**：`docs/rfcs/README.md:21,:60` 与 `spec/appendix-b-open-decisions.md:119` 三处状态改写为「§11 静态轨已实现；动态轨存储未选型（D-45 #28-①）」，落点列补 `spec/02-kernel.md §2.4.3（待吸收）`。
- **最小 MUST 集合**：(1) 台账状态**必须**区分「RFC 条款已生效」与「实现已覆盖」两轴；(2) 每次派发批次的收尾**必须**回写台账；(3) `spec/` 侧吸收完成前**必须**保留「双源，待收口」标记，**禁止**以「未派」代替「未吸收」。

### STALE-CAP-I18N-STATIC-2 · `major` · §11.2 仍立法一个已被裁定取消的 CLI 参数

见 §3 第 1 条。改 `:283` 为「语料目录**固定**为 `<输入目录>/i18n/`，**禁止**由 CLI 覆盖（D-45 #28-⑦）」，并删去「该参数是定位参数，不是 target 词汇」整句（该句现在无对应参数可指）。落点：RFC-0007 §11.2。

### STALE-CAP-I18N-STATIC-3 · `minor` · §11.8 的 FormRequest `messages()` 形态已废弃

改 `:449` 为「作者编写的 `<Entity>.constraints.<name>.message` 经 `Lang::get` 解析；框架内置规则文案归 target chrome」。根因与 GAP-1(c) 同源（字段规则在 §11.1 闭集里没有 key）。落点：RFC-0007 §11.8 laravel-cap 行；**overlay 词汇面不重复立案**（归 CAP-TARGET-VOCAB）。

### STALE-CAP-I18N-STATIC-4 · `major` · 静态轨已交付但无法声称符合（实现缺口 + Profile 外）

- **缺什么**：`grep -rln "locales" examples/ conformance/` **零命中**——没有一个示例应用声明 `locales:`，`conformance/` 与八个 `.x6` 扩展**无任何 i18n 用例**；证据链全在 Go 单测（`internal/i18n/i18n_test.go`、`internal/compile/i18n_test.go`）。而 `spec/07-conformance.md:78` 规定「符合性判定 **MUST** 依赖可执行测试，而非 implementer 自述」；`spec/level-1-profile.md`、`spec/level-2-profile.md` 对 `i18n`/`locales`/`I18N`/`RFC-0007` **零命中**，`spec/02-kernel.md` §7:332 只把 `localized_string`（字段类型）标 Specified，静态轨的语料轨**不在任何 Level 的符合性集合内**。
- **该写在哪**：`spec/level-2-profile.md` §8 增加「结构标签 i18n 静态轨」条目并纳入 RFC-0007；`spec/02-kernel.md` §7 表增一行；用例落 `conformance/level-2/positive/i18n-static/` 与一个反例目录（`I18N-003/004/005/012`）。
- **最小 MUST 集合**：
  1. 静态轨**必须**有一套可执行 golden：一个声明 `locales:` 的 BIR 0.6 应用 + 两份语料 + 期望 key 集与报告。
  2. `I18N-002/003/004/005/006/012` **必须**各有负例语料与期望诊断，**禁止**只由 Go 单测充当仲裁者。
  3. 被 Profile 纳入前，任何文档**禁止**声称「符合 RFC-0007 §11」；**应当**写「已实现、符合性集合外」。
  4. 动态轨存储未选型（D-45 #28-①）**不得**被用来否定静态轨已生效的条款；两者的符合性声明**必须**分开表述。

---

## 5. 未取证与残余不确定性

- **未实跑**：未跑 `targets.x6`、未跑 `regress.sh`、未起 Docker（BRIEF §5 与本任务预算约束）。本域全部结论为**静态取证**；`S6b-B.md:179-191` 记的绿/红与变异结果为该报告自述，未复核。`#28-②` 语言切换真请求按 D-45 不派，故 C2 的运行时行为本域无一手证据。
- **未逐行读**：`ADR-0001`（1635 行）只按其他报告的引用间接核对；`spec/level-1/2-profile.md` 只做了关键词命中（零命中即「Profile 外」判据的全部依据）；`internal/compile/i18n_test.go`、`internal/i18n/i18n_test.go` 只核对断言中的码名，未逐断言读。
- **判据较薄**：GAP-4（`locale.` 前缀 vs `locale.label`）依赖 §11.1 行 #12 一格的措辞范围，若 owner 认定行 #12 的 `…` 即前缀义，本条降为 minor 以下的措辞问题。GAP-1(c)（无名约束）是否算「作者可达路径」取决于 `constraints[].name` 在作者面是否可选——本域只核到 `Derive:177` 的跳过动作与 `S6b-B.md:95`，未核 registry 对 `name` 的必填性。
- **未立案（有意）与跨域指针**：`I18N-*` 命名空间在 `spec/06-processing-and-diagnostics.md` §5.3（`:94-102` 六行表）无落点 → **CAP-INFRA-DIAG-CONF GAP-1**，本域只记 §2 的码表账实；`scc i18n scaffold` 的 CLI 作者面集合无人界定 → **GAP-INFRA-10** 的同类实例，不重复立案；`storage.i18n` / `paths.i18n_catalog` 词汇立法 → **CAP-TARGET-VOCAB GAP-4** 与 D-46（`internal/compile/i18n_target.go:45-55`）；`localized_string` 参数校验 → **CAP-KERN-TYPES OK-7**（本域只判**应用级** `locales:`，spec/02 §2.1:24-29 无该键）；label key 的前端消费 → **CAP-PRESENT OK-7/OK-8**（差集说明：他们核对「坐标是否与 §11.1 行相符」，本域 GAP-1 核对「坐标**如何算出**」，不矛盾）；`CroppedSet` 的 D2 收窄定义 → **CAP-PERM**；`I18N-010/011` 只对 backendRenderer 判、前端-only 构建不判（`R72-i18n013.md:33`）→ 主责在动态轨/target 侧，本域仅登记指针。
- **已核对为相符、故不立案**：`I18N-001` / `I18N-007` 的 reserved 与「构造掉」理由（§2 末）；`pageViewID` 只是 `i18n.ViewID` 的委托（`context_i18n.go:14`），不存在第二套视图坐标；`localeTagPattern` 与 schema pattern 逐字一致，且 `internal/bir/load.go:57` 声明 schema 为「DESIGN CONTRACT only」，故不构成双 MUST 漂移。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
