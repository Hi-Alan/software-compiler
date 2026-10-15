# DECISION-R63-rfc0007-accepted

## D1 要你判什么

裁定是否将 RFC-0007（i18n 拆分落点）的 status 由 `draft` 转 `accepted`，以解锁 S6b-B（i18n 实现施工）。

## D2 现在什么状态

- RFC-0007 status 当前为 `draft`，自述「§11 为 S6b-A 阶段产出，待 owner 人审」（`docs/rfcs/RFC-0007-i18n-localization.md:5`）【两手段核实：读 front-matter + `git grep '**Status**'`，两处一致】。
- S6b-A（文档阶段：在 RFC-0007 增写 §11「与 sc-mini 实现的整合」）已交付：报告在库，记日期 2026-10-09、停止点为任务书「写完停下等人审」（`docs/planning/integrate-sc-mini/reports/S6b-A.md:3`、`:7`）。
- S6b-B（i18n 实现）无载体【三独立手段复验】：① `reports/` 下 S6b 系列仅 `S6b-A.md`（`git ls-files docs/planning/integrate-sc-mini/reports/ | grep -i s6b` 命中数 = 1）；② `git log --all | grep -i 's6b-b'` 命中数 = 0；③ `localized_string` 全仓命中 78 处，代码内仅 `internal/capir/types.go:63` 与 `internal/pattern/lookup.go:75`（属既有 lookup `display_i18n`，非 S6b-B 载体）。

## D3 各条路通向哪

| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A 全量 accepted | 把 `docs/rfcs/RFC-0007-i18n-localization.md:5` 改为 `accepted`，放行 S6b-B 全部（静态轨 + 动态轨） | 施工须把 BIR 版本位推进到 0.5（`schemas/business.ir.schema.yaml` version 枚举 + `internal/bir/validate.go:41` + drift guard 三处同步，`docs/rfcs/RFC-0007-i18n-localization.md:337`）；而 D1（locale 是否参与查询/排序）与 D2（并发粒度）未闭合时 C7/C11 悬空（`:372`、`:366`、`:370`）⇒ 动态轨契约不完整，相关 golden 可能随语义反复变动；`§11.10` 另列 7 项前置未批（`:483`） | 单点 revert（改回 status 行 + 不派 B） |
| B 维持 draft | 不改 status，S6b-B 继续冻结 | i18n 能力长期缺席；已交付的 RFC §11 文档闲置；S6b 叙事停在「待人审」 | 零改动 |
| C accepted 但限定范围 | 转 `accepted`，但显式限定只放行静态轨（key 体系 + 语料位置 + `locales:` 落点），动态轨（`localized_string` 物理实现 + D1/D2）暂缓 | 需在 RFC 内新增「范围限定」表述；accepted 语义被部分实现，易被后续读者当成完整 accepted；收益 = 先解锁不依赖未决项的部分 | 单点 revert（同 A，另删范围限定段） |

## D4 我的推荐

C —— `§11.10` 有 7 项前置未批（含跨任务共享的 BIR 0.5，`docs/rfcs/RFC-0007-i18n-localization.md:488`）且 D1/D2 未闭合（`:372`）；限定范围可先放行已定的静态落点，不必把未决项一次性转成规范承诺。

## D5 你不判会怎样

默认：我维持 `draft`、不派 S6b-B（现状即默认），等待你的裁决。
最迟：下一轮派发前（lead 下一次为本计划派新批时）；过了按默认走。

## D6 什么现象算我选错了

放行后若出现：BIR 0.5 落地使 `schema_consistency_test.go` 的 drift guard 变红，或 S6c（RFC-0022 同期也在动 BIR 概念）与 S6b-B 争同一版本位而冲突 ⇒ 说明放行时机错，应回到 B（维持 draft，等两任务的 BIR 版本位一并定）。

## D7 回退需要什么

回滚点：本简报未改任何文件；「转 accepted」= 单行 front-matter 改动（`docs/rfcs/RFC-0007-i18n-localization.md:5`），可单点 revert。若已派 S6b-B：revert 该批并重跑 `go build ./...` + conformance + `TestValueGate`。
