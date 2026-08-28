// Package api 的 scope.go：实例作用域枚举。
//
// 契约见 docs/core-ioc.md。
package api

// Scope 表示实例作用域。
type Scope int

const (
	// ScopeSingleton 表示容器内至多一份实例（默认）。
	ScopeSingleton Scope = iota
	// ScopePrototype 表示每次获取新建实例。
	ScopePrototype
)
