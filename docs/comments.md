# 注释策略

本文件是 leafgo **源码注释怎么写** 的唯一正文。契约行为仍以各域专篇为准（如 [`core-ioc.md`](core-ioc.md)），注释不复制专篇全文。

## 总则

1. **全中文**（文件头、类型/方法/参数说明、关键逻辑；标识符除外）。
2. **新建文件必须有文件头注释**：说明本文件职责、边界、与其它文件关系；禁止空头文件。
3. **为什么优先于是什么**：写契约、并发假设、调用时机、易错点；禁止复述代码的废话注释。
4. **复杂契约链到 `docs/`**：注释里用相对仓库根的路径点名专篇（如 `docs/core-ioc.md`），不在源码里贴长文。
5. **每个**类型、方法、以及方法/函数的**参数与返回值**均须有中文说明（可写在方法注释的分项里）。
6. **包注释格式（硬）：** 必须形如 `Package <包名> …`（`staticcheck`/习惯要求）；其后可用中文描述。包说明放 `doc.go`（或紧挨 `package` 的块），与文件头分工：文件头说本文件，包注释说本包。
7. **骨架生成 + lint：** 允许用 `go generate`/脚本为缺注释符号生成中文骨架，再以 lint/门禁拒绝长期空骨架；骨架不是终态文档。工具命令见 [`development.md`](development.md)（落地后补全）。
8. 目录与接口/实现放置见 [`code-structure.md`](code-structure.md)。

## 文件头模板（必用）

每个新建的 `.go` 生产文件、测试文件在 package 子句**之前**使用文件头；**另**在 `doc.go` 写包注释：

```go
// Package core 提供 leafgo IoC 对外门面（New* 返回 api 接口）。
//
// 行为契约见 docs/core-ioc.md；结构见 docs/code-structure.md。
package core
```

单文件（非 doc.go）文件头示例：

```go
// new.go — 构造默认 IoC 实现并返回 api.Container。
//
// 不包含登记/解析算法；实现位于 internal/core/container。
package core
```

测试文件头示例：

```go
// container_test.go — 针对 core 门面与 api.Container 的黑盒测试。
//
// 路径镜像；布局见 docs/testing.md。
package core_test
```

## 包级注释

```go
// Package api 定义 IoC 对外接口（Registrar、Lifecycle、Container 等）。
//
// 无实现；实现见 internal/core/<产品>。契约见 docs/core-ioc.md。
package api
```

**禁止**不以 `Package` 开头的包注释（例如只写 `// core 包…`）。

## 符号与参数注释模板

```go
// Registrar 提供启动前的显式登记能力。
type Registrar interface {
	// Register 登记一个构造函数或工厂。
	//
	// ctor 必须是函数；冲突登记返回错误。
	Register(ctor any) error
}

// Get 从 resolver 按类型取出实例。
//
// resolver 为已 Start 的解析源；类型参数为登记时的结果类型。
func Get[T any] (resolver Resolver) (T, error)
```

## 禁止

- 无文件头就提交新文件
- 英文为主的注释（专有名词 / 已确认类型名可保留英文标识符）
- `// 给 i 加一` 类复述
- 把整篇 `docs/` 抄进源码
- 用注释代替更新专篇（行为变了先改 `docs/`）

## 与确认门

类型/接口/命名未确认前，文件头与符号注释可描述**行为**，对暂用名可写「暂称」；确认后改为正式名并去掉含糊措辞。
