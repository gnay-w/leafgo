// lifecycle.go — 生命周期与校验相关小接口。
//
// 契约见 docs/core-ioc.md。
package core

import "context"

// Lifecycle 表示可启停的组件门面能力。
type Lifecycle interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Validator 在创建实例前校验登记是否可运行。
type Validator interface {
	Validate() error
}

// Starter 业务对象可选：Start 阶段回调。
type Starter interface {
	OnStart(ctx context.Context) error
}

// Stopper 业务对象可选：Stop 阶段回调。
type Stopper interface {
	OnStop(ctx context.Context) error
}
