// Package container 是 IoC 的默认实现（产品名 container）。
//
// 本文件含结构体、New 与配置；仓外勿依赖。契约见 docs/core-ioc.md。
package container

import (
	"log/slog"
	"reflect"
	"sync"

	"github.com/gnay-w/leafgo/core/api"
)

// Container 是默认 IoC 实现结构体。
//
// 对外通过 api.Container 使用；本类型留在 internal。
type Container struct {
	mu             sync.RWMutex
	log            *slog.Logger
	state          runState
	byType         map[reflect.Type]*registration
	order          []*registration
	instanceHooks  []api.InstanceHook
}

// runState 表示容器运行阶段。
type runState int

const (
	stateAssembling runState = iota
	stateRunning
	stateStopping
	stateStopped
)

// Config 是创建默认实现时的配置。
type Config struct {
	// Logger 为 slog 日志；nil 时使用 slog.Default()。
	Logger *slog.Logger
}

// New 创建处于组装期的默认实现。
//
// config.Logger 为 nil 时使用 slog.Default()。
func New(config Config) *Container {
	log := config.Logger
	if log == nil {
		log = slog.Default()
	}
	return &Container{
		log:    log,
		state:  stateAssembling,
		byType: make(map[reflect.Type]*registration),
	}
}

// 编译期断言实现 api.Container。
var _ api.Container = (*Container)(nil)
