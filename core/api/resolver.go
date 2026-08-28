// Package api 的 resolver.go：按类型解析实例的 Resolver。
//
// 契约见 docs/core-ioc.md。
package api

import "reflect"

// Resolver 按反射类型取出实例。
type Resolver interface {
	// ResolveByType 返回已登记类型 typ 的实例。
	//
	// 仅在 Start 成功后可用；Stop 开始后须失败。
	ResolveByType(typ reflect.Type) (any, error)
}
