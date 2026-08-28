// hooks.go — InstanceHook 及各生命周期阶段小接口。
//
// 对标 BeanPostProcessor 族；契约见 docs/core-ioc.md。
package core

// InstanceHook 聚合实例生命周期钩子；实现方只实现关心的小接口即可。
type InstanceHook interface{}

// BeforeCreate 在调用构造/工厂之前触发。
type BeforeCreate interface {
	BeforeCreate(desc *Descriptor) error
}

// AfterCreate 在实例创建之后、Init 之前触发。
type AfterCreate interface {
	AfterCreate(desc *Descriptor, instance any) (any, error)
}

// BeforeInit 在 OnStart 之前触发。
type BeforeInit interface {
	BeforeInit(desc *Descriptor, instance any) error
}

// AfterInit 在 OnStart 之后触发。
type AfterInit interface {
	AfterInit(desc *Descriptor, instance any) (any, error)
}

// BeforeDestroy 在 OnStop 之前触发。
type BeforeDestroy interface {
	BeforeDestroy(desc *Descriptor, instance any) error
}

// AfterDestroy 在 OnStop 之后触发。
type AfterDestroy interface {
	AfterDestroy(desc *Descriptor, instance any) error
}

// AfterAllSingletonsReady 全部非延迟单例创建并完成 Init 之后触发。
type AfterAllSingletonsReady interface {
	AfterAllSingletonsReady() error
}
