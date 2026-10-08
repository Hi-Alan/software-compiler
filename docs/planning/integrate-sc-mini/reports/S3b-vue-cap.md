# S3b Vue-cap 交付报告

日期：2026-10-05。状态：cap target 已交付，PS/DP 完整呈现与 document-flow 接续批保持独立跟踪。

## 实现

- v2 使用独立 `vue-cap` 注册名及通用 scope/slot 驱动。沿用 cap auth/i18n/http shell，不回读 BIR。
- 修复 API 和 reference form loader 的 import：cap http 客户端位于 `src/services/http.ts`，不再引用不存在的 `src/api/http.ts`。
- 删除确认修正为 TDesign 实际存在的 DialogPlugin.confirm，并以 confirm/close 回调决定是否删除；原 v1 MessagePlugin.confirm 在完整 build 下报错，未照搬。
- 恢复 cap 列表关键词参数、分页页码/总数、删除确认及 i18n 文案。最初在途版本误使用普通 Vue list，实际请求 search 而 cap 后端读 keywords，会造成关键词查询无效。
- page/size 参数来自 target 词汇；分页默认/上限保持既有 cap 配置。
- 复合金额/数量 precision 与后缀取自 TIR，address 表单按六平面字段读写，列表将六平面地址键组合显示，避免读取不存在的 address 主键。
- 元数据类型缺失明确失败，不输出空串。已支持完整 schema/render 加载测试。

## 验证

| 项目 | 结果 |
|---|---|
| CRM cap 两管线编译对照 | v1/v2 均通过，独立临时输出 |
| CRM `npm ci && npm run build` | 实际通过（vue-tsc + Vite），99 包，3908 模块 |
| procurement `npm ci && npm run build` | 实际通过，3920 模块，涵盖 decimal/money/quantity 与地址 form |
| 四个实际 v2 target 加载测试 | 通过 |

构建产物在 `/tmp/sc-s3b-cap-crm-fixed/frontend`、`/tmp/sc-s3b-cap-final/frontend`（最后修改后再次实际构建通过）。构建有大 chunk 提示，不影响通过；没有以编译成功替代 TypeScript/Vite 构建。

## 差异与剩余项

- 表单和 API 的 TIR 驱动派生、路径/注释变化：预期实现变化。
- v2 IR 隔离及 manifest 内容变化：预期。
- v1 form blocks／列 emphasis 等 Presentation overlay 必须在 S3c 交付完整消费后验收；当前不能据本次基础 target 构建声称 PS 功能已完成。
- document-flow derive API/button 接线由 S3a 兼容收尾批实现并再次构建。本报告不把暂未交付的 TIR 能力隐式降为非阻断项。
- 后端角色字段过滤已实测；frontend 不能承担授权裁剪职责。
