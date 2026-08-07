# AI 时代的软件编译：十日连载

这组文章面向 CTO、架构师和技术负责人，讨论一个具体问题：当 AI 让代码生成越来越便宜，企业软件工程真正稀缺、真正应该长期保存的东西是什么？

文章从软件交付的现实瓶颈出发，依次讨论业务资产、历史路线、编译机制、工程证据、Pattern、人机分工、职业变化、失败条件与后续实验。Software Compiler 只作为参考实现和实验装置出现，不作为理论成立的前提。

## 文章目录

1. [AI 把代码写快了，为什么软件交付并没有同样变快？](01-ai-writes-code-faster.md)
2. [企业真正购买的不是代码，而是一套业务秩序](02-business-order-is-the-asset.md)
3. [为什么 DDD、MDA 和低代码都没有完成这件事？](03-what-ddd-mda-low-code-left-open.md)
4. [如果业务是源代码，软件应该怎样被“编译”出来？](04-how-to-compile-business.md)
5. [可行性不靠口号：一个业务规则怎样穿过整个系统？](05-one-rule-through-the-stack.md)
6. [企业软件真正可复用的不是组件，而是业务模式](06-reuse-business-patterns.md)
7. [AI 应该放在软件生产链的什么位置？](07-where-ai-belongs.md)
8. [从程序员到 Business Engineer，人的工作会怎样变化？](08-the-changing-work-of-engineers.md)
9. [这套方法最可能失败在哪里？](09-how-this-could-fail.md)
10. [代码之后，企业软件工程将围绕什么建立？](10-what-comes-after-code.md)

## 发布说明

- 每篇可独立发布，也按上述顺序构成完整论证。
- 每篇开头提供主标题和两个备选标题；正文中的“发布前核验”不随公开稿发布。
- 文末问题用于收集反例和决策者反馈，不只是互动话术。
- 第 5 篇涉及实现状态，发布前应重新运行仓库测试并核对 `README.md`、`MVP.md` 与当前代码。
- 系列中的比例、数量级和缺陷率若无实验结果，均明确标为待验证假设。

