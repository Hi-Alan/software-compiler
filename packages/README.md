# packages/

SoftwareCompiler 子项目——可独立安装的旁路产物。

| Package | Description |
|---------|-------------|
| [`sra-laravel`](sra-laravel/) | SRA 授权运行时（Laravel） |
| [`sra-schema`](sra-schema/) | 可移植 schema + golden fixtures |

**与编译器 MVP 的边界：** [`MVP.md`](../MVP.md) 明确编译器**不做**权限。本目录是独立运行时库，**不等于** Permission Pass / Policy 代码生成已落地。衔接说明见 [`sra-laravel/docs/COMPILER-BRIDGE.md`](sra-laravel/docs/COMPILER-BRIDGE.md)。

包尚未发布到 Packagist；请用 monorepo path 安装（见各包 README）。
