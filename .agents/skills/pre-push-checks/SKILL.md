---
name: pre-push-checks
description: >
  Use before git push or before claiming checks passed — choose doc gates / unit
  tests / e2e from the diff; do not blindly run everything.
---

# 提交前检查

按 **diff 选门**，不要无脑全量。说明见 [`docs/development.md`](../../../docs/development.md)。声称「已通过检查」前：对照下表列出**实际跑过的命令与结果**。

## 选门表

| 改动类型（看 `git diff` / 暂存路径） | 至少跑 |
|---|---|
| 站岗文档 / Notes / postmortem / 文档链接 / `.agents/skills` / 发现壳 | `bash scripts/agent-gates/run-all.sh` |
| `*.go` / `test/**` / `go.mod` / `go.sum`（有 `go.mod` 后） | Core：`go test -count=1 -covermode=atomic -coverpkg=./core/...,./internal/core/... -coverprofile=coverage.out ./test/core/...`，并用 `go tool cover -func=coverage.out` 确认达 [`docs/testing.md`](../../../docs/testing.md) 门槛；**push 前必跑** |
| 仅注释/错别字且无行为 | 可跳过 Go 测；若动站岗链仍跑文档门 |

布局铁律：测试在 `test/` 镜像树，**禁止**生产包内 `*_test.go`。详见 [`docs/testing.md`](../../../docs/testing.md)。

## 纪律

- `bash scripts/agent-gates/run-all.sh` **不**默认并入 `go test`；改文档约定后必跑，但不要因此每次推送都无脑全量测。
- 多类改动取并集；含 Go 变更时测试+覆盖率与文档门一并考虑。
- 不要用「本地以前绿过」代替本 diff 的实跑证据。
- 覆盖率：Go 相关 push **默认要跑**并达标，不是可选项。

## 声称通过前的最小报告

```text
diff 范围: <路径摘要>
实跑:
  - <命令> → <通过/失败摘要>
未跑及原因: <若有>
```

相关：Notes 流转/归档见 [`.agents/notes/README.md`](../../../.agents/notes/README.md) 与 [archive-agent-notes](../archive-agent-notes/SKILL.md)；文档放置见 [doc-standards](../doc-standards/SKILL.md)。
