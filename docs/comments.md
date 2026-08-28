# 注释策略

本文件是 leafgo **源码注释怎么写** 的唯一正文。契约行为仍以各域专篇为准（如 [`core-ioc.md`](core-ioc.md)），注释不复制专篇全文。

## 总则

1. **全中文**（文件头、包注释、导出/非导出符号、关键逻辑说明）。
2. **新建文件必须有文件头注释**：说明本文件职责、边界、与其它文件关系；禁止空头文件。
3. **为什么优先于是什么**：写契约、并发假设、调用时机、易错点；禁止复述代码的废话注释。
4. **复杂契约链到 `docs/`**：注释里用相对仓库根的路径点名专篇（如 `docs/core-ioc.md`），不在源码里贴长文。
5. **导出符号也要有中文说明**（本仓不以英文 Godoc 为必须；若工具链以后要求导出注释，仍保持中文）。

## 文件头模板（必用）

每个新建的 `.go` 生产文件、测试文件、脚本（若团队约定）在 package 子句**之前**使用：

```go
// <简短标题：本文件做什么>
//
// <1～3 句：职责、不负责什么、关键协作对象。>
// 更完整的行为契约见 docs/<专篇>.md（若本文件涉及该域）。
package core
```

最小合格示例：

```go
// container.go — IoC 主门面 Container 的实现。
//
// 负责登记、获取、Start/Stop 的编排；不负责具体业务对象逻辑。
// 契约见 docs/core-ioc.md；日志约定见 docs/logging.md。
package core
```

测试文件头示例：

```go
// container_test.go — 针对 core.Container 的黑盒测试。
//
// 路径镜像生产代码；布局与覆盖率见 docs/testing.md。
package core_test
```

## 包级注释

每个生产包保留包说明（可在 `doc.go` 或包内主文件）：

```go
// Package core 实现 leafgo 的 IoC 内核（Container、Descriptor、OnDemand 等）。
//
// 详细契约见 docs/core-ioc.md。
package core
```

（包行上方的包注释按 Go 习惯紧挨 `package`；若与文件头合并，保证「文件职责」与「包职责」都说清，避免只有一句空话。）

## 符号注释模板

```go
// Container 是 IoC 主门面：登记、获取、启动与停止。
//
// Start 成功后禁止 Register；Stop 开始后禁止新的 Get。
// 完整约定见 docs/core-ioc.md。
type Container struct{}

// Register 在启动前登记一条创建方式。
// 冲突的 Descriptor 返回错误。详见 docs/core-ioc.md。
func (c *Container) Register(/* ... */) error {
```

非导出：

```go
// resolveGraph 构建依赖图，供校验与创建排序。
// 调用方必须已持有 c.mu。
func (c *Container) resolveGraph() { /* ... */ }
```

## 禁止

- 无文件头就提交新文件
- 英文为主的注释（专有名词 / 已确认类型名可保留英文标识符）
- `// 给 i 加一` 类复述
- 把整篇 `docs/` 抄进源码
- 用注释代替更新专篇（行为变了先改 `docs/`）

## 与确认门

类型/接口/命名未确认前，文件头与符号注释可描述**行为**，对暂用名可写「暂称」；确认后改为正式名并去掉含糊措辞。
