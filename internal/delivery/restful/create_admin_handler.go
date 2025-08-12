package restful

import (
	"logging/config"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type BFF000001CreateAdminRequest struct {
	Username    string `json:"username" binding:"required,usernameValidator"`
	FullName    string `json:"fullName" binding:"required,fullNameValidator"`
	Email       string `json:"email" binding:"required,email"`
	PhoneNumber string `json:"phoneNumber" binding:"required,phoneNumberValidator"`
	Password    string `json:"password" binding:"required,passwordValidator"`
}

type BFF000001AdminResponse struct {
	OperatorID        int64                 `json:"operatorId"`
	Username          string                `json:"username"`
	FullName          string                `json:"fullName"`
	Email             string                `json:"email"`
	PasswordChangedAt *time.Time            `json:"passwordChangedAt"`
	Role              BFF000001RoleResponse `json:"role"`
}

type BFF000001RoleResponse struct {
	RoleID       int64  `json:"roleId"`
	Admin        *int32 `json:"admin"`
	Operator     *int32 `json:"operator"`
	Post         *int32 `json:"post"`
	Notification *int32 `json:"notification"`
}

func (s *Server) CreateAdminHandler(gctx *gin.Context) {
	log.Info().Str(config.Api, "bff000001").Caller().Msg("CreateAdminHandler called")
	gctx.JSON(http.StatusOK, gin.H{
		"message": "This endpoint is not implemented yet",
	})
	//apiID := "bff000001"
	//ctx, err := s.SetContextValues(gctx, apiID)
	//if err != nil {
	//	log.Error().Str(config.Api, apiID).Err(err).Caller().Msg("Bad request")
	//	apperror.HandleHTTPError(gctx, apperror.BadRequestError("Bad request", err))
	//	return
	//}
	//logger := slogging.New(ctx)
	//logger.Info().Caller().Msg("CreateAdminHandler called")
	//
	//var ipt BFF000001CreateAdminRequest
	//logger.Info().Caller().Msg("Binding data")
	//if err := gctx.ShouldBindJSON(&ipt); err != nil {
	//	logger.Error(err).Caller().Msg("Failed to bind data")
	//	apperror.HandleHTTPError(gctx, apperror.BadRequestError("Failed to bind data", err))
	//	return
	//}
	//
	//request := &operator.BFF000001CreateAdminModel{
	//	Username:    ipt.Username,
	//	FullName:    ipt.FullName,
	//	Email:       ipt.Email,
	//	PhoneNumber: ipt.PhoneNumber,
	//	Password:    ipt.Password,
	//}
	//logger.Info().Caller().Msg("CreateAdmin called")
	//operatorResult, err := s.UseCase.UseCaseOperator.CreateAdmin(ctx, request)
	//if err != nil {
	//	logger.Error(err).Caller().Msg("Failed to CreateAdmin")
	//	apperror.HandleHTTPError(gctx, err)
	//	return
	//}
	//passwordChangedAt := operatorResult.Operator.PasswordChangedAt.AsTime()
	//gctx.JSON(http.StatusOK, BFF000001AdminResponse{
	//	OperatorID:        operatorResult.Operator.OperatorId,
	//	Username:          operatorResult.Operator.Username,
	//	FullName:          operatorResult.Operator.FullName,
	//	Email:             operatorResult.Operator.Email,
	//	PasswordChangedAt: &passwordChangedAt,
	//	Role: BFF000001RoleResponse{
	//		RoleID:       operatorResult.Operator.Role.RoleId,
	//		Admin:        operatorResult.Operator.Role.Admin,
	//		Operator:     operatorResult.Operator.Role.Operator,
	//		Post:         operatorResult.Operator.Role.Post,
	//		Notification: operatorResult.Operator.Role.Notification,
	//	},
	//})
}
