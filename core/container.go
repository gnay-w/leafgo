// container.go — IoC 主门面 Container：登记、获取、Start/Stop。
//
// 负责编排 Descriptor 与实例生命周期；不包含具体业务逻辑。
// 契约见 docs/core-ioc.md；日志约定见 docs/logging.md。
package core

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"sync"
)

// Container 是 IoC 主门面：登记、获取、启动与停止。
//
// Start 成功后禁止 Register；Stop 开始后禁止新的 Get。
// 完整约定见 docs/core-ioc.md。
type Container struct {
	mu     sync.RWMutex
	log    *slog.Logger
	state  containerState
	byType map[reflect.Type]*Descriptor
	order  []*Descriptor
	hooks  []InstanceHook
}

type containerState int

const (
	stateAssembling containerState = iota
	stateRunning
	stateStopping
	stateStopped
)

// New 创建一个处于组装期的 Container。
//
// 未传入选项时使用 slog.Default()。
func New(opts ...Option) *Container {
	c := &Container{
		log:    slog.Default(),
		state:  stateAssembling,
		byType: make(map[reflect.Type]*Descriptor),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Option 配置 Container。
type Option func(*Container)

// WithLogger 注入 slog.Logger；nil 时保持默认。
func WithLogger(log *slog.Logger) Option {
	return func(c *Container) {
		if log != nil {
			c.log = log
		}
	}
}

// Register 在启动前登记一个构造函数或工厂。
//
// ctor 必须是函数；返回值的第一个导出结果类型作为登记类型（单返回或 (T, error)）。
// 冲突的类型登记返回错误。详见 docs/core-ioc.md。
func (c *Container) Register(ctor any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Register 仅允许在 Start 之前")
	}
	d, err := descriptorFromCtor(ctor, ScopeSingleton, false)
	if err != nil {
		return err
	}
	if _, exists := c.byType[d.Type]; exists {
		return fmt.Errorf("leafgo/core: 类型 %s 重复登记", d.Type)
	}
	c.byType[d.Type] = d
	c.order = append(c.order, d)
	c.log.Debug("register", "component", "container", "op", "register", "type", d.Type.String())
	return nil
}

// Start 校验并物化非延迟单例，再按序执行 Init。
func (c *Container) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateAssembling {
		return fmt.Errorf("leafgo/core: Start 只能从组装期调用")
	}
	c.log.Info("start begin", "component", "container", "op", "start")
	if err := c.validateLocked(); err != nil {
		c.log.Error("validate failed", "component", "container", "op", "validate", "err", err)
		return err
	}
	for _, d := range c.order {
		if d.Scope != ScopeSingleton || d.Lazy {
			continue
		}
		if _, err := c.createSingletonLocked(ctx, d); err != nil {
			c.log.Error("create failed", "component", "container", "op", "create", "type", d.Type.String(), "err", err)
			_ = c.stopLocked(ctx)
			c.state = stateAssembling
			return err
		}
	}
	c.state = stateRunning
	c.log.Info("start ok", "component", "container", "op", "start")
	return nil
}

// Stop 逆序销毁已启动的单例；开始后拒绝新的 Get。
func (c *Container) Stop(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state == stateStopping || c.state == stateStopped {
		return nil
	}
	c.state = stateStopping
	err := c.stopLocked(ctx)
	c.state = stateStopped
	return err
}

func (c *Container) stopLocked(ctx context.Context) error {
	c.log.Info("stop begin", "component", "container", "op", "stop")
	var first error
	for i := len(c.order) - 1; i >= 0; i-- {
		d := c.order[i]
		if d.instance == nil {
			continue
		}
		if stopper, ok := d.instance.(Stopper); ok {
			if err := stopper.OnStop(ctx); err != nil && first == nil {
				first = err
				c.log.Error("onstop failed", "component", "container", "op", "stop", "type", d.Type.String(), "err", err)
			}
		}
		d.instance = nil
	}
	c.log.Info("stop ok", "component", "container", "op", "stop")
	return first
}

// Get 按类型取出实例；仅在 Start 成功后可用。
func Get[T any](c *Container) (T, error) {
	var zero T
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != stateRunning {
		return zero, fmt.Errorf("leafgo/core: Get 仅在 Start 成功后可用")
	}
	t := reflect.TypeOf((*T)(nil)).Elem()
	d, ok := c.byType[t]
	if !ok {
		// 也尝试指针/非指针：登记的是 *T 时 T 为 *helloService
		return zero, fmt.Errorf("leafgo/core: 未登记类型 %s", t)
	}
	inst, err := c.obtainLocked(context.Background(), d)
	if err != nil {
		return zero, err
	}
	out, ok := inst.(T)
	if !ok {
		return zero, fmt.Errorf("leafgo/core: 类型断言失败 %s", t)
	}
	return out, nil
}

func (c *Container) validateLocked() error {
	for _, d := range c.order {
		for _, dep := range d.depTypes {
			if _, ok := c.byType[dep]; !ok {
				return fmt.Errorf("leafgo/core: %s 缺少依赖 %s", d.Type, dep)
			}
		}
	}
	return nil
}

func (c *Container) obtainLocked(ctx context.Context, d *Descriptor) (any, error) {
	if d.Scope == ScopeSingleton && d.instance != nil {
		return d.instance, nil
	}
	return c.createSingletonLocked(ctx, d)
}

func (c *Container) createSingletonLocked(ctx context.Context, d *Descriptor) (any, error) {
	if d.instance != nil {
		return d.instance, nil
	}
	c.log.Debug("create", "component", "container", "op", "create", "type", d.Type.String())
	args := make([]reflect.Value, len(d.depTypes))
	for i, dep := range d.depTypes {
		dd, ok := c.byType[dep]
		if !ok {
			return nil, fmt.Errorf("leafgo/core: 缺少依赖 %s", dep)
		}
		inst, err := c.obtainLocked(ctx, dd)
		if err != nil {
			return nil, err
		}
		args[i] = reflect.ValueOf(inst)
	}
	results := d.ctor.Call(args)
	var inst any
	switch len(results) {
	case 1:
		inst = results[0].Interface()
	case 2:
		if errv := results[1].Interface(); errv != nil {
			return nil, errv.(error)
		}
		inst = results[0].Interface()
	default:
		return nil, fmt.Errorf("leafgo/core: 非法构造返回值")
	}
	if starter, ok := inst.(Starter); ok {
		if err := starter.OnStart(ctx); err != nil {
			return nil, err
		}
	}
	if d.Scope == ScopeSingleton {
		d.instance = inst
	}
	return inst, nil
}
