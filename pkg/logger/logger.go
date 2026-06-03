// Package logger 提供统一的 zap 日志封装，支持从 ctx 注入 trace_id。
package logger

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var defaultLogger *zap.Logger

// Init 初始化全局 logger。
func Init() error {
	l, err := zap.NewProduction()
	if err != nil {
		return err
	}
	defaultLogger = l
	return nil
}

// L 返回全局 logger。
func L() *zap.Logger {
	if defaultLogger == nil {
		defaultLogger, _ = zap.NewProduction()
	}
	return defaultLogger
}

// FromCtx 返回带 trace_id 的 logger。
func FromCtx(ctx context.Context) *zap.Logger {
	span := trace.SpanFromContext(ctx)
	sc := span.SpanContext()
	if !sc.IsValid() {
		return L()
	}
	return L().With(zap.String("trace_id", sc.TraceID().String()))
}
