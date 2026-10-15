# DECISION-R63-rfc0022-accepted

## D1 要你判什么

裁定是否将 RFC-0022（剩余 BIR 概念：Scopes / ViaChain / 序关系）的 status 由 `proposed` 转 `accepted`，以放行其后续代码任务。

## D2 现在什么状态

- RFC-0022 status 当前为 `proposed`（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:5`）【两手段核实：读 front-matter + `git grep '**Status**'`，一致】。
- S6c 本体（写 RFC）已完成且**不需要** owner 先放行：任务书逐字规定「只写 RFC，**写完停下等人审**」（`docs/planning/integrate-sc-mini/tasks/S6c-remaining-bir-concepts.md:4`；停止条件同义复述在 `:40`）；RFC 已写完、起草报告在库（`docs/planning/integrate-sc-mini/reports/R22-s6c.md:1`）⇒ 真正待裁的**不是「能不能写」，而是审阅后是否放行其后续代码**。
- RFC 自身保留 3 处 ⏳ 待裁：Q1 `slices` 与 `saved_views` 替换/并存、Q2 是否扩 CEL 类型环境（date/datetime/decimal）、Q3 未接 CEL runtime 的 target 求值路径（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:381`、`:382`、`:383`），另有 §5.3 序关系「落 CEL、不新增闭集 consequent」的建议裁决待确认（`:439`）。

## D3 各条路通向哪

| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A accepted + 放行后续代码 | 转 `accepted`，按 §3.5 / §4.6 / §5.6 验收要点派实现批 | 后续代码跨多层：`search` registry 增 `slices` + `searchConfig` 字段（`internal/pattern/search.go:21`）、`reporting.yaml` 的 `via` 类型由 `string` 改「标量或序列」（`patterns/registry/reporting.yaml:216`）、序关系落 CEL 并在 BIR 校验层加「有序类型门」（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:304`）、`code-mapping.md` §4.4/§4.10 映射改判（`:305`）；改 registry 会 churn 依赖它的 golden，新增负例会移动 conformance 计数 | 单点 revert 各实现批 |
| B accepted 但暂不派代码 | 只把 status 改为 `accepted`、确认 RFC 语义，代码任务另行排期 | 规范先行、实现滞后；Q1/Q2/Q3 未闭合，accepted 文本仍带 3 处待裁（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:381`） | 单点 revert（改回 status 行） |
| C 维持 proposed | 不改 status，后续代码无限期挂起 | 三概念落点已定但不可施工；S6c 叙事停在「待审阅」 | 零改动 |

## D4 我的推荐

B —— RFC 已写完，但 §9 明列 Q1/Q2/Q3 与 §5.3 待确认（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:439`），其中 Q2 直接决定序关系能否落地；故先接受 RFC 语义、待 Q1–Q3 与 §5.3 确认后再派代码。

## D5 你不判会怎样

默认：我维持 `proposed`、不派后续代码（现状即默认），等待你的裁决。
最迟：下一轮派发前；过了按默认走。

## D6 什么现象算我选错了

放行后若出现：`slices` 与既有 `saved_views` 两套命名过滤并存导致消费者二义，或序关系 CEL 在未扩类型环境时对 date 按字符串字典序比较（可观测：`starts_on` 的排列结果与时间序不一致）⇒ 说明 Q1/Q2 未闭合即放行是错的，回到 B（暂不派代码）。

## D7 回退需要什么

回滚点：本简报未改任何文件；「转 accepted」= 单行 front-matter 改动（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:5`），可单点 revert。若已派实现批：revert 该批并重跑 `go test ./...` + `TestV2IRGolden` + conformance。
