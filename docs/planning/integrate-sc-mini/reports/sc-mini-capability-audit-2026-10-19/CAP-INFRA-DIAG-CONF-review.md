---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-INFRA-DIAG-CONF
title: 诊断码命名空间与码表账实 · conformance 机制 · once 写入 · CLI
scope_files:
  - internal/diagnostic/codes.go
  - internal/diagnostic/registry.go
  - internal/diagnostic/diagnostic.go
  - internal/diagnostic/codes_lockstep_test.go
  - internal/compile/compile.go
  - internal/conformance/
  - conformance/
  - internal/render/v2/emit.go
  - internal/render/v2/onceabi.go
  - internal/render/v2/registry.go
  - internal/buildinfo/info.go
  - internal/trace/sourceref.go
  - cmd/scc/
  - docs/planning/integrate-sc-mini/code-mapping.md
  - docs/planning/integrate-sc-mini/00-decisions.md
  - docs/planning/integrate-sc-mini/DECISION-JOURNAL.md
  - docs/planning/integrate-sc-mini/reports/code-drift-resolution.md
  - docs/planning/integrate-sc-mini/reports/diagnostics-comparison-audit.md
  - spec/06-processing-and-diagnostics.md
  - spec/07-conformance.md
  - spec/08-versioning-and-evolution.md
capabilities_enumerated: 28
verdict: conflicts-and-gaps
counts: {CONF: 7, GAP: 10, STALE: 4, OK: 9}
blocking: [CONF-INFRA-2, CONF-INFRA-4, GAP-INFRA-1, GAP-INFRA-4]
decisions_checked: [D-13, D-17, D-32, D-33, D-35, D-39, D-44, D-45, D-46, ADR-0001-D-code-1..4, ADR-0001-D-wire-3, ADR-0001-D-exec-8, S3-0-decisions-D4]
spec_checked: [spec/README.md#1.1, spec/README.md#2.1, spec/00-conventions.md#6, spec/06-processing-and-diagnostics.md#5.1, spec/06-processing-and-diagnostics.md#5.2, spec/06-processing-and-diagnostics.md#5.3, spec/06-processing-and-diagnostics.md#7.1, spec/07-conformance.md#2, spec/07-conformance.md#4.2, spec/07-conformance.md#4.3, spec/07-conformance.md#5, spec/07-conformance.md#7, spec/08-versioning-and-evolution.md#4.1, spec/08-versioning-and-evolution.md#5, spec/level-1-profile.md#7, spec/level-1-profile.md#8, spec/level-2-profile.md#4]
rfcs_checked: [ADR-0001#7, ADR-0001#11, ADR-0001#12, ADR-0001#15.1, RFC-0007#11.9, RFC-0018#11, RFC-0019#5, RFC-0019#8, RFC-0020#6, docs/rfcs/README.md 规范落点台账]
scmini_source_confirmed: medium
evidence_confidence: high
---

## 1. 一句话结论

- **Q1（冲突）**：7 条，根因是同一件事——**码位的身份由代码与消息文本单方面决定**。作者可见的码表产物 `scc codes` 少印 13 个已注册码；18 个码在 `patterns/registry/*.yaml` 里对作者承诺、在码表里标 `active`，但全仓没有任何抛出点；spec/06 §7.1 的 provenance MUST 已无任何测试仲裁（原测试随 S3d 删除，v2 TIR golden 逐条无 source ref）；`CONF-001`/`PROC-002` 两个规范码走的是非结构化通道。
- **Q2（规范空白）**：**诊断码体系整体处于「无立法」状态**。`spec/06` §5.3 是一张**没有 MUST、没有闭集声明、没有子段规则、没有号位分配纪律**的六行表；现行的「命名空间固定为 7+1」「⛔不填空号」「一码一条件」「reserved/active 不得混淆」全部来自 `code-mapping.md` §1/§3.3/§5 与 D-44/D-46。符合性侧同样：T0/T1/T2 分层、`verify:`/`runtime:` 委托、extension manifest 的 14 个断言键、闭集覆盖闸门、once 写入与 ABI golden **在 `spec/` 与 `docs/rfcs/` 零条款**。

---

## 2. 能力清单与立法映射

| 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|
| 诊断命名空间集合（9 族） | `Namespace`（codes.go:9-23）；`namespaces`（codes_lockstep_test.go:22-24） | 父项目 6 族 + 迁入 3 族 | spec/06 §5.3（仅 6 行表，无 MUST、无闭集声明） | **GAP-1** |
| `PRES` 命名空间 | `NamespacePresentation`（codes.go:16）；45 个 `PRES-*` | sc-mini `PRES-*` 66 码迁入 | **无任何文档批准**（ADR-0001 §15.1 只批 `WIRE`） | **GAP-1 / STALE-2** |
| `I18N` 命名空间 | `NamespaceI18N`（codes.go:22）；13 码 | RFC-0007 §11.9 裁定 | RFC-0007（accepted，台账标「双源，待收口」，§11 阶段 B 未派） | **GAP-1** |
| 子段 / 中缀命名规则 | `KERN-REL-001`、`PAT-VAL-*`、`PAT-RPT-*`、`PRES-PROJ-*`、`EXPR-PROJ-*`、`-WARN-` 中缀 | 映射表 + Go | **无** | **GAP-2** |
| 号位分配纪律（3 位、不填空号、不重编号） | code-mapping.md §3.3「⛔ 不填 `PRES-014/021/067`」 | S2a + D-44/D-46 | **无**（spec/08 §4.1 未把码表变更列为需 RFC） | **GAP-2** |
| reserved / active 双态 | `Status`（codes.go:25-36）；180 active / 13 reserved | S2a | code-drift-resolution.md:29 判据；**spec/RFC 无** | **GAP-3** |
| `scc codes` 码表产物 | `scc codes`（cmd/scc/main.go:182）；`CodeTable`（registry.go:38） | 父项目原生 | **无**（spec 未界定作者面 CLI） | **CONF-1 / GAP-10** |
| registry `diagnostics:` 块 | `patterns/registry/*.yaml` 顶层键（28 个文件） | 迁入后父项目格式 | **无**（spec/03 未定义该键；无代码读取） | **CONF-2** |
| PROC 码族 | `PROC-001..004`（spec/06 §5.3:106-109） | 父项目原生 | spec/06 §5.3 逐条 Condition+severity | **OK**（001/002/004 相符）；`PROC-003` **CONF-3**；`PROC-005`（codes.go:247）**GAP-2** |
| 码位从错误文本提取 | `passDiagnostic` + `passDiagnosticCode`（compile.go:579-590） | 父项目原生 | **无** | **CONF-6** |
| `CONF-001/002` 码 | spec/07 §7:151-152；`confError`（runner.go:1424） | 父项目原生 | spec/07 §7 有，但 §5.3 无 `CONF` 前缀 | **CONF-5 / STALE-2** |
| `DEPR-001` 建议码 | spec/08 §5:123 | 父项目原生 | 仅建议句，全仓零命中 | **STALE-3** |
| 锁步闸门（双向） | `TestEveryCodeLiteralIsRegistered`、`TestNoSpecClauseIsRegistered` | 父项目原生（S2a） | **无**条款要求「码必须在码表登记」 | **OK**（机制在，立法缺，并入 GAP-2） |
| 分层符合性 T0/T1/T2 | `t1.target_verify.*` / `t2.behavior.*`（targetlayer.go:170,269）；`conformance/targets.yaml` | T12a（sc-mini run.sh 机制迁入） | **无**（spec/07 §4.3 只有 4 类测试类型） | **GAP-4** |
| target 自declare `verify:` / `runtime:` | `templates/*/target.yaml`；`SkippedCheck`（targetlayer.go:33-36） | T12a | **无** | **GAP-4** |
| skipped ≠ pass / required 零 skipped | runner 判定 + 00-decisions.md §11 第 5 条 | T12a | **无** | **GAP-4** |
| extension manifest schema | `version/extension/tests/type/status/pipeline/base/patches/expect_codes/absent_codes/exactly_codes/expect_no_publish`（negativepatch.go:38-131）+ 14 个 `expect_*/absent_*` 键 | T0/T12a | spec/07 §4.2 只给目录树，无字段 | **GAP-5** |
| `negative_patch` 按 error 计数 | `hasDiagnosticCode`（negativepatch.go:689-703,736） | T0 | **无**；code-mapping.md §3.3 自认 info 级不可断言 | **GAP-6** |
| `exactly_codes` / `absent_codes` | negativepatch.go:52-58 | D-13 / D-17 裁定 + Go | **无** | **GAP-5** |
| 闭集覆盖闸门 | `ClosedSet`/`CheckV2ClosedSetCoverage`（closedset.go:16-40） | T0（父项目新增，sc-mini 无对应） | **无** | **GAP-7** |
| once 写入 / staging 所有权 | `Writer.WriteOnce`（emit.go:38-46）；`.scc-manifest.json`（manifest.go）；`written_once`/`preserved` | sc-mini `once` 机制迁入 | RFC-0019 §5/§8（accepted 未吸收）、RFC-0007:285；**spec 零** | **GAP-8** |
| `once: true` / `abi:` 作者键 | `templates/*/overlays/registry.yaml:32-42`；`Once`/`Abi`（overlay_registry.go:43、render/v2/registry.go:96） | T12a + S5-B | **无** | **GAP-8** |
| once-ABI golden 闸门 | `ExtractOnceAbi`（render/v2/onceabi.go:62）、`normalizeOnceAbi`（onceabi.go:30） | T12a | **无** | **GAP-8** |
| T2 scenario 断言闭集 | `literal/regex/exists/absent`（scenario.go:26-33）；derived smoke（derived.go:14-33） | T12a | **无** | **GAP-9** |
| diagnostics golden 比较 | `compareDiagnosticsFile`（runner.go:1186-1213） | 父项目原生 | spec/06 §4:74「顺序 MAY 不同」 | **CONF-7** |
| 作者面 CLI（9 子命令 + 3 二进制） | `compile/validate/normalize/actions/analytics/i18n/codes/version/conformance`；`cmd/decisionfmt`、`agui-emit`、`sra-golden` | 混合 | spec/07:103 与 appendix-b:238 只提 `scc conformance`/`scc compile` | **GAP-10** |
| 符合性公开声明 | `buildinfo.CurrentDeclaration`（info.go:26-36）、`conformance.yaml`（`level: 2`、`extensions: [pattern.lookup, presentation.x6]`） | 父项目原生 | spec/07 §2/§5 有，但 `extensions` 语义未定义、声明由常量硬编码（info.go:8-33） | **GAP-4**（其 (4)(5) 条） |
| provenance 类型与元素命名 | `trace.SourceRef`（sourceref.go:22-26）+ 命名约定注释:15-21 | 父项目原生 | spec/06 §7.1 要求可观察映射，格式 Unspecified | **OK**（格式合规；命名约定仅注释，见 §5） |

核查为 **OK** 的 9 项（对应 `counts.OK`；§2 表的 28 行即 `capabilities_enumerated`，其中判定为 OK 的行与下列项有重叠）：`PROC-001/002/004` 与 §5.3 逐字相符；`ACT-*` 仅承载 Action Contract 合并冲突（符合 ADR-0001 D-code-3 与 code-mapping §1 第 2 条）；`KERN-013/014` reserved 登记正确；`PAT-SRCH-002` 的 `reserved` 判定与 `codes.go:183-185` 的不可达前提一致（`PAT-004` 先火），**但该先后序未独立复验**，且其码形 token 出现在 message 文本中（见 §5 第 1 条）；`ExtensionIDs` 9 项含 `targets.x6`，其清单在 `conformance/targets.yaml`（`extension: targets.x6`）而非 `extensions/` 目录，**非漂移**；`conformance/level-1/quote-to-cash/expected/` 五件套与 spec/07 §4.2 逐文件名一致；`L1-DIAG-001` 必填字段与 `diagnostic.Diagnostic` 一致；`TestNoSpecClauseIsRegistered` 的双向排除成立；once 文件不被检查侧读取（onceabi.go:19-23 自述并经代码核对成立）。

---

## 3. 冲突逐条（Q1）

**CONF-INFRA-1 · major · 作者可见码表少印 13 个已注册码**
`internal/diagnostic/registry.go:56-65` `namespaceOrder` 列出 8 个 namespace，**缺 `NamespaceI18N`**；`CodeTable()`（registry.go:38-52）按该列表过滤，故 I18N 码永不可见。实测 `go run ./cmd/scc codes` = **180 行 / `I18N` 命中 0**，而 `codeTable` 有 193 条（193−13=180，完全吻合）。规范原句：`spec/06:84`「诊断 MUST 符合 00-conventions §6」+ `spec/00-conventions.md:122`「`code`｜是｜唯一诊断码」——作者据以发现码位的唯一机器产物与唯一事实源（`code-mapping.md §5.1`「本表是唯一映射」）不同步。`registry.go:37` 注释自陈顺序取自 spec/06 §5.3，而 §5.3 根本不含 PRES/WIRE/I18N。未见于任何裁定。**收敛：改代码**（`namespaceOrder` 补全或直接遍历 `AllCodes()`），同时由 GAP-1 补立法。

**CONF-INFRA-2 · blocking · Pattern 契约向作者承诺、码表标 active，但永不抛出的 18 个码**（18 = 下文 §5 的 19 条 `active` 无站点数减去 `PROC-003`，后者由 spec 而非 registry 立法，单列为 CONF-3）
`codes.go:89-90` 自称「`patterns/registry/*.yaml` 的 `diagnostics:` 块是这些含义与级别的权威来源」；实测这些 YAML 键**没有任何代码读取**（`internal/pattern/registry.go:166-184` 只用硬编码 `PAT-001/002/004`）。下列码在码表为 `StatusActive`、在非测试 Go 中零抛出点：`PAT-VAL-002/003/004`、`PAT-VAL-WARN-001/002`（validation.yaml）、`PAT-ATTC-001..004`、`PAT-ATTC-WARN-001`（attachment.yaml）、`PAT-WB-004/005`（webhook.yaml）、`PAT-005`（notification.yaml）、`PAT-020`（crud-behaviors.yaml）、`PAT-DEPTH-001`（tree.yaml）、`PAT-DG-001`（master-detail.yaml）、`PAT-RPT-WARN-001`（reporting.yaml）、`PAT-SRCH-WARN-002`（search.yaml）。对照判据出自本仓库自己的报告：`code-drift-resolution.md:29`「**有 raiser ⇒ Active；无 raiser ⇒ 保持 Reserved**」。`codes.go:113-119` 更直白：`PAT-ATTC-*` 登记为 active 只是「so neither is unregistered」，即**明知无抛出点仍标 active**，直接违反 `code-mapping.md §5` 第 3 条「`active`/`reserved` 二者不得混淆」。上游产物（Pattern 的诊断契约）真值由 YAML 注释单方面决定 ⇒ blocking。

**CONF-INFRA-3 · major · `PROC-003` 由规范枚举立法、码表标 active、全仓零抛出**
`spec/06:108`「`PROC-003`｜warning｜Normalize 补全了缺省值（informative）」；`codes.go:241` 登记 `StatusActive`。除规范定义行与 `reports/S2a.md:243` 自己的登记行（「`PROC-003` 已登记但无调用点……保留登记，因为 spec 有定义」）外，全仓 `PROC-003` 零命中 ⇒ S2a 批次已**看见并故意放过**这一账实差，此后无任何批次或条款要求补齐。**非「未实现」而是「已声明存在却不成立」**：spec 的表格被读作「该码存在」，而实现既不产出也无法被 §5.2 聚合规则检验。与 D-1..D-46 无涉。收敛：**改文档**——若 `Normalize` 不打算申报补全，§5.3 该行应删除或降为 informative 注记；若要保留则须实现（并同步 `level-1-profile.md:172` 的「Level 1 定义或保留的诊断码」表，该表未列 `PROC-002/003`，两处清单已经不一致）。

**CONF-INFRA-4 · blocking · spec/06 §7.1 的 provenance MUST 已无任何仲裁**
`spec/06:138-146`：「Any Level 1 or Level 2 implementation that emits Target IR **MUST** attach a non-empty source reference to every derived table, column, resource, relation, endpoint, constraint, menu, page, page field/column, and API node… Missing provenance is a conformance failure. This requirement is normative.」实测 v2 Target IR golden `internal/compile/testdata/v2ir/conformance-level1-quote-to-cash/backend.ir.yaml`（1361 行）**零** provenance 字段（22 处 `source` 命中全部是字段名 `source_quote`）；`internal/tir/tir.go:24-28` 明写「tir nodes do not embed SourceRefs… may gain an optional side-car trace file… that decision lands with the first lowering batch」；`internal/conformance/traceability_test.go:13-26` 自述原 IR 测试（`TestTraceabilityMandatory` 等）在 S3d batch B 因类型删除而移除，「v2 IR SourceRef coverage is tracked separately as a follow-up」。而 `spec/appendix-a-traceability.md:109` 仍把该测试索引为 `meta.ir_traceability` 的证据。**不重开 S3-0-decisions D4**（CapIR 承载完整 trace、TIR 不内嵌已裁定），只登记：裁定未回写规范，MUST 与产物相反且闸门已删 ⇒ blocking。收敛：**改文档**（走 RFC，见 GAP-1 的 §4.1(5) 依据），把 §7.1 的可观察映射落点显式限定到 CapIR + `diagnostics.json`，或对 v2 TIR 设定期限旁挂 side-car 并补闸门。

**CONF-INFRA-5 · major · spec 定义的 `CONF-001` 走非结构化通道**
`spec/07:151`「`CONF-001`｜error｜实现声称 Level N 但未通过 level-N 套件」。实现：`internal/conformance/runner.go:1424-1426` `confError()` 返回 `fmt.Errorf("CONF-001 %s: %w", …)`——不是 `diagnostic.Diagnostic`，无 severity、无 location，也不在 `codeTable`（`CONF` 前缀不在 `codes_lockstep_test.go:22-24` 的 `namespaces`，锁步测试因此看不见它），`scc codes` 亦不印。`CONF-002`（`spec/07:152`）**零实现**。对照 `spec/06:84`「诊断 MUST 符合 00-conventions §6」与 `spec/00-conventions.md:119-126` 的必填字段表 ⇒ 同一码位有两份互不相容的承载形态。收敛：注册进码表并结构化，或在 spec 中把 `CONF-*` 明确定义为「runner 退出消息前缀、非诊断码」。

**CONF-INFRA-6 · major · 诊断码身份由错误消息文本决定；`PROC-002` 成为兜底码**
`internal/compile/compile.go:579-590` `passDiagnostic`：用 `passDiagnosticCode = regexp.MustCompile(\`\(([A-Z][A-Z0-9-]+)\)\`)` 从 pass 错误**消息正文的最后一个括号**里取码位，取不到就回落 `PROC-002`（compile.go:582）。调用点 `compile.go:570`：仅当 `diagnostic.FromError(err)` 返回空（即 pass 抛的是裸 `fmt.Errorf`）时才走这条通道。实测非测试 Go 里有 12+ 个码以 `(CODE)` 形式嵌在消息文本中（`CAP-003/011/014..024`、`ACT-002`、`PAT-SRCH-002`）；这些码**多数同时**有结构化抛点（如 `internal/bir/actions.go:90` 的 `add("CAP-003", …)`），故本条不是「唯一路径」问题，而是**同一码位可经两条形态不同、校验强度不同的通道发布**：结构化通道受锁步测试保护，文本通道不受任何条款约束，且 `(PAT-SRCH-002)`（`internal/pattern/search.go:94`）是一个 `reserved` 码——若其分支可达，一个「尚无实现」的码会被文本通道直接发布为 error 级诊断，与 GAP-3 的状态语义冲突。而 `spec/06:107` 给 `PROC-002` 的 Condition 是「Pass 管线配置无效」，实现却把它当**所有 pass 失败的兜底码**。⇒ 码位与 condition 的一一对应（本域最核心的语义契约）由 Go 的文本约定单方面决定。收敛：改代码（pass 错误必须携带结构化 Code；兜底码另立并注明 condition）+ GAP-2/GAP-3 立法。

**CONF-INFRA-7 · major · diagnostics golden 把「顺序」变成符合性判据**
`internal/conformance/runner.go:1195-1202` `compareDiagnosticsFile` 先比条数，再按**下标逐位**比较 `code/severity`（`expected[i]` vs `got[i]`）。而 `spec/06:74`「Diagnostics 集合相同（**顺序 MAY 不同**）」、`spec/07:113`「Well-formedness｜输入 BIR → 期望 error/warning **集合**」，且 `spec/06:92` 只要求同一 location 多条「SHOULD 合并展示」。叠加 `spec/07:78`「golden 测试套件才是仲裁者」，参考套件事实上把未被规范许可的顺序差异判为不符合。未实跑（本域静态取证；D-13/D-17 的 A/B 记录可复现其严格性）。收敛：改文档（把「顺序 MAY 不同」限定为 determinism 语境，golden 另行声明顺序规范）或改闸门为集合比较 + 显式排序。

---

## 4. 规范空白与勘误逐条（Q2）

**GAP-INFRA-1 · blocking · 命名空间闭集与扩族准入无条款**
现状：`spec/06` §5.3（96-102 行）是无模态词的六行表；`code-mapping.md:24`（§1 第 1 条）却写「父项目命名空间**固定**为 `KERN / PAT / EXPR / CAP / ACT / PROC / PRES`（`spec/06` §5.3），加 `WIRE`」——**§5.3 无 PRES 行**，该括注是虚假授权（见 STALE-2）；同一条把集合判为闭集（「本表不引入 …前缀」），而同一文件的 §4.15（426 行）把 sc-mini `I18N-*` 落在**该闭集之外**的 `I18N-*` 上，账本自相矛盾。`PRES` 从未被任何 RFC/ADR 批准（ADR-0001 §15.1 只批 `WIRE`，line 1577-1588；I18N 由 RFC-0007 §11.9 批准但阶段 B 未派，appendix-b:119）。`spec/08` §4.1（71-78 行）的「必须走 RFC」清单不含「新增命名空间 / 分配码位」，故扩族在程序上无人审批；Go 侧 `codes_lockstep_test.go:22-24` 的 9 族列表是现行**唯一**闭集执法点。旁证这类「以 planning 报告为账本」不可靠：`reports/S2a.md:242` 记「父项目当前**一个 `CAP-*` 码都没发出**」，而今天 `CAP-003` 有结构化抛点（`internal/bir/actions.go:90`）、`CAP-011`/`CAP-024`/`ACT-002` 亦各有非测试站点。落点：**新 RFC-0024《诊断码命名空间与号位分配纪律》**，正文写入 `spec/06` §5.3。最小 MUST：(1) §5.3 的前缀集合**必须**声明为闭集，未列前缀**禁止**出现在 `codeTable`；(2) 新增命名空间**必须**走 RFC 并回写 §5.3，`spec/` 正文**必须**是该集合的唯一现行法律（`spec/08` §4.2 的 Normative landing 同样适用）；(3) 每个码**必须**登记 namespace、severity、condition 与状态四元组，且 condition **必须**逐字出现在规范或 registry 之一，二者不同时以 `spec/` 为准；(4) `scc codes` 之类机器产物**必须**覆盖 `codeTable` 全集（**禁止**按 namespace 白名单过滤）；(5) `CONF-*`/`DEPR-*` 等 `spec/` 自用前缀**必须**在 §5.3 内自洽。

**GAP-INFRA-2 · major · 子段/中缀命名规则与号位分配纪律只有映射表在立法**
现状：`KERN-REL-001`、`PAT-VAL-*`、`PAT-RPT-*`、`PAT-RPT-WARN-001`、`EXPR-PROJ-*`、`PRES-PROJ-*` 的两段/三段式与「`-WARN-` 中缀表 warning 级」是事实约定，唯一成文处是 `code-mapping.md §1/§4.x` 与 D-44「⛔ 不填空号」、D-46「不填 `I18N-001/007`、不复用 `I18N-010`」；`PROC-005`（codes.go:247）、`PAT-ATT`/`PAT-ATTC` 双拼写（codes.go:113-127）与 `PAT-SRCH-002` 出现在 message 里都是该纪律缺失的直接代价。spec 侧还有一处**加重**：`level-1-profile.md:170-190` 与 `spec/06:104-109` 各持一份码位条件表且已不一致（Profile 未列 `PROC-002/003`；`KERN-005` 在 Profile 是「presentation hint 非法**或重复**」，在 codes.go:59 只剩「references an unknown field」）。落点：RFC-0024（同上）+ `spec/06` §5.3 新增小节。最小 MUST：(1) 码位格式**必须**为 `<NAMESPACE>[-<SUBSEGMENT>…]-<NNN>`，子段词表**必须**枚举；(2) 序号**必须**三位零填充、同一子段内单调分配，**禁止**回收已作废号位；(3) 一个码**必须**只对应一个可判定的 condition；同一码承载多条件时（D-45 已承认 `PRES-073` 三态合用一号）**必须**在规范中显式许可并说明作者如何区分；(4) **禁止**把 severity 编进码位（`-WARN-` 中缀）**或**同时允许两者而不校验一致性；(5) `spec/` 与 Level Profile 的两份码位条件表**必须**收口为一份。

**GAP-INFRA-3 · major · reserved / active 双态无条款**
`codes.go:25-36` 定义两态，判据在 `code-drift-resolution.md:29`，纪律在 `code-mapping.md:458`（§5 第 3 条「二者不得混淆」）——**`spec/` 与 `docs/rfcs/` 均无对应条款**；`spec/06` §5.3 的表根本没有 status 维度。另有术语撞车：`level-1-profile.md:170`「Level 1 定义或**保留**的诊断码」用「保留」指「本 Level 归此码族所有」，与码表 `reserved`（尚未实现）是两个意思。落点：RFC-0024 + `spec/07` §4。最小 MUST：(1) `reserved` 码**禁止**成为任何 Level 的符合性要求；(2) 每个 `active` 码**必须**存在可定位的抛出点，闸门**必须**双向校验（现仅 Go 字面量单向，见 CONF-2/CONF-6）；(3) 作者可见的码表**必须**逐码标注状态；(4) Profile 中「保留」一词**必须**改写到不与码表状态混用的表述。

**GAP-INFRA-4 · blocking · 分层符合性模型（T0/T1/T2 + `verify:`/`runtime:`）零立法**
`spec/07` §4.2 只画目录树、§4.3 只列 Well-formedness/Expansion/Projection/Determinism 四类；实际体系是三层：T0（target 无关，含补丁负例与闭集覆盖）、T1 `verify:`、T2 `runtime:` + scenarios，见 `targetlayer.go:23-33`（「the runner executes and judges, the *target* declares… nothing in this package names a language tool」）、`conformance/targets.yaml:1-16`、`SkippedCheck`（targetlayer.go:33）。**符合性级别到底由哪些闸门构成、skip 如何计入、Level 声明与 `buildinfo.ConformanceLevel = 2`（info.go:8）是否被校验**，全部只有 Go + T12a 任务文件在说。落点：**`spec/07` §4 新增 §4.4「分层符合性与 target 委托」**（或 RFC-0025《分层符合性套件》）。最小 MUST：(1) 实现**必须**声明其 T1/T2 检查由 target 清单提供，编译器侧**禁止**内嵌语言工具链命令；(2) 工具链缺失的检查**必须**记为 skipped，**禁止**记为 pass 或静默丢弃；(3) 声称达到某 Level 时，被标 `required` 的检查 skipped 数**必须**为零；(4) `conformance.extensions`（能力扩展）与 `conformance/extensions/*.x6`（检查套件）**必须**是两个不同术语，二选一改名；(5) Level 声明**必须**由套件结果推导，**禁止**由常量单方面决定。

**GAP-INFRA-5 · major · extension manifest 的字段与断言语义无条款**
`negativepatch.go:38-131` 定义 `version/extension/tests`，条目含 `id/type/status/pipeline/base/patches/op/path/value`、`expect_codes/absent_codes/exactly_codes/expect_no_publish` 及 `absent_resource_fields`、`expect_field_authorizations`、`absent_page_columns`、`expect_backend_artifact_contains`、`expect_entity_read_keys`、`expect_projection_view_modes`、`expect_write_rejected_fields` 等 14 个断言键；`type` 闭集 `generated_target|negative|negative_patch|positive_patch`（同文件 21-26 行）。`spec/07` §4.2 未定义任何字段，`spec/07` §4.3 也无「补丁型用例」概念。补充事实：`Status` 字段被解码但**从不被读取**（negativepatch.go:44；无消费点），146 处清单写 `status: pass`——一个无人执行、语义未定义的自述字段，正对 `spec/07:78`「MUST 依赖可执行测试，而非 implementer 自述」。落点：`spec/07` §4.2 增补清单模式规范。最小 MUST：(1) manifest 字段与 `type`/`op` **必须**声明为闭集，未知值**必须**判为清单错误而非忽略；(2) `expect_codes` **必须**为包含语义、`absent_codes` 为排除、`exactly_codes` 为计数，三者语义**必须**成文；(3) **禁止**保留无消费方的自述字段，或**必须**明写其为 informative；(4) `patches.path` **必须**声明为 JSON Pointer 且**必须**说明基线样本的解析根。

**GAP-INFRA-6 · major · severity 与符合性判定的关系无条款**
`spec/00-conventions.md:119-137` 定义三态 `error|warning|info`；`spec/06` §5.2 只给 error/warning 两条聚合规则，**info 级在符合性中的作用零条款**。实测：`negative_patch` 的 present/absent/exactly 三种断言一律按 error 级计数（`negativepatch.go:689-703,736`，注释「the same code space expect_codes and absent_codes speak」），于是 `code-mapping.md §3.3` 自认「限制 4 是 **info**，不是拒绝，因此**无法**用 `negative_patch` 断言」，为 `PRES-070` 另找机制。⇒ 「info/warning 级诊断能否成为符合性证据」由 Go 单方面决定，并反过来驱动了码位分配（D-44）。落点：`spec/06` §5.2 + `spec/07` §4.3。最小 MUST：(1) 每条断言**必须**声明其计数所用的 severity 域；(2) `info` 级**必须**可被某种断言形态（存在性/计数）检验，或**必须**在 `spec/00` §6 明写 info 不参与符合性；(3) 码的 severity 与规范声明的 severity 冲突时**必须**以 `spec/` 为准；(4) 同一 location 多条诊断的合并（§5.2 SHOULD）**必须**说明与计数型断言的关系。

**GAP-INFRA-7 · minor · 闭集覆盖闸门无条款**
`closedset.go:16-40`：`ClosedSet{Values, Inject}`，逐个注入后比较产物树，「a value that renders identically to its neighbours is accepted by the compiler but indistinguishable in the output」⇒ 判失败。该「声明面可写、产出面无差」的闸门在 `spec/` 与 `docs/rfcs/` 零命中（仅 ADR-0001:805 登记为 T0 交付）。落点：`spec/07` §4.3 增列第五种测试类型（可名 Closed-set coverage）。最小 MUST：(1) 任何作者可声明的闭集值**必须**能改变可观察产物，否则**禁止**入库；(2) 该检查**必须**在 target 无关层执行；(3) 相邻值不可区分**必须**判为符合性失败。

**GAP-INFRA-8 · major · once 写入、staging 所有权与 once-ABI golden 无条款**
作者可见面：`templates/*/overlays/registry.yaml:32-42` 的 `once: true` + `abi: {service_signature: "*"}`（`Once` 键 overlay_registry.go:43、`Abi` 键 render/v2/registry.go:96，且 registry.go:226 校验 `abi` 只能在 `once` 上声明）；产物侧：`Writer.WriteOnce`（emit.go:38-46，存在即 `Preserved`）、`.scc-manifest.json` 所有权记录（`outputManifestName`，internal/compile/manifest.go:18）的 `written_once`/`preserved`与「manifest 外且非 once 的文件在发布时清除」；ABI 侧：`ExtractOnceAbi`（render/v2/onceabi.go:62）+ `normalizeOnceAbi`（conformance/onceabi.go:30）比对 golden。检索结果：`spec/` 对 `once`/`abi` 零条款；RFC-0019:178 有 `written_once` 但该 RFC 在台账为「**accepted 未吸收**」（docs/rfcs/README.md:69）；RFC-0007:285 只在表格里提 once；D-33 只裁「不加版本戳、不加 `--force-skill`」，未裁机制本身。**「编译器写进开发者目录的文件归谁、编译器能否再覆盖、开发者代码依赖的 IR 子集由谁钉住」是本次迁入里对下游影响最大的能力，目前唯一事实来源是 Go。** 落点：新 RFC-0026《产物所有权与 once 契约》+ `spec/06` §2.2 Render 段或 `spec/07` §4 增节。最小 MUST：(1) 每次编译**必须**输出机器可读的所有权清单，且清单外的文件在发布时**必须**被清除；(2) `once` 文件**禁止**被后续构建覆盖，其内容**必须**归属开发者；(3) 声明 `abi` 的 once overlay **必须**由 IR 侧提取的子集 golden 保护，子集漂移**必须**判为符合性失败；(4) `abi` 的 kind 集合**必须**是闭集（render/v2/onceabi.go:104 已如此判，**必须**成文）；(5) golden 的期望来源**必须**是 IR 而非 once 文件自身（onceabi.go:19-23 的自证禁止**必须**立法）。

**GAP-INFRA-9 · minor · T2 scenario 与 derived smoke 的断言闭集无条款**
`scenario.go:26-33`（`literal`/`{regex}`/`{exists}`/`{absent}`，并说明 `{absent: true}` 是承载「裁剪字段消失」断言的那一条）与 `derived.go:14-33`（从 wire contract 的 ListKeys/GetKeys 与 TIR 必写参数派生 seed/读/缺参拒绝/裁剪回显四类检查，「The expectations come from the artifacts derived independently of the HTTP stack under test」）。`spec/` 与 `docs/rfcs/` 检索 `scenario` 零命中。落点：`spec/07` §4.4（新节，与 GAP-4 同处）。最小 MUST：(1) scenario **必须**与 target 无关、**禁止**指名框架或工具链；(2) 断言值形态**必须**为上述闭集；(3) 预期**必须**来自与被测实现无关的派生产物；(4) 缺参拒绝**必须**在授权满足之后判定（derived.go:24-26 的理由**必须**成文）。

**GAP-INFRA-10 · minor · 作者面 CLI 集合未被任何规范界定**
`spec/` 内只出现 `scc conformance`（spec/07:103、level-1-profile:207）与 `scc compile`（appendix-b:238）；实际 `cmd/scc/main.go:26-188` 注册 9 个子命令（`compile/validate/normalize/actions/analytics/i18n/codes/version/conformance`），另有 `cmd/decisionfmt`、`cmd/agui-emit`、`cmd/sra-golden` 三个独立二进制；`internal/decisionbrief/decisionbrief.go:1-6` 的七段契约属仓库治理（AGENTS-02 §6.1），非 sc-mini 迁入能力。`scc codes`/`scc analytics`/`scc i18n scaffold` 的输出形态目前是 CLI 帮助文本 + Go 实现。落点：`spec/README.md` §2 或 `spec/07` §4 增「参考实现入口」小节。最小 MUST：(1) 规范**必须**声明 CLI 是否属作者面契约（若声明为否，GAP 关闭并记录）；(2) 被 Profile 引用的入口（`scc conformance`）**必须**规定其参数与退出码语义；(3) 机器产物类子命令（`scc codes`）**必须**满足 GAP-1 第 (4) 条完备性。

**STALE-INFRA-1 · major · `spec/07` §4.2 描述的 level-2 manifest 字段形态不存在**
`spec/07:97`：`manifest.yaml  # source_model + source_ir (normalized)`。实际 `conformance/level-2/quote-to-cash/manifest.yaml:1-8` 为 `version/level/case/spec_version/status/profile/tests` + `excluded`，无 `source_model`/`source_ir`。同一文档 §4.2 的 level-1 树则**逐文件命中**（expected 下五件齐全），故这是局部陈旧。收敛：勘误 §4.2，改为描述实际字段并声明 `level`/`status` 的取值闭集。

**STALE-INFRA-2 · minor · `spec/06` §5.3 与 `spec/` 自身及映射表的授权关系三处错位**
(1) `code-mapping.md §1` 第 1 条把 `PRES` 归给 §5.3（§5.3 无此行）；(2) `spec/07:151-152` 用 `CONF-*`、`spec/08:123` 建议 `DEPR-001`，两者都不在 §5.3；(3) `spec/06:136` 把 `PROC-TRACE-001` 当**条款号**使用，而它形似码位、且被 `code-mapping.md §5` 第 4 条专门排除——文档未声明该排除规则。收敛：§5.3 改写时一并把条款号前缀格式（`L1-*`/`L2-*`/`<章>-TRACE-*`）与诊断码前缀分节列出。

**STALE-INFRA-3 · minor · `DEPR-001` 是被登记却不存在的码位**
`spec/08:123`「弃用诊断码建议：`DEPR-001`（warning）」；全仓（Go、registry YAML、conformance 清单、golden）零命中，`DEPR` 亦不在 `codes_lockstep_test.go:22-24`。规范正文因此「立法了一个不存在的码位」。收敛：注册为 `reserved` 或删该行并把弃用提示改挂到已有码族。

**STALE-INFRA-4 · minor · `spec/appendix-a` 索引的 provenance 证据已被缩窄**
`appendix-a:109` 以 `internal/conformance/traceability_test.go` 作为 `PROC-TRACE-001` 的证据行；该测试今天的覆盖面见 §3 CONF-INFRA-4 引文（只查诊断，IR 部分已随 S3d 删除）。即使 appendix 属 informative，也**必须**勘误，否则汇总轮会把它当成已覆盖。

---

## 5. 未取证与残余不确定性

1. **码表账实差的取证口径**：本轮用「非测试 Go 源文件中出现该码字面量（已剥离行注释）」作为 raiser 代理，`find internal cmd -name '*.go' ! -name '*_test.go'` + `grep -oE '[A-Z][A-Z0-9]*(-[A-Z0-9]+)*-[0-9]{3}'`，得码表 **193 条 = 180 `active` + 13 `reserved`**、**19 条 `active` 无任何非测试站点**（CONF-2 的 18 条 + CONF-3 的 `PROC-003`）；`reserved` 侧按「整串字面量」口径为 0 条有站点，但按「剥注释后的码形 token」口径有 **1 条**——`PAT-SRCH-002` 出现在 `internal/pattern/search.go:94` 的 message 文本里，可经 `passDiagnostic` 的文本通道发布（CONF-6），故 §2 把该行的 `reserved` 判定标注为「按 codes.go:183-185 的不可达前提成立，未独立复验 `PAT-004` 的先后序」。注：`scc codes` 实印 180 行与 `active` 恰为 180 条是**巧合**——两个集合不同（印出的含 11 条非 I18N 的 reserved，漏掉 11 条 I18N 的 active）。**误差方向**：`passDiagnostic` 从 message 取码（CONF-6）意味着「字面量在 message 里」也算真抛出，本报告已把这类计入「有站点」，故 19 条是**保守下界**；反向误报可能来自常量表/拼接构造，已对 6 条代表逐条 `grep` 复核（PAT-VAL-002、PAT-005、PAT-WB-004、PAT-DEPTH-001、PAT-RPT-WARN-001 确证零站点）。**未做逐码全量核对**：`code-mapping.md` 459 行 233 码的逐行对齐、`codes.go` 193 条的逐条 condition 比对均不在本轮范围，族级抽查覆盖 `PAT-VAL/PAT-ATTC/PAT-WB/PAT-RPT-WARN/PROC/KERN/CONF/DEPR/I18N` 共 9 族（约 I18N 13 + PROC 5 + PAT 未抛出 18 + ACT 2 + KERN reserved 2 条精查，其余以族为单位抽样），估计全量核对会再发现同型 drift（`code-drift-resolution.md` 第六批已登记 `WRN-003`/`PAT-RPT-WARN-002` 同类未处置项，可作下界参考）。
2. **实跑面**：仅实跑 `go run ./cmd/scc codes`（180 行、I18N 0，CONF-1 的依据）。**未跑** `scc conformance`、`targets.x6`、任何 `go test`（含 `./internal/diagnostic/...`），故 D-13/D-17 记录的「absent_codes/exactly_codes 共享 runner 路径无语料经过」只作引用性事实，未复验；CONF-7（顺序敏感）为**纯静态取证，未实跑**。
3. **`compareDiagnosticsFile` 的严格程度**已核到源码（条数 + 下标 + code/severity/location/message），但未确认存在多少 golden 实际依赖顺序、也未跑变异验证；`diagnostics-comparison-audit.md` §3 自认弱比较是「历史遗留」并已收紧，本轮据此判 CONF-7 的严重度为 major 而非 blocking。
4. **`buildinfo` 的 extensions 声明**（`info.go:33` 硬编码 `pattern.lookup` + `presentation.x6`）与 `spec/07` §5「MUST 在 `conformance.extensions` 中列出名空间与文档链接」的关系未立案：`presentation.x6` 是检查套件 ID（`conformance/extensions.go:5-15`）而非能力名空间，该术语混用的后果取决于 GAP-4 第 (4) 条如何裁定，故并入 GAP-4，不另计 CONF。
5. **未取证项**：`conformance/goldens/` 与 `conformance/level-3/` 的内容；`internal/conformance/layout_x6.go`、`action_vocab.go`、`agui_e2e_test.go` 的清单机制细节；`spec/appendix-b` X6/X8 段对 conformance 的全部引用；`internal/sra/golden/runner.go`（`cmd/sra-golden`）的能力面；`spec/02-kernel.md:365` 那句「`scc conformance` 全绿也与它无关」的完整上下文。
6. **sc-mini 回查**：本轮只以映射表与 ADR-0001 转述的 sc-mini 事实为据（233 码、`internal/diagnostics/diagnostics.go`），未打开 `/Users/edo/Projects/sc-mini` 逐码验证 ⇒ `scmini_source_confirmed: medium`。
7. **交叉核对**（不重复立案）：`PAT-RPT-WARN-002` 未注册 → CAP-REPORT-ANALYTICS；`PAT-RPT-028` 实为 active → 同份；`PRES-015`/`PAT-REG-012` 实现缺失 → CAP-PRESENT/CAP-REL-PATTERNS；`CAP-023` 零立法 → CAP-ACT-SVC；`KERN-*` 账实差与 `KERN-009` 兜底码 → CAP-KERN-TYPES（与本域 CONF-2 同型但不同族：KERN-009 有抛出点，PAT-ATTC-* 没有，故不重复）。D-45 承认的「一码三态」（`PRES-073`）已作为 GAP-2 第 (3) 条的证据引用。

跨域 pointers（不立案）：target 词汇项与 `target.yaml` 治理（`verify:`/`runtime:` 的字段形状、方言声明）→ 并行 CAP-TARGET-INFRA 域，本域只主张「T1/T2 分层与 skip/required 闸门须立法」；`WIRE-*`/`PRES-*` 各码的**语义**是否与各自域规范相符 → CAP-PERM / CAP-PRESENT / CAP-REPORT-ANALYTICS，本域只主张**码位与命名空间**的账实与立法；`scc analytics`/`scc actions` 的输出内容 → 对应产物域，本域只主张 CLI 集合未被界定（GAP-10）。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
