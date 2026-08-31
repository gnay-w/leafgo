# Agent Note: 目录 B + 只暴露 api + 多实现命名

Status: proposed

## Problem

需要标准子目录拆分、调用方不依赖具体实现，并说清「实现不一定叫 Container」时接口与实现如何命名、如何放置。

## Proposal

- 目录：`core` 门面 + `core/api`（仅接口）+ `internal/core/<产品>`（实现）。不用包名 `interface`。
- 对外只依赖接口；`New*` 返回 `api.Container` 等；实现不导出到仓外。
- 接口 = 能力名；实现 = 产品名（默认产品目录/类型可以是 container，也可以是 simple.Engine 等）。
- 组合门面接口名为 `api.Container`；其它实现不必叫 Container。
- 注释：骨架生成 + lint；包注释 `Package …` 形式。

## Alternatives considered

- **方案 A 同包多文件：** 维护者选 B 目录 → 不用 A。  
- **包名 `interface/`：** 与关键字混淆、不如 `api` 常见 → 否决。  
- **对外仍导出 `*Container`（原选项 A）：** 维护者选 B → 否决。  
- **所有实现强制叫 Container：** 无法表达多实现 → 否决；按产品目录命名。  
- **I/Impl 后缀：** 已否决。

## Acceptance criteria

- [`docs/code-structure.md`](../../../../docs/code-structure.md) 为结构真源。  
- 重构后应用侧只能 import `core` / `core/api`，不能依赖 `internal/core/...`。  
- 默认实现迁入 `internal/core/container`，门面返回 `api.Container`。

## Risks

- 子包变多后测试与 coverpkg 路径要改（`./internal/core/...` + 门面）。  
- `api.Container` 与内部 `container.Container` 同名不同包，文档须写清以免新人混淆。

## Related

- **层内递归**按职责子目录拆分（已归档）：[`../../archived/architecture/2026-08-31-recursive-subdir-field-ownership.md`](../../archived/architecture/2026-08-31-recursive-subdir-field-ownership.md)
- **小组件 type 持字段**（已归档）：[`../../archived/architecture/2026-08-31-container-flat-pkg-project-infra.md`](../../archived/architecture/2026-08-31-container-flat-pkg-project-infra.md)
- **现行：** dig 式状态在 Container + 按操作分文件 + 项目 infra 日志：[`../../implemented/architecture/2026-08-31-container-dig-style-layout.md`](../../implemented/architecture/2026-08-31-container-dig-style-layout.md)
