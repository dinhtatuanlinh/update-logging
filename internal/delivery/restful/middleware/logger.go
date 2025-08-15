package middleware

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"io"
	"logging/config"
	"logging/internal/apperror"
	"logging/logger"
	"net/http"
	"time"
)

func HttpLogger() gin.HandlerFunc {
	return func(gctx *gin.Context) {
		startTime := time.Now()

		// Read and store raw body
		bodyBytes, err := io.ReadAll(gctx.Request.Body)
		if err != nil {
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("failed to read body", err))
			return
		}
		//// Replace body so handlers can use it
		gctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		requestID := gctx.GetHeader(config.XRequestID)
		if requestID == "" {
			log.Error().Str(config.Api, "http_logger").Err(apperror.BadRequestError("requestID is empty", nil)).Caller().Msg("requestID is empty")
			apperror.AbortWithHTTPError(gctx, apperror.BadRequestError("requestID is empty", nil))
			return
		}
		operatorID := gctx.GetHeader(config.XOperator)

		ctx := gctx.Request.Context()
		ctx = logger.WithRequestID(ctx, requestID)
		ctx = logger.WithOperatorID(ctx, operatorID)

		// replace request context
		gctx.Request = gctx.Request.WithContext(ctx)

		gctx.Next()
		duration := time.Since(startTime)

		if gctx.Writer.Status() != http.StatusOK {
			for _, ginErr := range gctx.Errors {
				log.Error().
					Str("protocol", "http").
					Str("method", gctx.Request.Method).
					Str("path", gctx.Request.URL.RequestURI()).
					Str("payload", string(bodyBytes)).
					Int("status_code", gctx.Writer.Status()).
					Str("status_text", http.StatusText(gctx.Writer.Status())).
					Dur("duration", duration).
					Str("start_time", startTime.String()).
					Str("error", ginErr.Error()).
					Msg(" http request error")
			}
		}

		log.Info().Str("protocol", "http").
			Str("method", gctx.Request.Method).
			Str("path", gctx.Request.URL.RequestURI()).
			Str("payload", string(bodyBytes)).
			Int("status_code", gctx.Writer.Status()).
			Str("status_text", http.StatusText(gctx.Writer.Status())).
			Dur("duration", duration).
			Str("start_time", startTime.String()).
			Msg("received a http request")
	}
}
