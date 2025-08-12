package middleware

import (
	"errors"
	"logging/internal/apperror"
	"logging/internal/constant"
	"logging/token"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func AuthorizeRole(role string, ability int) gin.HandlerFunc {
	return func(gctx *gin.Context) {
		val, isExisting := gctx.Get(AuthorizationPayloadKey)
		if !isExisting {
			err := errors.New("no role is existing")
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}
		payload, _ := val.(*token.Payload)
		roleMap := mapRole(payload.Roles)
		if roleMap[role] == nil || roleMap[role] != nil && *roleMap[role] > int32(ability) {
			err := errors.New("access denied for this role")
			log.Error().Err(err).Caller().Msg(err.Error())
			apperror.AbortWithHTTPError(gctx, apperror.UnauthorizedError("unauthorized", err))
			return
		}

		gctx.Next()
	}
}

func mapRole(roles token.Role) map[string]*int32 {
	return map[string]*int32{
		constant.RoleTypeAdmin:        roles.Admin,
		constant.RoleTypeOperator:     roles.Operator,
		constant.RoleTypePost:         roles.Post,
		constant.RoleTypeNotification: roles.Notification,
	}
}
