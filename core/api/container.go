// Package api 的 container.go：组合门面接口 Container。
//
// 调用方依赖本接口而非具体实现；契约见 docs/core-ioc.md。
package api

// Container 是 IoC 对外组合门面：登记、校验、启停与按类型解析。
type Container interface {
	Registrar
	Lifecycle
	Validator
	Resolver
}
