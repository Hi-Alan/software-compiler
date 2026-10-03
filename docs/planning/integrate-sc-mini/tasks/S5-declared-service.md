# S5：Declared Service（契约每次重写，实现只写一次）和 export 投影

- **依赖**：阶段 A 依赖 S0-adr；阶段 B 依赖阶段 A 获批、S3c、S2b、T12a（once ABI 与行为机制）
- **性质**：RFC（短，**写完停下等人审**），获批后写代码
- **规模**：M–L

## 背景

按 §3 决策：

- sc-mini 的 `services:`（契约 + 手写实现）落在父项目 `theory/BM-SPEC.md` §3 已规划的 `capabilities: kind: service, usable_in`；
- 契约每次编译都重写，实现是 once；
- 实现绑定的具体路径属于 Target，不进 BIR。

这正好补上 `PARENT/theory/BCT.md` 里"手写代码如何在重编译中幸存，仍待机制设计"的缺口。

export 不作为独立概念，而是 DP 的导出投影：

- 列 = L1 读投影（声明的列 ∩ 字段授权）；
- 过滤归 L3；
- 声明位置扩展在 `import-export` Pattern 的 `ImportExportCapabilities` 上。

## 必读

- `../00-decisions.md` §3
- `WT/theory/BM-SPEC.md` §3、`WT/theory/BCT.md`（搜索"幸存"或"hand-written"）
- `WT/patterns/registry/import-export.yaml`、`WT/internal/capir/types.go` 中的 `ImportExportCapabilities`（零消费）
- `SC/internal/bir/types.go`：`Service`（约第 293–305 行）、`Action.Export`
- `SC/internal/tir/backend.go`：`Service`（`ContractFile / ImplFile`）
- `SC/templates/gin/overlays/service_contract.go.tmpl`、`service_impl.go.tmpl`、`services_types.go.tmpl`、`export_handler.go.tmpl`、`export_scope.go.tmpl`
- `SC/internal/render/pipeline/service_scope_test.go`、`context_export_scope_test.go`
- 阶段 B 必读 `../code-mapping.md`（S2a 交付）中的 `SVC-*`；阶段 A 可先写诊断议题，代码阶段前确认最终映射
- 阶段 B 必读 `reports/T12a.md` 中关于 once ABI 的机制；阶段 A 将其接口要求写进 RFC，不要求未产生的报告

## 阶段 A：RFC（短）

需要裁决：

1. `capabilities` 注册表的 BIR 写法：`{name, kind: service, usable_in: [...], inputs, outputs, errors}`。输入输出的类型只能用 BIR 字段类型。
2. `usable_in` 本轮闭集仅 `action_effect`，与 S5b 的 effects 引用对齐；computed / validation 留待后续 RFC，不解析、不预留死枚举。
3. 契约和实现在 overlay 注册表中的写法：`scope: service`，契约 `once: false`，实现 `once: true`，并用 `abi:` 指向契约签名。
4. export 的声明：`columns / filters / format(csv|xlsx) / scope.range`。不迁移 sc-mini 的手写 selection 钩子，改为 CEL 或闭集 scope；本轮 export 不新增 Service 引用位置，Service 仅由 S5b 的 Action effect 引用。
5. 诊断码。

## 阶段 B：代码

1. BIR loader 读取 `capabilities`；Pattern 或 pass 产出 `ServiceCap`，放在 `EntityCapabilities.Services` 或应用级位置（由 RFC 决定）。
2. v2 TIR 增加 `Service`；L4 不为 service 生成路由，因为本轮 service 只能被 Action effect 引用。
3. laravel v2 产物：
   - `app/Services/Generated/XxxContract.php`：interface，每次重写；
   - `app/Services/Xxx.php`：once，实现该 interface，默认抛出 NotImplemented；
   - ServiceProvider 绑定。
4. export：从 import-export CapIR 和 DP 产出导出端点：列来自 L1，过滤来自 L3。laravel 产出 CSV 流式响应。
5. T1：
   - 修改契约（加一个方法）后重新编译，手写的实现不被覆盖；
   - `verify` 中的 PHP 静态检查必须报"未实现方法"，证明契约变化能被发现。
6. T2：
   - export 只包含授权允许的列；
   - 过滤生效；
   - 被裁字段不出现。

## 不做

- Action 的 effects 引用 service（S5b）。
- computed / validation 的 Service 引用及运行时（后续 RFC；本轮不加入 `usable_in` 闭集）。
- gin 的产物（S7c）。

## 验收

- 阶段 A：RFC 覆盖 5 个问题。
- 阶段 B：
  - once 用例：手写实现在重新编译后逐字节不变。
  - 契约变化能被 T1 检测出来（附命令输出）；绑定检查通过。Action effect 的真实调用与事务验收归 S5b，不作为 S5 独立交付前提。
  - export 场景的正例和负例（被裁字段）都通过。
  - `ImportExportCapabilities` 新增的每个字段都有消费方（`rg` 证据）。
  - conformance 全绿。

## 交付物

- RFC、代码、`reports/S5-A.md`、`reports/S5-B.md`
