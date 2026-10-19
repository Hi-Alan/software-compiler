# sc-mini 迁移能力 ↔ RFC/spec 对照审计 · 汇总索引（INDEX）

> 审计代号：`sc-mini-capability-audit-2026-10-19` · 方向：**code → document**（与 [`rfc-audit-2026-10-18`](../rfc-audit-2026-10-18/INDEX.md) 的 document → 表达力互补，不重叠）
> 性质：**纯审计**。本轮未改动任何 RFC、spec、pattern 文档、registry、模板或 Go 代码。
> 准绳：[BRIEF.md](BRIEF.md)（四分类 CONF/GAP/STALE/OK、六步取证、权威顺序=Level Profile → spec 正文 → 被 Profile 纳入的 accepted RFC）。
> 逐条证据一律回到对应域报告，本文件不复制论证。

## 1. 直接回答两个问题

**Q1 有没有与 RFC/spec 冲突的？** 有。**29 条 CONF**，其中 **13 条 blocking**。冲突集中在三处：

1. **同一条规则两处各存一份真值且已漂移**（13 条 blocking 里 8 条属此类）：`decimal` 的 CEL 标量映射两份、`EXPR-PROJ-001` 的 severity 两份、根版本 MUST 三份、删除行为词汇两份、成员槽（主键位）两套、`median` 空集语义自相矛盾、`validation` Pattern 合成的伪 CEL 表达式违反 Level Profile 的 CEL 闭集、`spec/06` §7.1 的 provenance MUST 闸门已被 S3d 删除而无任何裁定废止它。
2. **规范立法了、代码从不执法**：18 个 registry 承诺 + 码表标 `active` 的码零抛出点、`PROC-003` 全仓零抛出、`L2-EXPR-001` 的禁式集合没有执法点（默认 `cel.NewEnv` + `DynType` 兜底）、`numeric.rounding` 的必填与缺省报错从未落地。
3. **代码单方面定真值**：复合数值类型的物理展开由 target 改写、响应 envelope 的条目键/总数键由模板硬编码、诊断码身份由错误消息文本反推且 `PROC-002` 成兜底码、diagnostics golden 把「顺序」变成符合性判据（`spec/06:74` 明文 MAY 不同）。

**Q2 有哪些还没有 RFC/spec 规范、应该编写或补足？** 有。**55 条 GAP + 34 条 STALE**（正文逐条 ID 实数；两份域报告 front matter 多报 3 条，见 §2 口径更正）。总账：**已枚举迁入能力面 230 项**，其中 **15 条 GAP 为 blocking**。最要紧的六块整段空白：

| 空白 | 现状的立法载体 | 影响 |
|---|---|---|
| **target 词汇表机制本身** | 只有 Go 加载期校验 + `00-decisions.md` + 两份 docs；`grep -rn "target.yaml\|api_prefix\|column_types\|cel_types\|key_cast\|buckets" spec/` **零命中** | 「target 必须声明哪些键、键的闭集、缺声明的行为」无处引用，投产方无法声称符合 |
| **Data Projection 四层（L1–L4）** | `ADR-0001` 决策记录 + S1/S3 planning 报告 + Go 注释，`spec/` 无该章 | 授权裁剪与读形状的真值由代码单方面决定 |
| **诊断码命名空间闭集与码位纪律** | `spec/06` §5.3 是无模态词的六行表；实际法律在 `code-mapping.md` §1/§3.3/§5 | `I18N`/`PAT-VAL`/`PAT-RPT`/`KERN-REL`/`EXPR-PROJ`/`PRES-PROJ` 各族的扩族准入无条款；reserved/active 双态无条款 |
| **分层符合性模型（T0/T1/T2、`verify:`/`runtime:`/`negative_patch`）与 once/staging** | `T12a.md` 报告 + Go | `spec/07` §4.2 描述的 manifest 字段形态根本不存在；作者可见的 CLI 集合未被任何规范界定 |
| **已注册已投产却完全无档案的 6 个 Pattern**（`GAP-REL-04`）与「Unspecified 但已投产」的 10 个 Pattern 参数闭集（`GAP-REL-02`） | registry yaml 自述 + Go expander | Pattern 层是本项目的主扩展面，其参数闭集是作者面 |
| **i18n key 坐标代数**（`GAP-CAP-I18N-STATIC-1`） | `internal/i18n/i18n.go` 的三个函数（`ViewID` 的 path→点分拼法、`I18N-005` vs `006` 的「只比第一个点段」判据、无名约束静默跳过） | 语料键的构成规则是作者与翻译方共同依赖的坐标系，规则变更即语料失效；`examples/` 与 `conformance/` 对 `locales` **零命中**、两份 Level Profile 零 i18n 条目 ⇒ 静态轨已交付却无法声称符合（违 `spec/07:78`） |

另有一类**不是空白而是文档在立法不存在之物**（`STALE`，34 条）：`spec/05` 整层仍写 Unspecified 而 service/action/effects/export 已是现行产物（blocking）、RFC-0020 本体 §4.1/§11 未回写归属环修订（三份真值，blocking）、`schemas/target.manifest.schema.yaml` 与 `docs/mvp/extending-targets.md` 在立法加载器会直接拒运的旧 manifest 形状（blocking）、RFC-0011 的 `groups[].interaction` 作者形从未落地而真实键是 `interact:`、`docs/rfcs/README.md:21/:60` 与 `spec/appendix-b:119` 三处台账仍写「RFC-0007 §11 阶段 B 未派」而该轨已于 D-43/S6b-B 交付。

## 2. 总账（按域）

| 域报告 | 能力面 | CONF | GAP | STALE | OK | blocking | 取证质量 |
|---|---:|---:|---:|---:|---:|---|---|
| [CAP-KERN-TYPES](CAP-KERN-TYPES-review.md) | 33 | 8 | 6 | 3 | 12 | 6 | sc-mini 一手核对 high · 证据 confidence **medium**（3 条静态未实跑） |
| [CAP-REL-PATTERNS](CAP-REL-PATTERNS-review.md) | 30 | 6 | 8 | 6 | 7 | 6 | high / high |
| [CAP-PERM](CAP-PERM-review.md) | 26 | 1 | 6 | 3 | 8 | 1 | sc-mini 核对 medium |
| [CAP-ACT-SVC](CAP-ACT-SVC-review.md) | 18 | 1 | 3 | 5 | 10 | 2 | high / high |
| [CAP-REPORT-ANALYTICS](CAP-REPORT-ANALYTICS-review.md) | 21 | 3 | 4 | 3 | 11 | 4 | high / high |
| [CAP-PRESENT](CAP-PRESENT-review.md) | 24 | 0 | 8 | 4 | 9 | 4 | high / high |
| [CAP-TARGET-VOCAB](CAP-TARGET-VOCAB-review.md) | 24 | 3 | 6 | 4 | 9 | 3 | high / high |
| [CAP-INFRA-DIAG-CONF](CAP-INFRA-DIAG-CONF-review.md) | 28 | 7 | 10 | 4 | 9 | 4 | sc-mini 核对 medium（族级抽样，非逐码全量） |
| [CAP-I18N-STATIC](CAP-I18N-STATIC-review.md) | 26 | 0 | 5 | 4 | 17 | 1 | sc-mini 核对 high · 证据 confidence **medium**（全域静态取证，未实跑） |
| **合计（front matter 申报）** | **230** | **29** | **56** | **36** | **92** | **31** | — |
| **合计（正文逐条实数）** | **230** | **29** | **55** | **34** | **92** | **31** | 见下方口径更正 |

**口径更正（汇总轮发现，本审计自身的账实差）**：两份域报告的 front matter 多报了 3 条 —— `CAP-PRESENT` 申报 GAP 8、正文逐条只有 `GAP-PRESENT-1…7`（其 §2 映射表也只引用到这 7 条）；`CAP-TARGET-VOCAB` 申报 STALE 4、正文只有 `STALE-CAP-TARGET-VOCAB-1/2`。
按 BRIEF §5「每份报告只对本域负责」的隔离约定，**汇总轮不回改域报告**，以正文逐条 ID 为准计数；程序化汇总时须用正文 ID 集合而非 front matter 数字。第九域 `CAP-I18N-STATIC` 账实相符（5 GAP / 4 STALE 逐条可数）。CONF 29 / blocking 31 不受影响。

`verdict`：7 域判 `conflicts-and-gaps`，2 域判 `conforms-with-gaps`（`CAP-PRESENT` 与 `CAP-I18N-STATIC` —— 两域同因，理由见 §5 主题三）。

## 3. Q1 冲突登记册（29 条 CONF，blocking 在前）

### 3.1 blocking（13）

| ID | 一句话 | 代码事实 | 规范原句 | 收敛 |
|---|---|---|---|---|
| CONF-KERN-TYPES-1 | 字段→CEL 标量类型两份定义，`decimal` 已漂移 | `internal/bir/validate.go` 类型表 vs `internal/expression/expand.go` | `spec/02-kernel.md` §2.4 / `spec/04` | 收成一处 |
| CONF-KERN-TYPES-2 | `decimal` + `computed` 被放行，规范明文禁止 | `validate.go:669`（allow-list 含 decimal） | `spec/level-2-profile.md:152` L2-FTS-005 | 改代码 |
| CONF-KERN-TYPES-3 | 根版本 MUST 三份互斥写法，代码是第四份 | `supportedVersions` 0.1–0.6 | `spec/08` + Profile + RFC 正文 | 收敛到 Profile |
| CONF-KERN-TYPES-6 | `L2-EXPR-001` 禁式集合没有执法点 | 默认 `cel.NewEnv` + `DynType` 兜底 | `spec/level-2-profile.md` L2-EXPR-001 | 补闸门 |
| CONF-REL-01 | 关系声明校验「映射已登记、判定未落地」 | `internal/bir/validate.go` 关系段 | `spec/02-kernel.md` §2.5.1 | 补实现或勘误映射表 |
| CONF-REL-02 | 同一条 MUST 两份且已漂移（删除词汇 + `reparent` 判定臂） | registry 与 Go 各一套 | `spec/02` §2.5.1 / RFC-0013 | 一份定义 |
| CONF-REL-03 | Pattern 写入的行为键越出规范封闭集，Target 义务无法满足 | `internal/pattern/*` 写入面 | `spec/03-patterns.md` 闭集 | 改文档需裁定 |
| CONF-REL-04 | `validation` Pattern 合成非 CEL 伪表达式，违反 Level Profile | `internal/pattern/validation.go` | `spec/level-*-profile` CEL 闭集 | 改代码 |
| CONF-RPT-01 | `EXPR-PROJ-001` 同码两份 severity 真值 | `codes.go:86` = error | `spec/04-expressions.md:156` = info | **lead 已复验**；改 spec |
| CONF-RPT-02 | `median` 空集读回 0，违反自身 MUST | `COALESCE(AVG(_m._v),0)`（laravel + gin 两 target） | RFC-0018 空集 MUST | 改模板 |
| CONF-CAP-TARGET-VOCAB-3 | 成员槽（主键位）两套互不换算真值 | `Endpoint.Parameter` 蛇形实体名 vs 字面量 `:id` | `spec/02`/RFC-0016 | 先改文档定规则 |
| CONF-INFRA-2 | 18 个码 registry 承诺 + 码表 `active`，全仓零抛出 | `codes.go` vs 抛出点 | `code-drift-resolution.md:29` 判据 | 补抛出或转 reserved |
| CONF-INFRA-4 | `spec/06` §7.1 的 provenance MUST 已无任何仲裁 | S3d 删闸门；v2 TIR golden 零 source ref | `spec/06` §7.1 | 废止或重建，⛔ 不得并存 |

### 3.2 major / minor（16）

`CONF-KERN-TYPES-4`（integer/boolean 活跃却 Unspecified、principal 无 §2.4 行）· `-5`（`on_delete: reparent` 非自引用边未抛 `KERN-REL-001`）· `-7`（复合数值物理展开被 target 单方面改写）· `-8`（`Constraint.kind` 接受 `precondition`，Profile 只授两值）· `CONF-REL-05`（`cross_field_dependency` 发出无 `target` 的约束）· `CONF-REL-06`（notification 与 audit-log 事件词汇不同源）· `CONF-CAP-ACT-SVC-1`（export 列授权是运行时单元格置空，规范写列整体被裁）· `CONF-RPT-03`（`PAT-RPT-028` 阻断粒度三处不一）· `CONF-CAP-TARGET-VOCAB-1`（`numeric.rounding` 必填与缺省报错未落地）· `-2`（envelope 条目键/总数键未声明，模板与骨架硬编码 `data`/`meta`）· `CONF-INFRA-1`（作者可见码表少印 13 个已注册码 — **lead 已复验**：`registry.go:56-64` 的 `namespaceOrder` 止于 `NamespaceWire`，而 `codes.go` 注册 `NamespaceI18N` 13 个，193 注册 vs 180 实印）· `-3`（`PROC-003` 规范立法、码表 active、零抛出）· `-5`（`CONF-001` 走非结构化通道）· `-6`（诊断码身份由错误消息文本决定，`PROC-002` 成兜底码）· `-7`（diagnostics golden 把顺序变成符合性判据，与 `spec/06:74`「顺序 MAY 不同」冲突）· `CONF-PERM-1`（minor：rbac 非法动作作用域报 `PAT-003`，`spec/03` L53 规定 `PAT-002`）。

## 4. Q2 立法空白登记册（55 GAP + 34 STALE，按落点归并）

### 4.1 blocking（15 GAP + 3 STALE）

| ID | 缺什么 | 该写在哪 |
|---|---|---|
| GAP-CAP-TARGET-VOCAB-1 | target 必须声明哪些键、键的闭集、缺声明的行为 | 新章 `spec/10-target-vocabulary.md` + RFC-0024 |
| GAP-INFRA-1 | 诊断命名空间闭集与**扩族准入**（`I18N`/`PAT-VAL`/`PAT-RPT`/`KERN-REL`/`EXPR-PROJ`/`PRES-PROJ` 从何而来） | `spec/06` §5.3 升为带模态词的闭集 + 扩族流程 |
| GAP-INFRA-4 | 分层符合性模型 T0/T1/T2 与 `verify:`/`runtime:`/`negative_patch` | `spec/07` 重写 §4 + RFC-0032 |
| GAP-PERM-1 | Data Projection 四层整块无 spec 正文 | 新章 `spec/09-data-projection.md` + RFC-0027 |
| GAP-KERN-TYPES-1 | 字段级 `unique` 零条款，且被 corpus 明文否认 | RFC-0029 + `spec/02` §2.6 |
| GAP-KERN-TYPES-4 | 系统列注入与保留名无立法，且 sc-mini 的拒绝机制在迁入时被丢弃 | RFC-0029 + `spec/02` §2.3 |
| GAP-REL-03 | 「已声明但未执行」既不被允许也不被要求诊断 | RFC-0030（跨域主题，见 §5 主题二） |
| GAP-REL-04 | 6 个已注册已投产 Pattern 完全无档案 | `spec/03` §3.3 + `docs/patterns/` 6 页 + RFC-0031 |
| GAP-RPT-01 | reporting 能力在 `spec/03` 清单、双 Profile、`spec/07` 三处**零落点** | `spec/03` 补条目并纳入 Profile |
| GAP-ANL-01 | 分析轨整体无立法（analysis.yaml 契约、五种产物、session 协议） | 新 RFC-0026 |
| GAP-PRESENT-1 | 交互三分法 + advisory 四限制 + 纯呈现诊断分工 | 新 RFC-0025 |
| GAP-PRESENT-2 | `layout` 区域几何闭集 | RFC-0025 §布局区域 |
| GAP-PRESENT-3 | 额外页机制（`path`+`api`）— **lead 已复验**：`grep -rn additional_page\|AdditionalPage spec/ docs/rfcs/` 零命中，而功能已交付（`40fbdd1`） | RFC-0025 §页面与路由 |
| GAP-PRESENT-4 | overlay-vs-page 选择律 + 冗余 path-less 视图**静默丢弃** | RFC-0025 §页面与路由 |
| GAP-CAP-I18N-STATIC-1 | key 坐标代数（`ViewID` 的 path→点分拼法、`I18N-005` vs `006` 的「只比第一个点段」判据、无名约束静默跳过）唯一真源是 Go | **就地**扩写 RFC-0007 §11.1.1（该域提的 `RFC-0027` 备选与 Data Projection 撞号，见 §6） |
| STALE-CAP-ACT-SVC-1 | 六环 ownership 归属三份真值已漂移（owner 裁 A、代码一致、RFC-0020 本体未勘误） | RFC-0020 §4.1/§11 加勘误节 |
| STALE-CAP-ACT-SVC-2 | `spec/05` 整层仍写 Unspecified，而 service/action/effects/export 已是现行产物 | `spec/05` 吸收 RFC-0019/0020/0021/0022 |
| STALE-CAP-TARGET-VOCAB-1 | `schemas/target.manifest.schema.yaml` 与 `docs/mvp/extending-targets.md` 在立法加载器会拒运的旧 manifest 形状 | 二者随 RFC-0024 重写 |

### 4.2 major / minor（40 GAP + 31 STALE）

按落点归并的检索入口（逐条 ID 见各域报告 §4）：

- **`spec/02-kernel.md`**：GAP-PERM-2 / GAP-KERN-TYPES-2（`write_only`/`sensitive` 两层可见性——**跨域重复立案，汇总轮并为一项**，落点 §2.3 Field + §5 诊断表 + Profile 可见性子段）· GAP-KERN-TYPES-3（`reveal_field` 语义唯一落在 registry yaml）· GAP-KERN-TYPES-5（`KERN-009` 无清单兜底码、`KERN-011` 一码四因）· GAP-KERN-TYPES-6（`KERN-012` active 却从不结构化抛出）· GAP-CAP-TARGET-VOCAB-4（`storage.i18n` 只有 RFC 层条款、零 target 声明，不推翻 D-45）· STALE-KERN-TYPES-1（`spec/02:71` 类型表落后实现三波）· STALE-KERN-TYPES-2（Profile 表头 serialization 版本落后其自身 §8/§11）
- **`spec/03-patterns.md` / `spec/03-pattern-composition.md`**：GAP-REL-01（跨 Pattern 统一词汇无落点）· GAP-REL-02（10 个 Unspecified 但已投产 Pattern 的参数闭集无签名法）· GAP-REL-05（registry 契约自封权威却不是法律）· GAP-REL-06（`inverse` 命名无章，且该迁入能力已从作者面删除）· GAP-REL-07（约束真值极性与谓词词表无落点）· GAP-REL-08（软删除承载层与 `deleted_at` 命名无条款）· GAP-PERM-3（SoD/`conflicts_with` 零条款，`PAT-004` 语义漂移）· GAP-PERM-4（field-security 多维与 computed 禁令）· GAP-PERM-5（org-scope 谓词方言——**且现代码若照 RFC-0012 原样接受即违规**）· GAP-PERM-6（`cross_partition` 取值语义）· STALE-REL-01…06（含 `spec/03:331` 示例失效、§5 诊断表 6 行 vs 码表 73 个 `PAT-*`、`PAT-INV-002` 注册语义与发射点无关、registry diagnostics 段三方不一致）· STALE-PERM-1/2（`PAT-PERM-003/002` MUST/SHOULD 从未实现也未注册）· STALE-PERM-3（sharing `Expand` 未实现 RFC-0009 §6.1）· STALE-ACT-SVC-3（kernel Constraint 仍旧闭集文字）
- **`spec/04-expressions.md` / Profile**：GAP-ANL-02（PHP 运行时授权孔契约无立法）· GAP-RPT-02（reporting 请求面 L3 无人消费亦无条款）
- **`spec/05-actions-and-capabilities.md`**：GAP-ACT-SVC-1（accumulate 已被代码强制执行而立法停在 draft RFC-0021）· GAP-ACT-SVC-2（`CAP-023` selection 基数拒绝零条款）· GAP-ACT-SVC-3（`CAP-015/019` 触发条件已被代码超出）· STALE-ACT-SVC-4（RFC-0019 §5 once 机制文字与交付形态不符）· STALE-ACT-SVC-5（RFC-0020 §4.4 的 8 值 kind 闭集覆盖检查未注册）
- **`spec/06-processing-and-diagnostics.md` / `spec/07-conformance.md`**：GAP-INFRA-2（子段/中缀命名与号位纪律只有映射表在立法）· `-3`（reserved/active 双态无条款）· `-5`（extension manifest 字段与断言语义）· `-6`（severity × 符合性判定关系）· `-7`（闭集覆盖闸门）· `-8`（once 写入、staging 所有权与 once-ABI golden）· `-9`（T2 scenario 与 derived smoke 断言闭集）· `-10`（作者面 CLI 集合）· STALE-INFRA-1…4（`spec/07` §4.2 manifest 形态不存在、§5.3 三处授权错位、`DEPR-001` 码位不存在、appendix-a provenance 证据已缩窄）· STALE-KERN-TYPES-3（`code-mapping.md` §4.2 五个映射行立法了不存在的作者面与号位）· STALE-RPT-1…3（`PAT-RPT-WARN-002` 映射落空、RFC-0018 §9.1 承诺的 `PRES-PROJ-005/006` 转 active 从未发生、映射表前言状态注记过期）
- **`spec/03` 呈现面与 `docs/rfcs/`**：GAP-PRESENT-5（`views[]` 作者面整体缺规范锚）· `-6`（区域 kind 选择面无 MUST）· `-7`（component 文件折叠律）· STALE-PRESENT-1（`PRES-015` 文档称已落地而实现不存在）· `-2`（`render_touches.frontend_blocks`/`PAT-REG-012` 是未迁移的 sc-mini registry 机制）· `-3`（RFC-0011 作者形 `groups[].interaction` 从未落地，真实键是 `interact:`）· `-4`（`presentation_defaults` 三路合并 loader 未实现，`spec/03:262` 却以摘要承载其 MUST）
- **`spec/10-target-vocabulary.md`（新建）**：GAP-CAP-TARGET-VOCAB-2（缺声明时静默降级 vs 显式诊断没有规则表）· `-3`（SQL 方言名闭集无处立法，第三数据库必须改 Go — `target.go:727` 写死 `sqlite|mysql`）· `-5`（分页默认值与 mode 名四处各存一份且已漂移：作者面 `offset` vs DP/IR 面 `page`）· `-6`（overlay 注册条目机制 scope/slot/once/optional/abi 无条款无 schema）· STALE-CAP-TARGET-VOCAB-2（五份 `target.yaml` 头注释把 IR 包名写成不存在的 `internal/tir2`）
- **`RFC-0007` §11 就地扩写（不新开 RFC）**：GAP-CAP-I18N-STATIC-2（语料文件**形状**与缺失报告的字段名/路径/空报告判据只在 Go，`HasFindings` 已成死符号）· `-3`（静态轨引用 §11.5 的 C3/C9 却无「跨轨适用」条款——空译文≡缺键、被裁字段的残留译文应 `I18N-005` 两条后果作者读不出）· `-4`（`chromePrefixes = {ui., err., locale.}` 闭集未成文，代码的 `locale.` 严格大于文档的 `locale.label`）· `-5`（未声明 locale 的语料文件被静默丢弃且无条款定性——**不重开 D-45 #28-③**，只补一句合法性）· STALE-CAP-I18N-STATIC-1（三处台账仍写「§11 阶段 B 未派」）· `-2`（§11.2:283 仍立法已被 D-45 #28-⑦ 裁定取消的 CLI 语料目录参数）· `-3`（§11.8:449 的 FormRequest `messages()` 形态已废弃，实为控制器侧 `Lang::get`）· `-4`（静态轨已交付却**无法声称符合**：`examples/` 与 `conformance/` 对 `locales` 零命中、两份 Level Profile 零 i18n 条目，违 `spec/07:78`「符合性判定 MUST 依赖可执行测试」）

## 5. 系统性主题（跨域，汇总轮判读）

**主题一 · 「码表即法律」。** 诊断码族是本审计最大的冲突+空白发生器（INFRA 7 CONF + 10 GAP，KERN 8 CONF，另有 REL/RPT/PERM 的码位单点）。成因不是写坏代码，而是**扩族准入、号位纪律、reserved/active 双态、severity×符合性四件事没有成文**，于是 `code-mapping.md`（planning 层）实际行使了 `spec/06` §5.3 的立法职能，账实漂移无从仲裁。**收敛顺序**：先把 §5.3 升为带模态词的闭集并规定扩族流程，再逐码对账（本轮为族级抽样，逐码全量见 §7）。

**主题二 · 「声明了但不执行」不是合法状态，却也没有诊断义务。** `GAP-REL-03`（blocking）、`GAP-PERM-4`（`encrypt_at_rest`）、`GAP-CAP-TARGET-VOCAB-2`（缺声明行为）、`CONF-KERN-TYPES-6`（禁式无执法点）、`CONF-INFRA-2/3`（active 零抛出）是同一个洞的五种表现；第九域补上第六种、也是最隐蔽的一种 —— **静默 `continue`**：`Derive` 对 `constraints[].name` 为空或消息空白的约束既不产 key 也不报错（`i18n.go:177`），`Load` 对文件名 locale 不在 `locales:` 清单的语料文件读后直接丢弃（`i18n.go:283-289`），两者都既无诊断也不进缺失报告，而 `DECISION-JOURNAL.md:1309` 自己写下了后果「文件名与声明的 locale 差一个字符时，整份语料被跳过，编译仍然成功」。现行法律既没允许「声明未执行」，也没要求它为可观测；`KERN-017` 只是一个 warning 级的事后补丁。**这是本项目「一份定义 + 失败可见性」两条内核共同的失守点**，值得单独一部 RFC 收口（建议 RFC-0030）。

**主题三 · `accepted` ≠ 现行法律；两个 0-CONF 域是同一成因的两面。** `CAP-PRESENT` 判 0 冲突不是因为它干净，而是 `spec/` 把 Presentation Spec(X6) **整体声明为非规范范围**（RFC-0010 §6.3 自陈「PS 接线无规范锚」），代码没有可违的 MUST，按 BRIEF §3 一律落 `GAP`。同理，`spec/05` 整层 Unspecified ⇒ action/service 的现行产物形态全部由代码单方面定值（STALE-ACT-SVC-2 blocking）。**反面案例是第九域 `CAP-I18N-STATIC`**：该域的法律是 `accepted` 的 RFC-0007 §11，代码逐行相符（17 行 OK，含 `I18N-002…013` 的抛点账实核对），**却仍然无法声称符合** —— 两份 Level Profile 对 `i18n`/`locales`/`I18N` 零命中、`examples/` 与 `conformance/` 对 `locales` 零命中，证据链全在 Go 单测，直接顶在 `spec/07:78`「符合性判定 MUST 依赖可执行测试」上（`STALE-CAP-I18N-STATIC-4`）。**判读**：冲突登记册的低数字不代表低风险；无法律的区域是 `GAP` 密度最高的区域（PRESENT 7 条逐条 GAP 中 4 条 blocking），而**有法律但既未入 Profile 又无可执行用例**的区域会产出「实现完成、合规为零」这类最容易被误读成绿灯的状态。

**主题四 · 迁入过程本身丢了三件 sc-mini 已有的机制**，且丢法未立法：`render_touches.frontend_blocks`/`PAT-REG-012`（STALE-PRESENT-2）、系统列/保留名的拒绝机制（GAP-KERN-TYPES-4）、`tir/frontend.go` 原五键 envelope 丢两键（CONF-CAP-TARGET-VOCAB-2）。**建议**：把「迁入时必须逐机制登记丢弃理由」写进流程，否则「未迁移」与「已废弃」不可区分。

**主题五 · 汇总轮发现的新冲突：本审计自身的编号撞车。** 四个域独立把新 RFC 提议为 **RFC-0024**（KERN-TYPES、PRESENT、REPORT-ANALYTICS、TARGET-VOCAB），另有 0025/0026/0028 与三处 `RFC-00NN` 占位；两个域同时索要 `spec/09`（`09-data-projection` 与 `09-target-vocabulary`）；第九域为坐标代数提的 `RFC-0027` 备选与 Data Projection 的 `RFC-0027` 撞号 —— 汇总轮判为**不该新开 RFC**（§11.1 已经使用 `<viewID>` 记号，缺的只是它自己的定义，就地补 §11.1.1 才符合「一份定义」）。**若不消解，按各域编号直接起草会写出同名文件并违反 `docs/rfcs/README.md` 的序号规则。** §6 是唯一编号表。

## 6. 建议编号表（汇总轮消解撞车，取代各域报告内的临时编号）

现有最大序号 RFC-0023，0024 起空闲。**本表为建议；实际起草前需 owner 认编号与拆分粒度。**

| 建议号 | 标题 | 收编条目 | 各域原报编号 |
|---|---|---|---|
| RFC-0024 | Target 词汇表机制与覆盖契约 | GAP-TARGET-VOCAB-1/2/3/6、CONF-TARGET-VOCAB-1/2/3、STALE-TARGET-VOCAB-1/2 | 该域原亦写 RFC-0024（撞车） |
| RFC-0025 | Presentation Spec（X6）：页面、布局区域、交互面语义与诊断契约 | GAP-PRESENT-1…7、STALE-PRESENT-1/3/4 | 该域原写 RFC-0024（撞车） |
| RFC-0026 | 分析轨：`analysis.yaml` 编译期契约与 session→SQL 协议 | GAP-ANL-01/02、GAP-RPT-02 | 该域原写 RFC-0024/0025（撞车） |
| RFC-0027 | Data Projection L1–L4 与授权分拣 | GAP-PERM-1（+ `PRES-PROJ-*` 命名空间登记） | 该域原写 RFC-00NN |
| RFC-0028 | 字段级安全维度与职责分离（SoD） | GAP-PERM-3/4 | 该域原写 RFC-00NN |
| RFC-0029 | 字段唯一性、系统列与保留名 | GAP-KERN-TYPES-1/4 | 该域原写 RFC-0024/0025（撞车） |
| RFC-0030 | 「已声明但未执行」的处置契约 | GAP-REL-03、GAP-CAP-TARGET-VOCAB-2、GAP-PERM-4 的执行面、CONF-KERN-TYPES-6 | 新（由主题二提出） |
| RFC-0031 | Pattern Registry 契约、自校验与 `docs/patterns/` 档案完备性 | GAP-REL-02/04/05、STALE-REL-01/03/06 | 该域原写 RFC-0028 |
| RFC-0032 | 分层符合性模型（T0/T1/T2、`verify:`/`runtime:`/`negative_patch`）与 once/staging 所有权 | GAP-INFRA-4/5/8/9/10、STALE-INFRA-1 | 该域原写 RFC-0024/0025/0026（撞车） |

**不新开 RFC，而是推动既有 draft 升 accepted 并落 `spec/`**（更贴「一份定义」）：RFC-0013（统一词汇，收 GAP-REL-01/07、CONF-REL-02、CONF-REL-06）· RFC-0012（权限谓词子集，收 GAP-PERM-5——注意现代码与该草案冲突，草案需先改）· RFC-0021（累计 effect，收 GAP-ACT-SVC-1）· RFC-0006（多公司，收 GAP-PERM-6）· RFC-0009（实例共享，收 STALE-PERM-3）· RFC-0003/0004（ledger 桶、workflow 划界）。

**就地扩写已 `accepted` 的 RFC-0007 §11，不占新号**（收 CAP-I18N-STATIC 全 9 条）：§11.1.1 新增「坐标代数」段收 `GAP-1`（blocking）与 `GAP-4`；§11.2 新增「输入语料的形状」「缺失报告的形状」两小段并删去 CLI 语料目录参数一句，收 `GAP-2` + `STALE-2`；§11.4 从两条扩成三条（跨轨适用 + 未声明 locale 文件的合法性定性），收 `GAP-3/5`；§11.8 修正 FormRequest `messages()` 一句，收 `STALE-3`；`STALE-1` 落在 `docs/rfcs/README.md:21/:60` 与 `spec/appendix-b:119` 三处状态改写；`STALE-4` 落 `spec/level-2-profile.md` §8 + `spec/02-kernel.md` §7 各一行，并新建 `conformance/level-2/positive/i18n-static/` 与一个反例目录。

**新章编号**：`spec/09-data-projection.md`（RFC-0027 的规范落点）与 `spec/10-target-vocabulary.md`（RFC-0024 的规范落点）。`spec/09` 的撞车按「投影更贴近既有 06/07 的处理链、target 词汇面向下游」排序，两章编号可互换，不改变内容归属。诊断命名空间与 reserved/active 条款**不新开章**，就地扩写 `spec/06` §5.3。

## 7. 本轮没做什么（残余局限）

- **逐码全量对账未做**：INFRA 域为命名空间族级抽样，193 个注册码/233 个 sc-mini 码未逐条核（`code-mapping.md` 的账实核对是独立批次）。
- **实跑证据缺**：九个域**一律未跑** `targets.x6`（本机会 OOM），多数窄检查亦未跑；`CONF-KERN-TYPES-2/6/7`、`CONF-INFRA-7`、`CONF-CAP-TARGET-VOCAB-1/2` 与 **`CAP-I18N-STATIC` 全 26 行**属静态取证。凡「代码会这样」的断言，投产前应由执行批用负例钉住。
- **本审计自身的分区漏了一轨**（汇总轮补齐，方法论留痕）。初版按 8 个不相交文件域切分，`internal/i18n/` 的**静态轨**（应用级 `locales:` · 语料装载 · key 坐标 · 锁文件 · scaffold · 缺失报告）被四个域各取一角：`CAP-KERN-TYPES` 只核 `localized_string` 参数、`CAP-TARGET-VOCAB` 只核 `storage.i18n`/`paths.i18n_catalog`、`CAP-PRESENT` 只核 label key 的前端消费、`CAP-INFRA-DIAG-CONF` 只核 `I18N-*` 号位，**没有人核「坐标怎么算出来」**。聚合轮做覆盖度自检时发现该空洞并追加第九域，随即产出本审计唯一一条由补充分区发现的 blocking 空白（`GAP-CAP-I18N-STATIC-1`）。**教训**：按文件域切分时，跨文件的「规则/代数」类能力（键名构成、路径拼接、命名约定）最容易掉进缝里；后续审计应在分区表外单列一行「哪些机制不属于任何单一文件域」。
- **lead 亲核五条**：`CONF-RPT-01`（severity 两份，已复验到行）、`CONF-INFRA-1`（13 个 `I18N` 码未进 `namespaceOrder`，193 vs 180，已复验）、`GAP-PRESENT-3`（额外页在 `spec/`+`docs/rfcs/` 零命中，已复验）、**`GAP-CAP-I18N-STATIC-1`**（`internal/i18n/i18n.go:106` `ViewID` 四条改写逐行复验；`checkUnknownKeys` 用 `strings.Cut(key,".")` **只比第一个点段**，而 `docs/rfcs/RFC-0007…:463` 写「父坐标」、`:464` 写「顶层坐标」——Go 两处 message 却统一用 *top-level coordinate*，术语分裂证实，两种合法解读均可写出；`grep -n viewID` 在 RFC-0007 只有 #6/#7/#8/#10/#11 五处**使用**、零处定义）、**`STALE-CAP-I18N-STATIC-1`**（`docs/rfcs/README.md:21/:60` 与 `spec/appendix-b-open-decisions.md:119` 三行原文逐字复验，均仍写「§11 阶段 B 未派」）、**`STALE-CAP-I18N-STATIC-4`**（`grep -rl locales examples/ conformance/` **零命中**，`grep -nE "i18n|I18N|locales|RFC-0007"` 对 `spec/level-1-profile.md` 与 `spec/level-2-profile.md` **零命中** —— 静态轨确落在任何 Level 的符合性集合之外）。另两条域前提被 agent 自己推翻并记录在案：`internal/pattern/naming.go` 已不存在（P1-naming 已收口）、后端 overlay 确实消费 `Pager`——**简报里我写的两条「已知线索」被证伪，说明 `production-design-audit-2026-10-17` 的部分措辞已过期**。
- **判据薄弱项**：`CONF-REL-06` 所依 `spec/03:215` 位于标 Unspecified 的 inventory 列，单句是否构成规范性陈述需 owner 判；`GAP-REL-01/02` 的严重度取决于 RFC-0013 何时升 accepted。
- **`sc-mini` 一手核对强度不齐**：KERN-TYPES/ACT-SVC/PRESENT/REL/RPT/TARGET-VOCAB/I18N-STATIC 为 high，PERM 与 INFRA 为 medium。

## 8. 阅读与处置顺序

1. 本 INDEX（冲突与空白总账 + 编号消解）。
2. 要拍板 → 先看 §5 主题一与主题二（两条系统性成因，决定后续批次粒度），再读 [CAP-INFRA-DIAG-CONF](CAP-INFRA-DIAG-CONF-review.md) §4 与 [CAP-REL-PATTERNS](CAP-REL-PATTERNS-review.md) §4。
3. 要动手改代码 → 按 §3.1 的 13 条 blocking CONF 逐条回域报告取「收敛方向」，每条都要配负例；`CONF-CAP-TARGET-VOCAB-3`（成员槽）与 `CONF-REL-04`（伪 CEL 表达式）会动到产物，优先级最高。
4. 要起草规范 → 按 §6 编号表逐部开稿，⛔ 不要直接用各域报告里的临时编号（会撞名）。
5. 与 [`rfc-audit-2026-10-18`](../rfc-audit-2026-10-18/INDEX.md) 合并看：该轮的 `OWNER-DECISIONS.md` 29 项是**文档内部**待裁，本轮的 30 条 blocking 是**代码与文档之间**待裁；两批有交集但判据不同，去重后才是完整的待拍板集。

<!-- aggregate-verified: lead 亲核 3 条 blocking，其余按域报告逐条引用；本轮未改动任何被审对象 -->
