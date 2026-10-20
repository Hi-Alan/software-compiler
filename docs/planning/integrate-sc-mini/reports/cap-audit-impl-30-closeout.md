# 能力审计 · impl-30 closeout（GAP-INFRA-9 · T0/T1/T2 断言族与 T2 场景 MUST）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-9 / impl-30（选项 A，纯文档，M 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) GAP-INFRA-9 推荐 **A**；
  `docs/rfcs/RFC-0032-layered-conformance.md` §4、§8、§9；[`CAP-INFRA-DIAG-CONF-review.md`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md) §4

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| 层归属 | Check ID 前缀：无前缀 T0、`t1.` T1、`t2.` T2 | `internal/conformance/runner.go:33-90` |
| T0 golden 布局 | `level-1` / `level-2` 的 `input/` + `expected/`；负例与告警在 `level-1/negative/`、`level-1/warnings/` | `conformance/level-1/`、`conformance/level-2/` |
| T0 补丁断言 | `extensions/<id>.x6/manifest.yaml` 的 `negative_patch` / `positive_patch`；键与 severity 域已在 §4.2 成文 | `conformance/extensions/*/manifest.yaml`；`spec/07-conformance.md:133-177` |
| T0 扩展套件场景 | `actions.x6/scenarios/` 由 action runner 执行为 `t2.action_behavior.*` | `internal/conformance/actions.go:290-332` |
| T1 `verify:` | `targets.yaml.verify_targets` → target manifest `verify:`；命令在产物子树内执行 | `internal/conformance/targetlayer.go:168-215`；`internal/render/v2/target.go:417-430` |
| T1 once-ABI | `once_abi: true` → `conformance/goldens/targets/<entry>.once-abi.json`；Check ID `t1.once_abi.<entry>` | `internal/conformance/onceabi.go:28-85`；`spec/07-conformance.md:271-283` |
| T2 `runtime:` | `image` / `prepare` / `start` / `ready_url` / `reset` / `stop` / `auth`；命令与 URL 全部来自 target | `internal/render/v2/target.go:391-414` |
| T2 场景闭集 | `expect.json` 字面量 / `{regex}` / `{exists}` / `{absent}`；未知 matcher 报错 | `internal/conformance/scenario.go:26-33,298` |
| T2 步骤约束 | 每步必须声明 `status` 或 `status_in`，否则加载错误 | `internal/conformance/scenario.go:160-169` |
| T2 keyset | `keyset.equals` 只接受 `wire.read_shapes.<Entity>.<list_keys\|get_keys>` | `internal/conformance/scenario.go:426-452` |
| T2 派生 smoke | `smoke.yaml` 提供角色与种子；键集来自 wire contract、必填来自 backend TIR | `internal/conformance/derived.go:14-56,85-111` |
| T2 跳过与排序 | `scenarios/*.yaml` 按文件名排序；`smoke.yaml` 排除；target 不适用记 skip 并计数 | `internal/conformance/targetlayer.go:257-311` |
| T1 注册校验 | `verify_targets` 只允许本 entry 的 backend/frontend；违规报 manifest 错误 | `internal/conformance/targetlayer.go:150-157` |
| 规范现状 | `spec/07` §4.4 只有层边界、目录映射与 once/ABI，无断言族清单与 T2 闭集条款 | 本单编辑前 `spec/07-conformance.md:202-288` |

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| §4.5（断言族） | `spec/07-conformance.md` | `289` | 总起：层按 Check ID、命令来自 target、RFC-0032 为 `draft` 候选 |
| §4.5.1（Normative） | 同上 | `297-327` | 9 行断言族表（T0 五族、T1 两族、T2 两族）+ A1–A10 MUST |
| §4.5.2（informative） | 同上 | `329-342` | `conformance/extensions/`、`conformance/targets.yaml`、`goldens/targets/`、target manifest、样例 `scenarios/` 落点 |
| DECISION 脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` | `47` | GAP-INFRA-9 收口（选项 A、改动点、未改 Go） |
| DECISION 下一批 | 同上 | `89` | 机制项清零，补记 impl-30 |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | `43` | 「下一步」行同步 impl-30 |
| 本报告 | `reports/cap-audit-impl-30-closeout.md` | — | — |

**未改动**：`internal/**`、`cmd/**`、`conformance/**`、`templates/**`、任何 golden。未 commit，未写 `.workbuddy/memory/**`。

## 3. 关键判断

1. **新开 §4.5，不塞进 §4.4.2。** §4.4.2 是「目录 → 层」摘要；GAP-INFRA-9 要的是
   「断言族 → 资产 → 判定语义」的可检索清单。混写会让目录映射表承担两件事，且 T2 的
   闭集条款无处安放。§4.5 只做索引，不复制 `conformance/**` 的内容。
2. **T0 不重复 §4.2。** 补丁断言的键、`type` / `op` / `pipeline` 闭集已在 §4.2
   成文；§4.5 只把它列为断言族并指回 §4.2。这样 `spec/07` 内部没有第二份键表。
3. **T2 MUST 按已执行行为写，不按 RFC 草案的未来态写。** A1–A9 逐条对应
   `scenario.go` / `derived.go` / `targetlayer.go` 的现状；A10 对应 `verify_targets`
   的加载校验。没有把 RFC-0032 §5 的 `not_run` 扩展或 C 系列 CLI 契约写进来。
4. **`smoke.yaml` 的地位单列。** 它既不是手写场景，也不是 target 声明；把它当场景
   会计入场景数并产生一个假的 `t2.*` 检查。A6/A7 把「矩阵」与「场景」分开，并保留
   排序的确定性。
5. **期望来源写成不变量。** A3/A9 的核心不是「怎么断言」，而是「期望不能来自被测
   实现的响应」；这与 §4.4.3 的 once-ABI「期望从 TIR 提取」是同一条纪律的 T2 版本。
6. **落点表标 informative。** 目录会随批次增删；把它写成 MUST 会把资产布局变成
   规范债务。层与断言语义是 Normative，具体路径只用于导航。

## 4. 验收 grep

```bash
grep -n "4.5 断言族\|4.5.1 断言族清单\|4.5.2 资产落点" spec/07-conformance.md
# 289 / 297 / 329

grep -n "A1 | T2 场景文件\|A10 | \`verify_targets\`" spec/07-conformance.md
# 318 / 327

grep -n "conformance/extensions/\|conformance/targets.yaml\|conformance/goldens/targets" spec/07-conformance.md
# 4.5 表与落点表内

grep -n "GAP-INFRA-9 已收口" docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# 47

git status --short -- spec/07-conformance.md \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md \
  docs/planning/integrate-sc-mini/PROGRESS.md \
  docs/planning/integrate-sc-mini/reports/cap-audit-impl-30-closeout.md
# M / M / M / ??

git status --short -- internal cmd conformance templates
# 期望：本单无输出
```

## 5. 残余（不在本单范围）

| 项 | 说明 |
|----|------|
| RFC-0032 §9 升格 | B1–B7 仍是 `draft`。RFC `accepted` 后应把 §4.5.1 的 A1–A9 改为指针或与 RFC 合并，删除重复条款 |
| T2 扩展套件的注册 | `actions.x6/scenarios/` 走 action runner，不经 `targets.yaml`；A5 的 target 过滤语义只覆盖 `targets.yaml` 的 scenario runner。若未来统一两条入口，A5 需要扩写 |
| `verify_targets` 的「产出」判定 | A10 的加载期校验是「名字等于 entry 的 backend/frontend」；实际产物子树缺失在 `runTargetEntry` 才报错。两处错误文案与时机不同，代码批可考虑合并为一次判定 |
| `expect.json` matcher 的完整闭集 | 本单只登记 `regex` / `exists` / `absent` 与字面量；`expect.status` / `status_in` / `body_contains` / `body_absent` / `keyset` 已在场景类型中存在，但 A2 只约束 `expect.json`。若后续新增 matcher，需要同步 §4.5.1 |
| `smoke.yaml` 缺失 | 当前缺失时不派生场景、不报错；报告只体现派生检查数为零。是否应显式报告为覆盖缺口，留 RFC/代码批 |
