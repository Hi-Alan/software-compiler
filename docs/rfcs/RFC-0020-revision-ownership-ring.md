# RFC-0020 修订提案：ownership 的环归属

- **状态**：已裁并回写本体勘误（方案 A，403）——`RFC-0020-action-contract.md` §14.1；D-47 / `b18c741`
- **性质**：**伴随文档（informative）**。本文只记录裁决输入与影响面，**不承担 Normative**；
  规范以 `RFC-0020` 本体 §11 / §14.1 为准
- **提出**：2026-10-10 · team-lead
- **触发**：S3d 裁决点 1 —— acceptance `RB-02` 实测「越权改他人报价应 403，实得 422」
- **依据**：`reports/RB-02-diagnosis.md`（`rb-diag` 诊断 + lead 逐条复核）
- **修改对象**：`docs/rfcs/RFC-0020-action-contract.md` §11 的环表（**原文已按方案 A 修订**，
  勘误落 §14.1；本文保持为决策过程记录，不再自带规范条款）

---

## 1. 事实：规范自身对 ownership 的环归属有重叠

RFC-0020 §11 的环表把 ownership 列在**两个**环里：

| 环 | 顺序 | §11 原文判定内容 | 拒绝码 | HTTP |
|---|---|---|---|---|
| authorization | 1 | 「rbac RoleGrant（动作名匹配）**∩ ownership** ∩ field-security 写面」 | `authorization_denied` | **403** |
| action_guards | 5 | 「CEL 守卫（ActionGuard 合取）+ **结构化守卫（terminal/ownership）**」 | `guard_failed` | **422** |

同一条 §11 表格内，ownership 既属 403 的授权环，又属 422 的守卫环。**规范没有
说明这是「同一事实的两处检查」还是「两个不同的半边」。**

## 2. 实现如何解决这个重叠（已实查）

`templates/laravel.v2/overlays/action_controller.php.jet` 选择了**切分**：

- **存在性半边**（记录是否带 owner）→ ring 1
- **身份半边**（owner 是否等于当前主体）→ ring 5

该文件的 `:196-201` 注释明说这是有意为之：

> "the identity half (the record must belong to the subject) is the ownership_deny
> structured guard of ring 5, which is where the RFC places it."

⇒ 实现的做法自洽，但它**把「越权」归到了 422 而非 403**。

## 3. 为什么这构成缺陷（不是风格问题）

`RB-02` 实测：销售改他人报价 ⇒ 422。含义：

- 客户端无法区分「你的数据不合法」（422 的语义）与「你无权限」（403 的语义）
- 该 422 由 ring 5 发出，而 ring 1 的 rbac 判定**已经放行**（sales 被授予 update）
  ⇒ 响应码与「授权通过、守卫不通过」的真实语义一致，但与 RFC §11 给 ring 1
  写的「∩ ownership → 403」**不一致**

⇒ 规范内部矛盾 + 实现选了其中一支 ⇒ **越权访问的可观测语义漂移**。

## 4. 提案（二选一；已裁方案 A，见状态行与 `RFC-0020` §14.1）

### 方案 A（推荐）：身份半边归 ring 1

- ring 1 的 authorization 判定的三段合取（rbac ∩ ownership ∩ field-security）
  **完整实现**：ownership 的存在性与身份**都在 ring 1**
- ring 5 的 `ownership_deny` **从结构化守卫集中移除**（或保留为空操作，
  以维持契约字段的位置）
- 后果：越权访问返回 **403 `authorization_denied`**，与 §11 表格 ring 1 的
  HTTP 列一致

**代价（必须写清）**：
1. `internal/render/v2/actiongate.go` 的 `SixRingSpec` 与生成模板的 `GATE` 常量注释需同步
2. `actions.x6` conformance 里凡钉住「ownership 违规 ⇒ `guard_failed` / 422」的
   用例会**转红**，需改为 `authorization_denied` / 403 —— **这是有意变更，
   必须在同一批内改，不能让它变成「永久红」**
3. `RFC-0020 §4.1` 的 `guards` 行（现写「结构化两族 terminal_state_deny /
   ownership_deny」）需相应修订

### 方案 B：保留现实现，修订 §11 的文字

- 把 ring 1 的「∩ ownership」改为「∩ ownership（存在性）」，
  并把身份半边**明文**归 ring 5
- 后果：越权访问**保持 422**，但规范不再自相矛盾

**代价**：`RB-02` 这类断言需改 spec（把预期 403 改为 422）。

⚠️ **lead 不建议方案 B**：它把「越权」永久定义成 422，等于承认产物无法区分
「数据不合法」与「无权限」。这是**产品可观测语义的降级**，而不是规范澄清。

## 5. 与既有闸门的关系（已实查，非推断）

**`actions.x6` 明确钉住了现行语义**：

| 场景 | 钉住 | 归属 |
|---|---|---|
| `500_ring5_guard_failed_ownership.yaml`（已随 `b18c741` 更名为 `500_ring1_authorization_denied_ownership.yaml`，422→403） | `status: 422` · `code: guard_failed`（旧基线） | 文件头即写「Ring 5 — action_guards (422 guard_failed): **the ownership_deny family**」 |
| `510_ring5_guard_failed_terminal.yaml` | `422 / guard_failed` | terminal 族，**不受本提案影响** |
| `110_ring1_precedes_later_rings.yaml` | `403 / authorization_denied` | ring 1 优先 |
| `200_ring2_parameters_invalid.yaml` | `422 / parameters_invalid` | transition 路径，**不受本提案影响** |

⇒ **方案 A 需要有意更新 `500_ring5_guard_failed_ownership.yaml`**（422→403、
`guard_failed`→`authorization_denied`），并把该文件重命名/改注释
（`ring5_*` → `ring1_*`）。**这是一次性、有意、有伴改的变更，不是「让它永久红」。**

### 5.1 actions.x6 当前基线（lead 实跑，本修订期的锚点）

```
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance actions.x6
→ PASS
   checks: 95
   T0 compiler: 79 passed, 0 skipped
   T1 target static: 3 passed, 0 skipped
   T2 behavior: 13 passed, 0 skipped
```

13 个 T2 行为场景全绿、**0 skipped** ⇒ 该闸门是「活的」（非绿而空）。
**实施批必须以这份基线为差分起点**：方案 A 落地的唯一合法差分就是
`ring5_guard_failed_ownership` 一项转红并改为 403。

### 5.2 已确认与 ring 2 改动无冲突

lead 在本提案同期改了闸门 ring 2 的入参面（`attachInput` 并入校验契约的
required 字段，见 commit `6402737`）。实跑确认 `actions.x6` **不受影响**：
`200_ring2_parameters_invalid.yaml` 走的是 **transition** 路径
（`POST /api/orders/{id}/transitions/approve`），而该改动只作用于
`kind ∈ {create, update}`。⇒ 两条线可独立推进。

## 6. 影响面清单（供实施批参考）

| 文件 | 需改什么 |
|---|---|
| `docs/rfcs/RFC-0020-action-contract.md` §11 环表 + §4.1 `guards` 行 | 落裁决 |
| `internal/render/v2/actiongate.go` `SixRingSpec` | 环语义 |
| `templates/laravel.v2/overlays/action_controller.php.jet` `ringAuthorization`（`:202-220`）、`GATE` 常量（`:37-44`）、`ownership_deny`（`:314-322`） | 身份半边上移 |
| `templates/laravel-cap.v2/**` 同构文件（若有） | 同上 |
| `conformance/extensions/actions.x6/**` | 期望码更新 |
| `shared/acceptance/led-erp-m1.yaml` RB-02 | **不改**（403 是目标语义） |

## 7. 与 S3d 切换闸门的关系

`RB-02` 是 4 项 v2 回归之一（另 3 项 SR-01/SR-02/DF-02 已闭合，RC-02 待定）。
本提案不解决 RB-02，只决定**用哪种语义解决它**。

⇒ 在裁决前，RB-02 无法闭合，S3d 的「原 PHP acceptance 全部通过」不成立。

**（已裁决：方案 A 随 `b18c741` 落地，`RB-02` 转绿为 403；本节保留裁决前的事实记录。）**
