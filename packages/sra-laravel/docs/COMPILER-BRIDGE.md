# 与 SoftwareCompiler 编译器 / templates 的衔接（informative）

本文件**不阻塞** `sra-laravel` 运行时库。描述未来 Permission Pass → 本库声明的可能映射。

## 1. 方向

```
Business IR / BIR Pattern
    → Permission Pass（规划中）
    → 声明式授权资产（abilities、stakeholders、propagations、listable…）
    → Laravel Renderer 写入 Policy / config / 迁移
    → 运行时：software-compiler/sra-laravel
```

当前仓库的 Go 编译器尚未实现完整 Permission Pass；本库已按 [SRA](../../../theory/SRA.md) 与 [RFC-0001](../../../docs/rfcs/RFC-0001-permission-composition-algebra.md) 提供可安装运行时。

## 2. Schema 对齐点

可移植资产见 [`packages/sra-schema`](../../sra-schema)：

| Schema / 声明 | 运行时挂点 |
|---------------|------------|
| `abilities[].name` + `listable` / `subject_listable` | `AbilityRegistry` 或 `AuthzCompiler` 声明 |
| `state_constraints` | `FieldStateConstraint` / 声明 `state` |
| `write_scope_bindings` | `AttributeWriteScopeBinding` / 声明 `write_scope` |
| stakeholder 角色字典 | `StakeholderGrantSource` / 声明 `data_roles` · `stakeholders` |
| `propagations[]` | `PropagationGrantSource` / 声明 `propagate` |
| `controlled_by_parent[]` | `ControlledByParent` / 声明 `controlled_by_parent` |

手写 / YAML 资产可先落到 **`AuthzCompiler::compile($definitions)`**（见 [USAGE.md §3.3](USAGE.md)），再进 `SraAuthorizer`；不必在 templates 里直接 `new` 各 GrantSource。

Golden YAML（`packages/sra-schema/golden/`）供跨语言**结构**对齐：Go runner 校验 schema 可解析与 case `id`；PHP 侧尚未消费同一批 fixture 做授权判定。**同学份语义验收尚未接线。**

## 3. Templates（Laravel）

未来 overlay 可生成：

- `config/sra.php` 中的 grant 源装配
- 模型旁的 `controlledByParent` / `propagations` 声明
- 迁移：`sra_stakeholders`（本包已提供）

**不要**在 templates 里生成逐行 `Gate::allows` 冒充 list。

## 4. Pattern RFC

SRA 升格为入库 Pattern 的条件（计划原文）：语料中 ≥2 个独立完整实现 + 第二语言 conformance。  
**本库完成 ≠ Pattern 已入库**；见 theory/SRA.md 状态说明。
