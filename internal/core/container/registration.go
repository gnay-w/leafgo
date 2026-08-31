// Package container 的 registration.go：一条登记定义（≈ BeanDefinition）。
//
// 公开视图见 api.Descriptor。
package container

import (
	"fmt"
	"reflect"

	"github.com/gnay-w/leafgo/core/api"
)

// registration 是一条内部登记定义。
type registration struct {
	// public 是对外描述视图。
	public api.Descriptor
	// ctor 是构造函数的反射值。
	ctor reflect.Value
	// dependencyTypes 是构造参数类型列表。
	dependencyTypes []reflect.Type
	// instance 是单例缓存；Prototype 不长期持有。
	instance any
}

// buildRegistration 从构造函数解析出内部登记。
//
// ctor 必须是函数，返回 T 或 (T, error)。
func buildRegistration(ctor any, scope api.Scope, lazy bool) (*registration, error) {
	value := reflect.ValueOf(ctor)
	if value.Kind() != reflect.Func {
		return nil, fmt.Errorf("leafgo/core: Register 需要函数，收到 %T", ctor)
	}
	funcType := value.Type()
	if funcType.NumOut() < 1 || funcType.NumOut() > 2 {
		return nil, fmt.Errorf("leafgo/core: 构造函数须返回 T 或 (T, error)")
	}
	if funcType.NumOut() == 2 && funcType.Out(1) != reflect.TypeOf((*error)(nil)).Elem() {
		return nil, fmt.Errorf("leafgo/core: 两返回值时第二个必须是 error")
	}
	outType := funcType.Out(0)
	deps := make([]reflect.Type, funcType.NumIn())
	for i := 0; i < funcType.NumIn(); i++ {
		deps[i] = funcType.In(i)
	}
	return &registration{
		public: api.Descriptor{
			Type:  outType,
			Scope: scope,
			Lazy:  lazy,
		},
		ctor:            value,
		dependencyTypes: deps,
	}, nil
}
