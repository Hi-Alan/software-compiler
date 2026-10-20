# 能力审计 impl-5 closeout — `not_run` 第四态

- **依据**：RFC-0032 §5.1 四态、§5.2 S6/S7、§5.4；`cap-audit-batch4-8-closeout.md` §5
  「gin `scenarios: false` 按 `not_run` 报告」。
- **范围**：P2 最小切片。只区分 `scenarios: false` 的 T2 块；未实现 RFC 全部 MUST。

## 1. 改动

| 文件 | 改动 |
|------|------|
| `internal/conformance/runner.go` | `Report` 新增 `NotRun []NotRunCheck`；新增 `Report.TierNotRun(tier)`；`targets.x6` 分支注入 `recordNotRun` |
| `internal/conformance/targetlayer.go` | 新增 `NotRunCheck`；新增 `targetEntry.notRunChecks()`；`runTargetsLayer` 在编译前枚举 manifest 关闭的块 |
| `internal/conformance/notrun_test.go` | **新建**：计数分离、真实 `targets.yaml` 规则、`required` 继承三组测试 |
| `internal/conformance/targetlayer_test.go` | 仅更新 `runTargetsLayer` 调用签名 |

语义：

- `Checks` = pass，`Skipped` = skip，`NotRun` = `not_run`，三者互不重叠。
- `scenarios: false` ⇒ 记录一条 `t2.behavior.<entry>`，`Required = entry.Required`，
  原因固定为 `manifest declares scenarios: false; the T2 block was not requested`。
- 当前唯一实例是 `crm-gin`（`required: true`）⇒ 报告中出现一个 **required 的声明覆盖缺口**，
  不再表现为「零 skipped」。
- `TierNotRun` 按 Check ID 前缀归层（RFC-0032 §4.1 T1），不复用 pass/skip 计数。

## 2. 验收

目标测试（全绿）：

```
GOMODCACHE="$HOME/go/pkg/mod" GOPROXY=off go test ./internal/conformance/ -count=1 \
  -run 'TestReportCountsNotRunSeparately|TestCheckedInGinEntryIsNotRun|TestTargetNotRunCarriesEntryRequiredFlag|TestTierOfCheck|TestTargetsManifestRejectsForeignVerifyTarget'
ok  github.com/Alan/SoftwareCompiler/internal/conformance
```

全包命令 `go test ./internal/conformance/... -count=1`：**仍有 2 个既有失败，与本次改动无关**
（本次未触碰相关代码）：

1. `TestAnalyticsArtifactRunnerPassesItsOwnGoldens` — 工作树中既有 median SQL 改动
   （`COALESCE(AVG(...), 0)` vs `AVG(...)`）与 analytics golden 不一致。未按禁令 regen golden。
2. `TestSpecMarkdownLinksResolve` — `spec/03-patterns.md` 指向的 `patterns/registry/`
   在本工作树不存在。

环境说明：沙箱默认 `GOMODCACHE` 为空且 `proxy.golang.org` 不可达，故使用本机
`~/go/pkg/mod`、`GOPROXY=off` 执行；不改变仓库配置。

## 3. 禁令核对

- 只改 `internal/conformance/`（3 个文件修改 + 1 个新测试）。
- 未改 `conformance/targets.yaml`、任何 golden、`cmd/scc`、`templates/**`。
- 未 regen 全量 extension golden；未 commit。

## 4. 残余

| 项 | 说明 |
|----|------|
| CLI 尚未展示 `not_run` | `cmd/scc/main.go` 仍只打印 pass/skip；按 RFC §5 S7，下一片必须打印 `TierNotRun` 并逐条列出 `NotRun`，否则用户可见输出仍会读成干净零 |
| required skip 退出语义 | RFC §5 S4 / §10 C3 未做；`conformant` 仍无条件打印 |
| 其他 manifest 开关 | 仅 `scenarios: false`；`once_abi: false` 等未分类为 `not_run` |
| T1/T2 实跑 | 本次未执行 `targets.x6`（需工具链/运行时）；计数语义由单元测试锁定 |
