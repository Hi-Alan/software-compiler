# 07 — Conformance

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

---

## 1. Purpose

本章定义 **Conformance Level**（一致性级别）的声明方式、级别结构与符合性判定原则。本版本固定 Level 1/2 Core；每个 Level 的唯一能力边界以对应 Profile 为准。

设计依据：[theory/BM-SPEC.md §4.3](../theory/BM-SPEC.md)。

---

## 2. Conformance Declaration

实现（编译器、验证器、编辑器等）若要声称符合 BM Spec，MUST 公开声明：

```yaml
conformance:
  spec_version: "0.3.0-rc.1"
  level: 1                         # 1 | 2 | 3
  extensions: []                   # 非标准扩展列表，见 §5
```

**Normative requirement：**

- 声明 Level N 的实现 MUST 满足 Level 1..N 的全部 MUST 要求；
- 声明的 Level MUST 由可执行符合性套件的实际结果推导（§4.4）；实现 MAY 在构建信息中缓存该值，但缓存 MUST NOT 取代套件结果；
- 不得声称符合未在 BM Spec 中定义的能力（即使语料中有证据）；
- 不得将 MVP 实现细节（如仅支持 YAML 输入）隐含为 Level 1 要求，除非本章或下层章节显式写入。

---

## 3. Level Structure

```mermaid
flowchart TD
    L1["Level 1<br/>Kernel + crud"]
    L2["Level 2<br/>+ Expression + 权限族 + lifecycle"]
    L3["Level 3<br/>+ approval + ActionRule/Capability + 数据/分析族 + Capability Registry"]

    L1 --> L2 --> L3
```

| Level | 设计意图（informative） | 本版本规范状态 |
|-------|------------------------|---------------|
| **Level 1** | Kernel 元模型 + `crud` Pattern | **Normative RC** — 见 [Level 1 Profile](level-1-profile.md) |
| **Level 2** | + master-detail + 标量 CEL + lifecycle + ownership/RBAC | **Normative RC** — 见 [Level 2 Profile](level-2-profile.md) |
| **Level 3** | + approval（自由 workflow 图不入库；见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)）+ 数据/分析族 + Capability Registry | **Unspecified in this version** |

**Informative note（后续版本候选，非 Level 2 Core 要求）：**

- 字段类型扩展 — **已于 0.3.0 规范**（[RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)）
- 多对多、关系属主强度、唯一约束、display 声明
- Expression 层（含 master-detail 门控聚合）
- 权限族：ownership / org-scope / rbac / field-security / **sharing**（G10）
- 权限组合代数中 ownership/rbac-wide 的单调 OR 子集已纳入 Level 2 Core；其它 grant 源延后。
- RFC-0002 的权限传导、L3-P/L3-C 与 WSB 未被当前 Profile 纳入。
- lifecycle + master-detail + lookup + tree

来源：[corpus/inventory.md §6.1](../corpus/inventory.md)。

**Informative note（Level 3 候选）：**

- approval（BPF 中间层参数）
- sequence、document-flow、snapshot、multi-company
- G2 动作机制、Capability Registry
- reporting 的**交叉表 / 财年 / 层级**（本代 reporting 仅运营统计面，见 [RFC-0018](../docs/rfcs/RFC-0018-reporting-metrics-breakdown.md) §范围边界；归 S7a）

来源：[corpus/inventory.md §6.2](../corpus/inventory.md)。

---

## 4. Conformance Testing

### 4.1 原则

符合性判定 MUST 依赖 **可执行测试**，而非 implementer 自述。规范文档说人话，**golden 测试套件才是仲裁者**（[theory/BM-SPEC.md §4.2](../theory/BM-SPEC.md)）。

### 4.2 测试套件结构与清单形态

现行目录布局：

```text
conformance/
  level-1/
    quote-to-cash/             # L1 positive goldens
      input/business.ir.yaml   # 同步 examples/quote-to-cash/business.ir.yaml
      expected/                # 五件套
        business.ir.normalized.yaml
        capability.ir.yaml
        backend.ir.yaml
        frontend.ir.yaml
        diagnostics.json
    negative/                  # error diagnostics
    warnings/                  # non-fatal diagnostics
  level-2/
    <case>/
      manifest.yaml            # 可选：覆盖登记
      input/
      expected/
    negative/<case>/
  level-3/
    quote-to-cash/manifest.yaml  # Unspecified；status: pending
  extensions/                  # 扩展检查套件（§5.1），不是能力扩展声明
    <id>.x6/
      manifest.yaml
      input/                   # 可选：套件内基线样本
      expected/                # 可选：产物 golden
      negative/                # 可选：独立负例样本
      scenarios/               # 可选：T2 场景
  targets.yaml                 # T1/T2 检查注册表（§4.4）
  goldens/targets/<entry>.once-abi.json
```

**Level 清单。** `level-N/<case>/manifest.yaml` 的共同字段为 `version`、`level`、`case`、
`spec_version`、`status`、`profile`、`tests`；各用例可再加 `excluded`、`description`、
`tags`、`categories`、`build`、`gate` 等登记字段。`level` 的取值闭集为 `{1, 2, 3}`；
`status` 的取值闭集为 `{executable, pending}`。该清单是覆盖登记；现行 runner 不解析它，
其中任何字段（含 `excluded`）都不产生 pass、skip 或 `not_run` 记录。

> **脚注（STALE-INFRA-1）**：旧版本节把 `source_model` 与 `source_ir` 记为 level-2 清单
> 字段。该形态只存在于 `conformance/level-3/quote-to-cash/manifest.yaml`（`status: pending`）；
> 现行 level-2 清单没有这两个字段。

**扩展检查套件清单。** `extensions/<id>.x6/manifest.yaml` 的形态如下。示例取自
`service.x6`；字段名与断言键以现行清单为准。顶层共同字段为 `version`、`extension`、
`tests`；`presentation.x6` 的 `requires_bir` / `requires_spec` / `status` / `profile` /
`manifest` 属套件元数据，runner 不读取。

```yaml
version: "0.2"                 # 清单格式版本；当前 runner 不读取
extension: service.x6          # 套件 ID；通常与目录名一致
tests:
  - id: svc.000_base_compiles  # 必填；作为检查 ID 的后缀
    type: positive_patch       # 闭集：generated_target | negative | negative_patch | positive_patch
    status: pass               # informative：自述，不是符合性证据
    description: ...           # informative
    pipeline: v2               # 闭集：省略或 v2
    base: input                # 必填；相对清单目录解析
    patches:
      - file: business.ir.yaml # 相对 base 解析
        op: replace            # 闭集：add | replace | remove
        path: /app/title       # RFC 6901 JSON Pointer；空串 = 文档根
        value: Service X6
    expect_codes: []
    absent_codes: [CAP-011, CAP-012]
```

| 断言键 | 语义 | 现行消费范围 |
|--------|------|-------------|
| `expect_codes` | 包含：每个码至少出现一次 | `negative_patch` 按 error 级；`positive_patch` 按任意 severity |
| `absent_codes` | 排除：列出的码不得出现 | 同上 |
| `exactly_codes` | 计数：每个码的出现次数等于声明值；`{X: 0}` 等价于 `absent_codes: [X]` | `negative_patch`，error 级 |
| `expect_no_publish` | 布尔：编译失败时不得产出 output 目录 | `negative_patch` |
| `expect_entity_read_keys` | 实体 → ListKeys / GetKeys 必须携带的读键 | `positive_patch` |
| `expect_projection_view_modes` | view id → `ProjectedView.mode` | `positive_patch` |
| `expect_backend_artifact_contains` | 字符串必须出现在 backend 产物（`.php` / `.go` / `.sql`） | `positive_patch` |
| `absent_backend_artifact_contains` | 字符串不得出现在 backend 产物 | `positive_patch` |

`expect_entity_read_keys` 与 `expect_projection_view_modes` 由 positive runner 支持，现行
8 份清单尚未使用；其余 6 键均有现行用例。

**清单边界。**

- `negative_patch` MUST 声明 `id`、`base`、至少一个 `patches` 和至少一个 `expect_codes`；
  `positive_patch` MUST 声明 `id`、`base`、至少一个 `patches`，并至少声明一条断言。
- `patches[].op` 的未知值 MUST 判为清单错误。`pipeline` 的未知值 MUST 判为错误；编译器只
  接受空值与 `v2`。
- `type` 的取值闭集为 `{generated_target, negative, negative_patch, positive_patch}`。本版
  runner 只执行后两者；其余值不产生检查，MUST NOT 被报告为已执行。
- 条目 `status` 与 `description` 无消费点；顶层 `version` 与 `extension` 也不参与判定。
  四者 MUST NOT 作为符合性证据。
- 解码器另保留一组 v1 形状键；其现行清单无使用，现行 runner 无消费点。新清单 SHOULD NOT
  依赖它们。

**计分与指针。** 断言的 severity 域、pass / fail / skip / `not_run` 四态与报告义务见
RFC-0032 §5；清单的最小 MUST 见 RFC-0032 §8。该 RFC 已 `accepted`；回写本节前，本节只描述现行
执行边界，不把其条款升为现行要求。

参考实现通过 `scc conformance --level all` 累计执行 Level 1/2 全部门槛；扩展检查套件由
`scc conformance --extension <id>` 单独开启（§5.1）。CRM 回归资产位于
[testdata/crm/](../testdata/crm/)，规范套件位于
[conformance/level-1/](../conformance/level-1/)。

Quote-to-Cash 制品分层见 [examples/quote-to-cash/README.md](../examples/quote-to-cash/README.md)：`business.model.yaml` / `business.ir.yaml` / `business.ir.normalized.yaml`。

### 4.3 测试类型

| 类型 | 判定 |
|------|------|
| **Well-formedness** | 输入 BIR → 期望 error/warning 集合 |
| **Expansion** | 输入 BIR → 期望展开后 IR 快照 |
| **Projection** | 输入 BIR → 期望 Target IR 或产物断言（L2 语义保持） |
| **Determinism** | 同一输入两次编译 → 输出等价 |

Level 1 参考套件 MUST 能由仓库测试命令执行；发布形式与跨实现分发协议
**Unspecified in this version**。

### 4.4 分层符合性（T0/T1/T2）与 target 委托

符合性检查分为三层：**T0**（target 无关）、**T1**（target 静态）、**T2**（target 行为）。
完整定义、评分规则、Level 推导、扩展清单与 once/ABI 最小 MUST 见
[RFC-0032](../docs/rfcs/RFC-0032-layered-conformance.md)（`accepted`）。RFC-0032 回写本节前，其
Normative 文本不单独构成现行符合性要求；本节以下条款是
现行边界。

**分析轨（analysis track）的落点。** 分析轨不属于本节 T0/T1/T2 分层符合性：其规范正文为
[spec/12-analytics-track.md](12-analytics-track.md)（Status: **Normative**），分析族
`PRES-033…069` 的 Condition 归属 `spec/12 §7`。分析轨的定级仍为 Level 3 数据/分析族**候选**；
本节不升级 Profile，也不把分析检查纳入 T0/T1/T2 的必需集合。

#### 4.4.1 现行 Normative 边界

| # | 义务 | 级别 |
|---|------|------|
| L1 | 检查由 runner 执行与判定，由 target 声明。语言工具链命令 MUST 只出现在 target manifest 的 `verify:` / `runtime:`；编译器与 runner MUST NOT 内嵌语言工具链 | MUST |
| L2 | 环境缺少 target 声明的前置（工具链、镜像）时，该检查 MUST 记为 skipped，MUST NOT 记为 pass，MUST NOT 静默丢弃；skip MUST 携带原因与 `required` | MUST |
| L3 | T0 检查 MUST 可执行且不依赖 target。T0 的不可执行 MUST 判为失败，MUST NOT 记为 skipped | MUST |
| L4 | 声称 Level N 时，该声称范围内被标 `required` 的检查 skipped 数 MUST 为零 | MUST |
| L5 | 检查的层 MUST 由其 Check ID 前缀决定：无前缀 = T0，`t1.` = T1，`t2.` = T2 | MUST |

#### 4.4.2 目录与检查类映射

下表是摘要；逐项定义见 RFC-0032 §4.2。

| 目录 / 检查类 | 层 | 判定 |
|---------------|----|------|
| `level-1/<case>/`、`level-2/<case>/` 的 `input/` 与 `expected/` | T0 | normalize / expand / projection / diagnostics 比较 |
| `level-1/negative/`、`level-1/warnings/` | T0 | 诊断码包含 / 排除 / 计数 |
| `extensions/<id>.x6/` 的补丁用例与产物 golden | T0 | 编译侧断言 |
| 闭集覆盖检查 | T0 | 每个闭集值必须可区分 |
| `targets.yaml` → target `verify:` | T1 | 声明的命令在 target 产物子树内执行 |
| `targets.yaml` → `once_abi: true` | T1 | IR 子集与 golden 比较（无语言工具链） |
| `targets.yaml` → `scenarios: true` + target `runtime:` + `scenarios/*.yaml` | T2 | 起服务、重置、执行场景 |

一个扩展检查套件 MAY 同时贡献 T0、T1、T2 检查（例：`actions.x6`）。层由 Check ID
决定，**不**由目录决定。

#### 4.4.3 once 写入、staging 所有权与 once-ABI golden（informative）

本小节描述参考实现已执行的产物所有权机制与现行纪律，不新增符合性 MUST。正式条款
候选见 [RFC-0032 §7](../docs/rfcs/RFC-0032-layered-conformance.md)（`accepted`）；该 RFC
回写本节前，本节只描述现行边界，不把其提案条款升为现行要求。

**staging 与发布。** 编译先渲染到输出目录同级的临时 staging 目录，完成后整体替换
输出目录。staging 阶段失败时，旧输出保持不变（见 `internal/compile/output.go` 的
`newStagingDir` / `publishStagingDir`）。

**所有权清单。** 每次编译在输出根发布 `.scc-manifest.json`，逐文件记录（清单自身
除外）`path` / `mode` / `bytes` / `sha256`，once 路径另带 `once: true`（见
`internal/compile/manifest.go`）：

| 模式 | 所有者 | 含义 |
|------|--------|------|
| `generated` | 编译器 | 每次编译重写 |
| `written_once` | 开发者 | 本轮首次 seed；此后不再覆盖 |
| `preserved` | 开发者 | 旧输出中已存在，原字节带入 staging |

路径相对输出根并按字典序排列，记录不含时间戳；确定性比较要求清单本身可复现。
发布是整树替换，因此旧输出中未被带入 staging 的文件不会出现在新输出中——清单是
「这次编译拥有哪些文件」的可检查记录，而不是增量补丁。

**once 写入。** overlay 条目以 `once: true` 声明。once 路径的字节来源按以下顺序确定：

1. 旧输出存在同名文件 ⇒ 原字节拷入 staging，记 `preserved`；渲染结果不覆盖它；
2. 旧输出不存在 ⇒ 渲染 seed 新文件，记 `written_once`；
3. 声明了 once 但本轮没有任何模板产出 ⇒ 编译向 stderr 报
   `declared once but not produced by any template: …`。这是可见性报告，不是编译错误。

已发布为 once 的文件其内容归开发者所有；后续编译不会用重新生成的字节覆盖它。
once 路径的枚举先于渲染：先确定本轮声明的 once 路径，再搬运旧文件，最后渲染。

**once-ABI golden。** `abi` 只允许声明在 `once: true` 的条目上；kind 为闭集
`read_shape` / `service_signature`（`internal/render/v2/registry.go`）。检查纪律：

| 规则 | 现行行为 |
|------|----------|
| 期望值来源 | 从 backend TIR 提取（`ExtractOnceAbi`），不读取 once 文件自身 |
| 比较 | 规范化 JSON 与 `conformance/goldens/targets/<entry>.once-abi.json` 逐字节比较 |
| golden 缺失 | 报错并使该 target 层失败；缺基线不是 pass |
| 子集漂移 | 报错并使该 target 层失败；检查 ID 为 `t1.once_abi.<entry>`，归 T1 |
| 无 ABI 声明 | 不产生检查；当前也不记为 `not_run` |

once 文件是开发者资产，ABI golden 是它的外部基线：期望侧与比较侧都不读 once
文件的字节，因此手写代码不能给自己签发合格证。

**与 `not_run` 的关系。** 层归属与计分见 §4.4.2 与 RFC-0032 §5。本版只有 manifest
主动关闭的块（如 `scenarios: false`）按 `not_run` 报告；`once_abi: false` 尚未分类为
`not_run`，不产生检查也不伪装成通过。

### 4.5 断言族（T0/T1/T2）

本节列出三层符合性现行的断言族、资产载体与判定语义，并给出 `conformance/` 下的
权威落点。断言由 runner 执行并判定；语言工具链命令只来自 target manifest 的
`verify:` / `runtime:`（§4.4.1 L1）。层归属仍由 Check ID 前缀决定（§4.4.1 L5），
目录只是资产的存放位置。RFC-0032 §4、§8、§9 是同一机制的正式条款；该 RFC
回写本节前，本节是现行边界。

#### 4.5.1 断言族清单（Normative）

| 层 | 断言族 | 资产载体 | 判定语义 |
|----|--------|----------|----------|
| T0 | normalize / expand / projection golden | `conformance/level-1/<case>/`、`conformance/level-2/<case>/` 的 `input/` 与 `expected/` | 规范化 IR、展开 IR、Target IR 与诊断的比较 |
| T0 | diagnostics 包含 / 排除 / 计数 | `conformance/level-1/negative/`、`conformance/level-1/warnings/` | 期望诊断码至少出现 / 不得出现 / 出现次数精确相等 |
| T0 | 补丁断言 | `conformance/extensions/<id>.x6/manifest.yaml` 的 `negative_patch` / `positive_patch` | 施加 RFC 6901 补丁后编译；断言键与 severity 域见 §4.2 |
| T0 | 产物 golden | `conformance/extensions/<id>.x6/expected/` | 产物字节或结构比较 |
| T0 | 闭集覆盖 | 扩展套件与 target 词汇的闭集声明 | 每个闭集取值可区分；不得出现不可达或同义取值 |
| T1 | `verify:` | `conformance/targets.yaml` 的 `verify_targets` → target manifest `verify:` | 命令在 target 产物子树内执行；退出码与 stdout RE2 匹配 |
| T1 | once-ABI | `targets.yaml` 的 `once_abi: true` → `conformance/goldens/targets/<entry>.once-abi.json` | 从 TIR 提取的 ABI 子集与 golden 规范化比较（§4.4.3） |
| T2 | scenarios | `targets.yaml` 的 `scenarios: true` + target manifest `runtime:` + 样例 `scenarios/*.yaml` | 起服务、重置、按文件名顺序执行 HTTP 场景并断言响应 |
| T2 | derived smoke | 样例 `scenarios/smoke.yaml` → L4 wire contract + backend TIR | 读键集、缺参拒绝、裁字段缺席的派生断言 |

扩展检查套件 MAY 同时贡献多个层（例：`actions.x6` 的补丁用例归 T0、
`scenarios/` 归 T2）；具体层仍由每条检查的 ID 前缀决定。

**Normative requirement：**

| # | 义务 | 级别 |
|---|------|------|
| A1 | T2 场景文件 MUST 与 target 无关：只使用语义词汇（路径、角色、JSON 期望），MUST NOT 指名框架、语言或工具链 | MUST |
| A2 | `expect.json` 的值形态 MUST 取自闭集：字面量、`{regex: <RE2>}`、`{exists: true}`、`{absent: true}`。未知形态 MUST 判为场景错误 | MUST |
| A3 | 期望值 MUST 来自与被测 HTTP 栈无关的派生产物（L4 wire contract、TIR 必写参数、样例独立声明的 `smoke.yaml`）；MUST NOT 从被测实现的响应复制 | MUST |
| A4 | 缺参拒绝 MUST 在授权满足之后判定。先返回授权失败会遮住参数校验缺失，使该断言永不可见 | MUST |
| A5 | 场景声明的 target 集合本轮未产出时 MUST 记为 skip 并计数；MUST NOT 记为 pass 或 fail | MUST |
| A6 | `scenarios/smoke.yaml` MUST 作为派生矩阵读取，MUST NOT 作为一个场景执行，MUST NOT 计入场景数 | MUST |
| A7 | 场景文件 MUST 按文件名排序执行，排序 MUST 稳定；`smoke.yaml` 在排序后排除 | MUST |
| A8 | 场景步骤 MUST 声明 `status` 或 `status_in`；两者皆无的步骤 MUST 判为加载错误，不得作为空断言执行 | MUST |
| A9 | `keyset` 断言 MUST 以 `wire.read_shapes.<Entity>.<list_keys\|get_keys>` 引用 L4 wire contract；MUST NOT 内联从响应抄录的键集 | MUST |
| A10 | `verify_targets` MUST 只指名本轮编译产出的 backend 或 frontend；指名其他 target MUST 判为 manifest 错误 | MUST |

#### 4.5.2 资产落点（informative）

| 想查 | 位置 |
|------|------|
| T0 Level 1/2 golden 与负例 | `conformance/level-1/`、`conformance/level-2/` |
| T0 扩展检查套件 | `conformance/extensions/<id>.x6/`（`manifest.yaml`、`input/`、`expected/`、`negative/`、`scenarios/`） |
| T1/T2 检查注册表 | `conformance/targets.yaml` |
| T1 once-ABI golden | `conformance/goldens/targets/<entry>.once-abi.json` |
| T1 `verify:` 与 T2 `runtime:` 命令 | target manifest（`templates/<target>/target.yaml`） |
| T2 手写场景与派生矩阵 | 样例的 `scenarios/*.yaml` 与 `scenarios/smoke.yaml` |

`targets.yaml` 中 `scenarios: false` 的条目按 §4.4.3 报告为 `not_run`；关闭原因登记在
该文件的注释与相应 gap 文档中，本节不复制。断言的实际执行顺序、重置与跳过的判定
口径见 RFC-0032 §5（`accepted`）。

---

## 5. Extensions

### 5.1 术语：能力扩展与扩展检查套件

本规范区分两个「extension」，二者 MUST NOT 混用：

| 术语 | 载体 | 含义 |
|------|------|------|
| **能力扩展**（capability extension） | `conformance.extensions` 键 | 实现声称支持的非标准能力名空间 |
| **扩展检查套件**（extension suite） | `conformance/extensions/<id>.x6/`；`scc conformance --extension <id>` | 可选的符合性测试资产；不是能力声明 |

- 不带限定的 **extensions** MUST 只指**能力扩展**。
- 套件 ID MUST 以 `.x6` 结尾。执行套件 MUST NOT 增删 `conformance.extensions`。
- 声明能力扩展 MUST NOT 被解读为「对应套件已执行」。报告 MUST 分列声明的能力扩展与
  执行的检查套件。
- 同一字符串同时出现在两处时，MUST 按字段或目录语境解释为两个不同角色。

### 5.2 声明义务

实现 MAY 声明超出 BM Spec 的**能力扩展**，但 MUST：

1. 在 `conformance.extensions` 中列出名空间与文档链接；
2. MUST NOT 与标准构造冲突或 silent 覆盖标准语义；
3. MUST NOT 使用与标准相同的构造名表达不同语义。

扩展域示例（均需 RFC 后才可进入标准）：G13 实体继承、G14 时态模型。

---

## 6. Relationship to Correctness Levels

BM Spec Conformance Level 与 [theory/BCT.md §3](../theory/BCT.md) 正确性分级的关系：

| BCT 级别 | 与 Conformance 的关系 |
|---------|----------------------|
| L1 结构正确 | Level 1 的最低要求 |
| L2 语义保持 | Level 2+ 引入 Expression/权限后 MUST 追求 |
| L3 行为等价 | 跨 Target 实现的可选声明，非 BM Spec 强制 |

---

## 7. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `CONF-001` | error | 实现声称 Level N 但未通过 level-N 套件 |
| `CONF-002` | warning | 使用了未声明的 extension |

`CONF-*` 是 conformance runner 的**结果码**，不是 [06-processing-and-diagnostics.md §5.1](06-processing-and-diagnostics.md) 的结构化诊断码（见该章 §5.3.6）。计分四态（pass / fail / skip / not_run）、`skip` 与失败的区分及报告义务见 [RFC-0032 §5](../docs/rfcs/RFC-0032-layered-conformance.md)。本版参考实现不产出 `CONF-002`（informative）；失败经 `confError`（[`internal/conformance/runner.go`](../internal/conformance/runner.go)）包成 `CONF-001 <check>: <err>`，随进程错误发布，不写入结构化诊断流（informative）。

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| 分级设计 | [theory/BM-SPEC.md §4.3](../theory/BM-SPEC.md) |
| 语料建议 | [corpus/inventory.md §6](../corpus/inventory.md) |
| MVP 验证标准 | [docs/mvp/ir-mvp.md §验证标准](../docs/mvp/ir-mvp.md) |
| golden 雏形 | testdata/crm/, conformance/level-1/quote-to-cash/ |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。

---

## 9. 当前不可表达与待指定 owner（D-47 登记）

> 本节是**登记**，不增加任何 Level Profile 的符合性要求；列入项在获得新裁决与
> 唯一落点之前，声明层写不出、编译器也不得据其报「已支持」。

### 9.1 Presentation / Formatting owner 待指定（D-20）

**Presentation / Formatting 的 owner 本代待指定**（不立项 widget registry）。
下列**格式类能力**列入「当前不可表达」，不得为它们新增 BIR / Pattern 声明位：

- 复数 / 性别形态；
- 千分位与数字格式；
- 日期格式本地化；
- RTL。

结构标签 i18n 仍按 [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) 归 Presentation 层；
内容 i18n 的 `localized_string` 不受本节影响（见 [02-kernel.md §2.4](02-kernel.md)）。

### 9.2 事件半边 RFC 的输入（D-27）

后续**事件半边（event half）** RFC 的输入 MUST 至少包含下列三项；缺任一项，
该 RFC 视为输入不完备、不得进入裁决：

1. **悬空清单**——已声明、但当前无执行载体的项；
2. **归属变更留痕**——ownership 变更的审计轨迹要求；
3. **非变迁触发登记**——不是由 lifecycle 变迁触发的累计 / 事件触发点。

本节只登记输入要求，不定义事件半边的语义或诊断码。

### 9.3 Endpoint 合并语义的 defer（D-12）

下列两项在本代**不定义合并语义**，不得由实现自行发明规则；需要时须先经 RFC 裁决：

1. **嵌套子资源路径**——父路径段的锚定与受控子资源名闭集（当前父段是自由字符串）；
2. **多源态同名动作**——同一个 `action` 名由多个来源 / 多个状态主张时的合并语义。
