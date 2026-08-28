# Agent Note: DI 接线模型（显式构造 + Lazy 破环）

Status: proposed

## Problem

Go 里依赖注入有运行时反射、编译期 Wire、显式 Provide+构造函数等路线；环依赖是否照搬 Spring 三级缓存会决定 Core 复杂度与心智。

## Proposal

- 主路径：**显式注册 + 构造函数（工厂）注入**（混合模型中偏显式；反射糖以后可选）。
- 环依赖：**默认失败**；需要时用延迟解析（暂称 Lazy/Provider）逃逸。
- **暂不做** Spring 三级缓存；不做纯 Wire 作为框架内核。

## Alternatives considered

- **默认运行时字段/标签注入（Spring 味）：** 魔法多、错误偏晚 → 不作默认。
- **以 Google Wire 为内核：** 与命名多实现、OnStart/Stop、统一运行时容器难拧在一起 → 否决作内核。
- **现拷三级缓存解环：** 主要服务字段注入；与构造函数主路径冲突，且引入半初始化对象心智 → **暂否决**（以后可再议）。
- **薄封装 dig/fx：** 长期被外部生命周期模型拖住，不利自有生产框架 → 否决；改为自研 Container。

## Acceptance criteria

- [`docs/core-ioc.md`](../../../../docs/core-ioc.md) 写明构造注入主路径与 Lazy 破环、三级缓存延后。
- 实现不得默认依赖字段注入完成组装。

## Risks

- 用户可能仍期望「自动扫包 + 字段注入」；需文档与示例强调显式登记。
