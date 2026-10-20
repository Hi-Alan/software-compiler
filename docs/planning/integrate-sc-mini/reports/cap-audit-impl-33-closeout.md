# 能力审计 · impl-33 closeout（RFC-0032 §8 M3/M9：未知 `tests[].type` / `patches[].op` 拒绝）

- **日期**：2026-10-19
- **批次**：波次 3 / impl-33（RFC-0032 M3/M9 runner，M 面）
- **依据**：[`cap-audit-impl-27-closeout.md`](cap-audit-impl-27-closeout.md) §5 残余第 2 条；
  [`cap-audit-impl-32-closeout.md`](cap-audit-impl-32-closeout.md) §5 残余第 2 条；
  [`tasks/capability-audit-wave3.md`](../tasks/capability-audit-wave3.md) 第 33 行
- **范围**：只改 extension manifest 的加载与校验；未改 RFC、未改 `conformance/**`、未 regen golden、未 commit

## 1. 事实基线（改动前）

| 项 | 结论 | 证据 |
|----|------|------|
| `loadNegativePatchCases` 对非目标 `type` | 直接 `continue`，未知 type 被静默丢弃 | `internal/conformance/negativepatch.go:552`（改前） |
| `loadPositivePatchCases` 对非目标 `type` | 同上 | `internal/conformance/negativepatch.go:225`（改前） |
| `loadActionPositiveCases` 对非目标 `type` | 同上（第三个读同一清单的解码器） | `internal/conformance/actions.go:121`（改前） |
| `patches[].op` 未知值 | 只在**被执行**的 case 应用补丁时报错；未执行分支里的错误 op 永不可见 | `internal/conformance/negativepatch.go:820-823` |
| 现有 `conformance/extensions/*/manifest.yaml` 的 `tests[].type` | 只有 `negative_patch`（139）与 `positive_patch`（7）；无空值 | `grep -rn '^    type:' conformance/extensions/*/manifest.yaml` |
| 现有 `pipeline` | 仅 `v2`（75 处）或不写（默认 v2） | 同上 + `internal/compile/compile.go:82-86` |

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| 闭集常量 | `internal/conformance/negativepatch.go` | `135-151` | `manifestTestTypes` = `{generated_target, negative, negative_patch, positive_patch}`（M1）；`manifestPatchOps` = `{add, replace, remove}`（M3）；`manifestPipelines` = `{"", v2}`（M8/M9，空值即默认 v2） |
| 统一加载 + 校验 | 同上 | `153-187` | `loadExtensionManifest` 在 `yaml.Unmarshal` 之后、任何按 type 分流之前逐条校验：空 `type`、未知 `type`、未知 `pipeline`、每个 `patches[].op`。错误文案带 `tests[i]` 与条目 id，返回给调用方，由 `Run*` 包成 `CONF-001 <check>: …` |
| 三个解码器改用统一入口 | 同上 `268` / `591`；`actions.go:109` | — | `loadPositivePatchCases`、`loadNegativePatchCases`、`loadActionPositiveCases` 共用同一校验，不再各自 `Unmarshal` |
| 单测 | `internal/conformance/manifest_validation_test.go` | 全文件（191 行） | 6 个用例：未知 type（**三个 loader 全部**报错）、空 type、未知 op（且故意让正例 loader 读负例条目，证明校验发生在分流前）、未知 pipeline、合法清单双 loader 仍各自只取本类型、仓库现有 8 份清单全部通过 |

`continue` 分支保留：它们现在只处理**合法但非本 runner 目标**的类型（如负例 loader 跳过 `positive_patch`），不再是未知值的逃生口。

## 3. 为什么集中在一个入口

1. **M3 的「MUST NOT 静默忽略」是清单级义务，不是 runner 级义务**。三个 loader 各写一份校验，
   迟早有一份漏掉；集中后新增 reader 只要走 `loadExtensionManifest` 就自动继承。
2. **校验位置必须在分流前**。若在每个 `if entry.Type != … { continue }` 之后校验，未知 op 藏在
   非目标类型的条目里仍然不可见——单测 `TestLoadExtensionManifestRejectsUnknownOpBeforeRouting`
   就是钉这一点。
3. **pipeline 一并校验**。任务标题是 M3/M9，M9 的 MUST 明确列出 `type` / `op` / `pipeline`；
   现有清单只有 `v2` 与空值，纳入闭集不改变任何既有文件。`v1` 现已被
   `compile.Run` 拒绝（`compile.go:85-86`），提前到清单加载期报错可让 manifest 错误与
   编译错误在检查 ID 上可区分。
4. **不校验未知字段**。M9 对未知字段只到 SHOULD，且 `manifestTest` 有大量断言键；用
   `KnownFields(true)` 会把 `excluded:` 之类历史键变成硬错误，超出本单。留在 §5 残余。

## 4. 验收

```bash
GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off \
  go test ./internal/conformance/... -count=1 -run 'Patch|Manifest|Negative'
# ok github.com/Alan/SoftwareCompiler/internal/conformance 0.682s

GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off \
  go test ./internal/conformance/ -count=1 -run 'TestLoadExtensionManifest|TestRepositoryExtensionManifests' -v
# PASS: 6/6
#   TestLoadExtensionManifestRejectsUnknownType
#   TestLoadExtensionManifestRejectsEmptyType
#   TestLoadExtensionManifestRejectsUnknownOpBeforeRouting
#   TestLoadExtensionManifestRejectsUnknownPipeline
#   TestLoadExtensionManifestAcceptsValidManifest
#   TestRepositoryExtensionManifestsPassValidation
```

`GOMODCACHE` / `GOPROXY` 覆盖是因为本会话沙箱把模块缓存指到空临时目录且外网不可达；这不是
仓库配置改动。

未执行：全量 x6、golden regen。本批不触及 golden，也不改变任何合法清单的执行结果。

## 5. 残余（不在本单范围）

1. **M1 的 `version` / `extension` 存在性仍未校验**：`extensionManifest` 不声明 `version`，
   `extension` 也不与目录名比对（impl-27 closeout §5.3 已记）。本批只落实 type 闭集。
2. **M9 的未知字段仅 SHOULD**：未启用严格解码；未知顶层键与未知断言键仍被忽略。
3. **M2 的逐类型必填项仍在分支内**：`id` / `base` / `patches` / `expect_codes` 的检查留在
   各 loader 内，因为它们依赖类型语义（合法清单里负例不需要正例的断言键）。
4. **`generated_target` / `negative` 在本包无执行体**：闭集允许它们，但扩展清单目前没有这类
   条目；若将来写入，加载会通过而无人执行，属接线问题，不是校验问题。

## 6. 边界遵守

- 未改 RFC-0032（impl-32 的 M6a/M6b 原样保留）。
- 未改 `conformance/**`、`templates/**`、`conformance.yaml`；未 regen golden。
- 未跑全量 x6，未 commit，未写入 `.workbuddy/memory/**`。
- 改动仅：`internal/conformance/negativepatch.go`、`internal/conformance/actions.go`、
  `internal/conformance/manifest_validation_test.go`、`PROGRESS.md`、
  `tasks/capability-audit-wb-dispatch.md`、本 closeout。
