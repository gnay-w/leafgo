// Package api 的 registrar.go：Registrar 接口定义。
//
// 契约见 docs/core-ioc.md。
package api

// Registrar 提供启动前的显式登记能力。
type Registrar interface {
	// Register 登记一个构造函数或工厂。
	//
	// ctor 必须是函数；冲突登记返回错误。须在 Start 之前调用。
	Register(ctor any) error
}
