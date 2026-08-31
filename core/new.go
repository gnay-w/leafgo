// Package core 的 new.go：构造默认实现并返回 api.Container。
//
// 算法在 internal/core/container；结构见 docs/code-structure.md。
package core

import (
	"log/slog"

	"github.com/gnay-w/leafgo/core/api"
	intcontainer "github.com/gnay-w/leafgo/internal/core/container"
	"github.com/gnay-w/leafgo/internal/infra"
)

// Option 配置创建时的进程级选项。
type Option func()

// WithLogger 设置项目统一 Logger（infra）；传入 nil 时忽略。
func WithLogger(logger *slog.Logger) Option {
	return func() {
		infra.SetLogger(logger)
	}
}

// New 创建默认 IoC 实现，返回 api.Container。
//
// 调用方只应依赖返回的接口，不应依赖具体实现类型。
func New(opts ...Option) api.Container {
	for _, opt := range opts {
		opt()
	}
	return intcontainer.New()
}
