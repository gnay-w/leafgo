// descriptor.go — 对外可见的登记描述（钩子与文档用）。
//
// 完整创建细节在实现包内部；契约见 docs/core-ioc.md。
package api

import "reflect"

// Descriptor 描述一条登记的公开视图。
type Descriptor struct {
	// Type 是登记结果类型。
	Type reflect.Type
	// Name 是可选限定名；空表示仅按类型。
	Name string
	// Scope 是作用域。
	Scope Scope
	// Lazy 为 true 表示 Start 时不物化（仅单例有意义）。
	Lazy bool
}
