# Agent Note: 作用域 — 单例、lazy 单例与 Prototype

Status: proposed

## Problem

需要钉死「一份定义对应几份实例、何时创建、生命周期谁管」，否则 Get/Start/钩子语义会互相打架。

## Proposal

- 默认 **单例**；支持 **lazy 单例**（仍一份，推迟创建）。
- 第一版做 **Prototype**：每次 Get 新建；Start 不批量创建；**无**自动 OnStop/容器 Destroy。
- 单例构造依赖 prototype：注入创建该单例**当时**那一份；每次要新的用延迟解析再取。
- 不做 request/session 自定义 Scope SPI。

## Alternatives considered

- **第一版只做单例、不做 Prototype：** 已改口，要做 Prototype → 否决「只做单例」。
- **Prototype 也走完整 Init/Destroy：** 销毁归属不清 → 否决；Prototype 只走 Create 钩子。
- **一上来做 Scope SPI：** 过早 → 延后。

## Acceptance criteria

- [`docs/core-ioc.md`](../../../../docs/core-ioc.md) 作用域表与 Prototype 边界写清。

## Risks

- 用户误以为单例依赖的 prototype 会每次刷新；需文档与测试钉死「注入当时那一份」。
