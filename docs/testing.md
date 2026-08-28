# 测试策略

本文件是 leafgo **怎么测、文件放哪、覆盖率与提交前测** 的唯一正文。命令入口见 [`development.md`](development.md)。

## 布局（镜像黑盒）

Go 默认是源码旁 `*_test.go`。本仓**不用**该默认：测试与实现分离，目录镜像生产代码。

| 被测 | 测试 |
|---|---|
| `core/…/foo.go` | `test/core/…/foo_test.go`（或同路径语义的 `*_test.go`） |
| 其它包 `pkg/…` | `test/pkg/…`（同样镜像） |

约定：

- 根目录统一用 **`test/`**（与部分大型 Go 仓一致；不用源码树内夹测）。
- 测试包名优先 `xxx_test`（黑盒，只测导出 API），与被测包 import 路径对应。
- **禁止**在生产包目录放置 `*_test.go`（含 `package xxx_test` 同目录写法）。
- 夹具数据可用各测包下 `testdata/`（Go 惯例，仅数据不放逻辑）。

有 `go.mod` 后，测的是独立测试包，覆盖生产代码须显式指定 `-coverpkg`（见下）。

## 测什么（Core 优先）

与 [`core-ioc.md`](core-ioc.md) 契约对齐，测试名见名知意（例：`TestStopRejectsGet`）：

- `Register` 冲突、缺依赖、环（有/无 `OnDemand`）、按类型歧义
- 单例只建一次；延迟创建单例；Prototype 每次新实例
- 单例依赖 Prototype「只注入当时那份」
- `Start` 后拒绝 `Register`；**Stop 后拒绝新 Get**（并发方案 A）
- 钩子顺序；Prototype 只走 Create 钩子
- 并发：延迟单例 single-flight；Stop 后并发 Get 均失败

示例冒烟可放 `test/examples/…` 或 `examples/` + 由 `test/` 驱动；不把契约测散落进文档。

## 覆盖率

- 每次跑测应产出 profile（默认 `coverage.out`，可 gitignore）。
- 统计对象是**生产包**（如 `./core/...`），不是 `test/` 自身。
- 推荐命令形态（有 `go.mod` 后写入 [`development.md`](development.md) 实表）：

```bash
go test -count=1 -covermode=atomic \
  -coverpkg=./core/...,./internal/core/... \
  -coverprofile=coverage.out \
  ./test/core/...
go tool cover -func=coverage.out
```

- **门槛：** `./core/...` 与 `./internal/core/...` 合计语句覆盖率 **≥ 80%**；未达标视为测试门失败。
- 改契约/核心路径时，覆盖率不得无故下降（棘轮：只升不降或 PR 说明例外）。

## 提交 / push 前

- 改动涉及 `*.go`、`test/**`、`go.mod` / `go.sum`：**push 前必须跑测试 + 覆盖率检查**（见 [`development.md`](development.md) 与 [pre-push-checks](../.agents/skills/pre-push-checks/SKILL.md)）。
- 仅文档 / Notes：跑文档门即可，不必跑 Go 测。
- 声称通过前须写出实跑命令与结果（含覆盖率是否达标）。

## 明确不做（第一阶段）

- 源码旁 `_test.go`
- 无 `-coverpkg` 的「假覆盖」（只盖到 test 包）
- 把文档门默认塞进 `go test`
