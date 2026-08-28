// Package container 的 resolve.go：Resolver 与实例创建。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"context"
	"fmt"
	"reflect"

	"github.com/gnay-w/leafgo/core/api"
)

// ResolveByType 按类型取出实例；仅在 Running 状态可用。
func (container *Container) ResolveByType(typ reflect.Type) (any, error) {
	container.mu.Lock()
	defer container.mu.Unlock()
	if container.state != stateRunning {
		return nil, fmt.Errorf("leafgo/core: Get 仅在 Start 成功后可用")
	}
	reg, ok := container.byType[typ]
	if !ok {
		return nil, fmt.Errorf("leafgo/core: 未登记类型 %s", typ)
	}
	return container.obtainLocked(context.Background(), reg)
}

// obtainLocked 获取已有单例或创建新实例。
func (container *Container) obtainLocked(ctx context.Context, reg *registration) (any, error) {
	if reg.public.Scope == api.ScopeSingleton && reg.instance != nil {
		return reg.instance, nil
	}
	return container.createSingletonLocked(ctx, reg)
}

// createSingletonLocked 调用构造、依赖注入与 OnStart，并按需缓存单例。
func (container *Container) createSingletonLocked(ctx context.Context, reg *registration) (any, error) {
	if reg.instance != nil {
		return reg.instance, nil
	}
	container.log.Debug("create", "component", "container", "op", "create", "type", reg.public.Type.String())
	args, err := container.resolveConstructorArgsLocked(ctx, reg)
	if err != nil {
		return nil, err
	}
	inst, err := callConstructor(reg.ctor, args)
	if err != nil {
		return nil, err
	}
	if err := container.invokeStarter(ctx, inst); err != nil {
		return nil, err
	}
	if reg.public.Scope == api.ScopeSingleton {
		reg.instance = inst
	}
	return inst, nil
}

// resolveConstructorArgsLocked 解析构造参数依赖。
func (container *Container) resolveConstructorArgsLocked(ctx context.Context, reg *registration) ([]reflect.Value, error) {
	args := make([]reflect.Value, len(reg.dependencyTypes))
	for i, dep := range reg.dependencyTypes {
		depReg, ok := container.byType[dep]
		if !ok {
			return nil, fmt.Errorf("leafgo/core: 缺少依赖 %s", dep)
		}
		inst, err := container.obtainLocked(ctx, depReg)
		if err != nil {
			return nil, err
		}
		args[i] = reflect.ValueOf(inst)
	}
	return args, nil
}

// callConstructor 调用反射构造函数。
func callConstructor(ctor reflect.Value, args []reflect.Value) (any, error) {
	results := ctor.Call(args)
	switch len(results) {
	case 1:
		return results[0].Interface(), nil
	case 2:
		if errValue := results[1].Interface(); errValue != nil {
			return nil, errValue.(error)
		}
		return results[0].Interface(), nil
	default:
		return nil, fmt.Errorf("leafgo/core: 非法构造返回值")
	}
}

// invokeStarter 若实例实现 Starter 则调用 OnStart。
func (container *Container) invokeStarter(ctx context.Context, inst any) error {
	starter, ok := inst.(api.Starter)
	if !ok {
		return nil
	}
	return starter.OnStart(ctx)
}
