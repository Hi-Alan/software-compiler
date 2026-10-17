# S6a-B1 收口报告（closeout）

- **工作树**：`integrate/sc-mini`（`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`）
- **基线**：批次 1 的在途状态（未提交）
- **日期**：2026-10-16
- **开工令**：D-43（按顺序派发）+ D-44（五个号）；本文件只做**验收收口**，不重做已落地的实现
- **未提交**（未 `git add`、未 `git commit`、未 `--amend`）
- **性质**：本文件**不改写** `reports/S6a-B1.md`（它按 D-44 修订后原样保留），只登记本次收口的四项与证据

---

## 1. 一句话结论

批次 1 的四项「验收未闭」全部收口：**① `runInteractX6` 的 positive 运行器已接线**（`interact.x6` 检查项由 10 负 / 0 正 ⇒ 10 负 / **1 正**）；**② 基础样本已真的 compiles clean**（详见 §4，含一条必须记账的跨层类型冲突）；**③ `patterns/interaction/conditional-reveal.yaml` 的 `condition → binding` 已落盘**（D-37 Q2，六处 + 散文）；**④ `theory/INTERACTION.md:629` 的过期陈述已按「记录而非删除」追加修订注记**（D-44 已分配 `PRES-070`）。

全量 `go test ./...` = **PASS 21 包 / 0 FAIL（exit 0）**；七扩展 conformance = PASS（exit 0）。

⚠️ **必须由 owner 复核的三点**（均在 §4 / §7 展开）：(a) 替换 `total_is_consistent` 无法做到「一条 decimal 规则」——`decimal` 在 BIR 层与 Expand 层类型不一致，**任何 decimal-vs-字面量 CEL 都过不了两层**，所以交付的规则改在字符串字段上，且与 `title` 的 `required` 逻辑冗余；(b) 为了让「壳」与「被绑规则」讲同一个故事，我改了 Order 规则绑定关系的 `source`/`target`（`amount`/`total → state`/`title`），这不是派工原文要求的，可一键回退；(c) 约束名 `total_is_consistent` 已改名为 `approved_orders_need_a_title`（保留旧名会与表达式不符）。

---

## 2. 逐条命令 + 显式退出码（本批次的证据门槛）

一律用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，**原地运行**（脚本自己向上找 `go.mod`）。⛔ 未用仓库根陈旧 `./scc`。日志在 `/tmp/scc-regress/integrate-sc-mini-501/log-*/`。

| # | 命令 | 退出码 | 结果 |
|---|---|---|---|
| 1 | `regress.sh build` | **0** | 构建通过 |
| 2 | `regress.sh conformance interact.x6`（**接线前基线**） | **0** | PASS；检查项 10 负 / **0 正** |
| 3 | `regress.sh conformance interact.x6`（**接线后**） | **0** | PASS；检查项 10 负 / **1 正** |
| 4 | `regress.sh test ./internal/conformance ./internal/presentation ./internal/compile ./internal/diagnostic` | **0** | 4 包全 PASS |
| 5 | `regress.sh conformance presentation.x6 wire.x6 interact.x6 layout.x6 reporting.x6 service.x6 analytics.x6` | **0** | 七扩展聚合 PASS |
| 6 | `regress.sh test ./internal/pattern` | **0** | pattern 包 PASS（注册/校验测试） |
| 7 | `regress.sh conformance interact.x6`（**承重突变**：注掉 positive 调用） | **0** | PASS 但检查项 positive = **0**（见 §5） |
| 8 | `regress.sh conformance interact.x6`（**还原后**） | **0** | PASS，positive 检查项回归 = 1 |
| 9 | `regress.sh test ./...` | **0** | `PASS ./... (21 packages ok, 0 FAIL)` |

补充的两条**手工**证据（直接跑本次构建出的 `/tmp/scc-regress/integrate-sc-mini-501/scc`）：

| # | 命令 | 退出码 | 结果 |
|---|---|---|---|
| 10 | `scc validate /tmp/ix6`（`input/` 的副本） | **0** | `valid`，3 entity / 3 expanded |
| 11 | `scc compile /tmp/ix6 -o /tmp/ix6-out --pipeline v2` | **0** | `compiled`，**只有 info 级诊断**：`EXPR-PROJ-002` ×2、`PRES-070` ×2，**零 error** |

> 记录 #7 的一个细节：#7 的退出码是 0（**PASS**）。也就是说**conformance 的 PASS 本身不能证明 positive 用例跑过**——它恰好就是 lead 要求对比「检查项清单」的原因。真正承重的是 #6 ⇒ **positive 检查项从 1 变 0**。

---

## 3. 接线前后 `interact.x6` 检查项清单对比

**接线前**（#2，`log-51982`）——10 条，**全为负例**：

```
interact.x6.negative_patch.advisory.loosening_effect
interact.x6.negative_patch.advisory.required_field_unfillable
interact.x6.negative_patch.advisory.when_outside_closed_set
interact.x6.negative_patch.advisory.when_reads_field_outside_view
interact.x6.negative_patch.businesslayer.derived_in_ps
interact.x6.negative_patch.purepresentation.target_outside_view
interact.x6.negative_patch.rulebound.binding_not_validation
interact.x6.negative_patch.rulebound.binding_orders_two_fields
interact.x6.negative_patch.rulebound.binding_undeclared
interact.x6.negative_patch.rulebound.condition_in_ps
```

**接线后**（#3 / #8，末次 `log-*`）——同 10 条 + **新增 1 条正例**：

```
（上面 10 条不变）
interact.x6.positive_patch.t0.advisory_is_frontend_only      ← 新增，且为 PASS
```

⇒ `manifest.yaml:271` 的 `t0.advisory_is_frontend_only` **第一次被真正执行**。此前 §6.2 记的「该用例的 `expect_codes` 是惰性的」到此结束。

**十条负例仍逐一成立**：全部带 `exactly_codes`（`internal/conformance/negativepatch.go:691` 的 `assertDiagnosticCodesExact` 强制），即每条负例仍断言**恰好命中它点名的那个码** ⇒ §6.1「只差一处」的口径未被我的基础样本改动破坏。

---

## 4. 替换 `total_is_consistent`：新表达式 + 「为何不是序关系」的论证

### 4.1 落盘内容

`conformance/extensions/interact.x6/input/business.ir.yaml:72-76`：

```yaml
      - name: approved_orders_need_a_title
        kind: validation
        target: title
        message: 已审批的订单必须填写标题
        expression: "state != 'approved' || title != ''"
```

`conformance/extensions/interact.x6/input/presentation.yaml:54-59`（Order 的规则绑定关系，`views[2].interact[0]`）：

```yaml
      - kind: conditional-required
        source: state
        target: title
        binding: approved_orders_need_a_title
        effect: require
```

⛔ **未动** `amount_before_total`（`business.ir.yaml:87-92`，`amount <= total`）——它仍是 `rulebound.binding_orders_two_fields` 这个 `PRES-048` 负例**唯一**的绑定目标。⛔ 未动 `order_has_a_title`（`:80-83`，`PRES-024` 负例的绑定目标）。

### 4.2 为何它**不是**序关系

- 序关系的判定实现是 `ordersTwoFields`（`internal/presentation/interact.go:574`）：只有当**关系运算符两侧都是裸标识符**时才算序关系；这由正则 `celOrdering`（`interact.go:612`）
  `\b([A-Za-z_]\w*)\s*(<=|>=|==|!=|<|>)\s*([A-Za-z_]\w*)\b` 机械判定。
- 新表达式的两处比较都是**字段 vs 字面量**：`state != 'approved'`（右侧是字符串字面量）、`title != ''`（右侧是空字面量）。右侧不是 `[A-Za-z_]` ⇒ **正则零命中** ⇒ `PRES-048` 不触发。（对照：单测 `interact_test.go:363-371` 把 `title != ''` 明确列为「orders nothing」。）
- 它也不是「两个值之间的关系」：每个子句只讲**一个控件**的状态（状态下拉是不是 `approved`；标题输入是不是空）。这正是壳能渲染的形状，也是规则绑定类 `conditional-required` + `effect: require` 的语义（`theory/INTERACTION.md:628`）。

### 4.3 为何它仍是一条讲得通的业务规则

「已审批的订单必须填写标题」。绕过页面、直接调 API 把一个已审批订单的标题清空，**同样是业务错误**（审批后订单必须可辨识）——所以这条规则天然属 BIR/服务端，绑定一条已有服务端 guard 的 BIR `kind: validation` 约束是正当的，也满足 §2.3.3 判据（「算业务错误」→ 留 BIR）。

### 4.4 🔴 无法做到派工原文的条件：`total_is_consistent` 不能再谈 `total`

派工要求新表达式「对该 `decimal` 字段合法」。**这在本仓当前状态下不可能**，根因是**同一个 `decimal` 类型被两层映射成不同类型**：

| 层 | 位置 | `decimal` 的 CEL 类型 |
|---|---|---|
| BIR 校验 | `internal/bir/validate.go:633-636` | **`int`**（注释明写「decimal maps to int for CEL type-checking」） |
| v2 Expand | `internal/pass/expand.go:149-158` | **`string`**（`default` 分支） |

⇒ 任何 `decimal`-vs-字面量的比较，都会在其中**一层**报 `EXPR-TYPE-001`。实测（`scc validate`，均失败）：

```
total != 0            → (string, int)      ← 来自 pass/expand.go（decimal=string）
total > 0             → (string, int)
total != ''           → (int, string)      ← 来自 bir/validate.go（decimal=int）
state != 'approved' || total != ''  → (int, string)
amount == 0 || total != 0           → (string, int)
```

（唯一「两层都合法」的写法是 `total >= amount` 这种**两个 decimal 互比**——那正是被判 `PRES-048` 的序关系形状。`total == amount` 之类同样会被 `celOrdering` 判为序关系。）

**故我改在两层类型一致的字符串/枚举字段上写规则**（`state`：enum→string 两层一致；`title`：string 两层一致）。这偏离了派工的字面条件，**在此显式记账**；跨层类型不一致本身是超出本批次的既有缺陷，⛔ 未动（见 §7）。

### 4.5 一处残留冗余（请在 §7 复核）

新规则与 `title` 的 `required: true`（`business.ir.yaml:58`）在逻辑上**冗余**：`required` 已要求任何合法 Order 都有 title。这是「只能用字符串字段」的连带后果。消除它的最干净办法是给 Order 加一个**可选字符串字段**（如 `note`），规则改为「已审批的订单必须填写备注」——需要 owner 授权新增夹具字段，故**未做**。

### 4.6 一处超出派工原文的改动（可一键回退）

为了让「壳」与「被绑规则」讲同一个故事，我把 `views[2].interact[0]` 的 `source`/`target` 由 `amount`/`total` 改为 `state`/`title`（`presentation.yaml:56-57`）。若 owner 认为不该动槽位，**回退这两行即可**：编译器对 CEL 绑定本来就**不投影任何 guard**（`Relation.ServerOnly`，`internal/presentation/interact.go:143-157`、`S6a-B1.md` §5.1），所以功能不变，只是夹具会变得「壳说 total、规则说 title」而不自洽。

---

## 5. 承重突变（红 / 绿对照）

**突变**：把 `internal/conformance/runner.go:669` 刚接上的 `RunPositivePatchCases(...)` 调用注掉（换成 `return nil`），重新构建后跑 `interact.x6`。

| 状态 | 命令 | 退出码 | positive 检查项 |
|---|---|---|---|
| 接线（突变前） | `regress.sh conformance interact.x6` | 0 | **1**（`positive_patch.t0.advisory_is_frontend_only`） |
| **注掉调用（突变）** | `regress.sh conformance interact.x6` | 0 | **0** |
| 还原 | `regress.sh conformance interact.x6` | 0 | **1** |

⇒ 「接上 ⇒ positive 跑；注掉 ⇒ positive 归零；还原 ⇒ 回绿」三步闭环。⚠️ 注意：突变时套件**仍 PASS**（负例本来就全过），所以**判据是检查项计数，不是退出码**——这也说明该 positive 目前**没有独立闸门**（详见 §6 的两处死字段）。这是「改断言」以外的突变（改的是生产者侧的接线），符合承重要求。

---

## 6. `patterns/interaction/conditional-reveal.yaml` 的 `condition → binding` 落盘

按 D-37 第 3 条（Q2）与 `docs/patterns/pattern-field-authoring.md` 的三层纪律（本文件属 `patterns/interaction/`，不在 POEA 六族，见 `theory/INTERACTION.md:358`）。**逐处改动**：

| # | 处 | 旧 | 新 |
|---|---|---|---|
| 1 | `slots[0]` | `name: condition` / `kind: expression` / `example: "host.type == 'vip'"` | `name: binding` / `kind: string` / `example: "vip_requires_level"`（`type: string`、`required: true` 保留）；`description` 改为「命名宿主实体上一条 `kind: validation` 约束；PS 不写条件」 |
| 2 | `params`（legacy alias） | `condition:` | `binding:`；description 改为「Alias for `slots[0].binding`」、example 同步 |
| 3 | `effect.source_pattern_slot` | `condition` | `binding`；`effect.behavior` 正文由「`condition` 表达式为真」改为「`binding` 槽所指 BIR 约束成立」 |
| 4 | `constraints` | `PAT-004`「`condition` 表达式只能引用源实体 BIR 中已存在的字段」 | `PAT-004`「`binding` 必须命名源实体上一条已存在的 `kind: validation` 约束」；`PAT-006`（stateless 警告）主语由「`condition` 表达式」改为「`binding` 所指约束的表达式」（码与语义保留）；`PAT-005` 不变 |
| 5 | `diagnostics` | `condition: condition_references_nonexistent_bir_field` | `condition: binding_references_nonexistent_bir_constraint`（`condition`→`binding`、`field`→`constraint` 的直接改名） |
| 6 | `examples` | `instance.slots.condition: "customer.type == 'vip'"`；`usage_in_presentation` 的 `interaction_params.condition` | `instance.slots.binding: "vip_requires_level"`；`interaction_params.binding: "vip_requires_level"` |

散文同步（同一份契约内必须自洽，超出「六处」但同属本次改写）：`__metadata.description`、`intent`、`unspecified.expression_language`。

**冲突 / 判断项（不自创名字，登记在案）**：

1. `unspecified.expression_language` 的前提是「本 pattern 有一个待定的表达式语言」。改为 `binding` 后表达式归 **BIR（CEL）** 所有，不再是本 pattern 的事。我**改写其 `reason` 说明「归 BIR 所有」而没有删除**（记录而非删除，`PROGRESS.md` §5.8）。
2. `PAT-006` 同理：它原本在管**本 pattern 的**表达式是否无副作用；现在其主语变成**被绑约束的**表达式，归属已偏向 BIR 层。我做了语义的机械转写（保留码），**是否仍应留在本 pattern 的 `constraints` 里，请 owner 复核**。
3. 顶部注释引用 `docs/patterns/INTERACTION.md §9.1`——该文件**不存在**（真正的文件是 `theory/INTERACTION.md §9.1`）。过期交叉引用，**未改**（不在六处之内）。
4. `RFC-0011 §5.3` 的规范形态含 `class: rule-binding`；本文件**没有**该键。我**未新增**（不在六处之内）。请 owner 决定是否补齐。

**测试证据**：`regress.sh test ./internal/pattern` = **0**（PASS）。
⚠️ **如实说明**：本仓**没有任何 Go 测试或加载器读 `patterns/interaction/**`**（`/usr/bin/grep -rln "patterns/interaction" --include="*.go" .` = **0 命中**；`patterns/registry/` 里**没有** conditional-reveal 条目，故无「对应条目或生成物需同步」）。因此「注册/校验测试仍绿」是**无条件成立**的（该文件根本不在任何门控的读取面内），而不是「测试覆盖了它」。既有测试扫描的是 `patterns/registry/`（`internal/pattern/registry_consistency_test.go:26`）与 `docs/patterns/`（`internal/pattern/status_index_test.go:83`）。`templates/*/overlays/interaction/conditional-reveal/` 目录当前也**不存在**（pattern 为 draft，loader 未实现）——与 `evidence_strength: weak` 一致，本次未新增。

---

## 7. 未完成 / 需 owner 裁的项（点名 + `文件:行号`）

**本批次新引入、需 owner 复核**：

1. 🔴 **`total_is_consistent` 的替换方案**：`conformance/extensions/interact.x6/input/business.ir.yaml:72-76`、`presentation.yaml:54-59`。两个判断点：约束改名（`total_is_consistent → approved_orders_need_a_title`）、关系槽位改动（`amount`/`total → state`/`title`）；以及 §4.5 的冗余。替代方案（加可选 `note` 字段）已备，待授权。
2. 🔴 **跨层 `decimal` 类型不一致（既有缺陷，本轮未动）**：`internal/bir/validate.go:633-636`（`decimal→int`）vs `internal/pass/expand.go:149-158`（`default→string`）。它使「decimal 字段的 CEL 约束」几乎写不出来——**修它属编译器语义变更，超出本批次，需另裁**。

**承接 `S6a-B1.md`、本轮仍未闭合**：

3. ⚠️ **T0 positive 的两个死字段**：`absent_frontend_mentions` 与 `expect_resource_fields`（`manifest.yaml:289-291`）在 `runPositivePatchCase`（`internal/conformance/negativepatch.go:286-347`）里**没有被消费**（它只调 `assertEntityReadKeys` / `assertViewModes` / `assertBackendArtifact`；`assertFrontendOutputOmits` 定义了但未被正例路径调用）。⇒ 接线后，「前端不出现 `ssn`」这一半**仍不被断言**。这是 `S6a-B1.md` §8.1 末尾登记的第二个独立问题。
4. ⚠️ **`PRES-073` 是否含「`when` 缺失」态**（`S6a-B1.md` §3.2）：⛔ 本轮未动语义，仍待 owner 裁。
5. ⚠️ **`code-mapping.md` 表头数字口径 / 「三行 vs 四个号」**（`S6a-B1.md` §4.3）：仍待 owner 裁。
6. ⚠️ **`conditional-reveal.yaml` 的两处**：`class` 键是否补（RFC-0011 §5.3）；顶部 `docs/patterns/INTERACTION.md §9.1` 过期引用是否改指 `theory/INTERACTION.md`。

**越界即失败（本轮确认未碰）**：未动号位、未注册 `PRES-014/021/067`、未注册 `KERN-023/024/025`、未改 `PRES-073` 语义；未碰 `packages/analytics-laravel/**`、`internal/projection/projection.go`、`internal/conformance/targetlayer.go`、`AGENTS.md`；未回写 `S6a-B1.md`；未提交、未 `git add -A`、未 `--amend`。

---

## 8. 本次改动清单

| 文件 | 改动 |
|---|---|
| `internal/conformance/runner.go` | `runInteractX6` 补 `RunPositivePatchCases`（`:669-674`）；`KNOWN GAP` 注释改写为「已接线」（`:651-658`），失效引用 `§13 → §8.1` |
| `conformance/extensions/interact.x6/input/business.ir.yaml` | `total_is_consistent → approved_orders_need_a_title`（`target: title`、`expression: state != 'approved' \|\| title != ''`、`message` 同步，`:72-76`）；头部注释同步（`:11-27`） |
| `conformance/extensions/interact.x6/input/presentation.yaml` | Order 规则绑定关系 `source: amount → state`、`target: total → title`、`binding → approved_orders_need_a_title`（`:54-59`） |
| `patterns/interaction/conditional-reveal.yaml` | `condition → binding`：`slots` / `params` / `effect.source_pattern_slot` / `constraints` / `diagnostics` / `examples` 六处 + 散文同步（§6） |
| `theory/INTERACTION.md` | `:629` 原句保留，`:630` 追加「修订（2026-10-16，D-44）」注记（`PRES-070` 已分配） |
| `docs/planning/integrate-sc-mini/reports/S6a-B1-closeout.md` | 本文件（**新建**，不改写 `S6a-B1.md`） |

**未改**：`reports/S6a-B1.md`（原样保留）、`internal/diagnostic/codes.go`（号位未动）、`internal/presentation/interact.go`（`PRES-073` 语义未动）。**未提交**：全部改动仍在工作区。
