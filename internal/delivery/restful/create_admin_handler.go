package restful

import (
	"logging/internal/apperror"
	"logging/internal/usecase/operator"
	"logging/logger"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type BFF000001CreateAdminRequest struct {
	Username    string `json:"username"`
	FullName    string `json:"fullName"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phoneNumber"`
	Password    string `json:"password"`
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
	ctx := gctx.Request.Context()
	ctx = logger.WithAPIID(ctx, "bff000001")
	log := logger.From(ctx)
	log.Info().Msg("CreateAdminHandler called")
	//apiID := "bff000001"
	//ctx, err := s.SetContextValues(gctx, apiID)
	//if err != nil {
	//	log.Error().Str(config.Api, apiID).Err(err).Caller().Msg("Bad request")
	//	apperror.HandleHTTPError(gctx, apperror.BadRequestError("Bad request", err))
	//	return
	//}
	//logger := slogging.New(ctx)
	//logger.Info().Caller().Msg("CreateAdminHandler called")

	var ipt BFF000001CreateAdminRequest
	log.Info().Msg("Binding data")
	if err := gctx.ShouldBindJSON(&ipt); err != nil {
		log.Error().Err(err).Msg("Failed to bind JSON")
		apperror.HandleHTTPError(gctx, apperror.BadRequestError("Failed to bind data", err))
		return
	}

	request := &operator.BFF000001CreateAdminModel{
		Username:    ipt.Username,
		FullName:    ipt.FullName,
		Email:       ipt.Email,
		PhoneNumber: ipt.PhoneNumber,
		Password:    ipt.Password,
	}
	log.Info().Msg("CreateAdmin called")
	operatorResult, err := s.UseCase.UseCaseOperator.CreateAdmin(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("Failed to CreateAdmin")
		apperror.HandleHTTPError(gctx, err)
		return
	}
	passwordChangedAt := operatorResult.Operator.PasswordChangedAt.AsTime()
	gctx.JSON(http.StatusOK, BFF000001AdminResponse{
		OperatorID:        operatorResult.Operator.OperatorId,
		Username:          operatorResult.Operator.Username,
		FullName:          operatorResult.Operator.FullName,
		Email:             operatorResult.Operator.Email,
		PasswordChangedAt: &passwordChangedAt,
		Role: BFF000001RoleResponse{
			RoleID:       operatorResult.Operator.Role.RoleId,
			Admin:        operatorResult.Operator.Role.Admin,
			Operator:     operatorResult.Operator.Role.Operator,
			Post:         operatorResult.Operator.Role.Post,
			Notification: operatorResult.Operator.Role.Notification,
		},
	})
}
