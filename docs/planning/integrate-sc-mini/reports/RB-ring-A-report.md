# RB-ring-A 报告：RFC-0020 §11 环归属修订（方案 A）落地

- **批次**：integrate-sc-mini / RB 线（ownership 环归属）
- **基线**：`73a7453`
- **裁决**：方案 A —— ownership 的**身份半边**归 ring 1，越权访问返回
  **403 `authorization_denied`**
- **裁决材料**：`docs/rfcs/RFC-0020-revision-ownership-ring.md`
- **状态**：核心改动 + 有意更新的 conformance 场景已落地，M1 达成 10/10；
  `targets.x6` 判据因本机 SIGTERM 无法执行（见 §⑤），未据此宣称完成

---

## ① 改了什么（文件:行号）

### 1. 生成模板 `templates/laravel.v2/overlays/action_controller.php.jet`

- **`:192-206` ring 1 注释改写**：删除「身份半边故意放 ring 5」的旧说明，
  改为「ownership 轴在 ring 1 完整（存在半边 + 身份半边）」，并写明
  `all_within_tenant` 授权的覆盖规则与 field-security 由 ring 2 承担的理由。
- **`:218-229` `ringAuthorization` 补身份半边**：存在性检查
  （`:218-222`）之后新增身份检查——owner 等于当前主体，除非主体持有
  `wide_roles`（`all_within_tenant`）授权（`:225-228`）。任一半边失败即
  ring 1 的 403。
- **`:308-314` ring 5 注释改写**：`action_guards` 只评估 CEL + 结构化
  `terminal_state_deny`；ownership 家族不再在此评估。
- **`:330-332` `ownership_deny` 降为显式空操作**：保留 case 以便生成的
  contract guard 列表无需重塑，并注明「由 ring 1 执行」。
- **`:35-38` `GATE` 常量注释**：明确「ring 1 是唯一 403，且承载完整授权
  合取（rbac、ownership 两半边、field-security）」。

### 2. Go 侧同构定义 `internal/render/v2/actiongate.go`

- **`:27-33` `RingAuthorization` 注释**：补充「承载 ownership 两半边」。
- **`:43-46` `RingActionGuards` 注释**：结构化族仅 `terminal_state_deny`；
  `ownership_deny` 为 no-op，归 ring 1。
- **`:113-117` `ActionGateContract.Guards` 注释**：同步。
- **`:159-164` `ActionGuardClauseGate.Kind` 注释**：说明 `ownership_deny`
  由 ring 1 评估、此处为 no-op。

> **未改** `SixRingSpec`（`:63-74`）：六环的 ring/code/http 元组**不变**
> （ring 1 = `authorization_denied`/403，ring 5 = `guard_failed`/422），
> 本次只是「哪条判定落在哪个环」的迁移，环表本身不动，故
> `actiongate_*_test.go` 的 `TestSixRingSpecCanonical` 等无需改动。

### 3. `templates/laravel-cap.v2/overlays/action_controller.php.jet`

**不存在**（已用 Glob 确认）。cap 分区无同构 action controller 模板，无需同步。

---

## ② 四条 conformance/test 判据结果

| 判据 | 命令 | 结果 |
|---|---|---|
| build | `regress.sh build` | **PASS**（`scc -> /tmp/scc-regress/scc`） |
| actions.x6 conformance | `regress.sh conformance actions.x6` | **PASS** · checks **95** · T0 79 / T1 3 / T2 13，**0 skipped**（与基线逐项一致） |
| render/v2 单测 | `regress.sh test ./internal/render/v2` | **PASS** `./internal/render/v2` |
| targets.x6 conformance | `regress.sh conformance targets.x6` | **未执行成功** —— 4 次调用均 `exit 137` (SIGTERM)，见 §⑤ |

摘要证据（`regress.sh conformance actions.x6` 的落盘摘要行，节选）：

```
  [conformance] actions.x6 ...
  PASS  conformance actions.x6
  checks: 95
  T0 compiler: 79 passed, 0 skipped
  T1 target static: 3 passed, 0 skipped
  T2 behavior: 13 passed, 0 skipped
```

T2 行为层的 **13 个场景全绿、0 skipped**，其中包含本次有意更新的
`500_ring1_authorization_denied_ownership`（见 §④）。

---

## ③ M1 是否达到 10/10

**达到 10/10。**

终极判据：

```
SCC_ACCEPTANCE_TMP=/tmp sh scripts/acceptance.sh --pipeline v2 \
  --backend laravel --backend-only --keep led-erp-full
```

结果（节选）：

```
PASS  Tests\Feature\AcceptanceM1Test
 ✓ m1 spec   0.16s

FAIL  Tests\Feature\AcceptanceOtcTest
 ⨯ otc spec track b
 4/5 passed, 1 failed
 failed: RC-02
```

- `AcceptanceM1Test` 通过 ⇒ M1 由 9/10 → **10/10**，**RB-02 转绿**。
- 注入产物中的 M1 规格共 **10 个场景**（`RB-01/02/03`、`SR-01/02` 等），
  测试整体通过即 10/10。
- RB-02 的规格断言为 `http_error: 403`
  （注入产物 `tests/Acceptance/led-erp-m1.yaml:54-64`），与其标题
  「他人修改被拒 403」一致 ⇒ 越权改他人报价现返回 **403**，不再是 422。
- 唯一红项是 `AcceptanceOtcTest` 的 **RC-02**，属**别的批次**（lead 已标注
  RC-02 待定），本次**未触碰**，非本改动的回归。

---

## ④ 有意更新的 conformance 场景及理由

**文件重命名**（`git mv`，无留名不副实文件）：

```
conformance/extensions/actions.x6/scenarios/
  500_ring5_guard_failed_ownership.yaml
    -> 500_ring1_authorization_denied_ownership.yaml
```

**内容变更**：`status: 422` → `403`，`code: guard_failed` →
`authorization_denied`；`name:` 字段与文件头注释由「Ring 5 / ownership_deny
422」改为「Ring 1 / ownership 身份半边 / 403」。

**理由**：该场景此前**明确钉住**「ownership 违规 ⇒ ring 5 `guard_failed` /
422」的现行语义。方案 A 落地后它**必然转红**——这是**一次性的、有意的、
有伴改的**语义变更，不是「让它永久红」：

- 场景仍是**活**的（未删未 skip），仍断言「非 owner 修改被拒」，只是把
  期望从 422 改为 403，与 §11 ring-1 行的 HTTP 列对齐；
- 文件名、`name:`、注释三者一并改为 ring 1 语义，避免出现名不副实的
  `ring5_*` 文件；
- 场景正文新增说明：存在半边与身份半边**现同归 ring 1**，客户端得以把
  「不是你的记录」(403) 与「你的数据不合法」(422) 区分开——这正是本次
  修订要钉死的可观测语义。

**未改动**（与裁定一致）：

- `510_ring5_guard_failed_terminal.yaml` —— terminal 族，不受影响，仍
  422/`guard_failed`；
- `200_ring2_parameters_invalid.yaml` —— transition 路径的 ring 2，不受
  影响；
- `110_ring1_precedes_later_rings.yaml` —— 双重违规仍走 ring 1，403 不变
  （rbac 与 ownership 现同环同码，场景继续绿）。

---

## ⑤ 未完成项与已排除的可能性

### 未完成项：`targets.x6` conformance 未能执行

`conformance/targets.x6` 是**真实存在**的 conformance 组（定义于
`conformance/targets.yaml:15`，`extension: targets.x6`，会编译
`examples/crm` 并跑 php/go/npm 全工具链的 T1/T2 检查）。

本机对该组连续 **4 次**调用均 `exit 137` (SIGTERM)，日志落盘为空（0 字节）。
按派发纪律「连续 3 次 SIGTERM → 停止 shell 调用」，已停止对该组的 shell
调用。**这是本机并发重载的已知现象，不是任务失败，也不据此宣称 target 侧
静态检查通过。**

**已获得的替代信号**（说明闸门改动的静态面风险很低）：

- `actions.x6` 的 **T1 target static = 3 passed**（含生成产物的静态检查）
  随本次改动全绿；
- `render/v2` 单测 PASS；
- 终极判据 acceptance 实际**编译并运行**了带本改动的生成 controller，
  M1 10/10 —— 说明改动后的模板可正常渲染、编译、执行。

⇒ target 侧的完整回归仍**建议由环境空闲时补跑一次** `regress.sh conformance
targets.x6`，作为收尾。

### 已排除的可能性

1. **cap 分区同构文件**：`templates/laravel-cap.v2/overlays/` 下**无**
   `action_controller.php.jet`（Glob 确认），不存在遗漏的同步点。
2. **Go 侧 `SixRingSpec` 元组漂移**：六环的 (ring, code, http) 未变，故
   `TestSixRingSpecCanonical`、`TestGateEachRingReportsOwnCode`、
   `TestGateDoubleViolationReturnsAuthorization` 均无需改动且仍绿
   （`render/v2` 包整体 PASS）。
3. **`wide_roles` 覆盖语义丢失**：身份半边迁移时保留了
   `all_within_tenant` 覆盖（模板 `:225`），与迁移前 ring 5 的
   `wide_roles` 判断（旧 `:315`）等价。
4. **terminal 族被误伤**：`510_*`、ring 5 的 `terminal_state_deny` 分支
   （模板 `:324-329`）原样保留，`actions.x6` 全绿佐证。
5. **RB-02 因他因转绿**：注入规格 `led-erp-m1.yaml:54-64` 断言
   `http_error: 403`，改前实得 422（基线），改后实测 403 ⇒ 转绿归因于本
   改动的 ownership 身份半边上移，而非其它轴。

### 提交纪律

本次改动逐文件 `git add`（未用 `git add -A`），提交之一为
`fix(rfc-0020): ...`，正文列明改了什么、为什么、验证命令与结果、有意更新的
场景及理由。

**一处需说明的索引交错**：`git mv` 产生的「重命名 + 旧内容」曾在索引中排队，
被并行批次 rc02-rfc 的提交 `d00740e`（其自身跑 `git add -A`）**顺带带走**，
故重命名已先落入该提交（HEAD 内容仍是旧 422 语义）；本次提交只承载该文件的
**内容变更**（422→403、`guard_failed`→`authorization_denied`）与 Go/模板/报告。
净结果与「重命名 + 内容变更同一提交」等价，无文件丢失。
