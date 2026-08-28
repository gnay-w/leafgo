# leafgo — AGENTS.md

Go 生产向应用框架：先做 Core IoC，解决 Spring 问题域但不抄 Java API。

本文件只写本仓站岗铁律与「以后怎么工作」。通用个人规范见 agent 运行时配置。文档分层与**维护义务**见 [`docs/AGENTS.md`](docs/AGENTS.md)。

## 以后怎么工作

1. 读本文件铁律 → 相关 [`docs/`](docs/) 专篇 → 搜 [`.agents/notes/`](.agents/notes/README.md)
2. **非琐碎决策 agent 主动写/更新 Agent Note**（不跟是否开头脑风暴；未建成→`proposed`，已落地→`implemented`，否决→`rejected`；机械改动豁免，见 notes README）；行为/契约变了按 [`docs/AGENTS.md`](docs/AGENTS.md)「维护义务」同步专篇/runbook/债/路线图/产品文档
3. **系统性翻车 agent 主动写** [`docs/postmortem/`](docs/postmortem/README.md) + 更新事故→门表（见 testing 专篇若有）
4. 提交前：`bash scripts/agent-gates/run-all.sh`；改 Go/`test/**` 则 **push 前必跑测试+覆盖率**（见 [`docs/testing.md`](docs/testing.md)、[`docs/development.md`](docs/development.md)）
5. 功能怎么做：`docs/specs/`；为什么/否决：Notes

## 文档地图

| 文档 | 用途 |
|---|---|
| [`docs/AGENTS.md`](docs/AGENTS.md) | **书写原则**：分层、一事实一家、词数预算、维护义务 |
| [`docs/development.md`](docs/development.md) | 本地命令与质量门 |
| [`docs/testing.md`](docs/testing.md) | 测试布局、覆盖率、push 前必测 |
| [`docs/logging.md`](docs/logging.md) | 日志级别、详细度、slog 约定 |
| [`docs/comments.md`](docs/comments.md) | 中文注释、文件头、Package 形式、骨架+lint |
| [`docs/code-structure.md`](docs/code-structure.md) | 目录拆分、api 与 internal 实现、命名 |
| [`docs/postmortem/`](docs/postmortem/README.md) | 事故 → 护栏 |
| [`.agents/notes/`](.agents/notes/README.md) | 决策记忆 |
| [`docs/core-ioc.md`](docs/core-ioc.md) | Core IoC 现行契约 |
| [`docs/specs/`](docs/specs/) | specs / plans（不做站岗长文） |

## 跑起来（高频）

| 操作 | 命令 |
|---|---|
| 文档门 | `bash scripts/agent-gates/run-all.sh` |

全文命令表见 [`docs/development.md`](docs/development.md)。

## 域铁律摘要

### Core IoC
- 现行契约：[`docs/core-ioc.md`](docs/core-ioc.md)。组装大于继承；显式注册 + 构造函数注入为主。
- **确认门：** 新增或重命名任何类型、接口、导出符号及文档中的能力命名，**必须先与维护者确认**；未确认不得写入专篇定稿或实现。
- 测试：[`docs/testing.md`](docs/testing.md)。日志：[`docs/logging.md`](docs/logging.md)。注释：[`docs/comments.md`](docs/comments.md)。结构：[`docs/code-structure.md`](docs/code-structure.md)（只依赖 api，实现在 internal）。
- 不把 `docs/specs/` 当现行行为权威。

## 质量门

- `bash scripts/agent-gates/run-all.sh`：文档预算、Note 格式、禁止路径、站岗链接、skill 发现壳（**不**并入默认业务 `test` 目标，除非本仓明确合并）
- 说明：[`docs/development.md`](docs/development.md)

## Skills

Skill **正文真源**一律在 [`.agents/skills/`](.agents/skills/)。`.claude/skills/` 与 `.cursor/skills/` 只放**发现壳**（同名目录，指向真源）；改流程只改 `.agents/skills/`。

| Skill（`.agents/skills/…`） | 文档/脚本真源 |
|---|---|
| `agent-notes` | [`.agents/notes/README.md`](.agents/notes/README.md) |
| `archive-agent-notes` | [`.agents/notes/README.md`](.agents/notes/README.md) |
| `doc-standards` | [`docs/AGENTS.md`](docs/AGENTS.md) |
| `code-review` | 根 [`AGENTS.md`](AGENTS.md) + [`docs/core-ioc.md`](docs/core-ioc.md) |
| `pre-push-checks` | [`docs/development.md`](docs/development.md) |
