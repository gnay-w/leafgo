# Agent Note: 并发模型 A — Stop 后拒绝新 Get

Status: proposed

## Problem

Container 在组装、Start/Stop、运行期的并发契约不清时，会出现重复创建、Stop 中途仍取出半死实例等问题。

## Proposal

- 组装期：约定单 goroutine 组装。
- Start/Stop **互斥**；Start 后冻结注册。
- 运行期 Get **并发安全**；lazy 单例首次物化 **single-flight**。
- **方案 A：** Stop **开始后拒绝新 Get**；按严格拒新实现（非「先停业务再 Stop」的宽松未定义）。

## Alternatives considered

- **宽松 B（Stop 与 Get 并发未定义，靠调用方先停流量）：** 实现简单但生产易踩坑 → 否决作契约。
- **C（先 B 再升 A）：** 已直接选 A → 不采用过渡契约。

## Acceptance criteria

- [`docs/core-ioc.md`](../../../../docs/core-ioc.md) 并发表写明方案 A。
- 落地后须有测试：Stop 开始后 Get 返回错误。

## Risks

- 进行中 Get 与 Stop 的交接若实现不当仍可能用到关闭中资源；实现时需明确进行中请求的等待或失败策略并补测。
