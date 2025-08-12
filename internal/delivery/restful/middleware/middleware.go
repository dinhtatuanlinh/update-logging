package middleware

import (
	"errors"
	"fmt"
	"logging/infrastructure/redis"
	"logging/internal/apperror"
	"logging/token"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const (
	AuthorizationHeaderKey  = "authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
)

func AuthMiddleware(tokenMaker token.Maker, redisStore redis.RedisClienter) gin.HandlerFunc {
	return func(gctx *gin.Context) {
		authorizationHeader := gctx.GetHeader(AuthorizationHeaderKey)

		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is not provided")
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != AuthorizationTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authorizationType)
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}

		accessToken := fields[1]
		payload, err := tokenMaker.VerifyToken(accessToken)
		if err != nil {
			log.Error().Err(err).Caller().Msg("failed to verify token")
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}
		isExisting, err := redisStore.IsTokenBlackListed(gctx, payload.ID.String())
		if err != nil {
			log.Error().Err(err).Caller().Msg("get token isBlackListed failed")
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}
		if isExisting {
			err = errors.New("token is blacklisted")
			log.Error().Err(err).Caller().Msg("token is in blacklist")
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}

		gctx.Set(AuthorizationPayloadKey, payload)
		gctx.Next()
	}
}
