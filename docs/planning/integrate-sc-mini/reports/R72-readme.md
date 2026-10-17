# R72-B · README 旧口径清理（纯文档）

**改了哪几句**（均在 `README.md`，逐条 Edit，无并发）：
1. L4 `**状态：**` 行尾 → `D-45 已裁 #24/#27/#28。#24/#27 已闭合。#28-⑥ 号位 = I18N-013（D-46）。T2 仍不排期。`
2. L156 `当前断点` 行 → `D-45 已裁。#24/#27 已闭合。#28-⑥ = I18N-013（D-46）。T2 仍不排期`
3. L162 句尾（`§2.2 与 §3：` 之后）→ `#24/#27 已闭合；#28-⑥ 号位 = I18N-013（D-46）。T2 仍不排期。`
4. L134 S6a 行末 → `见 [PROGRESS.md](PROGRESS.md) §0、§3（#24 已闭合，R71）`

**diff stat（两条口径须分开读）**
- 未限定路径 `git diff --stat`：**9 files changed** — 其中 8 个是本轮开工前就存在的未提交改动（R69–R71：`PROGRESS.md`、`DECISION-JOURNAL.md`、`internal/**`、`conformance/**`、`AGENTS.md`、memory），**不是本轮产生**。
- 唯一相关口径 `git diff --stat -- docs/planning/integrate-sc-mini/README.md`：**1 file changed, 14 insertions(+), 14 deletions(-)**。
- 本轮真实 delta（隔离验证）：`diff -u /tmp/R72-readme-before.md README.md` → 恰好 4 个 hunk，即上述 4 句，无其他行变动。

**自证命令**
```
git diff --stat -- docs/planning/integrate-sc-mini/README.md        # 1 file changed（README）
cd docs/planning/integrate-sc-mini && /usr/bin/grep -nE '本轮不派代码|待裁只剩' README.md
# → 无输出，exit 1（零命中）
```

**两处须报告的偏差（不自行消化）**
- 🔴 「`git diff --stat` 必须是 1 file changed」**在未限定路径下不成立**，原因见上：工作区基线本身脏（README 亦自 R71 起即 dirty）。要满足字面条件只能回滚他人未提交改动，越出本轮授权 ⇒ 未做，改用路径限定口径 + 快照 delta 双证。
- ⚠️ 残留检索为**零命中**，而非「只剩历史快照」：三处旧串原本都是开工令，L157–160 复验行本就不含这两个串 ⇒ 零命中即为预期形态。

**未触碰（已验证）**：L23 PARENT 40 项、L157–L160 四条复验数字、任务清单/依赖图/§4 纪律/§6 模板、`PROGRESS.md`、`code-mapping.md`、全部代码。未 commit。未跑测试、未编译。
