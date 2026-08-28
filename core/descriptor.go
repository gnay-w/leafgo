// descriptor.go — Descriptor 与作用域：描述一条登记如何创建实例。
//
// 契约见 docs/core-ioc.md。
package core

import (
	"fmt"
	"reflect"
)

// Scope 表示实例作用域。
type Scope int

const (
	// ScopeSingleton 容器内一份（默认）。
	ScopeSingleton Scope = iota
	// ScopePrototype 每次获取新建。
	ScopePrototype
)

// Descriptor 描述一条登记：类型、创建方式、作用域等。
type Descriptor struct {
	Type     reflect.Type
	Name     string
	Scope    Scope
	Lazy     bool
	ctor     reflect.Value
	depTypes []reflect.Type
	instance any
}

func descriptorFromCtor(ctor any, scope Scope, lazy bool) (*Descriptor, error) {
	v := reflect.ValueOf(ctor)
	if v.Kind() != reflect.Func {
		return nil, fmt.Errorf("leafgo/core: Register 需要函数，收到 %T", ctor)
	}
	t := v.Type()
	if t.NumOut() < 1 || t.NumOut() > 2 {
		return nil, fmt.Errorf("leafgo/core: 构造函数须返回 T 或 (T, error)")
	}
	if t.NumOut() == 2 && t.Out(1) != reflect.TypeOf((*error)(nil)).Elem() {
		return nil, fmt.Errorf("leafgo/core: 两返回值时第二个必须是 error")
	}
	out := t.Out(0)
	deps := make([]reflect.Type, t.NumIn())
	for i := 0; i < t.NumIn(); i++ {
		deps[i] = t.In(i)
	}
	return &Descriptor{
		Type:     out,
		Scope:    scope,
		Lazy:     lazy,
		ctor:     v,
		depTypes: deps,
	}, nil
}
