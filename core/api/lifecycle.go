// Package api 的 lifecycle.go：启停、校验与业务回调接口。
//
// 契约见 docs/core-ioc.md。
package api

import "context"

// Lifecycle 表示容器级启动与停止。
type Lifecycle interface {
	// Start 校验并物化非延迟单例，完成初始化回调。
	Start(ctx context.Context) error
	// Stop 开始后拒绝新的获取，并逆序销毁单例。
	Stop(ctx context.Context) error
}

// Validator 在创建实例前校验登记是否可运行。
type Validator interface {
	// Validate 检查缺依赖、冲突与明显环等；失败返回错误。
	Validate() error
}

// Starter 是业务对象可选实现的启动回调。
type Starter interface {
	// OnStart 在实例创建后、进入可用前调用。
	OnStart(ctx context.Context) error
}

// Stopper 是业务对象可选实现的停止回调。
type Stopper interface {
	// OnStop 在容器停止该实例时调用。
	OnStop(ctx context.Context) error
}
