package app

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func requestLogger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:       true,
		LogRemoteIP:      true,
		LogHost:          true,
		LogMethod:        true,
		LogRoutePath:     true,
		LogRequestID:     true,
		LogUserAgent:     true,
		LogStatus:        true,
		LogContentLength: true,
		LogResponseSize:  true,
		HandleError:      true,
		LogValuesFunc:    logRequest,
	})
}

func logRequest(c *echo.Context, v middleware.RequestLoggerValues) error {
	level, message := slog.LevelInfo, "REQUEST"
	attrs := []slog.Attr{
		slog.String("method", v.Method),
		slog.String("route", v.RoutePath),
		slog.Int("status", v.Status),
		slog.Duration("latency", v.Latency),
		slog.String("host", v.Host),
		slog.String("bytes_in", v.ContentLength),
		slog.Int64("bytes_out", v.ResponseSize),
		slog.String("user_agent", v.UserAgent),
		slog.String("remote_ip", v.RemoteIP),
		slog.String("request_id", v.RequestID),
	}
	if v.Error != nil {
		level, message = slog.LevelError, "REQUEST_ERROR"
		attrs = append(attrs, slog.String("error", v.Error.Error()))
	}
	c.Logger().LogAttrs(context.Background(), level, message, attrs...)
	return nil
}
