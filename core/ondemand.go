// Package core 的 ondemand.go：OnDemand 延迟向 Resolver 取依赖。
//
// 契约见 docs/core-ioc.md。
package core

import (
	"fmt"

	"github.com/gnay-w/leafgo/core/api"
)

// OnDemand 表示延迟解析的依赖。
type OnDemand[T any] struct {
	// resolver 是已绑定的解析源。
	resolver api.Resolver
}

// NewOnDemand 绑定到指定 Resolver，供按需 Get。
func NewOnDemand[T any] (resolver api.Resolver) OnDemand[T] {
	return OnDemand[T]{resolver: resolver}
}

// Get 按需解析并返回 T。
func (onDemand OnDemand[T]) Get() (T, error) {
	if onDemand.resolver == nil {
		var zero T
		return zero, fmt.Errorf("leafgo/core: OnDemand 未绑定 Resolver")
	}
	return Get[T](onDemand.resolver)
}
