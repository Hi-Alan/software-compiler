# Pattern 提案语义完整性审查（2026-08-19）— 索引与执行清单

## 文件索引

| 文件 | 内容 |
|---|---|
| [主报告.md](主报告.md) | 总评、21 个 pattern 评级总表、8 条系统性发现（S1–S8）、分族详评、优先级行动清单 |
| [分报告/01-结构族.md](分报告/01-结构族.md) | crud / master-detail / lookup / tree |
| [分报告/02-流程族.md](分报告/02-流程族.md) | lifecycle / approval |
| [分报告/03-权限族A.md](分报告/03-权限族A.md) | ownership / rbac / org-scope / sharing |
| [分报告/04-权限族B.md](分报告/04-权限族B.md) | stakeholder / permission-propagation / field-security |
| [分报告/05-协作数据族.md](分报告/05-协作数据族.md) | audit-log / assignment / sequence / snapshot |
| [分报告/06-数据族.md](分报告/06-数据族.md) | document-flow / import-export / ledger / multi-company |

## 执行清单（勾选进度）

依据主报告 §6，按优先级排列；完成后勾选并在对应 pattern 文档 / RFC 中落地。

### P0（结构性/纪律级，修改代价小）

- [ ] lifecycle×approval 分叉缝：显式 `bypass_to` + 提交动作绑定判据 + 唯一性措辞消歧（主报告 S1）
- [ ] 「Expand 可提议」MAY 措辞改确定性规则（audit-log / assignment，主报告 S3）
- [ ] lookup 正文剔除 Laravel/HTTP 实现泄漏（分报告 01 §3.2-1）
- [ ] 权限谓词子集横切 RFC 立项（org-scope / sharing / stakeholder / field-security，主报告 S2）

### P1（补位即可用）

- [ ] 统一 Kernel OnDelete 封闭集（主报告 S6）
- [ ] 统一角色词表跨 pattern 校验（主报告 S6）
- [ ] 统一 lifecycle「钉子」参数形状（主报告 S6）
- [ ] 静态诊断批量补位：reset×mask 一致性、传导图无环、L3-P↔L3-C 全局断言、FLS 引用禁令、match_on 唯一性、events×lifecycle、allocate_on 幂等、多 snapshot 实例交集（主报告 S4，共七条以上）
- [ ] approval L2 增补：`user_field` 路由、`recall`、`when` 缺省恒真、`empty_candidates`、`reject_to`（分报告 02）
- [ ] org-scope 核心改 scope 封闭枚举 + `include_subtree` 闭包钉死（分报告 03）
- [ ] sequence `gap_tolerance` 合规位；multi-company 共享粒度决议；import-export dry-run/引用解析 MUST 面（分报告 05/06）
- [ ] 裁决 RFC-0009 共享表形状矛盾并修 §6.1「两型 MUST」表述（分报告 03）

### P2（表达面扩展）

- [ ] 主体集 `{user, org, group}` + 退化码 `{owner, assignee}` 四处同步（主报告 S7）
- [ ] permission-propagation 多源列表化、子→父只读；stakeholder `edge_override`；crud 系统字段/查询面挂点；master-detail `reparentable`；tree move_node；snapshot `line_set`/`captures`；document-flow `allow_rederive`/`source_gate`；audit-log `fields`/`retention`/`view` 事件
- [ ] Target 义务键族（render_touches 扩展）+ conformance 求值口径声明（主报告 S5）
- [ ] 「策略参数必须显式、编译器不填默认业务策略」升格为结构族写作通则（分报告 01）

## 备注

- 横切决议（谓词子集、钉子形状、OnDelete 统一）须以 RFC 形式落规范文本，单改 pattern 文档会造成第三套口径。
- 报告中「证据来源」小节保留了对标平台出处，采纳建议前可对目标版本二次核验。
