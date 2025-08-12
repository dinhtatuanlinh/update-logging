package restful

import (
	"context"
	"errors"
	"logging/config"
	"logging/internal/apperror"
	"logging/token"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func (s *Server) SetContextValues(gctx *gin.Context, apiID string) (context.Context, error) {
	ctx := gctx.Request.Context()
	//nolint:staticcheck // we are fine using string as key here
	ctx = context.WithValue(ctx, config.ApiID, apiID)
	//nolint:staticcheck // we are fine using string as key here
	requestID := gctx.GetHeader(config.XRequestID)
	if requestID == "" {
		log.Error().Str(config.Api, apiID).Err(errors.New("requestID is empty")).Caller().Msg("requestID is empty")
		return ctx, apperror.BadRequestError("bad request", errors.New("requestID is empty"))
	}
	//nolint:staticcheck // we are fine using string as key here
	ctx = context.WithValue(ctx, config.XRequestID, requestID)
	value, exists := gctx.Get(config.AuthorizationPayloadKey)
	if !exists {
		//nolint:staticcheck // we are fine using string as key here
		ctx = context.WithValue(ctx, config.XOperator, "")
		//nolint:staticcheck // we are fine using string as key here
		ctx = context.WithValue(ctx, config.XRole, "")
	} else {
		authPayload := value.(*token.Payload)
		//nolint:staticcheck // we are fine using string as key here
		ctx = context.WithValue(ctx, config.XOperator, authPayload.Username)
		//nolint:staticcheck // we are fine using string as key here
		ctx = context.WithValue(ctx, config.XRole, authPayload.Roles)
	}
	return ctx, nil
}
