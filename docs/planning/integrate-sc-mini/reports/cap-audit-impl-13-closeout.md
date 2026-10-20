# 能力审计 · impl-13 closeout（STALE-RPT-2：RFC-0018 §9.1 勘误）

- **日期**：2026-10-19
- **范围**：`PRES-PROJ-005/006` 的文档口径（S 面，纯 spec/RFC/registry 文本）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) STALE-RPT-2 推荐 A（RFC 勘误，删除「已转 active」承诺）

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| 码表状态 | 005/006 均为 `StatusReserved` | `internal/diagnostic/codes.go:437-438` |
| 编译器 raiser | **零**：`internal/`、`cmd/` 内 005/006 只出现在码表本身 | `rg -n 'PRES-PROJ-00[56]' --glob '*.go' .` → 仅 `internal/diagnostic/codes.go:430,437,438`（430 为注释） |
| 现行行为 | 视图引用未声明 metric 时静默无格子，非 error | `internal/projection/wire.go` `attachReporting` 只按已声明 breakdowns 生成 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| RFC §9.1 勘误 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md` | 标题改为「按预留语义使用（码位保持 Reserved）」；明确 005/006 **保留 Reserved**，**目标语义**不变（视图引用 reporting 未声明 metric → error、阻断投影），**实现与转 active 归阶段 B**；补勘误注记 |
| RFC §13 第 6 行 | 同上 | 与 §9.1 同口径：「保持 Reserved（号位与目标语义固定，实现与转 active 归阶段 B）」 |
| registry cross_references | `patterns/registry/reporting.yaml:507` | `"semantics unchanged"` → 「Reserved code slots（no raiser yet）；目标语义见 RFC-0018 §9.1；实现与激活 pending stage B」；未新增任何 YAML 行为字段 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` §2 | STALE-RPT-2 行下补「RFC 勘误已收口」，指向本报告 |
| `spec/09` | — | **已一致，未改**：§5（`spec/09-data-projection.md:218`）原文为「`PRES-PROJ-005/006/007` 已被其他语义占用或保留，本章 MUST NOT 复用」，不暗示已 active |
| 本报告 | `reports/cap-audit-impl-13-closeout.md` | — |

## 3. 为什么是文本勘误而不是实现（选项 A 而非 B）

- accepted RFC 的职责是固定**语义**与**号位**，不是宣告实现进度。旧稿「维持预留语义并在本能力落地时转 active」把两件事写在同一句里，落地后无法区分「RFC 授权转 active」与「已经转 active」，于是审计读成后者。
- 选项 B（实现投影检查）会把一次纯文档收口扩成新能力：需要 PS 视图 → metric 引用面的可枚举声明、wire 侧 error 路径、负例与 golden，属阶段 B 的实现批次，不是本条范围。
- 勘误后三处口径一致：RFC（目标语义 + 归属）、registry（Reserved + 指针）、码表（`StatusReserved` + 无 raiser）。**没有注册新码，也没有改 Go。**

## 4. 验收 grep

```bash
# 1. 005/006 在 internal/ cmd/ 无 Raise —— 命中只有码表登记本身
rg -n 'PRES-PROJ-00[56]' internal cmd
# → internal/diagnostic/codes.go:430（注释）、:437、:438（两条 StatusReserved）
#   无 internal/**、cmd/** 的 raise 调用点

# 2. RFC 全文无「已转 active」误读句
rg -n '转 ?active' docs/rfcs/RFC-0018-reporting-metrics-breakdown.md
# → :302 否定式（「不得把 §9.1 读成……已转 active」）
#   :306 勘误注记（引用旧稿并说明改写）
#   :368 §13 第 6 行（「实现与转 active 归阶段 B」）
#   无陈述「已转 active」的句子

# 3. registry 无「semantics unchanged」替身
rg -n 'semantics unchanged' patterns/registry/reporting.yaml
# → 零命中；:507 为 Reserved + 指针

# 4. spec/09 保留句（与勘误同口径）
rg -n 'PRES-PROJ-005/006' spec/09-data-projection.md
# → spec/09-data-projection.md:218（「…占用或保留，本章 MUST NOT 复用」）
```

## 5. 闸门

| 闸门 | 结果 |
|------|------|
| `go test ./internal/diagnostic` | **PASS**（0.846s；未改 Go，仅确认码表未受影响） |
| `go test ./internal/pattern` | **未能执行**：模块缓存缺 `cel-go v0.30.0` / `yaml.v3 v3.0.1`，`proxy.golang.org` 网络超时（setup failed，非测试失败）。本次未改 Go，registry 仅改 `note` 字符串；待有网环境可复跑 |

## 6. 未做

- 未注册新码；未改 Go；未 regen golden；未 commit。
- 未动 `.workbuddy/memory/**`、`templates/*/target.yaml` 的 `cel_types`。
- 未改历史 planning 文档（`S4-A.md`、`00-decision-rfc0018-0019-review-2026-10-05.md` 等）中的旧表述——它们是当时的记录，按「历史来源不改」判例处理；现行口径一律以 RFC-0018 §9.1 为准。
- 未处理同表其余项（GAP-INFRA、STALE-RPT-3 等）。
