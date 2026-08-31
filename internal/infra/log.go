// Package infra 的 log.go：项目统一 slog 入口。
//
// 子系统通过本包打日志，不各自注入或持有 *slog.Logger。约定见 docs/logging.md。
package infra

import (
	"log/slog"
	"sync/atomic"
)

// loggerHolder 允许启动时替换默认 Logger。
var loggerHolder atomic.Pointer[slog.Logger]

func init() {
	loggerHolder.Store(slog.Default())
}

// SetLogger 设置项目统一 Logger；logger 为 nil 时忽略。
//
// 应在进程启动、业务并发开始前调用（如 core.WithLogger）。
func SetLogger(logger *slog.Logger) {
	if logger == nil {
		return
	}
	loggerHolder.Store(logger)
}

// Logger 返回当前项目统一 Logger。
func Logger() *slog.Logger {
	return loggerHolder.Load()
}

// Debug 输出调试级日志。
func Debug(msg string, args ...any) {
	Logger().Debug(msg, args...)
}

// Info 输出信息级日志。
func Info(msg string, args ...any) {
	Logger().Info(msg, args...)
}

// Warn 输出警告级日志。
func Warn(msg string, args ...any) {
	Logger().Warn(msg, args...)
}

// Error 输出错误级日志。
func Error(msg string, args ...any) {
	Logger().Error(msg, args...)
}
