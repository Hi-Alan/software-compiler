# 能力审计 · impl-29 closeout（GAP-INFRA-8 · once/staging/once-ABI 成文）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-8 / impl-29（选项 A，纯文档，M 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) GAP-INFRA-8 推荐 **A**；
  `docs/rfcs/RFC-0032-layered-conformance.md` §7；[`cap-audit-impl-5-closeout.md`](cap-audit-impl-5-closeout.md)（`not_run` 先例）

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| staging 与发布 | 输出目录同级临时目录；完成后整树替换；发布失败回滚旧输出 | `internal/compile/output.go:74-123`；`internal/compile/compile.go:344-348,528-531` |
| 所有权清单 | `.scc-manifest.json`；逐文件 `path` / `mode` / `bytes` / `sha256`，once 路径另带 `once`；按路径排序、无时间戳 | `internal/compile/manifest.go:18-62,89-143` |
| 模式闭集 | `generated` / `written_once` / `preserved` | `internal/compile/manifest.go:30-41` |
| once 写入顺序 | 先枚举本轮 once 路径 → 从旧输出搬运同名文件（`preserved`）→ 渲染只 seed 不存在的文件（`written_once`） | `internal/compile/compile.go:472-514`；`internal/render/v2/emit.go:39-55` |
| 清单外文件 | 发布为整树替换，未带入 staging 的旧文件随旧目录一起消失 | `internal/compile/output.go:86-123` |
| 声明未产出 | stderr 报告 `declared once but not produced by any template: …`；非 error | `internal/compile/compile.go:525-527`；`internal/compile/manifest.go:232-260` |
| `abi` 声明约束 | 只能挂在 `once: true`；kind 闭集 `read_shape` / `service_signature` | `internal/render/v2/registry.go:36-47,226-250`；`templates/*/overlays/registry.yaml` |
| once-ABI 期望来源 | 从 backend TIR 提取，不读 once 文件字节 | `internal/render/v2/onceabi.go:58-62`；`internal/conformance/onceabi.go:13-23,60-85` |
| golden 纪律 | 规范化 JSON 与 `conformance/goldens/targets/<entry>.once-abi.json` 字节比较；缺 golden 报错；漂移报错；Check ID `t1.once_abi.<entry>` | `internal/conformance/onceabi.go:28-85` |
| 无 ABI 声明 | 不产生检查；当前不计入 `not_run` | `internal/conformance/onceabi.go:76-78`；`cap-audit-impl-5-closeout.md` §4 |
| 规范现状 | `spec/07` §4.4 只有三层边界与目录映射，无 once/staging/ABI 条款 | 本单编辑前 `spec/07-conformance.md:202-236` |

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| §4.4.3（informative） | `spec/07-conformance.md` | `237-289` | staging 发布、三模式所有权、once 三条写入路径、missing-once 报告、once-ABI golden 五条纪律、与 `not_run` 的关系 |
| DECISION 脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` | `45` | GAP-INFRA-8 收口（选项 A、改动点、未新增 MUST、未改 Go/golden） |
| DECISION 下一批 | 同上 | `87` | 剩余机制项收敛为 GAP-INFRA-9；GAP-INFRA-8 移入已收口 |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | 「下一步」行 | 同步 impl-29 与剩余项 |
| 本报告 | `reports/cap-audit-impl-29-closeout.md` | — | — |

**未改动**：`internal/**`、`cmd/**`、`conformance/**`、`templates/**`、任何 golden。未 commit，未写 `.workbuddy/memory/**`。

## 3. 关键判断

1. **落在 `spec/07` §4.4.3，不落 RFC-0032 §7。** RFC-0032 §7 已给出 O1–O9 的 MUST
   草案；本单的任务是「对齐 impl-5 行为」，把已执行事实放在面向实现的 §4.4，并保留
   RFC 作为正式条款候选。这样 `spec/07` 读者不必先读一份 `draft` 才能知道 once 怎么工作。
2. **不新增 MUST。** §4.4.3 显式声明 informative，且不把 RFC §7 的 O1–O9 复制进来。
   复制会制造第二份法律，并在 RFC 被修订时留下漂移；当前只写「参考实现怎么做」。
3. **与 `not_run` 并列而不合流。** impl-5 的 `not_run` 已覆盖 `scenarios: false`。
   本单在 §4.4.3 末尾补一条边界：`once_abi: false` 尚未分类为 `not_run`，避免读者
   把「没检查」误读为「已通过」或「已按第四态报告」。
4. **once 归属写「行为」而非「规范」。** 文档按调用点描述：once 路径来自本轮声明，
   旧输出同名文件优先；没有把 `manifest.go` 注释中「上一份 manifest 是 once 来源」
   的意图写成事实（该函数当前无调用点，见 §5）。
5. **ABI 两侧都不读 once 文件。** 这是该机制的核心不变量：期望来自 TIR，golden 是
   外部基线；因此文档把它单列，而不是混在「golden 比较」一行里。

## 4. 验收 grep

```bash
grep -n "4.4.3 once 写入" spec/07-conformance.md
# 237

grep -n "generated\` | 编译器\|written_once\` | 开发者\|preserved\` | 开发者" spec/07-conformance.md
# 253-255（三模式行）

grep -n "declared once but not produced by any template\|t1.once_abi.<entry>\|once_abi: false" spec/07-conformance.md
# 266 / 279 / 286

grep -n "GAP-INFRA-8 已收口" docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# 45

git status --short -- spec/07-conformance.md \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md \
  docs/planning/integrate-sc-mini/PROGRESS.md \
  docs/planning/integrate-sc-mini/reports/cap-audit-impl-29-closeout.md
# M / M / M / ??

git status --short -- internal cmd conformance templates
# 期望：本单无输出
```

## 5. 残余（不在本单范围）

| 项 | 说明 |
|----|------|
| `manifest.go` 注释与调用点不一致 | `readOutputManifest` / `oncePathsFromManifest` 当前全仓无调用点（`internal/compile/manifest.go:145-179`），而 `preserveOnceFiles` 收到的是本轮 `onceSet`（`internal/compile/compile.go:495`）。函数注释称「上一份 manifest 是 once 来源」，与实际调用不符。本单按调用行为写文档；模板重命名导致旧 once 文件不被保留的情形，建议代码批复核后再补条款 |
| `once_abi: false` 的第四态 | impl-5 只把 `scenarios: false` 分类为 `not_run`；`once_abi: false` 等开关仍未进入报告。RFC-0032 §5.4 的完整落地留代码批 |
| RFC-0032 §7 升格 | 本单未改 RFC；O1–O9 仍是 `draft`。RFC `accepted` 后应把 §4.4.3 的 informative 文本替换为指针或升格，并删除重复描述 |
| 发布树「清单外清除」的强断言 | 当前依赖整树替换实现，而非逐文件删除。若未来发布改为增量合并，需要新增显式清理逻辑；届时 §4.4.3 的措辞必须同步 |
