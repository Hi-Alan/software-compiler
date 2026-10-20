# 能力审计 batch 4.7 closeout — 诊断码命名空间立法（`spec/06` §5.3）

- **日期**：2026-10-19
- **任务**：`tasks/capability-audit-wb-prompt-4.7.txt`（GAP-INFRA-1/2/3、CONF-INFRA-2/3/5/6、STALE-INFRA-2/3）
- **执行者**：WorkBuddy 主会话
- **性质**：纯文本；不改 Go、不改 `codes.go`、不新开诊断号、不重编号、不 regen golden、不 commit

## 1. 必读与取证

| 材料 | 用途 |
|------|------|
| `tasks/capability-audit-rulings-workbuddy.md` | 全局禁令；批次边界 |
| `reports/sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md` §3–§4 | CONF-INFRA-2/3/5/6；GAP-INFRA-1/2/3 的最小 MUST |
| `reports/cap-audit-batch3b-closeout.md` §5–§6 | PAT active⇔raiser 对账结果；warning 通道缺口；双向闸门建议 |
| `internal/diagnostic/codes.go` | 193 条登记（163 active / 30 reserved）；namespace 与 status 语义 |
| `internal/diagnostic/codes_lockstep_test.go` | 9 族闭集与字面量双向闸门的现状 |
| `spec/09-data-projection.md` §5 | `PRES-PROJ-*` / `WIRE-*` 码义（本次只登记命名空间与状态，不复制条件） |
| `docs/rfcs/RFC-0025-presentation-spec-x6.md` §7.6、§8 | `PRES-*` 码义与对 4.7 的交接 |

## 2. 产出

| 文件 | 变更 |
|------|------|
| `spec/06-processing-and-diagnostics.md` | §5.3 由 16 行扩写为 6 个小节（94–210 行）：族登记表、状态与抛出点、号位纪律、严重级与通道、PROC 码表、非诊断码形 |
| `spec/09-data-projection.md` | §8 Traceability 的「待收口」行：删去已完成的 §5.3 命名空间登记，改为「已由批次 4.7 承载」 |
| `docs/rfcs/README.md` | 0025 / 0027 行的落点台账同步（`§5.3` 码表待 4.7 → 已登记命名空间与状态） |
| `reports/cap-audit-batch4-7-closeout.md` | 本文件 |

**未改动**：`internal/**`（含 `codes.go`）、`templates/**`、`conformance/**`、golden、`spec/*` 其余章节、`.workbuddy/memory/**`。

## 3. 关键裁决

1. **命名空间闭集**（D1/N6）。§5.3.1 的 9 个前缀 + 子段词表是唯一规范来源；未列前缀/子段不得进入机器码表；新增走 RFC 并回写本表。`PRES` 的授权由本表正式给出（此前仅 ADR-0001 §15.1 批过 `WIRE`），`PRES-PROJ` 作为 `PRES` 子段单列，语义指向 `spec/09 §5`。
2. **账实对齐口径**。active/reserved 计数与 `codes.go` 逐族一致（16/4/53+20/21+3/2/5/44+1/5+3/2+1/11+2 = 163 active / 30 reserved）；30 个 reserved 码位在 §5.3.1 全部列出，作为作者面「不得依赖」清单。**不复制**逐码 Condition（DRY；条件归归属章节），机器产物 `scc codes` 是逐码事实源。
3. **active⇔raiser 分层**（GAP-INFRA-3）。语义不变量写成 MUST：D2（active ⇒ 有结构化抛出点）、D3（reserved ⇒ 零抛出、不作 Level 要求）；机器闸门写成 SHOULD：D4（双向扫描）。按任务要求本单不加 Go 测试，闸门现状以 informative 记录（`PRES` 分析码已有双向闸门，`PAT` 等族待补）。D6 另要求机器产物覆盖全集并逐码标 `status`；D7 要求每个 Condition 有可定位的规范落点（GAP-INFRA-1 第 3 条）。
4. **warning 通道缺口**（batch3b §3.4/§5.1）。写成 S1–S3：只能以 warning 表达而 Pass 无 warning 通道 ⇒ MUST `reserved`；MUST NOT 改用 `error` 拒绝合法声明；通道本身是 SHOULD。`PAT` 族 9 个 warning 码全部 reserved 的事实与「不得翻 active」写进 §5.3.1。
5. **文本通道**（CONF-INFRA-6）。S4：不得新增依赖 message 码形 token 的发布路径；S5：既有文本通道 SHOULD 收敛。本版不宣称现状已闭合。
6. **非诊断码形**（STALE-INFRA-2/3）。`L1-*`/`L2-*`/`PROC-TRACE-*` 定性为条款号；`CONF-*` 定性为 runner 结果码（Condition 仍由 `spec/07 §7` 定义，但承载形态不是 §5.1 的结构化诊断）；`DEPR-*` 声明为未分配占位，登记前不得引用。三者均不进入码表，也不需要新开号。
7. **`PROC-003` 已知账实差**（CONF-INFRA-3）。不改 `codes.go`、不重编号的前提下，在 §5.3.5 以 informative 明确记录「active 但无抛出点，按 D2 应为 reserved」，收敛留代码批。
8. **`PROC-005`** 补入 §5.3.5（`codes.go:282` 已注册 active），消除「码表有、规范表无」的缺口；不新增号位。

## 4. 验收 grep

```sh
grep -c '^#### 5\.3\.' spec/06-processing-and-diagnostics.md
# 6   （5.3.1–5.3.6）

grep -c '^| D[1-7] |' spec/06-processing-and-diagnostics.md   # 7
grep -c '^| N[1-7] |' spec/06-processing-and-diagnostics.md   # 7
grep -c '^| S[1-6] |' spec/06-processing-and-diagnostics.md   # 6

grep -n "已知账实差\|PROC-005" spec/06-processing-and-diagnostics.md
# 193:| `PROC-005` | error | 必需的输入文件缺失或不可读 |
# 195:> **已知账实差（informative，本版）：** `PROC-003` …

GOMODCACHE=/Users/edo/go/pkg/mod go run ./cmd/scc codes | wc -l
# 195（193 码 + 2 行表头；I18N 13 条已在列）

GOMODCACHE=/Users/edo/go/pkg/mod go run ./cmd/scc codes | \
  awk '/active/{a++} /reserved/{r++} END{print a, r}'
# 163 30   （与 §5.3.1 计数一致）
```

**族计数与 reserved 清单的机器核对**（解析 `codes.go` 的 `CodeDef`，展开 §5.3.1 的 `001…004` / `001/002` 简写后集合比较）：

```
KERN 16/0   EXPR 4/0   PAT 53/20   CAP 21/3   ACT 2/0
PROC 5/0    PRES 44/1  PRES-PROJ 5/3   WIRE 2/1   I18N 11/2
sum active 163  reserved 30
spec reserved set == codes.go reserved set : True (30 == 30)
```

**改动面**：

```sh
git status --short -- spec/06-processing-and-diagnostics.md spec/09-data-projection.md \
  docs/rfcs/README.md internal/diagnostic/codes.go
#  M docs/rfcs/README.md
#  M internal/diagnostic/codes.go   ← 批次 3b 基线，本批未写入
#  M spec/06-processing-and-diagnostics.md
# ?? spec/09-data-projection.md     ← 批次 4.4 新建，尚未 commit

git diff --numstat internal/diagnostic/codes.go
# 58  23  （同上，批次 3b 基线）
```

## 5. 残余与后续

| 项 | 类型 | 处置 |
|----|------|------|
| `PAT` 族双向闸门无 Go 测试（D4 为 SHOULD） | 测试缺口 | 后续单：把 `analysis_codes_test.go` 的双向扫描推广到全部族；本批按任务要求不加测试 |
| 9 个 PAT warning 码与 4 个其他 reserved warning 码 | 实现缺口 | 需 `Expand`/`ExpandPass` 携带诊断的跨包改造；S1/S3 已规定翻转前置条件 |
| `PROC-003` active 无抛出点 | 账实差 | 代码批补 Normalize 申报，或把 §5.3.5 行降为 informative；本版只登记 |
| `PAT-SRCH-002` 以码形 token 出现在 `search.go:94` 的 message | 文本通道 | S5 的收敛对象；该分支当前不可达（`PAT-004` 先火） |
| `PRES` 逐码 Condition 仍以 RFC-0025 §7.6（draft）为准 | 规范缺口 | 阶段 B 落 `spec/`；本版只完成命名空间与状态登记 |
| `PAT-ATT` / `PAT-ATTC` 双拼写 | 命名漂移 | RFC-0031 裁定；本版把两者都登记在子段词表，未改名 |
| `spec/level-1-profile.md` 的码位条件表与 §5.3.5 并存 | 双表 | N7（SHOULD + 不得冲突）；收口留 Profile 批 |
| `CONF-*` 定性只写在 §5.3.6，`spec/07 §7` 未同步一句 | 跨章一致性 | 留批次 4.8（`spec/07` 独占）；本版不改 07 |
| `DEPR-001` 仍留在 `spec/08 §5` 的建议行 | 陈迹 | 本版声明其未分配；`spec/08` 由后续文档批删除或改写 |
