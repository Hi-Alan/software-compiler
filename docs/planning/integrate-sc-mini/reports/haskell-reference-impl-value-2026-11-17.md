# Haskell 参考实现（路径 B）价值评估

> **Doc-status:** snapshot
> **As-of:** 2026-11-17
> **Authority:** no（本报告不新增规范条款，不改变实现；仅评估一条未采纳路径的价值与成本）
> **Supersedes:** —

**问题**：以 Haskell 重写「语义核心」作为 reference implementation，用现有 golden / conformance 作 oracle，是否值得？

**前提**：不安装任何 Haskell 工具链。本报告**未运行**一行 Haskell，全部结论建立在既有仓库证据与公开生态事实之上。

**证据强度**：仓库侧数字为 🅒（亲跑命令实测）；Haskell 生态侧为 🅐/🅑（公开事实与推断，未在本机验证）。

---

## §0 结论

| 问题 | 结论 |
|---|---|
| 技术上可行吗 | **可行**。 oracle 已就位，语义核心的外部依赖近乎为零。 |
| 值得做吗 | **不值得作为一次性迁移投入**；**值得作为极窄的规范验证实验**。 |
| 关键理由 | 真正的缺口是 **spec 不完整**，不是 **实现不可靠**。参考实现修不了前者。 |

一句话：**路径 B 能证明「规范是否可独立实现」，但它同时暴露——规范目前不足以独立实现。**

---

## §1 决定性发现：spec 与实现存在 6.6:1 的体量落差

| 对象 | 非空行数 |
|---|---|
| spec 语义核心七章（02/03/03c/04/05/06 + level-2-profile） | **1,752** |
| 对应 Go 实现（bir / capir / pattern / pass / expression，**不含测试**） | **11,536** |
| 对应 Go 测试 | **13,323** |

比值 **1 : 6.6 : 7.6**。

这不是「实现太胖」——是**规范承载不了实现所要决定的全部事情**。参考实现的价值主张是「照着 spec 写第二遍，能写出同样的行为」。在当前 1:6.6 的比例下，第二遍的作者必须从 Go 代码补足 6 倍的判断，**否则写不出来**。

> 参考实现随即退化为「Go 代码的 Haskell 转写」。转写不验证规范，只验证转写者的耐心。

### §1.1 直接佐证：registry YAML 的 expansion 段质量参差

`patterns/registry/*.yaml` 被定位为「同一契约的机器形状草案」（README「三层 + 一索引」②）。实测其 `expansion:` 段的声明密度：

| 质量档 | Pattern | expansion 行数 | 对应 Go 实现 |
|---|---|---|---|
| **可执行**（有逐步 op） | approval | 89 | 410 |
| | field-security | 88 | — |
| | snapshot | 84 | 135 |
| | crud | 61 | 220 |
| | ledger | 58 | 232 |
| **空壳**（只有 output 路径） | **lifecycle** | **6** | **207** |
| | rbac | 5 | 98 |
| | ownership | 5 | 79 |
| **完全缺失** | reporting | **0** | **550** |
| | validation | **0** | **230** |
| | attachment / webhook | **0** | 179 / 194 |

合计：registry 声明 1,099 行 expansion，对应 3,905 行 Go expander；而**全部** Go pattern 代码是 16,563 行。

`crud` 声明了完整的 op 序列，`lifecycle` 只有六个字。**但 lifecycle 有 207 行实现**——那 201 行的差距，就是只能在 Go 代码里读到、spec 里读不到的知识。报告架构的 550 行实现，`expansion` 声明为 0。

---

## §2 决定性发现：oracle 是「逐字节语义比较」，参考实现门槛比预期低

这是**支持**路径 B 的最强证据。

conformance 对 IR golden 的比对**不是**逐字节文本相等，而是**反序列化后 `reflect.DeepEqual`**：

```go
// internal/conformance/runner.go:1451 compareYAMLFile
// 读 golden → Unmarshal → 再 Marshal got → Unmarshal → reflect.DeepEqual
```

含义：

| 契约 | 是否约束参考实现 |
|---|---|
| YAML 键顺序 | ❌ **不约束** |
| 缩进 / 引号风格 | ❌ **不约束** |
| 数字 / 布尔书写形式 | ❌ **不约束** |
| 字段存在性与取值 | ✅ **严格约束** |
| null vs 缺失 | ✅ 严格（`reflect.DeepEqual` 区分） |
| 数组顺序 | ✅ **严格约束** |

**因此 Haskell 无需复刻 `gopkg.in/yaml.v3` 的发射格式**——这一项「不可能任务」被排除了。参考实现只需产出**语义等价**的 YAML 树。

例外（必须逐字节）：`internal/conformance/runner.go:1329` 的 `v2Artifacts = ["backend.ir.yaml","frontend.ir.yaml","data.projection.yaml"]` 走 `string(want) != got` 的**逐字节**比较。所以 **Lower + Render 不能进参考实现范围**，必须止步于 Capability IR 与 Normalized BIR。

> 边界由此确定：**参考实现 = Normalize + Validate + Expand，止于 Capability IR。**

---

## §3 决定性发现：oracle 覆盖面窄，但便宜

conformance + examples 输入实际使用的 Pattern（YAML 解析实测）：

```
合计去重 11 个：crud, lifecycle, rbac, master-detail, field-security,
                lookup, multi-company, ownership, audit-log, reporting, validation
```

对应 Go 实现 **1,830 行**（10 个文件合计）。

- **好**：要拿满 conformance 绿灯，只需重写 ≤1.8k 行 expander，加 bir/capir/pass 的类型与校验。
- **坏**：30+ 个 Pattern 里，**21 个不在 oracle 覆盖内**。参考实现对这些 Pattern 零价值——它们没有 golden 可对齐，写了也无法判对错。

**参考实现的可验证边界 = 仓库现有 oracle 的边界，不是项目的边界。**

---

## §4 成本估算（未含 Haskell 学习曲线）

| 项 | 估算 | 依据 |
|---|---|---|
| BIR / CapIR / Normalize / Validate 类型与校验 | 3–4k 行 | 对应 Go `bir` 2,793 + `capir` 1,319 + `pass/normalize` |
| 10 个被覆盖 Pattern 的 expander | 2–3k 行 | 对应 Go 1,830，Haskell 通常 0.8–1.3× |
| 合并代数（claim 冲突检测） | 0.5–1k 行 | 对应 `pattern/merge.go` 773 行含 reflect |
| 诊断码表与消息 | 0.5k 行 | 291 个 code，可用生成器 |
| YAML 树读写（`Data.Yaml` libyaml） | ~0 | 已有库 |
| **小计（生产代码）** | **6–8k 行** | vs Go 语义核心 11.5k（Haskell 通常更短） |

**不含**：Render / 模板（8.8k + 8,040 行 `.jet`）、conformance runner（7.2k 含 docker）、bm-editor（3.5k HTTP）、analytics（5.8k）。这些全部排除在范围外——且它们正是 Haskell 的劣区。

在 Mac Studio M4 上另需：GHC（~2GB）+ cabal 依赖树首次构建 20–40 分钟。

---

## §5 收益（哪些是真的）

| # | 收益 | 强度 |
|---|---|---|
| 1 | **规范完整性检验**：任何 spec 未写清、只能从 Go 读出的判断，都会在第二实现时暴露。这是全项目**唯一**能系统发现规范空洞的手段 | 🅒 高，且当前无替代 |
| 2 | 排除「实现偶然正确」：如果两套独立实现在同一 golden 上一致，说明行为由规范决定，而非 Go 的巧合 | 🅑 中高 |
| 3 | 规范可认证化：对外声明「符合 BM Spec」时，有第二实现做背书 | 🅑 中，但需先解决 §6 |
| 4 | DSL / Parser 前置投资：[ARCHITECTURE.md](../../../../ARCHITECTURE.md) 明确 Parser 未实现，Haskell 在此是绝对主场 | 🅑 中，但**不在本次范围** |

---

## §6 风险（哪些会吃掉收益）

| # | 风险 | 判断 |
|---|---|---|
| 1 | **漂移**：Go 侧继续演进，Haskell 侧不同步。「一份定义」原则（AGENTS-02 §1）默认判错并存两份真值 | **最致命**。无门禁则半年后必然腐化 |
| 2 | **覆盖即天花板**：21 个 Pattern 无 oracle，第二实现对其零价值 | 结构性限制 |
| 3 | **发现的问题仍需 owner 裁决**：spec 空洞暴露后，填哪个由人定，不由 Haskell 定 | 收益兑现成本 |
| 4 | **organizational**：仓库高度依赖 LLM agent（914 commits，AGENTS 体系）。Haskell 训练语料远小于 Go，agent 易产出「能编译但不合规范」的代码 | 中高，且难量化 |
| 5 | **生态缺失**：CEL 在 Haskell 无对等实现（现用 `cel-go`）；若要保留，需自写子集 | 中，但用量小（`expression` 仅 247 行） |

---

## §7 判断

**路径 B 的价值为真，但兑现方式必须改变。**

原设想（重写一份完整参考实现）成本 6–8k 行、收益被覆盖率（11/30+）与漂移风险严重折损，**净值为负**。

真正低成本高收益的变体是 **「规范-实现一致性探针」**：

> 不做完整第二实现，只针对 §1.1 暴露的**空壳 Pattern**（lifecycle / rbac / ownership / reporting / validation），用 Haskell 或**纯文字推导**写出「仅凭 registry + spec 应得的 CapIR」，与 Go 实际产出比对。
>
> 差异列表 = 规范的缺口清单。

这个变体：
- 成本 **百行量级**，不是千行；
- 直击 §1 的 6.6:1 落差；
- 产出的不是代码，是**一份可执行的规范缺口报告**——而这正是仓库当前最缺的资产（对比 `patterns/registry` 是「草案」、`docs/patterns/README.md` 是「差值报告」，二者都不揭示「spec 是否够用」）。

---

## §8 若 owner 仍要完整路径 B：成立条件

必须**同时**满足，缺一即净收益为负：

1. 范围硬钉在 **Normalize + Validate + Expand → Capability IR**（§2 逐字节证据决定）；
2. 有 **CI 门禁**：Go 侧任意改动使参考实现红，必须同批修复（否则漂移）；
3. 接受 **21/30+ Pattern 无 oracle 覆盖**，不因此扩张参考实现范围；
4. 参考实现**只做验证，不投产**——不进入交付链路，不承担 bm-editor / Render 职责；
5. 有明确的**停手条件**（例如：暴露的 spec 缺口 > N 条后，先补 spec，不再扩实现）。

---

## §9 待 owner 裁定（B 级，不阻塞）

| # | 问题 | 建议 |
|---|---|---|
| Q1 | 是否接受「不做完整参考实现，改做空壳 Pattern 的规范-实现一致性探针」 | 建议接受（成本百行 vs 千行） |
| Q2 | 若做探针，`lifecycle` / `reporting` / `validation` / `rbac` / `ownership` 五个中先做哪个 | 建议 `lifecycle`（207 行实现 vs 6 行声明，落差最大且被 conformance 覆盖） |
| Q3 | 参考实现是否允许进入 `packages/` 作为旁路资产（与 `sra-laravel` 同级） | 建议允许，但无需 CI 门禁，作为研究资产 |

---

## §10 复现命令

```bash
# spec vs 实现 体量
cat spec/02-kernel.md spec/03-patterns.md spec/03-pattern-composition.md \
    spec/04-expressions.md spec/05-actions-and-capabilities.md \
    spec/06-processing-and-diagnostics.md spec/level-2-profile.md | grep -cv '^$'
find internal/{bir,capir,pattern,pass,expression} -name '*.go' ! -name '*_test.go' -exec cat {} + | grep -cv '^$'

# registry expansion 密度
for f in patterns/registry/*.yaml; do
  n=$(basename $f .yaml)
  e=$(awk '/^expansion:/{flag=1;next} /^[a-z_]+:/{flag=0} flag' "$f" | wc -l)
  printf "%-24s %s\n" "$n" "$e"
done | sort -k2 -rn

# golden 比对方式（语义 vs 逐字节）
sed -n '1451,1470p;1329p' internal/conformance/runner.go

# oracle 覆盖的 Pattern
grep -rhoE 'patterns: \[[^]]*\]' conformance examples --include='*.yaml' | sort -u
```
