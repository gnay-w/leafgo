# Agent Note: 全仓按职责子目录递归拆分与字段归属

Status: implemented
Archived: 2026-08-31

## Problem

实现里常把多职责字段摊在组合根类型上、同目录多文件直接摸字段；拆分标准若只写在某一个产品包（如 container），后人会当成特例。需要一条**全仓递归**适用的目录与字段归属规则。

## Decision

- **拆分单位 = 子目录（独立 Go 包）**，形态如 `…/infra/log.go`；同职责可多文件，**目录即包边界**。
- **范围：所有实现与门面相关代码递归适用**，不限 `internal/core/container`；新代码按此拆，既有代码迁到符合为止。
- **字段跟职责包走：** 谁管语义，谁的 type 拥有字段；组合根类型**只持有**各职责类型并编排。
- **公共能力**进 `infra/`（锁、日志等）；业务职责不把横切散字段挂在组合根上。
- **条目 type ≠ 集合/簿 type**（例：`registration` 条目 vs `register` 的 `byType`/`order`）。
- 对外仍只依赖 `core` / `core/api`。站岗正文在 [`docs/code-structure.md`](../../../../docs/code-structure.md)；与 [`2026-08-28-code-structure-api-internal.md`](../../proposed/architecture/2026-08-28-code-structure-api-internal.md) 互补。
- 默认实现已迁：`internal/core/container/{infra,lifecycle,register,registration,hooks}/`，根包 `Container` 只编排。

## Alternatives considered

- **仅约束默认 container 实现内部：** 维护者纠正为全仓递归 → 否决窄范围。
- **同包多文件 + 根类型继续持有全部字段：** 包边界挡不住直读写 → 否决作目标形态。
- **单一 `store`/`engine` 吞掉全部可变状态：** 维护者明确不抽大 store → 否决。
- **仅同包 `infra_*.go` 前缀、不建子目录：** 与「一律 `infra/log.go` 目录逻辑」不一致 → 否决。

## Consequences

- 子包变多：跨包字段须导出或方法化；`coverpkg` 用 `./internal/core/...` 已覆盖子树。
- review 以「字段属本包 type、优先方法」为准；禁止为拆而拆空目录。
- 默认 container 行为契约未改；黑盒测通过，覆盖率仍 ≥ 80%。
