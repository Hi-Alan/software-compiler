# 能力审计 batch 4.6 closeout — 分析轨（Analysis Track）

- **日期**：2026-10-19
- **任务**：`tasks/capability-audit-wb-prompt-4.6.txt`（GAP-ANL-01、GAP-ANL-02）
- **执行者**：WorkBuddy 主会话
- **性质**：纯文本；不改 Go、template、golden、`spec/` 正文；不 commit
- **编号**：RFC-0026（审计建议的 0024 已被 target 词汇占用）

## 1. 必读与取证

| 材料 | 用途 |
|------|------|
| `tasks/capability-audit-rulings-workbuddy.md` | 全局禁令；批次边界；不新开诊断号 |
| `reports/sc-mini-capability-audit-2026-10-19/CAP-REPORT-ANALYTICS-review.md` §4 | GAP-ANL-01/02 的缺什么、该写在哪、最小 MUST |
| `internal/analytics/types.go` | `analysis.yaml` 形状、共享词表归属、分析独有闭集 |
| `internal/analytics/validate.go` | 窗口/维度/via/bucket/requires/measures/compare 的实际规则与诊断码 |
| `internal/analytics/session.go`、`cmd/scc/analytics.go` | session 协议、产物写入顺序与闸门 |
| `internal/analytics/{sqlgen,catalog,slots,projection,skill,load}.go` | 五个 JSON、`sql/`、`SKILL.md (once)` 的语义与受众 |
| `packages/analytics-laravel/{README.md,src/Support/*}` | `:scc_auth_<n>`、`SlotMode`、未替换拒绝、`visits` 内层缺口 |
| DECISION-JOURNAL `D-26` / `D-36` / `D-41` / `D-42` | planning 裁定 → RFC 升格 |
| `conformance/extensions/analytics.x6` | 48 条负例；基础样例 13 条 query；37 个 golden（含 32 条 SQL） |

## 2. 产出

| 文件 | 说明 |
|------|------|
| `docs/rfcs/RFC-0026-analytics-track.md` | 新建 draft RFC：`analysis.yaml` 编译期契约、五种 JSON 产物 + `sql/` + `SKILL.md` 的闸门、session 协议、PHP 孔契约；含与 RFC-0018 的边界、D-26/D-36/D-41/D-42 决策吸收、测试计划与残余 |
| `docs/rfcs/README.md` | Index 增加 RFC-0026；规范落点台账增加 0026（RFC 决策；Profile 外） |
| `reports/cap-audit-batch4-6-closeout.md` | 本文件 |

**未改动**：Go、`templates/*/target.yaml`、golden、`spec/` 正文、`.workbuddy/memory/**`。

## 3. 关键裁决

1. **边界**：reporting Pattern / metrics 归 RFC-0018 + `spec/03 §4.2`（4.2b 已写）；本 RFC 只立法分析轨。共享值域经 `internal/pattern` 单一出口，分析轨不得复制字面量；`median` / 补零 / 守恒只给指针。
2. **作者面**：`analysis.yaml` 版本 `0.1`；严格解码（未知键 `PROC-004`）；恰一份文档；query 的 `entity/date_field/window/requires/dimensions/measures/order/limit/compare` 逐键定契约；分析独有闭集（order、compare、`_prev`、link、duration）在本 RFC 定义。
3. **产物**：五种 JSON = `analytics.ir.json` / `analytics.json` / `catalog.json` / `analytics.slots.json` / `analytics.projection.json`；外加 `sql/<id>.<dialect>.sql` 与 `SKILL.md (once)`。闸门顺序写成 G0–G10：授权失败不写任何产物；`PRES-069` 前不写 SQL/manifest；`analytics.ir.json` 只作追溯，不进产物对比。
4. **session**：请求/成功/拒绝三形；恰一 query（`session_multi_query`）、禁 `compare`（`session_compare_unsupported`）、方言闭集、协议版本可缺省；`statement.sql` 与 build 的 `sql/<id>.<dialect>.sql` 逐字节相同；`statement.query` 是 manifest 记录去掉 `file/files`；`scan_tables` 补 committed projection 不知道的实体。
5. **运行时孔**：只替换 `:scc_auth_<n>`，不重写 SELECT/JOIN/GROUP BY；`Noop = 1 = 1` 只用于 golden；`Sra` 无来源时 `0 = 1`；未替换/空谓词/残留记号一律拒绝；`visits` 内层无行级孔，不得宣称全覆盖。
6. **reporting 冲突只留指针**：CONF-RPT-01（`spec/04` severity）、CONF-RPT-02（median 模板 COALESCE 0）、CONF-RPT-03（`PAT-RPT-028` 粒度）、R14（median 模板批）均指向 RFC-0018 / `spec/04` / 实现批；本 RFC 不改 `target.yaml`，也不得被引用来接受 median=0。

## 4. 验收 grep

```sh
rg -n "0026" docs/rfcs/README.md
# 39: Index 行
# 80: 落点台账行

rg -n "^## " docs/rfcs/RFC-0026-analytics-track.md
# 18 节：Summary / Motivation / 边界 / 决策吸收 / 三章 Normative Text /
# 延后项 / Corpus / Alternatives / Pattern vs Kernel / Spec impact /
# Conformance / Migration / Test plan / Residual / Traceability

rg -n "GAP-ANL-0[12]" docs/rfcs/RFC-0026-analytics-track.md
# 头部 Closes + §2 两条 + 本 closeout

rg -n "CONF-RPT-0[123]|R14" docs/rfcs/RFC-0026-analytics-track.md
# §9 四行，全部为「本 RFC 不裁 / 只保留指针」

rg -n "session_multi_query|session_compare_unsupported|protocol_version_mismatch" docs/rfcs/RFC-0026-analytics-track.md
# §7.4 拒绝表与 §16 T5

rg -n ":scc_auth_|SlotMode|visits" docs/rfcs/RFC-0026-analytics-track.md
# §8.1–8.5、§16 T10/T11/T14

rg -n "RFC-0018|spec/03|spec/04" docs/rfcs/RFC-0026-analytics-track.md
# §3 边界表、§9 指针、§13 Spec impact
```

结果：全部命中。RFC 章节满足 `spec/08 §4.2` 的必备项。

## 5. 残余与后续

| 项 | 类型 | 处置 |
|----|------|------|
| 分析轨无 `spec/` 正文 | 文本缺口 | 阶段 B 写 `spec/03` 分析轨小节 + `spec/07` 定级；本批不写 |
| `PRES-040` 仍 Reserved；`limit < 1` 无 active 门 | 实现缺口 | RFC §17-2 登记；本批不开号、不改 Go |
| `analytics.ir.json` 不进产物对比 | 覆盖缺口 | RFC §6.4/§17-3 登记；只作追溯 |
| via 的 `ON` 孔缺失，可解析 via 链一律 `PRES-047` | 已知限制 | RFC §5.2/§17-4；若未来加 ON 孔须重开条款 |
| `visits` 内层无行级孔 | 已知缺口（D-41 #4） | RFC §8.5/§17-5；不得宣称全覆盖 |
| session 程序每次重建 snapshot | 部署成本 | RFC §17-6；常驻进程是后续选项，不改协议 |
| `cmd/scc/analytics.go:208-209` 注释与写入顺序不完全一致 | 文档漂移（minor） | RFC §6.2 采用准确口径「不写 SQL/manifest」；本批不改代码/注释 |
| CONF-RPT-01/02/03、R14 | reporting 域 | 本批只留指针；由文档批/模板实现批处置 |
