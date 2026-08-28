# Agent Note: 测试镜像目录 test/ + 覆盖率 + push 前必测

Status: proposed

## Problem

需要统一测试放置方式、覆盖率，以及 push 前是否跑测；Go 默认「测与源同目录」与「实现/测试分离」目标冲突。

## Proposal

- 测试不放生产包内；统一在根目录 **`test/`**，路径镜像被测树：`core/.../x.go` → `test/core/.../x_test.go`。
- 黑盒为主（`package xxx_test`）；禁止生产目录 `*_test.go`。
- 用 `-coverpkg=./core/...`（及后续生产包）做真实覆盖率；提案门槛 **≥ 80%** 语句覆盖。
- 改 Go / `test/**` / `go.mod` 时 **push 前必须**跑测试与覆盖率检查。

## Alternatives considered

- **源码旁 `*_test.go`（Go 默认）：** 最省事，但维护者要求测与实现目录分离 → 否决。
- **根目录 `tests/` 复数：** 亦常见；本仓选 `test/` 与维护者举例一致。
- **同目录 `package core_test`：** 仍在包目录内 → 否决。
- **无覆盖率门槛、仅人工看：** 不够 → 否决；要有 cover + 门槛。
- **push 前可不跑测：** 否决；Go 相关变更必跑。

## Acceptance criteria

- [`docs/testing.md`](../../../../docs/testing.md) 为布局/覆盖率/选测真源。
- [`docs/development.md`](../../../../docs/development.md) 与 pre-push skill 含 Go 测与 cover 命令（无 `go.mod` 时标明待启用）。
- 实现阶段不得把契约测写进 `core/**/*_test.go`。

## Risks

- 外置测试无法直接测未导出符号；需保持导出面可测，或将来极少数内部测另议（仍不默认破例）。
- 80% 门槛是否过严：落地后可按数据微调，改门槛须更新专篇与 Note。
