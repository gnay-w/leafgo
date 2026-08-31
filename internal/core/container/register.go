// Package container 的 register.go：Register 与登记表写入。
//
// 契约见 docs/core-ioc.md。
package container

import (
	"fmt"

	"github.com/gnay-w/leafgo/core/api"
	"github.com/gnay-w/leafgo/internal/infra"
)

// Register 在启动前登记一个构造函数或工厂。
//
// ctor 必须是函数；冲突类型返回错误。
func (c *Container) Register(ctor any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Register 仅允许在 Start 之前")
	}
	reg, err := buildRegistration(ctor, api.ScopeSingleton, false)
	if err != nil {
		return err
	}
	if _, exists := c.byType[reg.public.Type]; exists {
		return fmt.Errorf("leafgo/core: 类型 %s 重复登记", reg.public.Type)
	}
	c.byType[reg.public.Type] = reg
	c.order = append(c.order, reg)
	infra.Debug("register", "component", "container", "op", "register", "type", reg.public.Type.String())
	return nil
}
