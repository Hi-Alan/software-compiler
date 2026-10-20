# 能力审计 · impl-23 closeout（STALE-INFRA-4：`appendix-a` provenance 证据缩窄）

- **日期**：2026-10-19
- **范围**：`spec/appendix-a-traceability.md`（§0 一句、§6 表格 1 行、§9 一段）+ 决策表脚注/收口清单（纯文档，S 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) STALE-INFRA-4 选项 **B**（标 informative）
- **审计原文**：[`sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md:148-149`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md)

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| 规范条款 | `PROC-TRACE-001` 的可观察落点已限定为 Capability IR + diagnostics，TIR 可不内嵌 provenance | `spec/06-processing-and-diagnostics.md:256-270` |
| 原索引 | §6 `meta.ir_traceability` 行把 `internal/conformance/traceability_test.go` 直接列为 test 证据 | 改前 `spec/appendix-a-traceability.md:109` |
| 测试实际覆盖面 | 仅诊断支路：可定位诊断必须携带 `SourceRef`；v1 的 IR 溯源测试已在 S3d batch B 随类型删除，v2 IR 覆盖另行跟踪 | `internal/conformance/traceability_test.go:13-50`（文件注释与断言） |
| 误读风险 | 附录整体虽为 Informative，但单行证据路径会被汇总轮读成「`PROC-TRACE-001` 已覆盖」 | 审计原文 `:149` |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 顶部索引纪律补句 | `spec/appendix-a-traceability.md:8` | 在「只索引证据，不增加符合性要求」后补「也不表示所索引条款已被全量测试覆盖」 |
| §6 证据行限定 | 同上 `:109` | test 列改为 `informative：internal/conformance/traceability_test.go（仅诊断支路，见 §9）` |
| §9 措辞改写 | 同上 `:138-147` | 明写 **Informative** 证据索引、不构成符合性证据链、不表示全量覆盖；限定测试只覆盖诊断支路，v2 TIR provenance 不在范围内，按 06 §7.1 由 CapIR 与 diagnostics 承载 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md:64` | STALE-INFRA-3 脚注后追加「STALE-INFRA-4 已收口（impl-23）」 |
| 决策表收口清单 | 同上 `:75` | 「已收口」追加 impl-23 |
| 本报告 | `reports/cap-audit-impl-23-closeout.md` | — |

改后 §9 核心句：

> 本节为 **Informative** 证据索引，不构成符合性证据链，也不表示 `PROC-TRACE-001`
> 已被全量覆盖。当前索引的参考实现证据
> `internal/conformance/traceability_test.go` 只覆盖**诊断支路**（可定位诊断必须携带
> `SourceRef`）；v2 Target IR 的 provenance 不在该测试范围内……

## 3. 为什么选 B 而不是 A

- **A1「缩 appendix」**：删行会丢失唯一的证据指针，且 `PROC-TRACE-001` 仍需一个可定位的 evidence 入口，属过度删除。
- **A2「补证据」**：本批明确禁止扩新证据；补 v2 TIR provenance 闸门是 GAP/CONF-INFRA-4 的实现工作，不属于 S 面勘误。
- **B 的定位**：保留指针，只标注**覆盖面与效力**。附录整体 Informative 是文档级声明，容易被表格里的测试路径覆盖；在行内与 §9 同时限定，才能阻止汇总轮把「有测试路径」读成「条款已覆盖」。
- **不改 `spec/06` §7.1**：该节已是收窄后的规范句，且第 265-268 行已规定「Appendix A indexes evidence; it MUST NOT contradict this section」。本次只让附录与它一致。

## 4. 验收 grep

```bash
# 1. 证据行不再裸列测试路径（预期命中限定措辞）
rg -n 'meta\.ir_traceability' spec/appendix-a-traceability.md
# → 109: ... informative：`internal/conformance/traceability_test.go`（仅诊断支路，见 §9）

# 2. §9 有三重限定
rg -n 'Informative|不构成符合性证据链|不表示.*全量覆盖|仅诊断支路|v2 Target IR' spec/appendix-a-traceability.md
# → 顶部补句 + §9 各限定句

# 3. 决策表脚注与收口清单
rg -n 'STALE-INFRA-4' docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# → :48 决策行 + :64 收口脚注 + :75 收口清单
```

## 5. 闸门

| 闸门 | 结果 |
|------|------|
| 文档改动范围 | `spec/appendix-a-traceability.md`（3 处）、决策表（脚注 + 收口清单）、本报告；无 `spec/06` 改动、无 Go/YAML/golden 改动 |
| `go test ./internal/conformance -run TestLocatableDiagnosticsHaveSourceRef -count=1` | **未通过（环境原因）**：依赖下载 `proxy.golang.org` IPv6 超时，包 setup 失败；非代码/文档导致的失败。本批为纯文档改动，未以此作为验收依据 |
| 证据事实来源 | 只读 `internal/conformance/traceability_test.go:13-50` 的注释与断言 |

## 6. 未做

- 未新增任何证据、测试、golden 或 conformance 清单。
- 未改 `spec/06` §7.1（该节已是收窄后的规范句）。
- 未改审计原文 `CAP-INFRA-DIAG-CONF-review.md:148-149` 的历史取证句。
- 未改 Go；未 regen；未跑完整 conformance。
- 未 commit；未写入 `.workbuddy/memory/**`。
