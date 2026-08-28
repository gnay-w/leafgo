# 注释策略

本文件是 leafgo **源码注释怎么写** 的唯一正文。契约行为仍以各域专篇为准（如 [`core-ioc.md`](core-ioc.md)），注释不复制专篇全文。

## 总则

1. **全中文**（说明文字；标识符除外）。
2. **每个 `.go` 文件**在紧挨 `package` 之上必须有注释，且 **必须以 `Package <包名>` 开头**（gopls / ST1000：否则会提示 `Package comment should be of the form 'Package …'`）。Go 会把「紧挨 package 的注释」当成包注释，因此不能只写 `// register.go — …`。
3. **为什么优先于是什么**：写契约、并发假设、调用时机、易错点；禁止复述代码的废话注释。
4. **复杂契约链到 `docs/`**：点名专篇路径，不贴长文。
5. **每个**类型、方法、以及参数与返回值均须有中文说明。
6. **骨架生成 + lint：** 见 [`development.md`](development.md)（落地后补全）。
7. 目录与接口/实现见 [`code-structure.md`](code-structure.md)。

## 文件头 / 包注释模板（必用）

格式：`Package <包名>` + 本文件职责（可含文件名）+ 可选专篇链接。

**实现文件示例：**

```go
// Package container 的 register.go：Registrar 显式登记实现。
//
// 契约见 docs/core-ioc.md。
package container
```

**包总述（doc.go）示例：**

```go
// Package container 是 IoC 的默认实现（产品名 container）。
//
// 仅供门面 core 装配；仓外勿依赖本包。契约见 docs/core-ioc.md。
package container
```

**门面 / api / 测试同理：**

```go
// Package core 的 get.go：包级泛型 Get（基于 api.Resolver）。
package core

// Package api 的 registrar.go：Registrar 接口定义。
package api

// Package core_test 的 container_test.go：门面黑盒测试。
package core_test
```

**禁止：**

```go
// register.go — Registrar 实现。  // 缺 Package <包名>，编辑器报错
package container
```

## 符号与参数注释模板

```go
// Registrar 提供启动前的显式登记能力。
type Registrar interface {
	// Register 登记一个构造函数或工厂。
	//
	// ctor 必须是函数；冲突登记返回错误。
	Register(ctor any) error
}
```

## 禁止

- 无 `Package <包名>` 前缀的包前注释
- 英文为主的说明（类型名等标识符除外）
- 复述代码的废话注释
- 把整篇 `docs/` 抄进源码
- 用注释代替更新专篇

## 与确认门

未确认命名可写行为并标「暂称」；确认后改为正式名。
