# S3b Laravel-cap 交付报告

日期：2026-10-05。状态：cap 注册、既有已降低能力及真实构建已交付；document-flow 兼容批另行集成，不代表 S3d 切换门槛已达成。

## 实现

- 保留在途 target，统一通过 generic scope/slot 驱动读取 v2 TIR，无 target 名分支。cap controller/policy 支持权限、tenant 分区、keywords、filter/sort 白名单和分页 envelope。
- 排除 v1 不允许的 id filter/sort，白名单按逻辑键排序，修复最初 v2 意外扩大查询面。
- 清除误嵌的未引用 `laravel.v2/` 副本。Sanctum lock 由 Composer 最小变更重算：仅新增 Sanctum v4.3.3，原依赖版本保持。
- 拆分 render context 的片段、查询和复合类型派生，各文件不超过 500 行。
- 复合字段使用 lowering 声明的 StorageType，decimal 固定精度列和 bigint 分开处理，money/quantity 常量卫星由模型 defaults 注入且不进 fillable。address 六平面字段保持。
- 0.4 输入窄化使用十进制字符串算法，拒绝 int64 溢出及已越过安全范围的 float；精确大数必须以字符串提交。支持七种声明舍入，未知舍入/缺 Scale 构建失败。factor 域明确为 10^Scale，不推断单位转换。
- Resource 消费展开后的 FieldAuthorizations，调用 SRA `visibleFields`，按当前主体裁剪金额卫星和 address 子键。应用须按 SRA 文档装配运行时；未装配时不返回条件字段，解析 Authorizer 失败而 fail closed。
- 修复可选 CurrentSubject、LaravelCurrentSubject、Policy 模板 PHP 开头之前的空白；真实权限应用此前会因 namespace 声明位置失败，基础无权限 CRM route:list 不能发现此问题。

## 已实际执行

| 项目 | 结果 |
|---|---|
| `go test ./internal/render/v2` | 通过，真实四 target 注册加载、缺类型等负例、授权模板消费、缺精度/未知舍入失败覆盖 |
| CRM v2 cap 编译 | 通过 |
| `composer install --no-interaction --prefer-dist && php artisan route:list` | PHP 8.4 镜像实际通过，19 路由 |
| 0.3 procurement v2 cap 编译 | 通过，decimal(19,2)、六地址列、CNY 默认值已抽查 |
| S1 真实 HTTP 跨角色脚本 | cap 11/11、普通 Laravel 11/11，通过列表、详情、finance/sales/未知 viewer（403） |
| 临时复合授权样例 HTTP | finance/sales 金额主键+currency/address 六键按主体统一过滤，write_only secret 不返回；标准 11 项及额外复合检查通过 |
| NumericInput PHP 8.4 独立实际执行 | 18 cases，通过超过 JS 安全整数的大数、七舍入、正负 int64边界、溢出/非法输入拒绝、非10幂factor拒绝和unsafe float拒绝 |

数值测试可重跑：`docker run --rm -v "$PWD/internal/render/v2/testdata":/tests:ro -v "$PWD/templates/laravel.v2/overlays/numeric_input.php.jet":/NumericInput.php:ro scc-acceptance-php:8.4 php /tests/NumericInputAcceptance.php /NumericInput.php`。

真实 HTTP 证据：`/tmp/sc-s3b-auth-plain.log`、`/tmp/sc-s3b-auth-cap.log`、`/tmp/sc-s3b-auth-composite.log`。这些是本轮临时验证，不代替后续 T12a 固定机制。

## v1/v2 CRM 目录对照

- Controller 方法布局、注释和变量派生重排：实现形式变化，查询白名单语义已恢复；分页 envelope、关键词参数与 v1 一致。
- migration 的关键词索引尚待 lowering 后续收尾；记录为待补缺口，不以预期改进消除。
- v2 命名 IR、manifest 随管线隔离变化：预期。
- cap 运行时 lock 新增原 lock 遗漏的必需 Sanctum：构建修复。
- S3c PS/DP 完整消费、S3a document-flow 接续项显式待集成；本报告不把尚未交付的 TIR 行为计为完成。

F7 已批准默认不序列化嵌套关联。旧 S1 脚本的 relation 展示值仍为 reference id，该展示不计验收通过，也不作为新增硬阻塞；任何后续开启的嵌套 Resource 必须复用同样过滤契约。
