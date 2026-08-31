// Package container 的 resolve.go：按类型解析与实例创建。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"context"
	"fmt"
	"reflect"

	"github.com/gnay-w/leafgo/core/api"
	"github.com/gnay-w/leafgo/internal/infra"
)

// ResolveByType 按类型取出实例；仅在 Running 状态可用。
func (c *Container) ResolveByType(typ reflect.Type) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateRunning {
		return nil, fmt.Errorf("leafgo/core: Get 仅在 Start 成功后可用")
	}
	reg, ok := c.byType[typ]
	if !ok {
		return nil, fmt.Errorf("leafgo/core: 未登记类型 %s", typ)
	}
	return c.obtain(context.Background(), reg)
}

// obtain 获取已有单例或创建新实例（调用方须已持写锁）。
func (c *Container) obtain(ctx context.Context, reg *registration) (any, error) {
	if reg.public.Scope == api.ScopeSingleton && reg.instance != nil {
		return reg.instance, nil
	}
	return c.createSingleton(ctx, reg)
}

// createSingleton 调用构造、依赖注入与 OnStart，并按需缓存单例（调用方须已持写锁）。
func (c *Container) createSingleton(ctx context.Context, reg *registration) (any, error) {
	if reg.instance != nil {
		return reg.instance, nil
	}
	infra.Debug("create", "component", "container", "op", "create", "type", reg.public.Type.String())
	args, err := c.resolveConstructorArgs(ctx, reg)
	if err != nil {
		return nil, err
	}
	inst, err := callConstructor(reg.ctor, args)
	if err != nil {
		return nil, err
	}
	if err := c.invokeStarter(ctx, inst); err != nil {
		return nil, err
	}
	if reg.public.Scope == api.ScopeSingleton {
		reg.instance = inst
	}
	return inst, nil
}

// resolveConstructorArgs 解析构造参数依赖（调用方须已持写锁）。
func (c *Container) resolveConstructorArgs(ctx context.Context, reg *registration) ([]reflect.Value, error) {
	args := make([]reflect.Value, len(reg.dependencyTypes))
	for i, dep := range reg.dependencyTypes {
		depReg, ok := c.byType[dep]
		if !ok {
			return nil, fmt.Errorf("leafgo/core: 缺少依赖 %s", dep)
		}
		inst, err := c.obtain(ctx, depReg)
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
func (c *Container) invokeStarter(ctx context.Context, inst any) error {
	starter, ok := inst.(api.Starter)
	if !ok {
		return nil
	}
	return starter.OnStart(ctx)
}
