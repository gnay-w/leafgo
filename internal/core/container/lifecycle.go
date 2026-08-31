// Package container 的 lifecycle.go：Start / Stop / Validate。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"context"
	"fmt"

	"github.com/gnay-w/leafgo/core/api"
	"github.com/gnay-w/leafgo/internal/infra"
)

// Validate 检查缺依赖等启动前问题。
func (c *Container) Validate() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.validateLocked()
}

// validateLocked 在已持锁时校验依赖是否齐全。
func (c *Container) validateLocked() error {
	for _, reg := range c.order {
		for _, dep := range reg.dependencyTypes {
			if _, ok := c.byType[dep]; !ok {
				return fmt.Errorf("leafgo/core: %s 缺少依赖 %s", reg.public.Type, dep)
			}
		}
	}
	return nil
}

// Start 校验并物化非延迟单例。
func (c *Container) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Start 只能从组装期调用")
	}
	infra.Info("start begin", "component", "container", "op", "start")
	if err := c.validateLocked(); err != nil {
		infra.Error("validate failed", "component", "container", "op", "validate", "err", err)
		return err
	}
	if err := c.materializeEagerSingletons(ctx); err != nil {
		_ = c.stopAll(ctx)
		c.state = stateAssembling
		return err
	}
	c.state = stateRunning
	infra.Info("start ok", "component", "container", "op", "start")
	return nil
}

// materializeEagerSingletons 物化所有非 Lazy 单例（调用方须已持写锁）。
func (c *Container) materializeEagerSingletons(ctx context.Context) error {
	for _, reg := range c.order {
		if reg.public.Scope != api.ScopeSingleton || reg.public.Lazy {
			continue
		}
		if _, err := c.createSingleton(ctx, reg); err != nil {
			infra.Error("create failed", "component", "container", "op", "create", "type", reg.public.Type.String(), "err", err)
			return err
		}
	}
	return nil
}

// Stop 逆序销毁单例；开始后拒绝新的 Get。
func (c *Container) Stop(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state == stateStopping || c.state == stateStopped {
		return nil
	}
	c.state = stateStopping
	err := c.stopAll(ctx)
	c.state = stateStopped
	return err
}

// stopAll 逆序调用 OnStop 并清空实例（调用方须已持写锁）。
func (c *Container) stopAll(ctx context.Context) error {
	infra.Info("stop begin", "component", "container", "op", "stop")
	var first error
	for i := len(c.order) - 1; i >= 0; i-- {
		reg := c.order[i]
		if reg.instance == nil {
			continue
		}
		if err := c.invokeStopper(ctx, reg); err != nil && first == nil {
			first = err
		}
		reg.instance = nil
	}
	infra.Info("stop ok", "component", "container", "op", "stop")
	return first
}

// invokeStopper 若实例实现 Stopper 则调用 OnStop。
func (c *Container) invokeStopper(ctx context.Context, reg *registration) error {
	stopper, ok := reg.instance.(api.Stopper)
	if !ok {
		return nil
	}
	if err := stopper.OnStop(ctx); err != nil {
		infra.Error("onstop failed", "component", "container", "op", "stop", "type", reg.public.Type.String(), "err", err)
		return err
	}
	return nil
}
