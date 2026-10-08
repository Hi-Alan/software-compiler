# S3a 既有行为收尾：声明式 document-flow

- 日期：2026-10-05
- 状态：lower / TIR / 两套 Laravel 与 Vue 模板切片已实现；两套后端专用真实 HTTP 验收通过。完整原 acceptance 尚未通过，不据此宣布 S3a/S3b/T12a 全部完成。
- 依据：[S3a-5 盘点](S3a-5.md)、S3-0 §7.2.1 既有行为矩阵。document-flow 属已有能力迁移，不新增正式任务节点。

## 实现与来源

1. `internal/capir/documentflow.go` 增 DeriveMapping；InputContract 携带可序列化字段映射。
2. `internal/pass/documentflow_contract.go` 前半段兼容适配器：只为声明 document-flow 的 source/target collection 建字段匹配快照。复用 v1 同名映射约定及既有 `qty → shipped_qty` 规则，并在异名映射记录 `v1-document-flow-field-alias`。排除 v1 无字段时虚构 product/qty 的 fallback，未声明字段绝不凭空进入映射。
3. `internal/lower/documentflow.go` 只读 CapIR，不能根据业务实体名或 qty/shipped_qty 分支。校验 source/target/trace/reference、state pin、once/many 和映射完整性。输出 source endpoint 的 Derives、frontend API DeriveActions、form Page.Derives。missing 或模糊 parent/map 显式失败，不像 v1 `continue` 静默吞掉错误。
4. `internal/tir2/documentflow.go` 承载 scalar/line copy、trace、gate、once、target initial state/owner/目标create权限；lower 仅派生物理名，不生成语言拼写。
5. renderer 独立 `context_documentflow.go`；target actions registry 的 derive fragment 必须存在，缺失则构建失败。两套 Laravel 模板生成独立 `/derive/{action}`，源记录读授权与事务锁、目标create角色授权、state gate、once、header+line copy、目标state和主体owner。目标卫星常量由目标模型维护。
6. 两套 Vue API/form 接入 derive 调用与编辑态按钮。完整 Action 可用性归 S5b；本切片不在前端伪造授权判定。

直接复制必须同声明类型、StorageType、Scale、Numeric、Currency、Unit；reference target 必须相同。不同币种、单位、存储尺度需要显式转换契约，当前拒绝。没有维度表来源时不猜测“不同单位但相容”。同base unit可直接复制；目标常量卫星不从源覆盖。

## 验证

| 检查 | 实际结果 |
|---|---|
| `go test -count=1 ./internal/pass ./internal/lower ./internal/render/v2 ./internal/compile` | 全部通过 |
| `TestV2IRGolden` | 六样例确定性与 golden 通过；复合类型归 S3a-4，led-erp/led-erp-full derive 与 TargetPermissions/前端载体/pending 收窄归本批 |
| mapping 正负例 | 既有alias记录compat来源；删source字段不虚构fallback；删Pattern后映射消失 |
| copy 安全负例 | 不同currency/storage/numeric scale/unit/reference target拒绝；同单位money/quantity成功、目标卫星不复制 |
| v2 LED-full Laravel | GeneratedDocumentFlowTest：3通过、20断言、0 skipped |
| v2 LED-full Laravel-cap | 同测试：3通过、20断言、0 skipped |
| Vue-cap `npm run typecheck` | 通过；最终 build 结果由 lead 集成报告登记 |
| lower依赖与业务硬编码 | `go list -deps ./internal/lower` 不含 BIR/Wire；新 documentflow lower 无 qty/shipped_qty/Receipt/SalesOrder 字符串 |
| `git diff --check` | 通过 |

真实 HTTP 测试固定在 `internal/compile/testdata/v2documentflow/GeneratedDocumentFlowTest.php`：header partner/tenant/trace、line product/qty→shipped_qty/seq/parent/tenant、目标owner与initial state、once重复422无新增写入、source gate及unknown action422无写入、目标create403。可用 `bash scripts/document-flow-acceptance.sh` 在独立临时目录重跑两套后端；工具/镜像缺失报失败，不能作 skipped 成功。

另实际运行原 `AcceptanceOtcTest`：**失败**于第一条 seed Partner 的 tenant 缺参422，后续源单据未建立；尚未触及derive。保留原断言，身份/租户种子前提修复归 T12a，不能删除 tenant 校验以迎合旧测试。Vue-cap build 曾因既有 List.vue 的 MessagePlugin.confirm TS2339失败，S3b-cap 已修为 DialogPlugin；本批新目录重编后的完整 build 由集成复验确认。

## 限制与责任

- 累计 received_cents 的旧专用 hook 不复制；最新 D5 将声明式累计 effect 归 S5/S5b，无 producer 的缺口保持 pending，禁止声称完整原 LED OTC 等价已闭合。
- 不新增作者可写 mapping DSL；现有alias是前半段已有行为兼容事实，不作为新增通用转换能力。
- 一些 target 的分区/权限完整性及生成应用全部原验收仍归 T12a。专用切片测试通过不能替代四套target完整T1/T2与原acceptance。
- 未修改 v1 lower/templates，未修改 SC/PARENT，未提交推送。
