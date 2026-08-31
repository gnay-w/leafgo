# Agent Note: 日志多等级且偏详细（slog）

Status: proposed

## Problem

Core 需要可观测的启动/装配/失败轨迹；仅靠返回 error 或「失败才打一条」不够排障；又不能无级别乱打。

## Proposal

- 采用 `log/slog`；**项目统一**经 `internal/infra` 打日志（见后续 Decision / [`docs/logging.md`](../../../../docs/logging.md)），不在各实现上再持有 Logger。
- **多等级都用：** Debug（细轨迹）/ Info（启停与阶段里程碑）/ Warn / Error（失败，与 error 返回并存）。
- 默认输出 **Info+**；Debug 可开，用于登记、解析、钩子进出、OnDemand、Prototype 等详细路径。
- 结构化字段：`component` / `op` / `phase` / `type` / `name` / `err` 等。
- 高频成功 `Get` 不打 Info，细节进 Debug。

## Alternatives considered

- **默认全静默、只靠 error：** 排障弱 → 否决作默认。
- **仅 Error 日志：** 维护者要求更详细且要有等级 → 否决。
- **强绑 zap：** 第一版不必要 → 延后，经 slog Handler 适配即可。
- **fmt.Println：** 无级别、难测 → 禁止。

## Acceptance criteria

- [`docs/logging.md`](../../../../docs/logging.md) 为真源；根文档地图可链到它。
- 实现不得用无级别打印替代 slog。

## Risks

- Info 过多仍可能吵：靠「热路径只用 Debug」与 Handler 过滤约束。
- 字段键名未走确认门逐字钉死；语义先定，键名实现前可再确认一版。
