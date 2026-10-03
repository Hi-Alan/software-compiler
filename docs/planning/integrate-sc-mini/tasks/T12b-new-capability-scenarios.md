# T12b：新增 metrics、Service、Action 场景迁移

- **依赖**：T12a、S4（阶段 B）、S5b（阶段 B，已包含 S5）
- **性质**：YAML 场景与验证登记，不新增业务实现
- **规模**：中；可随 S4 / S5b 逐批迁入，全部完成后交付本任务

## 必读

- [总索引](../README.md) 与 [决策](../00-decisions.md) §9、§11
- `reports/T12a.md` 的覆盖清单、`reports/S4-B.md`、`reports/S5-B.md`、`reports/S5b-B.md`
- `SC/examples/mini-crm/run.sh` step 5、6、6.5、7 的新增能力检查

## 目标

1. 依据 T12a 映射表迁入新增 Action、metrics/breakdown、export 与 Service effect 场景；已有行为不重复建立另一份真相。
2. 度量、固定 UTC 时间窗口、补零、守恒由 S4 交付测试，本任务负责迁移覆盖与登记；effect 调用、事务和错误顺序由 S5b 交付测试。
3. Service 仅 `action_effect`；不迁入 computed / validation。运行时授权后键集、行级及字段级拒绝均有独立场景预期。
4. 每条 SC 原断言登记原位置、新位置、等价性、执行结果；删除或不迁移须有已批准的范围依据。SC run.sh 只读。

## 不做

- 不阻塞 S3d；不要求 v1 支持新增能力。
- 不重复实现 T12a 的 runner、ABI 或 runtime 机制。
- 不迁入 S6a 的 layout-showcase 或 S7a 的 analytics；它们由各任务使用 T12a 验证并提供映射表。

## 验收

- 新增能力映射清单无未解释缺口，所有已交付场景失败均阻断；尚未交付的能力显式 pending。
- laravel v2 的 metrics、export、Service effect、Action 正负例实际执行通过，必需项 skipped 为零。
- 故意改错一个 HTTP 期望，runner 必须失败；修改后恢复原场景。
- conformance 全绿，按 S0 名称/原因清单核对，无新增测试失败。

## 交付物

- 场景与覆盖清单、`reports/T12b.md`
