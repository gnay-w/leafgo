// ondemand.go — OnDemand：需要时再向容器解析依赖。
//
// 用于破环与每次获取新的 Prototype；契约见 docs/core-ioc.md。
package core

import "fmt"

// OnDemand 表示延迟解析的依赖：调用 Get 时才向 Container 取实例。
type OnDemand[T any] struct {
	c *Container
}

// NewOnDemand 绑定到指定 Container，供按需 Get。
func NewOnDemand[T any](c *Container) OnDemand[T] {
	return OnDemand[T]{c: c}
}

// Get 按需解析并返回 T。
func (o OnDemand[T]) Get() (T, error) {
	if o.c == nil {
		var zero T
		return zero, fmt.Errorf("leafgo/core: OnDemand 未绑定 Container")
	}
	return Get[T](o.c)
}
