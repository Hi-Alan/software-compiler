# RFC-0032: Layered Conformance（T0/T1/T2）与产物所有权

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-10-19 |
| **Task** | 能力审计批次 4.8（`capability-audit-wb-prompt-4.8`） |
| **Closes** | GAP-INFRA-4/5/8/9/10、STALE-INFRA-1（能力审计 2026-10-19） |
| **Normative landing** | `accepted`；规范落点见 [spec/07 §4.4](../../spec/07-conformance.md)：Normative 指针 + 核心边界 + 映射摘要。本 RFC 其余 Normative 文本在回写 spec 前**不**单独构成现行 MUST |
| **Related** | [RFC-0019](RFC-0019-declared-service-export.md)（`accepted`，规范落点台账为「accepted 未吸收」）；[spec/06 §5.3](../../spec/06-processing-and-diagnostics.md)；[spec/10](../../spec/10-target-vocabulary.md)；ADR-0001 D-exec-2 |
| **Numbering note** | 本 RFC 使用 `0032`（INDEX §6 建议号）；`0028`–`0031` 留给并行批 |

> **读者注意**：本文只定义**符合性机制**，不新增 BIR / Kernel / Pattern 构造，不改
> `templates/*/target.yaml` 的 `cel_types`，不改 golden。§4–§10 是 accepted 条款（待回写
> `spec/`）；现行符合性要求以 [spec/07 §4.4](../../spec/07-conformance.md) 与各 Level Profile 为准。

---

## 1. Summary

把参考实现已经执行、但 `spec/` 与 `docs/rfcs/` 零条款的三层符合性模型写成可判定契约：

1. **T0/T1/T2 分层**：T0 = target 无关的编译层；T1 = target 产物的静态检查；T2 = target 产物的行为检查。
2. **target 委托**：runner 执行与判定，target 声明检查。语言工具链命令只出现在 target manifest；编译器与 runner **禁止**内嵌语言工具链。
3. **skipped 计分**：skip 不是 pass，也不静默丢弃；`required` skip 阻断符合性声称；manifest 主动关闭的层记为 `not_run`，不是干净的零。
4. **Level 声明**：Level 由同一次套件的实际结果推导；`buildinfo` 可缓存，但常量不得单方面决定声明。
5. **once/abi 所有权**：每次编译发布机器可读所有权清单；once 文件归开发者；ABI golden 从 IR 提取，不从 once 文件自身读取。

本文同时给出扩展清单的断言语义、T2 scenario 闭集与 `scc conformance` 的最小 CLI 契约；三者都是 GAP-INFRA-5/9/10 的收敛落点。

---

## 2. Motivation

`CAP-INFRA-DIAG-CONF-review` 的结论是：T0/T1/T2、`verify:`/`runtime:` 委托、
skip 计分、闭集覆盖、once 写入与 ABI golden **在 `spec/` 与 `docs/rfcs/` 零条款**。
唯一事实来源是 Go 代码、`conformance/targets.yaml` 与 T12a 任务文件。

由此产生三个可观察后果：

1. **符合性声称无仲裁**：`buildinfo.ConformanceLevel = 2` 是常量
   （`internal/buildinfo/info.go:8`）。`compareDeclaration` 只把 `conformance.yaml`
   与同一个常量比较（`internal/conformance/runner.go:1057-1071`）。这不证明任何检查
   通过。
2. **skip 可以伪装成干净结果**：`scc conformance` 在存在 required skip 时仍打印
   `conformant`（`cmd/scc/main.go:196-220`）。`targets.yaml` 的 gin 条目
   `scenarios: false` 更直接：T2 块整段不运行，报告里既无 pass 也无 skip。
3. **产物所有权只有代码**：`once: true` / `abi:` 是作者可写键；`.scc-manifest.json`
   记录 `generated|written_once|preserved`；once-ABI golden 由 IR 提取。三者无规范
   条款（RFC-0019 为 `accepted 未吸收`）。

本文的动机是**把已执行事实写成可判定条款**，不是重新设计编译器。

---

## 3. Scope and terminology

### 3.1 两个「extension」必须分开

`conformance.extensions` 与 `conformance/extensions/*.x6` 是两件事。混用会让
「声明了能力」与「执行了检查」互相冒充。

| 维度 | **能力扩展**（capability extension） | **扩展检查套件**（extension suite） |
|------|--------------------------------------|--------------------------------------|
| 载体 | `conformance.yaml` 的 `conformance.extensions` 键 | `conformance/extensions/<id>.x6/` 目录 |
| 语义 | 实现声称支持超出 BM Spec 的能力名空间 | 验证某扩展能力的测试资产集合 |
| 选择方式 | 声明 | `scc conformance --extension <id>` |
| 选择后果 | 不执行检查 | 只执行该套件；不改变 `conformance.extensions` |
| 失败后果 | `CONF-002`（warning，本版未实现） | 检查失败或 skip |
| 规范落点 | `spec/07` §5 | 本 RFC §4.2、§10 |

**Normative requirement（本文的术语选择）：**

| # | 义务 | 级别 |
|---|------|------|
| E1 | 不带限定的 **extensions** MUST 只指**能力扩展**。检查套件 MUST 称 **suite**，并以 `<id>.x6` 标识 | MUST |
| E2 | 套件 ID MUST 取自实现声明的闭集；未知或重复的 ID MUST 在检查执行前判为错误 | MUST |
| E3 | 声明能力扩展 MUST NOT 被解读为「对应套件已执行」；执行套件 MUST NOT 增删 `conformance.extensions` | MUST |
| E4 | 符合性报告 MUST 分列 **声明的能力扩展** 与 **执行的检查套件** | MUST |
| E5 | 能力扩展条目 MUST 给出名空间与文档链接；MUST NOT 与标准构造同名异义 | MUST |

**Known delta（informative）：** 参考实现的 `ExtensionIDs` 是套件闭集
（`internal/conformance/extensions.go:5-15`，9 项）；`conformance.yaml` 的
`extensions` 是能力声明（`pattern.lookup`、`presentation.x6`）。字符串
`presentation.x6` 同时出现在两处，但按 E3 它们是两个角色。本批不重命名，不用
一次改名制造第二个迁移面。另外，CLI 现行输出把**执行的套件**打印为
`extension: <id>`（`cmd/scc/main.go:204-206`），E4 要求改成分列
`capabilities declared` 与 `suites executed`。

### 3.2 本文不覆盖

Target manifest 字段闭集与词汇（RFC-0024 / `spec/10`）；诊断码命名空间与号位纪律
（`spec/06` §5.3）；RFC-0019 的 Declared Service 声明形状与 export 投影；Level 3 能力
（本版 Unspecified）。

---

## 4. Tier model

### 4.1 三层定义

| 层 | 检查对象 | 执行者 | Check ID | 可 skip | 典型检查 |
|----|----------|--------|----------|---------|----------|
| **T0** | 与 target 无关的编译结果 | runner 自身 | 无前缀（默认 T0） | **否** | normalize、expand、projection golden、diagnostics、determinism、no-publish、闭集覆盖、补丁负例 |
| **T1** | 某个 target 产出的静态产物 | target 声明的 `verify:`；runner 执行 | `t1.` | 是（工具链/镜像缺失） | 构建、静态检查、迁移文件、once-ABI golden |
| **T2** | 某个 target 的运行中服务 | target 声明的 `runtime:`；runner 驱动 | `t2.` | 是（工具链缺失、场景不适用） | scenario、derived smoke、action 行为 |

**Normative requirement：**

| # | 义务 | 级别 |
|---|------|------|
| T1 | 检查的层 MUST 由其 Check ID 前缀决定：无前缀 = T0，`t1.` = T1，`t2.` = T2。MUST NOT 按目录推断层 | MUST |
| T2 | T0 检查 MUST 可在没有 target 工具链的环境中执行。T0 的不可执行 MUST 判为失败，MUST NOT 记为 skipped | MUST |
| T3 | T1/T2 检查 MUST 只在本轮编译实际产出的 target 上执行 | MUST |
| T4 | 一个扩展套件 MAY 同时贡献 T0、T1、T2 检查（例：`actions.x6` 的 `t1.action_verify.*` / `t2.action_behavior.*`）。层仍按 ID 判定 | MUST |

### 4.2 目录树与检查类映射

```
conformance/
  level-1/
    quote-to-cash/
      input/business.ir.yaml
      expected/                  # 5 件套，见 spec/07 §4.2
    negative/                    # error 诊断用例          → T0
    warnings/                    # warning 诊断用例        → T0
  level-2/
    quote-to-cash/
      manifest.yaml              # version/level/case/status/profile/tests（+ excluded）
  level-3/                       # 本版 Unspecified
  extensions/
    <id>.x6/
      manifest.yaml              # 补丁用例与断言           → T0（编译侧）
      expected/                  # 产物 golden              → T0
      scenarios/                 # 若 target 驱动            → T2
  targets.yaml                   # T1/T2 注册表
  goldens/targets/<entry>.once-abi.json   # T1 golden
```

| 目录 / 检查类 | 层 | 判定 |
|---------------|----|------|
| `level-1/<case>/input|expected` | T0 | normalize / expand / projection / diagnostics 的字节或结构比较 |
| `level-1/negative/`、`level-1/warnings/` | T0 | 诊断码包含 / 排除 / 计数 |
| `level-2/<case>/input|expected` | T0 | 同上，累计到 Level 2 |
| `extensions/<id>.x6/manifest.yaml` 的 `negative_patch` / `positive_patch` | T0 | 补丁后编译结果与诊断断言 |
| `extensions/<id>.x6/expected/*` 的产物 golden | T0 | 产物字节比较 |
| 闭集覆盖（`ClosedSet`） | T0 | 注入每个闭集值，产物必须可区分 |
| `targets.yaml` → target `verify:` | T1 | 声明的命令在 target 产物子树内执行 |
| `targets.yaml` → `once_abi: true` | T1 | IR 子集与 golden 比较，无语言工具链 |
| `targets.yaml` → `scenarios: true` + target `runtime:` + `scenarios/*.yaml` | T2 | 起服务、重置、跑场景 |
| `scenarios/smoke.yaml` 派生的读写/缺参场景 | T2 | 从 wire contract 与 TIR 派生，不读被测实现 |

**Informative：** `conformance/level-2/quote-to-cash/manifest.yaml` 的实际字段是
`version / level / case / spec_version / status / profile / tests / excluded`。
`spec/07` §4.2 旧树写的 `source_model + source_ir` 是陈旧描述，本批就地勘误。

### 4.3 target 委托原则

**Normative requirement：**

| # | 义务 | 级别 |
|---|------|------|
| D1 | runner MUST 执行并判定；target MUST 声明检查。检查内容 MUST NOT 由 runner 猜测或补全 | MUST |
| D2 | 每个语言工具链命令 MUST 只出现在 target manifest 的 `verify:` / `runtime:`。编译器与 runner MUST NOT 内嵌、推断或硬编码语言工具链命令 | MUST |
| D3 | runner MAY 调用通用执行载体（`/bin/sh`、容器运行时）。通用载体 MUST NOT 成为夹带未声明语言命令的通道；实际命令 MUST 来自 manifest | MUST |
| D4 | `verify_targets` MUST 只指名本轮编译的 backend 或 frontend。指名其他 target MUST 判为 manifest 错误 | MUST |
| D5 | target 声明的前置条件缺失（工具链、镜像）MUST 记为 skipped，并记录原因与 required。MUST NOT 记 pass，MUST NOT 静默丢弃，MUST NOT 判为产物缺陷 | MUST |
| D6 | target 未产出被检查的子树 MUST 判为失败，MUST NOT 记为 skipped。skip 只用于**环境**缺前置，不用于**产物**缺失 | MUST |
| D7 | 检查 MUST 在 target 自己的产物子树内执行；MUST NOT 在仓库根或另一 target 的子树内执行 | MUST |

### 4.4 报告形状

报告 MUST 至少包含：

1. 规范版本与声称 Level；
2. 每层 `passed` / `skipped` 计数；
3. 每个 skip 的 Check ID、原因、`required` 标记；
4. 每个 `not_run` 的条目与层（见 §5.4）；
5. 声明的能力扩展与执行的套件，分列（E4）。

`T0` 的 skipped 计数 MUST 恒为零。非零即违反 T2。

---

## 5. Scoring: pass, fail, skip, not_run

### 5.1 四态

| 状态 | 定义 | 计入 passed | 使本轮失败 |
|------|------|-------------|------------|
| **pass** | 检查已执行，期望满足 | 是 | 否 |
| **fail** | 检查已执行，期望不满足 | 否 | 是（`CONF-001`） |
| **skip** | 检查被请求，但因环境缺 target 声明的前置而未执行 | **否** | 仅当 `required` |
| **not_run** | manifest 主动关闭该层/该块，检查未被请求 | **否** | 否，但必须报告为覆盖缺口 |

### 5.2 Normative requirement

| # | 义务 | 级别 |
|---|------|------|
| S1 | skip MUST NOT 计入 passed，MUST NOT 被静默丢弃，MUST 携带原因与 `required` | MUST |
| S2 | `required` 的判定 MUST 为 `entry.required ∨ check.required`。在 `targets.yaml` 注册的 T2 scenario，其 skip MUST 继承 `entry.required`；其他套件的场景 MUST 声明其 `required` 归属 | MUST |
| S3 | 报告 MUST 按层给出 passed 与 skipped 计数，并逐条列出 skip | MUST |
| S4 | `required` skip 数大于零时，本轮 MUST NOT 声称该 Level 或该 target 层符合；支撑声称的运行 MUST 报 `CONF-001` | MUST |
| S5 | T0 MUST 不产生 skip。T0 的 skipped 计数非零 MUST 判为实现错误 | MUST |
| S6 | `not_run` MUST 在报告中按条目与层枚举。`required: true` 的条目关闭某层时，MUST 报为**声明的覆盖缺口** | MUST |
| S7 | `not_run` 的层 MUST NOT 被描述为「通过」「零 skipped」或「已覆盖」 | MUST |
| S8 | skip 的计数口径 MUST 声明其 severity 域。补丁断言的 severity 域按用例类型分开，见 §8 M6a / M6b：`negative_patch` 计 **error** 级，`positive_patch` 计**任意 severity** | MUST |

**Known delta（informative）：** 参考实现满足 S1–S3、S5，未满足 S4 的退出语义
（`cmd/scc/main.go:196-220` 无条件打印 `conformant`）与 S6/S7
（`scenarios: false` 的 T2 块完全不进入报告）。收敛留代码批。

### 5.3 skip 与失败的区别

- 环境缺工具链：服务未起、`php`/`npm`/`go`/`docker` 不在 PATH、镜像未构建 ⇒ **skip**。
- 产物缺失、命令存在但退出码不符、stdout 不符 ⇒ **fail**。
- 场景声明了本轮未产出的 target 集合 ⇒ **skip**（场景不适用），原因必须写明。
- T0 的任何无法执行（输入缺失、golden 缺失、解析失败）⇒ **fail**。

### 5.4 `not_run` 的必要性

`not_run` 表示**没有请求检查**，不是 skip。`scenarios: false` 的 required 条目若只按
pass/skip 统计，会得到「零 skipped、零 failed」的干净数字，但行为覆盖为零；`not_run`
把这个事实显式化。

---

## 6. Level claim and buildinfo

### 6.1 判定规则

**Normative requirement：**

| # | 义务 | 级别 |
|---|------|------|
| L1 | 声称 Level N MUST 表示：Level 1..N 的 T0 核心门槛全部执行并通过 | MUST |
| L2 | 声称 Level N 时，该声称范围内被标 `required` 的检查 skipped 数 MUST 为零 | MUST |
| L3 | Level 声明 MUST 由同一次套件执行结果推导。`buildinfo` MAY 缓存该值用于 `scc version`，但缓存 MUST NOT 取代套件结果 | MUST |
| L4 | 发布声明（`conformance.yaml`）MUST 与运行结果一致。两个常量互相相等 MUST NOT 被视为验证 | MUST |
| L5 | 扩展套件与 T1/T2 检查 MUST NOT 抬高 Level。target 层覆盖 MUST 作为**单独的声称**报告，并列出条目与层 | MUST |
| L6 | Level 3 在本版 Unspecified。声称 Level 3 MUST 被拒绝 | MUST |
| L7 | 报告 MUST 区分「Level N（T0 核心）」与「Level N + 条目 X 的 T1/T2」 | MUST |

**Why L5：** Level 1/2 是编译器能力。T1/T2 是某个 target 实现的能力。把两者混成
一个数字，会让「换一个 target 后行为全绿」变成不需要证据的推断。

### 6.2 参考实现现状（informative，不构成本文要求）

| 事实 | 位置 |
|------|------|
| `ConformanceLevel = 2` 是常量 | `internal/buildinfo/info.go:8` |
| `CurrentDeclaration` 的 `extensions` 是硬编码两项 | `internal/buildinfo/info.go:26-36` |
| `Run` 在 `Level == 0` 时直接取该常量 | `internal/conformance/runner.go:95-101` |
| `compareDeclaration` 比较 `conformance.yaml` 与同一常量 | `internal/conformance/runner.go:1057-1071` |
| CLI 在 required skip 存在时仍打印 `conformant` | `cmd/scc/main.go:196-220` |

收敛路径：先由代码批让 `Run` 返回「已证明的 Level」，再由 CLI 用该值替换常量；
`conformance.yaml` 保留为发布快照，但必须与运行结果比较。

---

## 7. once / ABI 产物所有权

### 7.1 与 RFC-0019 的关系

[RFC-0019](RFC-0019-declared-service-export.md) 为 `accepted`，但规范落点台账为
**「accepted 未吸收」**（[docs/rfcs/README.md](README.md)）。其 §11.2 已勘误：
现行 once 写法是 overlay 注册表的**条目式 `once: true`**，不是顶层路径列表。
本文**不吸收** Declared Service 的声明形状；本文只固定 once/ABI 的**符合性侧**
最小 MUST。二者均已 `accepted`；所有权条款落 `spec/06` §2.2（Render）或
`spec/07` §4.4（待阶段 B 回写）。

### 7.2 Normative requirement

| # | 义务 | 级别 |
|---|------|------|
| O1 | 每次编译 MUST 发布机器可读所有权清单（参考实现：`.scc-manifest.json`），逐文件记录 `generated` / `written_once` / `preserved` | MUST |
| O2 | 发布时，清单外的文件 MUST 被清除；MUST NOT 留下无主的旧产物 | MUST |
| O3 | once 文件已存在时 MUST NOT 被覆盖。其内容 MUST 归开发者所有 | MUST |
| O4 | `abi` MUST 只声明在带 `once: true` 的条目上。在非 once 条目声明 `abi` MUST 判为 manifest 错误 | MUST |
| O5 | `abi` 的 kind 集合 MUST 为闭集。未列 kind MUST 判为 manifest 错误，MUST NOT 静默忽略 | MUST |
| O6 | once-ABI 的期望值 MUST 从 IR 提取（参考实现：`ExtractOnceAbi`），MUST NOT 读取 once 文件自身 | MUST |
| O7 | once-ABI 比较 MUST 使用规范化后的稳定序列化。子集漂移 MUST 判为 T1 失败 | MUST |
| O8 | 声明了 once 路径但本轮未产出 MUST 被报告。MUST NOT 静默当作成功 | MUST |
| O9 | 所有权清单 MUST 使用相对路径且不含时间戳，以保持确定性比较 | MUST |

**现行 kind 闭集（reference）：** `read_shape`、`service_signature`
（`internal/render/v2/registry.go:47`）。

**O6 的理由：** 如果 golden 从 once 文件生成，手写代码会给自己发合格证。期望必须
来自被测代码之外的派生产物。

**O8 的现行承载：** `describeMissingOnceOutputs` 返回
`declared once but not produced by any template: …`
（`internal/compile/manifest.go:243-264`）。它是报告字符串，不是错误。本文要求
「可见」，不要求升级为 error；是否升级留 owner。

**与 T1 的关系：** once-ABI 检查的 Check ID 是 `t1.once_abi.<entry>`，归 **T1**：
它静态判定 target 产物所依赖的 IR 子集，不执行 target 运行时。它的 golden 位于
`conformance/goldens/targets/<entry>.once-abi.json`。

---

## 8. Extension manifest（补丁用例）最小 MUST

GAP-INFRA-5。现行 manifest 由 `internal/conformance/negativepatch.go:38-131` 解码。

| # | 义务 | 级别 |
|---|------|------|
| M1 | `version`、`extension`、`tests[]` MUST 存在。`tests[].type` MUST 取自闭集 `{generated_target, negative, negative_patch, positive_patch}` | MUST |
| M2 | 补丁用例 MUST 声明 `id`、`base`、至少一个 `patches`；`negative_patch` MUST 声明至少一个 `expect_codes` | MUST |
| M3 | `patches[].op` MUST 取自闭集 `{add, replace, remove}`。未知 `type` 或 `op` MUST 判为 manifest 错误，MUST NOT 静默忽略 | MUST |
| M4 | `patches[].file` MUST 相对 `base` 解析。`patches[].path` MUST 是 RFC 6901 JSON Pointer；空指针 MUST 表示文档根 | MUST |
| M5 | `expect_codes` MUST 为包含语义；`absent_codes` MUST 为排除语义；`exactly_codes` MUST 为计数语义 | MUST |
| M6a | 每条补丁断言 MUST 声明其计数的 severity 域。`negative_patch` 的 `expect_codes` / `absent_codes` / `exactly_codes` MUST 按 **error** 级计数；同码 warning MUST NOT 满足包含断言，也 MUST NOT 触发排除或计数断言 | MUST |
| M6b | `positive_patch` 的 `expect_codes` / `absent_codes` MUST 按**任意 severity**计数：warning 出现即满足包含断言，也即触发排除断言 | MUST |
| M7 | `status` 字段无消费方。它 MUST 被明确标为 informative，或从 manifest 移除；MUST NOT 作为符合性证据 | MUST |
| M8 | `pipeline` MUST 取自实现声明的闭集；未知值 MUST 判为 manifest 错误。新用例 SHOULD 显式写 `v2` | MUST |
| M9 | 未知字段 SHOULD 被拒绝。至少，未知的 `type` / `op` / `pipeline` MUST 被拒绝 | SHOULD / MUST |

**Severity 域的分界（reference）：** M5 只定义包含 / 排除 / 计数的语义，不规定 severity 域；
severity 域由 M6a / M6b 按用例类型规定，二者不重复。参考实现的两个谓词不同，且这是有意的：
`negative_patch` 用 `hasDiagnosticCode`（仅 error，`internal/conformance/runner.go:1012-1019`），
同码 warning 不得冒充负例点名的 error；`positive_patch` 用 `hasDiagnostic`（任意 severity，
`internal/conformance/runner.go:1021-1032`），因为正例的期望结果本身可能就是 warning，限定
error 会让断言不可满足（`internal/conformance/negativepatch.go:668-688`）。
[`spec/07` §4.2](../../spec/07-conformance.md) 的断言键表已与参考实现对齐，本 RFC 与之同口径。

**Why M7：** 146 处 `status: pass` 是自述。`spec/07` §4.1 已规定符合性依赖可执行
测试，不依赖 implementer 自述。

---

## 9. T2 scenario（GAP-INFRA-9）

| # | 义务 | 级别 |
|---|------|------|
| B1 | scenario MUST 与 target 无关。MUST NOT 指名框架、语言或工具链 | MUST |
| B2 | 断言值形态 MUST 取自闭集 `literal` / `{regex}` / `{exists}` / `{absent}`。未知形态 MUST 判为 scenario 错误 | MUST |
| B3 | 期望值 MUST 来自与被测 HTTP 栈无关的派生产物（wire contract、TIR 必写参数、smoke 矩阵）。MUST NOT 从被测实现的响应复制 | MUST |
| B4 | 缺参拒绝 MUST 在授权满足之后判定。理由 MUST 成文：先判 403 会遮住 400，使「参数校验缺失」永远不可见 | MUST |
| B5 | 场景声明了本轮未产出的 target 集合时 MUST 记为 skip，MUST NOT 记为 fail 或 pass | MUST |
| B6 | `scenarios/smoke.yaml` MUST 被当作派生矩阵，不是 scenario 本身。它 MUST NOT 计入场景数 | MUST |
| B7 | 场景文件 MUST 按稳定顺序执行；文件名排序 MUST 是确定性的 | MUST |

---

## 10. CLI 入口最小契约（GAP-INFRA-10）

`scc conformance` 是 Profile 引用的入口（`spec/level-1-profile.md:207`）。其余子命令
是参考实现的便利入口，不是作者面契约。

| # | 义务 | 级别 |
|---|------|------|
| C1 | `scc conformance` MUST 接受 `--suite <path>`、`--templates <path>`、`--level 1\|2\|all`、可重复的 `--extension <id>` | MUST |
| C2 | 未知或重复的 `--extension` ID MUST 在执行前判为错误 | MUST |
| C3 | 退出码 0 MUST 表示：本轮所有已执行检查通过，且没有 required skip 使声称失效。否则 MUST 非零 | MUST |
| C4 | 输出 MUST 包含 §4.4 的五类信息 | MUST |
| C5 | `--level all` MUST 表示实现声称的 Level；该值 MUST 来自运行结果，不得来自常量 | MUST |
| C6 | `scc codes` 类机器产物 MUST 覆盖机器码表全集，见 `spec/06` §5.3 D6 | MUST |

**Known delta（informative）：** 现行 `fatal` 只覆盖 runner 返回 error 的情形；required
skip 不改变退出码。现行 `--level all` 解析为 2，不读取声称值。C3 与 C5 是代码批的
收敛目标。

---

## 11. Corpus evidence

本文不主张语料证据。它是符合性机制，不是语言能力。

| # | 证据 | 位置 | 强度 |
|---|------|------|------|
| F1 | 审计逐条结论：T0/T1/T2、`verify:`/`runtime:`、skip、once/abi 零立法 | `reports/sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md` §2、§4 GAP-INFRA-4/5/8/9/10 | high（源码逐行） |
| F2 | 「runner executes and judges, the target declares」 | `internal/conformance/targetlayer.go:21-31` | high |
| F3 | `SkippedCheck` 三字段；required 组合规则 | `internal/conformance/targetlayer.go:33-42,173,274` | high |
| F4 | Tier 划分与 ID 前缀 | `internal/conformance/runner.go:33-90` | high |
| F5 | `targets.yaml` 注册项与 gin 的 `scenarios: false` 覆盖缺口 | `conformance/targets.yaml:15-133` | high |
| F6 | `buildinfo` 常量与 declaration 自比较 | `internal/buildinfo/info.go:8,26-36`；`internal/conformance/runner.go:1057-1071` | high |
| F7 | once 写入、manifest、missing-once 报告 | `internal/render/v2/emit.go:38-46`；`internal/compile/manifest.go:18,243-264` | high |
| F8 | once-ABI 提取、kind 闭集、golden 比较 | `internal/render/v2/onceabi.go:62`；`internal/render/v2/registry.go:47`；`internal/conformance/onceabi.go:30-85` | high |
| F9 | 补丁断言字段与 severity 口径（负例 error / 正例任意 severity） | `internal/conformance/negativepatch.go:38-131,303-312,610-624,689-746`；`runner.go:1012-1032` | high |
| F10 | scenario 闭集与派生期望 | `internal/conformance/scenario.go:26-33`；`internal/conformance/derived.go:14-33` | high |
| F11 | RFC-0019 的 `accepted 未吸收` 状态 | `docs/rfcs/README.md` 规范落点台账 | high |
| F12 | 外部语料 | — | 无。本文不作语料完备性声称 |

---

## 12. Alternatives

| # | 方案 | Trade-off | 结论 |
|---|------|-----------|------|
| A1 | 维持现状：三层只在 Go 与 `targets.yaml` 注释里 | 零改动；但符合性声称无仲裁，skip 可伪装干净 | 拒绝 |
| A2 | 两层：T0 + 「target 检查」，静态与行为合并 | 少一层；但静态检查的 skip（工具链缺失）与行为检查的 skip（服务起不来/场景不适用）语义不同，合并后无法判定「静态过了、行为未跑」 | 拒绝 |
| A3 | 编译器内建语言工具链（内置 PHP/Node 构建器） | 开箱即用；但把编译器绑定到语言，违反 target 通用性与 RFC-0024 的方向 | 拒绝 |
| A4 | Level 由 `buildinfo` 常量声明，套件只做回归 | 简单；但常量与结果可长期背离，且 required skip 不影响声明 | 拒绝 |
| A5 | skip 计入 pass 的「软通过」 | 报告好看；但把环境缺失伪装成能力，直接违反 `spec/07` §4.1 | 拒绝 |
| A6 | 把 `conformance.extensions` 重新定义为「套件列表」，能力声明改名 | 术语单一；但会改动 `spec/07` §5、`conformance.yaml`、`buildinfo` 与已发布声明，迁移面最大 | 拒绝（本版） |
| A7 | once 归属靠「文件已存在就不覆盖」，不写 manifest | 机制最小；但无法清除旧产物、无法审计谁拥有哪个文件 | 拒绝 |
| A8 | ABI golden 从 once 文件提取 | 实现简单；但被测代码给自己签发合格证，漂移永远不可见 | 拒绝 |

---

## 13. Pattern vs Kernel

不新增 Kernel 概念、Pattern 参数或 BIR 字段。本文约束**符合性执行器**与**产物所有权**，
是 `spec/07` 的元规则，不是作者可声明的模型构造；因此不需要「为什么不能是 Pattern」
的论证。

---

## 14. Spec impact

| 文件 | 变更 | 状态 |
|------|------|------|
| [spec/07 §2](../../spec/07-conformance.md) | 增加一句：Level 声明必须由套件结果推导，常量可缓存但不得取代结果 | 本批 |
| [spec/07 §4.2](../../spec/07-conformance.md) | 勘误目录树：删除不存在的 `source_model + source_ir`；补 `extensions/` 与 `targets.yaml` | 本批 |
| [spec/07 §4.4](../../spec/07-conformance.md) | 新增：三层定义摘要、五条现行边界、目录/检查类映射、RFC-0032 指针 | 本批 |
| [spec/07 §5](../../spec/07-conformance.md) | 新增 §5.1：能力扩展 vs 扩展检查套件的术语与 MUST | 本批 |
| [spec/07 §7](../../spec/07-conformance.md) | 增加一句：`CONF-*` 是 runner 结果码，不是结构化诊断码 | 本批 |
| `spec/06` §2.2（Render） | once 所有权条款的候选落点 | 待阶段 B 回写 |
| `spec/07` §4.4 | Level 推导、once/abi、manifest、scenario、CLI 的完整 MUST | 待阶段 B 回写 |
| Level Profile | 不增加任何符合性要求 | 无变更 |

**RFC-0019 状态：** 保持 `accepted 未吸收`。本文不把它升级，也不声称其 service 形状
已符合。

---

## 15. Conformance impact

| 范围 | 影响 |
|------|------|
| Level 1 / Level 2 核心 | 无新增要求。T0 门槛不变 |
| T1 / T2 | 成为**独立的 target 层声称**。`targets.x6` 的 required 条目必须在声称范围内零 skipped |
| `once_abi` | 归 T1；不改变 Level |
| 扩展套件 | 不改变 Level；报告必须分列「声明的能力扩展」与「执行的套件」 |
| Level 3 | 仍为 Unspecified；声称必须被拒绝 |

**不重开** D-47 / S3-0 的既有裁决：本文不为 Level 2 增加 target 工具链要求。

---

## 16. Migration

1. **BIR / 作者声明**：无迁移。无新字段、无新语法。
2. **`conformance.yaml`**：形状不变。语义从「发布快照」变为「运行结果的发布快照」；
   实现必须在运行时校验两者一致。
3. **报告与 CLI**：新增 `not_run` 枚举、required skip 标记、声明/套件分列。旧输出
   的 `✓` / `⊘` 行可保留。
4. **`targets.yaml`**：本批不改。gin 条目的 `scenarios: false` 继续是已登记的覆盖
   缺口，按 §5.4 报 `not_run`，不改 `required`。
5. **golden**：不 regen。once-ABI golden 已由 IR 提取，迁移只补条款。
6. **代码批次**（后续）：Level 推导、required skip 退出码、`CONF-002`、`status` 字段
   处置、`presentation.x6` 的角色分列。

---

## 17. Test plan

本批为纯文本，不执行。下列用例进入后续代码批。

| # | 用例 | 层 | 期望 |
|---|------|----|------|
| P1 | 删除 PATH 上的 `php`，跑 `targets.x6` 的 crm 条目 | T1 | `t1.target_verify.crm.laravel.*` 记 skip，原因含工具链；不记 pass |
| P2 | 同上，且条目 `required: true` | 声称 | 退出码非零；`CONF-001`；不打印 `conformant` |
| P3 | `verify_targets` 写入不属于本轮编译的 target | manifest | 执行前失败 |
| P4 | T0 负例 golden 缺失 | T0 | fail，不是 skip |
| P5 | `scenarios: false` 的 required 条目 | T2 | 报告 `not_run: t2`，不是「零 skipped」 |
| P6 | 场景声明未产出的 target 集合 | T2 | skip，原因可见 |
| P7 | 缺参场景在无权限主体上执行 | T2 | 仍判 400/缺参，不被 403 遮住 |
| P8 | 修改 once 文件后重编译 | once | 字节不变，`preserved` 记录 |
| P9 | 删除 once 文件后重编译 | once | 重新 seed，`written_once` 记录 |
| P10 | 修改 IR 使 once-ABI 子集漂移 | T1 | `t1.once_abi.<entry>` fail |
| P11 | 删除 once-ABI golden | T1 | fail（缺基线不是 pass） |
| P12 | 发布目录放入清单外文件 | once | 发布后该文件不存在 |
| P13 | 声明 `abi: {unknown_kind: x}` | manifest | 加载失败 |
| P14 | `--extension` 重复或未知 | CLI | 执行前失败 |
| P15 | 声明 `presentation.x6` 但不传 `--extension presentation.x6` | 术语 | 报告声明存在、套件未执行；不推断已覆盖 |
| P16 | `--level 3` | Level | 拒绝 |

---

## 18. Open issues

1. **T1/T2 是否属于 Level 2 声称**：本文选择「独立 target 层声称」（L5）。若 owner
   要求把某个 target 的 T1/T2 纳入 Level 2，需要新增一条显式条款，不能靠推断。
2. **`presentation.x6` 的命名**：本文用 E3 区分角色，不做改名。若后续改名，需同时
   改 `conformance.yaml`、`buildinfo`、`ExtensionIDs` 与报告。
3. **`CONF-002`**：`spec/07` §7 定义 warning，但参考实现零产出。保留条件还是降为
   informative，留 owner。
4. **`status` 字段**：删除还是标 informative。本文允许两者，要求 M7。
5. **once 未产出**：当前为报告字符串。是否升级为 warning/error，留 owner。
6. **T0 扩展套件的层归属**：`actions.x6` 同时产出 T0/T1/T2。本文按 ID 判定（T1）。
   若未来套件目录需要声明层，应新增 manifest 字段，不在本文发明。
7. **`targets.x6` 的 gin 条目**：`scenarios: false` 持续期间，T2 覆盖为零。翻转条件
   已在 `conformance/targets.yaml` 注释与 `gap.md` GAP-008 登记；本文不改变它。

## 19. Traceability

| 主题 | 链接 |
|------|------|
| 审计报告 | [CAP-INFRA-DIAG-CONF-review.md](../planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md) |
| 施工单 | [capability-audit-rulings-workbuddy.md](../planning/integrate-sc-mini/tasks/capability-audit-rulings-workbuddy.md) |
| 参考实现 runner | `internal/conformance/runner.go`、`targetlayer.go`、`onceabi.go` |
| target 注册表 | `conformance/targets.yaml` |
| once 写入 | `internal/render/v2/emit.go`、`internal/compile/manifest.go` |
| 本文落点 | [spec/07 §4.4](../../spec/07-conformance.md) |
