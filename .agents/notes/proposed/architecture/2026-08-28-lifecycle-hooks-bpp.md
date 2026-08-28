# Agent Note: 生命周期钩子（BeanPostProcessor 各阶段）

Status: proposed

## Problem

生产框架需要在创建/初始化/销毁路径上可扩展（代理、观测、摘流量）；若无钩子，AOP 类能力无处挂。

## Proposal

- 第一版要有 BeanPostProcessor 族；阶段包括 Create / Init / Destroy 的前后，以及全部非 lazy 单例就绪后的容器级时机。
- 用**小接口组合**（实现了才调），避免大而全空方法基类。
- **Prototype 只走 Create 钩子**，不走 Init/Destroy 容器回调（与作用域决策一致）。
- 不做 FactoryPostProcessor 改定义流水线、不做事件总线进 Core。

## Alternatives considered

- **第一版完全不留钩子：** 短期更纯，但与「各生命周期都要有钩子」要求不符 → 否决。
- **只留 AfterCreate：** 不够覆盖 Init/Destroy → 否决。
- **照搬 Java BPP 方法名与 InstantiationAware 全套：** 与 Go 组合风格不符，且字段注入相关阶段无主路径 → 不照搬。

## Acceptance criteria

- 专篇列出阶段集合与 Prototype 限制；具体接口名待确认门通过后再定稿。

## Risks

- 钩子过多导致启动路径难测；应用例与门禁测试覆盖关键阶段。
