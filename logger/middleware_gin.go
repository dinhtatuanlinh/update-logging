package logger

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		reqID := c.Request.Header.Get("X-Request-Id")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		traceID := c.Request.Header.Get("X-Trace-Id")

		ctx := c.Request.Context()
		ctx = WithRequestID(ctx, reqID)
		if traceID != "" {
			ctx = WithTraceID(ctx, traceID)
		}

		// augment logger with http fields
		l := From(ctx).With().
			Str("method", c.Request.Method).
			Str("path", c.FullPath()).
			Str("remote_ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent()).
			Logger()
		ctx = IntoContext(ctx,
			"method", c.Request.Method,
			"path", c.FullPath(),
			"remote_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)

		// replace request context
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		l.Info().
			Int("status", c.Writer.Status()).
			Dur("latency", time.Since(start)).
			Msg("http_request")
	}
}
