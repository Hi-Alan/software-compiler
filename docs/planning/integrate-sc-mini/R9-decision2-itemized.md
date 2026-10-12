# 裁决 2 逐项清单：零消费能力（2026-10-11 22:5x）

> 依据 `reports/R9-zero-consumption-inventory.md`（413 行）。lead 已独立复核其关键论断。
> **用法：每项回一个「接 / pending / 删」即可。**

---

## ⚠️ 先纠正一个口径错误（我此前写错了）

| | |
|---|---|
| ❌ 我此前写 | 「**14 个**零消费能力」 |
| ✅ 实际口径 | **14 = 14 个 Pattern 名**（`S3-0-estimate.md:452` 的 S3a-5 行：notification / audit-log / approval / sequence / snapshot / ledger / import-export / reporting / assignment / stakeholder / webhook / validation / attachment / permission-propagation） |
| **按字段口径实测** | **顶层真零消费 18 个**；展开嵌套结构后 **43 个** |

⚠️ **「14」这个数本身没错，但单位是 Pattern 不是字段。** 我把它当成字段数写进了上一版材料，
这会让你为一个错位的数字做判断 —— 特此更正。

---

## 第 1 组：疑似缺口 10 项 —— **是缺口，不是设计上的 pending**

**判据**：同族字段都已接线，**唯独它没接**。lead 已复核「同族已接线」的依据。

### ⭐ 最高优先级（正确性 / v1 等价）

| # | 字段 | 危害 | 一句话 | **你的裁决** |
|---|---|---|---|---|
| 1 | `ValidationKinds`<br>`types.go:81` | 🔴 **数据完整性** | 声明了 `acyclic`/`not_self_parent`/`not_descendant_parent` 三条**正确性不变量**，一条都不检查 ⇒ **树可成环**。注释自称「runtime data checks」，但 lead 已核实：**这三个值全仓库零命中，模板侧也没实现** ⇒ 不是「推给运行时」，是没做 | ☐接 ☐pending ☐删 |
| 2 | `Paginated`<br>`types.go:116` | 🔴 **v1 等价** | 同组 `DefaultPageSize`/`MaxPageSize`/`CursorSupport`/`StableSortColumn` **全部已接线**（`projection/requests.go:60-75`，连错误处理都有），**唯独总闸门零消费**。而 `00-decisions.md:200` 的 v1 等价要求明列「分页 envelope」 | ☐接 ☐pending ☐删 |
| 3 | `PerContextPageSizeOverrides`<br>`types.go:121` | 🔴 **v1 等价** | 全仓库**仅定义行一处命中**，连生产者都没有 | ☐接 ☐pending ☐删 |
| 4 | `OptimisticLockField`<br>`types.go:95` | 🟠 **并发数据损坏** | 注释写 MUST compare on update；guard 已生成（`crud_behaviors.go:145-147`）但 lock_field 无可见性 | ☐接 ☐pending ☐删 |

### 🟡 中优先级（功能缺失 / 数据丢失）

| # | 字段 | 危害 | 一句话 | **你的裁决** |
|---|---|---|---|---|
| 5 | `CodeField`<br>`types.go:64` | 数据传递 | CatalogRole 族**全部已接线**，唯独它丢失 ⇒ 缺稳定 Kernel 键 | ☐接 ☐pending ☐删 |
| 6 | `DisplayI18n`<br>`types.go:63` | 国际化 | `DisplayField` 已接线，但 lookup 声明它**是本地化类型**，目标按非本地化渲染 ⇒ 正交维度丢失 | ☐接 ☐pending ☐删 |
| 7 | `ChildrenRelation`<br>`types.go:72` | 功能缺失 | tree 同组 **4 个已接线**（`lower/lower.go:568-575`），唯独它零消费 ⇒ 目标不知从哪个 relation 下钻 | ☐接 ☐pending ☐删 |
| 8 | `SiblingOrderField`<br>`types.go:75` | 功能缺失 | 同上，注释写 **required** ⇒ 声明了兄弟排序必需字段，目标拿不到字段名 | ☐接 ☐pending ☐删 |
| 9 | `QueryIntents`<br>`types.go:80` | 功能缺失 | 声明 Target **MUST implement** 的 3 个遍历意图；已进 TIR 但无执行点；**测试只断言长度 = 3**（不验内容） | ☐接 ☐pending ☐删 |
| 10 | `Filter`<br>`types.go:62` | 死字段 | **零生产零消费**，连元数据都不是 | ☐接 ☐pending ☐删 |

### ⚠️ 三条安全/合规相关项（建议一并登记）

| 字段 | 风险 | **你的裁决** |
|---|---|---|
| `write_only` / `sensitive` 相关 | 敏感字段可能被投影到响应 | ☐登记缺口 ☐暂不处理 |
| `field-security` 授权语义 | 字段级授权声明了但零消费 | ☐登记缺口 ☐暂不处理 |
| `lifecycle` terminal / field_rules | 状态机终止规则未生效 | ☐登记缺口 ☐暂不处理 |

---

## 第 2 组：零生产零消费 5 项 —— **建议移除**

不是「没接线」，是「IR 有位置但**没人往里写**」。

| 字段 | 备注 | **你的裁决** |
|---|---|---|
| `Notification.DedupMode` | — | ☐接 ☐pending ☐删 |
| `Approval.EntryAction` | 审批入口动作 | ☐接 ☐pending ☐删 |
| `Approval.OnApprove` | — | ☐接 ☐pending ☐删 |
| `Approval.OnReject` | — | ☐接 ☐pending ☐删 |
| `Approval.OnRecall` | — | ☐接 ☐pending ☐删 |
| `Approval.PendingState` | — | ☐接 ☐pending ☐删 |
| `ImportExport.StreamExport` | 注释写 **MUST** | ☐接 ☐pending ☐删 |

---

## 第 3 组：已 pending 且被探针锁定 —— **无需你逐项裁决**

共 9 个顶层 + 大量嵌套字段，已由 `collectPending`（`lower.go:275-356`）+
探针锁定（`capabilities_probe_test.go:37-53`，断言 pending **精确等于** 15 项）覆盖。

`Notification` / `AuditLog` / `Sequence` / `WebhookEndpoints` / `AllowedWebhookEvents` /
`Snapshot` / `Ledger` / `Assignment` / `Stakeholder`

⚠️ **但有两个例外，不在这 15 项内，需你单独处置**：

| 字段 | 情况 | **你的裁决** |
|---|---|---|
| `ReportCapabilities.Filters` / `SortFields` / `MaxPageSize` | Pattern 已在 `batchPatterns` 里，但字段不在 pending 清单内 | ☐接 ☐pending ☐删 |
| `Approval` 的 5 个字段 | 同上（第 2 组已列） | 见第 2 组 |

---

## lead 的建议

| 组 | 建议 | 理由 |
|---|---|---|
| **第 1 组 1–4**（正确性/v1 等价） | **全部接线** | 这 4 项都有「**同族已接线**」或「**v1 等价要求明列**」的硬依据。它们不是待选的设计选项，而是**漏掉的实现**。尤其 `ValidationKinds` 声明了正确性不变量却零检查 = 数据完整性无保护 |
| **第 1 组 5–9**（功能缺失） | **接线** | 同族已接线、注释写 required、MUST implement —— 同属漏接线 |
| **第 1 组 10** `Filter` | **移除或接线** | 零生产零消费，要么补上要么删 |
| **第 2 组**（零生产零消费 5 项） | **接线或移除二选一** | 注释写 MUST 的（`StreamExport`）倾向接线；其余倾向移除 |
| **第 3 组** | **不动** | 已被探针锁定，「pending 且可见」是正确的状态 |

⚠️ **若你全部选「接线」，工作量估算需要一个速率数据** —— 当前**没有**，我不会虚构。
建议按组拆批，先做第 1 组 1–4（有硬依据、危害明确），验收后再做下一组。

---

## 复核命令

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# ⚠️ 陷阱：toybox grep 的 ERE 不支持 \b，会静默返回「全部零命中」的假结果
# 用 ripgrep（Grep 工具）复验，不要只信 shell

# 第1组1号：ValidationKinds —— 只见生产侧 merge.go，无消费侧
/usr/bin/grep -rn 'ValidationKinds' --include='*.go' internal/

# 第1组2号：同族已接线（证明 Paginated 是孤儿）
/usr/bin/grep -rn 'DefaultPageSize\|CursorSupport' --include='*.go' internal/projection/

# 三个校验值全仓库零命中（含模板）⇒ 不是「推给运行时」
/usr/bin/grep -rn 'acyclic\|not_self_parent' --include='*.go' --include='*.jet' .

# 探针锁定的 15 项 pending
/usr/bin/grep -n 'wantProbePending' internal/compile/capabilities_probe_test.go
```

## 未完成项（调研 agent 如实登记）

1. 未跑 `go test` 验证消费路径可达性
2. `ActionGuard` 端到端链路未逐跳确认（影响 G3 定级）
3. `.jet` 未逐文件人工通读（只做 grep 全扫，存在别名/下标绕过的理论盲区）
4. `examples/` 与 `packages/` 未扫
