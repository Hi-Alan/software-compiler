# Attachment Pattern

> Status: `specified-draft` (cap-audit batch 4.1)  
> Registry: [`patterns/registry/attachment.yaml`](../../patterns/registry/attachment.yaml)

## 用途

实体附件上传、大小/类型限制与存储引用。参数闭集以 registry 与 `internal/pattern/attachment.go` 为准。

## 诊断

`PAT-ATTC-*` 族见 `internal/diagnostic/codes.go`；码表标 `reserved`，当前编译器实际发出 `PAT-ATT-*`（同一条件）。两套拼写的收敛待 RFC-0031，见 spec/03 §5。
