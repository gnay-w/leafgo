# Agent Note: 产品包同包多文件 + 项目 infra 日志

Status: implemented
Archived: 2026-08-31

## Problem

曾把职责拆成 `container/register/register.go` 等子包，并出现父包 `register.go` 与子包同名并存；又把「infra」挂在 container 下且 Container 再注入 Logger，读起来别扭，也不符合「infra 是项目基础设施」。

## Decision

- **产品包（如 `internal/core/container`）用同包多文件**：按职责分文件与小组件 type（登记簿在 `register.go`、条目在 `registration.go` 等）；组合根 `New` 装配；**禁止** `./register.go` + `register/register.go` 双层。
- **项目级** [`internal/infra/log.go`](../../../../internal/infra/log.go) 为统一日志入口；实现不注入、不持有 Logger；`core.WithLogger` → `infra.SetLogger`。
- 锁等实现私有横切留在产品包内（如 `gate.go`），**不**进项目 infra。
- 站岗：[`docs/code-structure.md`](../../../../docs/code-structure.md)、[`docs/logging.md`](../../../../docs/logging.md)。
- 部分取代并归档：[`../../archived/architecture/2026-08-31-recursive-subdir-field-ownership.md`](../../archived/architecture/2026-08-31-recursive-subdir-field-ownership.md)（全仓强制子目录拆分）。

## Alternatives considered

- **产品包内强制子目录（`register/`、`lifecycle/`…）：** 维护者否决双层同名与过度分包 → 否决作 container 布局。
- **Container / Config 注入 `*slog.Logger`：** 与「项目统一 infra 日志」冲突 → 否决。
- **把锁也放进 `internal/infra`：** infra 只放真共用能力；锁属实现私有 → 否决。
- **全部 API 方法塞进单一 `container.go`：** 可分文件按角色拆，同包即可 → 不采用单文件硬塞。

## Consequences

- 同包仍可直接摸未导出字段；靠「字段属职责 type + review」约束，不以子包边界强挡。
- `coverpkg` 扩为 `./internal/...` 以含 infra。
- 日志相关 proposed Note（多等级 slog）仍成立；注入方式以本 Decision 与 logging 专篇为准。
