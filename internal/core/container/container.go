// Package container 是 IoC 的默认实现（产品名 container）。
//
// 同包按操作分文件；可变状态集中在 Container（对齐 dig 习惯）。
// 仓外勿依赖。契约见 docs/core-ioc.md；布局见 docs/code-structure.md。
package container

import (
	"reflect"
	"sync"

	"github.com/gnay-w/leafgo/core/api"
)

// Container 是默认 IoC 实现结构体。
//
// 对外通过 api.Container 使用；本类型留在 internal。日志走项目 infra。
type Container struct {
	mu     sync.RWMutex
	state  runState
	byType map[reflect.Type]*registration
	order  []*registration
	hooks  []api.InstanceHook
}

// runState 表示容器运行阶段。
type runState int

const (
	stateAssembling runState = iota
	stateRunning
	stateStopping
	stateStopped
)

// New 创建处于组装期的默认实现。
func New() *Container {
	return &Container{
		state:  stateAssembling,
		byType: make(map[reflect.Type]*registration),
	}
}

// 编译期断言实现 api.Container。
var _ api.Container = (*Container)(nil)
