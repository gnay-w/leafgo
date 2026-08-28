// Package core 的 get.go：包级泛型 Get（基于 api.Resolver）。
//
// 契约见 docs/core-ioc.md。
package core

import (
	"fmt"
	"reflect"

	"github.com/gnay-w/leafgo/core/api"
)

// Get 从 resolver 按类型取出实例。
//
// resolver 须已 Start；类型参数为登记时的结果类型。
func Get[T any] (resolver api.Resolver) (T, error) {
	var zero T
	if resolver == nil {
		return zero, fmt.Errorf("leafgo/core: Resolver 为 nil")
	}
	typ := reflect.TypeOf((*T)(nil)).Elem()
	inst, err := resolver.ResolveByType(typ)
	if err != nil {
		return zero, err
	}
	out, ok := inst.(T)
	if !ok {
		return zero, fmt.Errorf("leafgo/core: 类型断言失败 %s", typ)
	}
	return out, nil
}
