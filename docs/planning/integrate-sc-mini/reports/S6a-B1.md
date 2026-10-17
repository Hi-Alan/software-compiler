# S6a-B1 报告：Presentation 与 Interaction（批次 1 · interact）

- **工作树**：`integrate/sc-mini`（`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`）
- **基线**：`a85db84`
- **日期**：2026-10-16（第一版）+ 同日 D-44 补充
- **开工令**：第一版 = D-43；本补充 = **D-44**
- **未提交**（未 `git add`、未 `git commit`；未用 `git add -A`）

> ⚠️ **本文件已按 D-44 修订。** 第一版写于 D-44 之前，其 §1 结论、§4（Q1/Q4 号位）与 §6（advisory 四条限制的码）当时按「Q1 缺号停住、Q4 自决用 `PRES-001`」记录。D-44 指定号位后，这三处**已重写**；§3 改名、§5 声明面、§7 管线、§8 产物四节的**事实未变**（只在括号里更新了码号）。第一版的历史结论不再作为现状引用。

---

## 1. 一句话结论

批次 1 的五件事全部落地，五件事的验收全部通过。**D-44 的两个缺号已闭合**：Q4 用映射表已有的 `PRES-023`，Q1 用新开的 `PRES-070`（info），advisory 三条 error 分别是 `PRES-071`/`072`/`073`。五个码全部注册并全部**有抛出点（Active）**；`PRES-014`/`021`/`067` 与 `KERN-023/024/025` **未注册**。

**另外发现三处与本次授权无关、但影响本批次证据强度的既有问题**（§8 分级登记，未擅自处理）：

| 级别 | 发现 |
|---|---|
| 🔴 | `interact.x6` 的 **T0 positive 用例从未被执行**（`runInteractX6` 只跑 `negative_patch`）；接线后立即暴露**基础样本本身编译不过**（`total >= amount` 是序关系 → `PRES-048`）。二者互为因果，须 owner 裁。 |
| 🔴 | `patterns/interaction/conditional-reveal.yaml` 的 `condition` **仍未改为 `binding`**（D-37 对 S6a-A Q2 的裁决）。 |
| ⚠️ | `theory/INTERACTION.md:629` 仍写「该 info 级诊断码**尚未分配**」（已被 D-44 推翻）。 |

---

## 2. 五条诊断码的落地（D-44）

| 号 | 级别 | 语义（写入 `codes.go` 的 `Meaning`） | 注册位置 | 抛出点 | 状态 |
|---|---|---|---|---|---|
| `PRES-023` | error | a business-layer pattern cannot be applied to a presentation view（视图声明归业务层的 Kind：`derived`/`cascading-select`/`default-value`） | `internal/diagnostic/codes.go:284` | `internal/presentation/interact.go:267`（`validateRelation`） | **Active**（有抛出点） |
| `PRES-070` | **info** | an advisory relation takes effect on the client only; the server enforces no corresponding rule | `codes.go:285` | `interact.go:228`（`ExpandInteractions`，每条被接受的 advisory 一条） | **Active** |
| `PRES-071` | error | an advisory effect is outside the tighten-only set (`require`/`readonly`/`disable`/`confirm`)，会放宽或解除一条 BIR 约束 | `codes.go:286` | `interact.go:444`（`validateAdvisoryRelation`） | **Active** |
| `PRES-072` | error | an advisory effect would make a BIR-required field unfillable（渲染成只读/失效） | `codes.go:287` | `interact.go:464` | **Active** |
| `PRES-073` | error | an advisory `when` is absent, is not a closed-set predicate, or reads a field the view does not declare | `codes.go:288` | `interact.go:452`（缺失）+ `interact.go:495`（`checkSlotsAndCondition`，形态与字段两半） | **Active** |

**Status 判定口径**（照 `codes.go` 头部自述）：`Active` = 有调用点会抛它；`Reserved` = 号位与含义已定但无人抛。本批五个号**全部有抛出点**，故全部 `Active`——没有 `Reserved`。

**未注册**：`PRES-014`/`PRES-021`/`PRES-067` 的空号**原样留空**（⛔ 不为号段连续补位）；`KERN-023`/`024`/`025` 不注册。`⛔` 未挪用 `EXPR-PROJ-002` 承担 advisory 诊断。

---

## 3. 相对第一版改了什么（逐条）

| 事项 | 第一版 | 现在 | 依据 |
|---|---|---|---|
| Q4 归业务层 Kind 的报错码 | `PRES-001`（标 `[自决]`） | **`PRES-023`** | D-44 §1 |
| Q1 advisory 的 info 诊断 | **停住**（无号 → 静默生效） | **接线 `PRES-070`**，每条 advisory 一条 | D-44 §2 |
| 限制 1（只能收紧） | `PRES-001` | **`PRES-071`** | D-44 §3 |
| 限制 2（不得隐藏必填） | `PRES-001` | **`PRES-072`** | D-44 §3 |
| 限制 3（`when` 闭集 + 视图内） | `PAT-VAL-020`（形态）/ `PRES-002`（字段） | **`PRES-073`（两半合用一号）** | D-44 §3 |

### 3.1 三条**没有**改、理由必须写下来（避免「改了五条，其余悄悄跟着变」的误读）

第一版把若干**其它**拒绝挤在 `PRES-001` 上。D-44 未授权动它们，且它们不是 D-44 点名的三/四条限制，故**原样保留 `PRES-001`**：

1. **advisory 不得带 `binding`**（`interact.go:432` 前）——它不是 §2.3.3 四条限制之一，是通道的定义性拒绝（带 binding 说明作者以为服务端会执行）。它属「声明形态错」，`PRES-001` 已在用。
2. **`submit` 目标只允许 advisory + `confirm`**（`interact.go` `checkSlotsAndCondition` 内）——同上，属通道定义的保留目标名。
3. **advisory 的 `effect` 缺失**（空串）——D-44 给 `PRES-071` 的语义是「**放宽或解除** BIR 约束」；**空 effect 没有放宽任何东西**，它是缺必填参数，故仍判 `PRES-001`。若把空串并入 `PRES-071`，该码的 `Meaning` 就得写成它做不到的事（本仓明令禁止的语义漂移）。
4. 纯呈现类的 `when` 违规仍用 `PAT-VAL-020` / `PRES-002`（§3.2）。

### 3.2 一处**超出 D-44 字面**的收敛，请 owner 复核

D-44 对 `PRES-073` 的措辞是两态（「`when` 不是闭集谓词，或引用了视图外的字段」），而实现把它做成**限制 3 的全部三态**：缺失 / 非闭集谓词 / 字段在视图外。

理由：限制 3 是**一条规则**（theory §2.3.3「`when` **必须**是闭集谓词，且只能引用视图内字段」）。若「缺失」落到 `PAT-VAL-020`、「形态」落到 `PRES-073`，同一条规则会被拆成两个号，而 `PAT-VAL-020` 是**纯呈现类**的族码，让 advisory 借它会重新制造本仓禁止的「同一条语义两个载体」。第一版正是这样拆的（`PAT-VAL-020` + `PRES-002`），D-44 的用意就是收敛它。

⚠️ 该收敛**扩大了 `PRES-073` 的触发面**（多盖「缺失」一态），且**没有任何 conformance 反例**覆盖「缺失」态——只有单测 `TestAdvisoryRestrictions` 的 `restriction 3: the predicate is absent` 一条。**若 owner 认为 `PRES-073` 必须严格限于 D-44 字面的两态，请指出，我改回**（缺失态可退回 `PAT-VAL-020`，或另开 `PRES-001`）。

---

## 4. 映射表（`code-mapping.md`）的改动

### 4.1 新增 §3.3「S6a 批次 1 新增的码（D-44）」

四个新号**逐行登记**（`code-mapping.md:83` 起），含级别、含义、出处、**抛出点**与状态。并写入两条禁令：不复用 `EXPR-PROJ-002`；不填 `PRES-014/021/067`。

### 4.2 `PRES-023` 那一行补落地说明（`code-mapping.md:348`）

该行原本是 `映射 | PRES-023 | 呈现层检查，S6a 落地`。现补为：**S6a 批次 1 落地（D-44）**，并写明抛出点（`interact.go` `validateRelation`）与已注册为 `active`。

### 4.3 🔴 表头三个数字**没有改**，以及为什么（与派工原文的差异，必须记账）

派工原文：「先读表头当前的「映射 / 暂不迁移 / 新分配」数字，**只加上这三行新号**」。

**（a）算术上改不动。** 表头 §2 的 `映射 211 / 暂不迁移 20 / 由构造保证删除 2 / 合计 233` 四个数字**只数 sc-mini 的 233 个码**，且 211+20+2=233 是恒等式；「新分配 180」是「映射 211」的子集。这四个新号**无 sc-mini 来源**（父项目侧新增），加进任何一行都会与「合计 233」冲突。§3.1 的 `KERN-017`、§3.2 的 `I18N-008..012` 同样单列、同样未进表头——本批照此先例。故我在 §2 表后加了一句口径说明（`code-mapping.md:41`），**未改任何数字**。

**（b）「三行新号」与 D-44/PROGRESS 的「四个新号」不符。** 派工原文写「070、071、072、073 三行新号」，但 D-44 标题与 PROGRESS.md:109 都记**四个**新号（`PRES-070` info + `PRES-071/072/073` 三条 error）。我按**四个号**登记。若 owner 的原意是「只登记三个」或「表头数字要动」，请指出要哪一种——这两处我按上面 (a)(b) 的口径处理，**属于需要确认的点**。

---

## 5. 声明面与三类校验（第一版事实未变，码号已更新）

- `schemas/presentation.spec.schema.yaml` 新增 `views[].interact[]`（含 `$defs/interact_entry`、`$defs/closed_predicate`）；`internal/prespec/types.go` 新增 `InteractionEntry`/`ClosedPredicate` 与 `View.Interact`（纯数据，零 IR 依赖）。
- `kind` 的 enum **故意包含三个归业务层 Kind**（`derived`/`cascading-select`/`default-value`）：schema 层直接 enum 拒绝只会说「不在允许列表」，而 §2.3.1 要求「报错并提示正确写法」。放进 enum 才能让编译器按名拒绝并给出去处 → 现在报 **`PRES-023`**。
- 三类校验（`internal/presentation/interact.go`）：

| 类 | Kind | 校验与码 |
|---|---|---|
| 规则绑定类 | 5 个 | `binding` 必须解析到宿主实体上**已存在**的 constraint（`PRES-013`）；必须是 `kind: validation`（`PRES-024`）；序关系不可投影（**`PRES-048`**，D-37/D-44 均维持）；**不得自带 `when`**（`PRES-001`，消息指向 advisory 通道）；effect 取五值闭集（`PRES-001`） |
| 纯呈现类 | 4 个 | 不得带 `binding`（`PRES-001`）；不得带自由 `effect`（`PRES-001`）；必须带 `when`（`PAT-VAL-020`）；`when` 形态（`PAT-VAL-020`）与字段在视图内（`PRES-002`） |
| 归业务层 | 3 个 | **`PRES-023`** + 消息给出正确写法（CEL computed / lookup filter / BIR `default`） |
| advisory（正交于三类） | 复用规则绑定类 Kind | 不得带 `binding`（`PRES-001`）；限制 1 → **`PRES-071`**；限制 2 → **`PRES-072`**；限制 3 → **`PRES-073`**；限制 4 → **`PRES-070`**（info，每条一条） |

### 5.1 一个必须记录的实现事实：`kind: validation` 是 CEL-only（第一版发现，未变）

`internal/bir/validate.go:691-707`：`kind: validation` 走 `expression.Check(...)`，**必须**有 CEL `expression`；RFC-0020 §6 只把闭集 `require` 形式给了 `precondition`。⇒ 规则绑定类唯一允许绑定的约束**永远是 CEL**，拿不到闭集谓词。处置（不新开号）：接受该 `binding`，发 **`EXPR-PROJ-002`**（已注册的 info 码，语义正是「服务端规则投不到客户端」），并由 `Relation.ServerOnly` 把事实带到前端、模板据此不发 guard。

⚠️ **`EXPR-PROJ-002` 与 `PRES-070` 是一对反向事实，不得互写**：前者 = 服务端规则投不到客户端；后者 = 客户端规则服务端不校验。二者不会出现在同一条关系上。

---

## 6. conformance 扩展（`conformance/extensions/interact.x6/`）

### 6.1 四个 advisory `negative_patch` 的期望码已重指向（每条限制一个反例）

| 反例 id | 期望码（旧 → 新） |
|---|---|
| `advisory.loosening_effect` | `PRES-001` → **`PRES-071`**（`exactly_codes: {PRES-071: 1}`） |
| `advisory.required_field_unfillable` | `PRES-001` → **`PRES-072`** |
| `advisory.when_outside_closed_set` | `PAT-VAL-020` → **`PRES-073`** |
| `advisory.when_reads_field_outside_view` | `PRES-002` → **`PRES-073`** |

`businesslayer.derived_in_ps`：`PRES-001` → **`PRES-023`**。（`rulebound.*`、`purepresentation.target_outside_view` 六条不变。）

### 6.2 T0 positive 用例的 `expect_codes` 已加 `PRES-070`——⚠️ **该用例当前不被执行**

`t0.advisory_is_frontend_only` 的 `expect_codes` 由 `[EXPR-PROJ-002]` 改为 `[EXPR-PROJ-002, PRES-070]`。但 `runInteractX6`（`internal/conformance/runner.go:664`）**只调用 `RunNegativePatchCases`**，所以该 positive 用例**从未被跑过**（conformance 日志只有 10 条 `interact.x6.negative_patch.*`，见 §7.3）。

⇒ **这条改动目前是「惰性」的**：它让用例在将来被接线时是对的，但**今天不构成任何门控**。我**试过接线并实测**（见 §7.3），接线后立刻红——基础样本本身不 clean。故**未接线**（属 D-43 的「范围不变」边界外，且修它要选新的业务规则，是 owner 的裁量）。**`PRES-070` 目前由两条 Go 测试钉住**（§7.2）。

---

## 7. 测试与验收

一律用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`（已 `cp` 到仓库根，**用完已删**；⛔ **未用**仓库根陈旧 `./scc`）。

### 7.1 全量 `go test ./...`（改名验收要求的一行摘要）

```
PASS  ./... (21 packages ok, 0 FAIL)
```

### 7.2 定向测试（`regress.sh test`）

| 包 | 结果 |
|---|---|
| `./internal/diagnostic` | PASS（含 `TestEveryCodeLiteralIsRegistered`、`TestAnalysisCodesMatchMappingTable`——四个新号已注册、§3.3 未污染分析码口径） |
| `./internal/presentation` | PASS（`TestBusinessLayerKindIsRefusedWithACorrection` 等全部按新码重断言） |
| `./internal/compile` | PASS（`TestAdvisoryIsFrontendOnlyAndBusinessRuleIsNot` 新增 `PRES-070` 恰一条 + info 级别断言） |
| `./internal/conformance` | PASS |

### 7.3 conformance

```
PASS  conformance presentation.x6 wire.x6 interact.x6 layout.x6 reporting.x6 service.x6 analytics.x6
```

⚠️ **口径**：⛔ 不能用裸 `regress.sh conformance`（不带参数一个扩展都不跑，见 `reports/S6a-B2.md` §4）；上表是**显式点名七个扩展**的聚合跑，`interact.x6` 单跑亦为 PASS。

**接线 positive 的实测（失败，已回退）**：把 `runInteractX6` 补上 `RunPositivePatchCases` 后，`interact.x6` 立即 FAIL：

```
CONF-001 interact.x6.positive_patch.t0.advisory_is_frontend_only:
positive case failed to compile: EXPR-PROJ-002, PRES-048, PRES-070, PRES-070
```

`PRES-048` 来自**基础样本本身**（`input/business.ir.yaml` 的 `total_is_consistent` = `total >= amount`，是字段间序关系），故 manifest 开头「The base sample compiles clean」是**假陈述**。详见 §8.1。

### 7.4 受控突变（承重证明，非「闸门绿了就算）

按纪律「登记『已保护』前先塞垃圾」，对**生产者侧**做了两处语义突变（不是改断言）：

| 突变 | 期望变红的位置 | 实测 |
|---|---|---|
| `interact.go` 归业务层报错码 `PRES-023` → `PRES-001` | 单测 + conformance 反例 | ✅ 红：`TestBusinessLayerKindIsRefusedWithACorrection`（3 子例全红）、`TestExpandInteractionsIsAdditivePerRelation`、`interact.x6.negative_patch.businesslayer.derived_in_ps`（`expected PRES-023, got EXPR-PROJ-002, PRES-048, PRES-001`） |
| 删掉 `PRES-070` 的发射（`if false && rel.Advisory`） | 单测 + 管线测试 | ✅ 红：`TestAdvisoryAcceptedCarriesNoServerOnlyDegradation`（`got 0`）、`TestAdvisoryIsFrontendOnlyAndBusinessRuleIsNot`（`got 0`） |

还原后复跑：`internal/presentation` + `internal/compile` PASS、`interact.x6` PASS。

**突变实验的副作用（有价值）**：conformance 的失败消息把基础样本的 `PRES-048` 一并打了出来，这就是 §8.1 的独立证据。

### 7.5 改名验收

`/usr/bin/grep -rn "InteractionRule" --include="*.go" .` → **0 命中**（旧名只留在 `theory/INTERACTION.md` 与 `ADR-0001` 的改名史正文中，属裁决记录，保留）。

---

## 8. 发现（分级；均**未**擅自处理）

### 8.1 🔴 `interact.x6` 的 T0 positive 用例从未执行 + 基础样本不 clean（互为因果）

**证据链**：

1. `runner.go:664` 的 `runInteractX6` 只调 `RunNegativePatchCases`；`loadNegativePatchCases` 跳过非 `negative_patch` 条目 ⇒ `t0.advisory_is_frontend_only` 永不加载。
2. 实跑日志（`/tmp/scc-regress/**/conformance.log`）中 `interact.x6` 的检查项**只有 10 条** `negative_patch.*`，**零条** `positive_patch.*`。
3. 接线后立刻 FAIL，报 `EXPR-PROJ-002, PRES-048, PRES-070, PRES-070` ⇒ 基础样本**自身**含 error 级 `PRES-048`。

**后果（两处假陈述）**：

- `manifest.yaml` 开头「The base sample compiles clean … every case below diverges exactly one declaration from a **legal** input」——基础样本不合法；§6.1 的九个反例因此**不是**「从一个合法输入只改一处」。
- 第一版报告 §9 的「conformance 全量（含新 `interact.x6`）PASS」——**该 PASS 只覆盖 10 条 negative 反例**，不含 T0 positive。本报告已按此更正。

**为何未修**：修它要**选一条新的业务规则**替换 `total_is_consistent`（现表达式 `total >= amount` 本身就是序关系，且约束名与消息都写着序关系语义），这是 T0 样例讲什么故事的裁量，属 owner。**建议的最小修法**：把 `total_is_consistent` 的表达式换成非序关系的 CEL（单测 `interactDoc()` 用的是同名的 `state != 'approved' || total != ''`，可对齐），同步改消息；然后接线 `RunPositivePatchCases`。

**同时请注意**：该用例的 `absent_frontend_mentions` 与 `expect_resource_fields` 两个字段在 `runPositivePatchCase` 里**根本没有被使用**（框架里的死角）——即使接线，「前端不出现 `ssn`」这一半也**不会被断言**。这是第二个独立问题，一并登记。

### 8.2 🔴 `patterns/interaction/conditional-reveal.yaml` 的 `condition` 未改为 `binding`

派工把「`conditional-reveal.yaml` 的 `condition` 改为 `binding`」列入批次 1 范围；实测该文件（`patterns/interaction/conditional-reveal.yaml`，自 `814e7f6` 后未再改）**仍是** `slots[0].name: condition`（`:39`）、`params.condition`（`:53`），并保留 `PAT-004 condition_references_nonexistent_bir_field`（`:110`）。

D-37 已就 S6a-A 的 Q2 裁「改为 `binding`」，但**落盘从未发生**（S6a-A Q2 当时记的是「该文件不在本任务允许写入清单内」，第一版报告也未登记为缺项——**这是我的记账遗漏**）。

**未擅自改**：该文件是**规范级 pattern 契约**（`docs/patterns/pattern-field-authoring.md` 三层体系），改写要走 pattern 写作纪律，且会动 `slots`/`params`/`effect.source_pattern_slot`/`constraints`/`diagnostics`/`examples` 六处。**请裁：并入本批次补做，还是单开一刀？**

### 8.3 ⚠️ `theory/INTERACTION.md:629` 的陈述已过期

「**该 info 级诊断码尚未分配**（ADR-0001 §9 D-pres-4：「码待 S2a 分配」），属待裁决项」——D-44 已分配 `PRES-070`。该句现在为假。⛔ 未改：阶段 A 正文是 D-37 接受的文本，回注与否属 owner。

### 8.4 ⚠️ 号位纪律的执行情况（符合指令）

未注册 `PRES-014`/`PRES-021`/`PRES-067`；未注册 `KERN-023/024/025`；未复用 `EXPR-PROJ-002`。`code-mapping.md` §3.3 已写明这三条禁令。

---

## 9. 本次改动清单（相较于 D-44 前的在途状态）

**新增**：无新增文件（`S6a-B1.md` 本为未跟踪的既有文件，本版为改写）。

**修改**：

| 文件 | 改动 |
|---|---|
| `internal/diagnostic/codes.go` | 在 `PRES-048` 后插入 `PRES-023` / `PRES-070` / `PRES-071` / `PRES-072` / `PRES-073`（含落地注释块） |
| `internal/presentation/interact.go` | 归业务层 → `PRES-023`；限制 1 → `PRES-071`；限制 2 → `PRES-072`；限制 3（含缺失）→ `PRES-073`；新增 `PRES-070` 发射；`checkSlotsAndCondition` 参数化 `whenCodes`；注释同步 |
| `internal/presentation/interact_test.go` | 四处期望码更新；限制 3「缺失」子例新增；限制 4 断言（`PRES-070` 恰一条 + info 级别）；新增 `withCode` 辅助 |
| `internal/compile/interact_pipeline_test.go` | `TestAdvisoryIsFrontendOnlyAndBusinessRuleIsNot` 新增 `PRES-070` 恰一条 + info 级别断言 |
| `internal/compile/compile.go` | 仅注释：把「该 info 码未分配、故未接线」改为「已由 `PRES-070` 接线」 |
| `conformance/extensions/interact.x6/manifest.yaml` | 五个反例期望码重指向；T0 positive 的 `expect_codes` 加 `PRES-070`（惰性，见 §6.2）；注释同步 |
| `internal/conformance/runner.go` | 仅注释：登记「positive 运行器未接线」这一已知缺口与原因 |
| `docs/planning/integrate-sc-mini/code-mapping.md` | 新增 §3.3（四个新号）；§2 表后加口径说明；§4.12 `PRES-023` 行补落地说明 |
| `docs/planning/integrate-sc-mini/reports/S6a-B1.md` | 本文件（按 D-44 修订） |

**未碰**（派工明令）：`packages/analytics-laravel/**`、`projection.go`、`targetlayer.go`、`AGENTS.md`。**未动**：批次 2/3、S6b、`visits` 内层孔、会话 spec→SQL 程序、T2 审计 24 条。**D-39 注释**（`internal/analytics/compile.go`、`internal/analytics/sqlgen.go`）原样保留——本批未触碰这两个文件。

---

## 10. 边界与后续

- **未提交**：本批全部改动仍在工作区（`git status` 可见）。⛔ 未 `git add -A`。
- **未开始的**：批次 2、批次 3、S6b（D-43/D-44 的顺序纪律）。
- **等 owner 裁的三项**：§3.2（`PRES-073` 是否含「缺失」态）、§4.3（「三行 vs 四个号」+ 表头数字口径）、§8.1/§8.2（T0 夹具与 pattern 契约两处，是否并入本批补做）。
