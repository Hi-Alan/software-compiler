# Roadmap

## MVP 0.1 — BM Spec Level 1

- [x] 冻结 Level 1 Profile（Kernel + `crud`）
- [x] BIR 封闭解析：拒绝未知字段和不支持版本
- [x] 结构化 diagnostics 与 `scc validate`
- [x] `scc normalize`、normalized BIR golden 与编译产物
- [x] 公开 `conformance.yaml`、`scc version` 与 `scc conformance`
- [x] Normalize defaults 与幂等性测试
- [x] Capability IR / Target IR golden
- [x] Level 1 正例、负例与完整编译确定性测试
- [x] 安全输出目录与 staging 发布
- [x] 建立 CI：验证 Go 编译器及生成应用的后端/前端构建
- [x] 使用容器完成生成应用验收：Composer/Laravel migration+test、npm audit+typecheck+build
- [x] 在 MySQL 8 上执行生成 CRM 的 CRUD、关系与校验端到端验收
- [ ] 在 CI 首次实际运行后修复所有环境或生成产物问题
- [ ] 发布 `BM Spec 0.1.0` 与 `scc 0.1.0`

## MVP 之后

## BM Spec Level 2 Core

- [x] 冻结累计 Level 2 Profile 与 BIR 0.2
- [x] master-detail 进入 Level 2 executable conformance
- [x] 标量 CEL 静态检查、校验与只读计算字段投影
- [x] lifecycle 状态机、迁移端点与 Vue 迁移操作
- [x] ownership/RBAC 单调 OR 授权与 CurrentSubject 适配层
- [x] Level 1/2 累计 conformance、MySQL 8 Laravel 验收与 Vue build

- [x] 通过 RFC + conformance 推进第二个端到端 Pattern（quote-to-cash 已是 Level 2 第二个端到端 conformance fixture，含 CI Laravel acceptance）
- [x] Presentation Spec / Interaction Pattern 接线（X6）：`scc compile` 现读取 `presentation.yaml` 并投影到前端列表（compose 列 + emphasis），见 `internal/presentation`
- [ ] 评估 WASM Expand/Renderer 动态加载；不得阻塞 MVP 0.1（本轮明确排除，非 Level 2 收口范围）
