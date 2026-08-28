// Package core 的 new.go：构造默认实现并返回 api.Container。
//
// 算法在 internal/core/container；结构见 docs/code-structure.md。
package core

import (
	"log/slog"

	"github.com/gnay-w/leafgo/core/api"
	intcontainer "github.com/gnay-w/leafgo/internal/core/container"
)

// Option 配置默认实现的创建参数。
type Option func(*settings)

// settings 是门面侧收集的创建设置。
type settings struct {
	// logger 为注入的日志；nil 表示用默认。
	logger *slog.Logger
}

// WithLogger 注入 slog.Logger；传入 nil 时忽略（保持默认）。
func WithLogger(logger *slog.Logger) Option {
	return func(s *settings) {
		if logger != nil {
			s.logger = logger
		}
	}
}

// New 创建默认 IoC 实现，返回 api.Container。
//
// 调用方只应依赖返回的接口，不应依赖具体实现类型。
func New(opts ...Option) api.Container {
	s := &settings{}
	for _, opt := range opts {
		opt(s)
	}
	return intcontainer.New(intcontainer.Config{Logger: s.logger})
}
