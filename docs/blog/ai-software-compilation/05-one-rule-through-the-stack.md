# 可行性不靠口号：一个业务规则怎样穿过整个系统？

> 备选标题一：从 `required: true` 到 MySQL、Laravel 和 Vue
> 备选标题二：我用一个 CRM 原型检验业务模型能否驱动可运行软件

谈“业务模型驱动软件”很容易停在架构图上。方框和箭头可以解释任何愿景，却不能证明生成结果能安装、能运行，更不能证明同一条规则到了数据库、后端和前端以后没有变形。

所以我更愿意从一条不起眼的规则开始。

在 CRM 模型中，客户名称被声明为必填：

```yaml
entities:
  - name: Customer
    fields:
      - name: name
        type: string
        required: true
        label: 名称
    patterns: [crud]
```

如果“业务是源代码”不只是口号，这个 `required: true` 就不能只帮前端画一颗红星。它至少要约束数据库、服务端输入和前端表单，而且这些约束应来自同一条模型事实。

Software Compiler 是我用来检验这件事的参考实现。当前原型从手写 Business IR 出发，经过 Normalize、Pattern Expansion、Lowering 和 Renderer，生成 Laravel 后端、Vue 前端及若干可检查的中间产物。

## 第一站：规范化模型，而不是直接套模板

编译器先读取 `business.ir.yaml`，校验版本、命名、类型、引用和 Pattern。模型通过后会产生规范化 Business IR。

这一步看起来没有生成任何用户可见功能，却决定了后续 Target 能否共享同一解释。若 `required` 在业务层没有确定含义，Laravel 和 Vue 只能各自猜测。

编译还会保留结构化 diagnostics。非法引用、Pattern 参数错误或冲突不应该变成半套代码，而应在进入 Renderer 前终止。当前输出采用 staging 后替换；编译失败时，已有输出不会被半成品覆盖。

## 第二站：`required` 进入后端 IR

Lowering 将字段投影为后端 schema。业务层的 `required: true` 对应技术侧的 `nullable: false`，同时进入资源输入的验证规则。

这两个投影解决的是不同风险。数据库非空防止任何入口写入空值；请求验证则尽早返回可理解错误。只做后者，后台任务或其他写入口可能绕过规则；只做前者，用户会得到数据库异常而不是业务错误。

关键是，二者不是开发者在两个文件中分别“记得加上”，而是共享 Lowering 从同一字段事实派生。

Laravel Renderer 再把后端 IR 写入 migration 和请求验证代码。这里允许出现 Laravel 与数据库词法，但不再决定字段是否必填。

## 第三站：同一规则进入前端 IR

前端 Lowering 也读取同一 Business IR，将字段投影为表单字段，并保留 `required: true`。Vue Renderer 据此生成表单配置和交互提示。

前端校验改善体验，不能成为安全边界。用户可以绕过页面直接请求 API，所以后端和数据库投影仍不可省略。反过来，只有后端拒绝而前端不提示，也不算好的交付。

这正是语义保持在企业系统中的一个朴素版本：同一条业务事实可以有多种技术投影，但每种投影的口径必须一致且可追溯。

## Pattern 在这条链里做了什么

`patterns: [crud]` 不是选择一套页面模板。Pattern Expansion 先产生 Capability IR，显式描述 Customer 的动作、页面、菜单等业务能力；之后 Backend 与 Frontend Lowering 分别消费这些能力。

当前实现还支持 master-detail、lifecycle、ownership 和 RBAC 等 Level 2 核心 Pattern。以 lifecycle 为例，模型声明状态字段、初始状态与允许的迁移，展开结果会进入后端端点和前端页面所需的生命周期结构。ownership 与 RBAC 则投影为权限策略。

这些能力比 `required` 复杂得多，因此也更能暴露 Pattern 冲突、权限合并和 Target 一致性问题。仓库为它们保留了 Level 2 conformance 用例与生成目标验收样例，但这仍只是有限领域中的原型证据，不等于已经覆盖完整 ERP。

## 确定性怎样被检查

同一模型和同一编译器版本，重复编译应得到逐字节一致的 IR 与生成结果。否则一次无业务变化的重编译也会产生大量 diff，审查者无法区分真正变更与随机漂移。

当前实现有针对编译确定性的测试，也对 Level 1、Level 2 和 Presentation 扩展运行 golden 与重复执行检查。迁移文件使用固定、可重现的命名策略，而不是把当前时间混入结果。

确定性并不保证业务模型本身正确。它保证的是：一旦业务决定被确认，软件不会因为模型随机性或生成器猜测而产生另一种解释。

## 三种状态必须分开说

为了避免把参考实现写成宣传材料，有必要把当前能力分成三类。

第一类是已经进入主链并有测试的能力：Business IR 的 Normalize、Validate、Pattern Expansion，Capability IR 与 Backend/Frontend Target IR，Laravel/Vue Renderer，CRUD，以及当前 Level 2 核心的 master-detail、受限表达式、lifecycle、ownership/RBAC。编译输出的确定性与失败保留旧输出也有对应测试。

第二类是已有独立扩展接线，但不应混同于 Level 2 核心的能力。Presentation Spec 的 `presentation.x6` 已能由 `scc compile` 读取，投影组合列、强调档位和表单顺序，并有自己的 conformance 套件。它是并列的呈现规格扩展，不是业务权限来源。

第三类仍是设计或研究计划：Interaction Pattern 尚未接入编译链；AI Pass 尚未实现；第二个真实 Backend/Frontend Target 也尚未提供。因此，“同一 BIR 无修改迁移到另一技术栈”目前是架构命题，不是已经完成的实验证明。

仓库中的部分旧文档对这些状态存在时间差。发布任何实现结论前，都应重新以当前代码、构建信息和测试为准。

## 测试通过也不等于命题成立

Go 单元测试和 IR golden 可以证明编译器内部行为，却不能独自证明生成项目可交付。更强的门禁还应包含 Composer 安装、Laravel migration、MySQL 行为测试、前端依赖安装、类型检查和生产构建。

当前仓库已有生成 CRM 与 Quote-to-Cash 的 Laravel 验收用例，项目历史上也做过 Laravel/MySQL 与 Vue 构建检查。但是否“此刻仍然通过”是时间敏感事实，文章发布前必须重新执行，不能引用旧结果冒充当前状态。

这条纪律很重要：理论、规范、conformance 和生成目标是四种不同证据。只验证其中一种，不能替其他三种背书。

## 这条小规则证明了什么，又没有证明什么

`required: true` 穿过数据库、后端和前端，证明了一种构造是可行的：业务事实可以先进入稳定 IR，再由共享规则生成多层投影。它比架构图多了一步，因为我们可以检查每个中间结果和最终代码。

它没有证明所有企业规则都能被这样表达，也没有证明建模成本一定低于编码，更没有证明更换技术栈会降低一个数量级的成本。那些需要更复杂的案例、独立 Target 和对照实验。

参考实现的意义不是宣布问题已经解决，而是让主张暴露在测试和失败面前。

下一篇将讨论一个更困难的问题：若每个复杂需求都继续扩充模型 schema，系统很快会重走 MDA 的老路。有没有一种复用单位，既能提高表达密度，又不让业务模型内核无限膨胀？

**留给读者的问题：** 对你们最关键的一条业务规则，如果要求追溯到数据库、后端、API 和前端，今天能否证明各层来自同一事实源？

<!-- 发布前核验：运行 go test ./...、go run ./cmd/scc conformance --level 2 --extension presentation.x6，并按仓库当前 CI/验收说明检查生成目标。 -->
