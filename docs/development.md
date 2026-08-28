# 本地开发与质量门

本地命令、生成、提交前手跑哪些门——本文件为真源。运维命令细节见 `（暂无）`（若有）。  
测试布局与覆盖率策略见 [`testing.md`](testing.md)。

## 常用命令

| 操作 | 命令 |
|---|---|
| 文档 / Notes / skill 壳门 | `bash scripts/agent-gates/run-all.sh` |
| Go 测试 + 覆盖率（Core） | `go test -count=1 -covermode=atomic -coverpkg=./core/...,./internal/core/... -coverprofile=coverage.out ./test/core/...` 且 `go tool cover -func=coverage.out` 达 [`testing.md`](testing.md) 门槛 |
| 覆盖率 HTML（可选） | `go tool cover -html=coverage.out` |

尚无 `go.mod` 时：上表 Go 命令待模块初始化后启用；策略已定，不改为源码旁测试。

注释骨架生成（`scripts/gen-comment-stubs`）与缺注释 lint 将随后补齐；见 [`comments.md`](comments.md)。

## 质量门

| 门 | 命令 | 何时跑 |
|---|---|---|
| 文档 / Notes / skill 壳 | `bash scripts/agent-gates/run-all.sh` | 改站岗文档、Notes、postmortem、`.agents/skills`、发现壳后 |
| Go 测试 + 覆盖率 | 见上表与 [`testing.md`](testing.md) | 改 `*.go`、`test/**`、`go.mod`/`go.sum`；**push 前必跑** |
| 其它 e2e | 见 [pre-push-checks](../.agents/skills/pre-push-checks/SKILL.md) | 按 **diff** 选跑 |

**纪律：** `bash scripts/agent-gates/run-all.sh` **不**默认并入 `go test`。声称通过前须列出本 diff 实跑命令与结果（含覆盖率是否达标）。

实现：`scripts/agent-gates/run-all.sh`（Makefile 目标见同目录 `Makefile.snippet`）。

## Notes / Skills

- Notes 合约：[`.agents/notes/README.md`](../.agents/notes/README.md)
- 归档 skill：`archive-agent-notes`
- Skill 真源在 `.agents/skills/`；Claude/Cursor 仅发现壳
