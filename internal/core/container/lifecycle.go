// Package container 的 lifecycle.go：Start / Stop / Validate 实现。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"context"
	"fmt"

	"github.com/gnay-w/leafgo/core/api"
)

// Validate 检查缺依赖等启动前问题。
func (container *Container) Validate() error {
	container.mu.RLock()
	defer container.mu.RUnlock()
	return container.validateLocked()
}

// validateLocked 在已持锁时校验依赖是否齐全。
func (container *Container) validateLocked() error {
	for _, reg := range container.order {
		for _, dep := range reg.dependencyTypes {
			if _, ok := container.byType[dep]; !ok {
				return fmt.Errorf("leafgo/core: %s 缺少依赖 %s", reg.public.Type, dep)
			}
		}
	}
	return nil
}

// Start 校验并物化非延迟单例。
func (container *Container) Start(ctx context.Context) error {
	container.mu.Lock()
	defer container.mu.Unlock()
	if container.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Start 只能从组装期调用")
	}
	container.log.Info("start begin", "component", "container", "op", "start")
	if err := container.validateLocked(); err != nil {
		container.log.Error("validate failed", "component", "container", "op", "validate", "err", err)
		return err
	}
	if err := container.materializeEagerSingletonsLocked(ctx); err != nil {
		_ = container.stopLocked(ctx)
		container.state = stateAssembling
		return err
	}
	container.state = stateRunning
	container.log.Info("start ok", "component", "container", "op", "start")
	return nil
}

// materializeEagerSingletonsLocked 物化所有非 Lazy 单例。
func (container *Container) materializeEagerSingletonsLocked(ctx context.Context) error {
	for _, reg := range container.order {
		if reg.public.Scope != api.ScopeSingleton || reg.public.Lazy {
			continue
		}
		if _, err := container.createSingletonLocked(ctx, reg); err != nil {
			container.log.Error("create failed", "component", "container", "op", "create", "type", reg.public.Type.String(), "err", err)
			return err
		}
	}
	return nil
}

// Stop 逆序销毁单例；开始后拒绝新的 Get。
func (container *Container) Stop(ctx context.Context) error {
	container.mu.Lock()
	defer container.mu.Unlock()
	if container.state == stateStopping || container.state == stateStopped {
		return nil
	}
	container.state = stateStopping
	err := container.stopLocked(ctx)
	container.state = stateStopped
	return err
}

// stopLocked 在已标记 stopping 时逆序调用 OnStop 并清空实例。
func (container *Container) stopLocked(ctx context.Context) error {
	container.log.Info("stop begin", "component", "container", "op", "stop")
	var first error
	for i := len(container.order) - 1; i >= 0; i-- {
		reg := container.order[i]
		if reg.instance == nil {
			continue
		}
		if err := container.invokeStopper(ctx, reg); err != nil && first == nil {
			first = err
		}
		reg.instance = nil
	}
	container.log.Info("stop ok", "component", "container", "op", "stop")
	return first
}

// invokeStopper 若实例实现 Stopper 则调用 OnStop。
func (container *Container) invokeStopper(ctx context.Context, reg *registration) error {
	stopper, ok := reg.instance.(api.Stopper)
	if !ok {
		return nil
	}
	if err := stopper.OnStop(ctx); err != nil {
		container.log.Error("onstop failed", "component", "container", "op", "stop", "type", reg.public.Type.String(), "err", err)
		return err
	}
	return nil
}
