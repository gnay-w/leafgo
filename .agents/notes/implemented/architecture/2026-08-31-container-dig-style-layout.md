# Agent Note: container 按 dig 式组织（状态在 Container，按操作分文件）

Status: implemented

## Problem

为「字段找主人」抽了 `gate` / `registry` / `lifeCycle` 等半封装后，编排文件仍 `container.mu.Lock()`、直写 `life.state` / `regs.order`，比扁平更乱。需对照 Spring / dig 定可长期执行的组织标准。

## Decision

- **对齐 dig（及 Spring 工厂「状态在主体上」）：** `Container` 持有 `mu` / `state` / `byType` / `order` / `hooks`；同包内直接读写这些字段是常态，不是坏味道。
- **按操作/阶段分文件**（非按字段分包）：`container.go`（类型+New）、`registration.go`（单条定义 ≈ BeanDefinition）、`register.go`、`resolve.go`、`lifecycle.go`。
- **不做** `gate` 包装、`registry`/`lifeCycle` 假所有者；**不做** `register/register.go` 子包双层。
- **保留** 项目级 [`internal/infra/log.go`](../../../../internal/infra/log.go) 与「实现不注入 Logger」；站岗 [`docs/code-structure.md`](../../../../docs/code-structure.md)、[`docs/logging.md`](../../../../docs/logging.md)。
- 部分取代并归档：[`../../archived/architecture/2026-08-31-container-flat-pkg-project-infra.md`](../../archived/architecture/2026-08-31-container-flat-pkg-project-infra.md)（小组件 type 持字段）、以及更早的全仓强制子目录卡。

## Alternatives considered

- **字段必须挂在职责小组件 type 上：** 实践中半封装 + 仍直写 → 否决。
- **产品包内强制子目录：** 已否决（双层同名、过度分包）。
- **Spring 式深继承链照搬到 Go：** 与 Go 组合习惯不符；学其「工厂持状态 + 定义对象单独」即可 → 不抄继承。
- **Container 只做门面、另建 Scope/Engine 持全部状态（dig 变体）：** 当前体量不必要；以后图变复杂可再议。

## Consequences

- review 看「操作是否在对的文件」，不追求「编排文件零字段访问」。
- `registration` 仍单独 type；表/序/锁/阶段状态在 `Container` 上。
