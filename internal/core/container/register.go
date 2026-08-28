// Package container 的 register.go：Registrar 显式登记实现。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"fmt"

	"github.com/gnay-w/leafgo/core/api"
)

// Register 在启动前登记一个构造函数或工厂。
//
// ctor 必须是函数；冲突类型返回错误。
func (container *Container) Register(ctor any) error {
	container.mu.Lock()
	defer container.mu.Unlock()
	return container.registerLocked(ctor)
}

// registerLocked 在已持锁时完成登记。
func (container *Container) registerLocked(ctor any) error {
	if container.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Register 仅允许在 Start 之前")
	}
	reg, err := buildRegistration(ctor, api.ScopeSingleton, false)
	if err != nil {
		return err
	}
	if _, exists := container.byType[reg.public.Type]; exists {
		return fmt.Errorf("leafgo/core: 类型 %s 重复登记", reg.public.Type)
	}
	container.byType[reg.public.Type] = reg
	container.order = append(container.order, reg)
	container.log.Debug("register", "component", "container", "op", "register", "type", reg.public.Type.String())
	return nil
}
