// hooks.go — 实例生命周期钩子小接口（对标 BeanPostProcessor 族）。
//
// 实现方只实现关心的接口即可；契约见 docs/core-ioc.md。
package api

// InstanceHook 标记实例钩子；具体能力由嵌入的小接口表达。
type InstanceHook interface{}

// BeforeCreate 在调用构造/工厂之前触发。
type BeforeCreate interface {
	// BeforeCreate 在创建 desc 对应实例前调用。
	BeforeCreate(desc *Descriptor) error
}

// AfterCreate 在实例创建之后、Init 之前触发。
type AfterCreate interface {
	// AfterCreate 可返回替换后的实例。
	AfterCreate(desc *Descriptor, instance any) (any, error)
}

// BeforeInit 在 OnStart 之前触发。
type BeforeInit interface {
	// BeforeInit 在初始化回调前调用。
	BeforeInit(desc *Descriptor, instance any) error
}

// AfterInit 在 OnStart 之后触发。
type AfterInit interface {
	// AfterInit 可返回替换后的实例。
	AfterInit(desc *Descriptor, instance any) (any, error)
}

// BeforeDestroy 在 OnStop 之前触发。
type BeforeDestroy interface {
	// BeforeDestroy 在销毁回调前调用。
	BeforeDestroy(desc *Descriptor, instance any) error
}

// AfterDestroy 在 OnStop 之后触发。
type AfterDestroy interface {
	// AfterDestroy 在销毁回调后调用。
	AfterDestroy(desc *Descriptor, instance any) error
}

// AfterAllSingletonsReady 在全部非延迟单例就绪后触发。
type AfterAllSingletonsReady interface {
	// AfterAllSingletonsReady 在 Start 物化阶段结束后调用。
	AfterAllSingletonsReady() error
}
