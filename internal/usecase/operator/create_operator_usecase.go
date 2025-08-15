package operator

import (
	"context"
	"logging/internal/apperror"
	"logging/worker"
	"strconv"
	"time"

	operatorpb "github.com/dinhtatuanlinh/source_proto/pkg/operatorpb"
	"github.com/hibiken/asynq"
)

type BFF000004CreateOperatorModel struct {
	Username    string
	FullName    string
	Email       string
	PhoneNumber string
	Role        BFF000004RoleModel
}

type BFF000004RoleModel struct {
	Admin        *int32
	Operator     *int32
	Post         *int32
	Notification *int32
}

func (u *UseCaseOperator) CreateOperator(ctx context.Context, req *BFF000004CreateOperatorModel) (*operatorpb.CreateOperatorResponse, error) {
	//logger := slogging.New(ctx)
	//logger.Info().Caller().Msg("CreateOperator called")

	serviceReq := &operatorpb.CreateOperatorRequest{
		Username:    req.Username,
		FullName:    req.FullName,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		Role: &operatorpb.CreateRoleRequest{
			Admin:        req.Role.Admin,
			Operator:     req.Role.Operator,
			Post:         req.Role.Post,
			Notification: req.Role.Notification,
		},
	}
	//logger.Info().Caller().Msg("CreateOperator called")
	serviceResp, err := u.client.OperatorAPI.CreateOperator(ctx, serviceReq)
	if err != nil {
		//logger.Error(err).Caller().Msg("Failed to CreateOperator")
		return nil, err
	}
	taskPayload := &worker.PayloadSendOperatorVerification{
		OperatorID: strconv.FormatInt(serviceResp.Operator.OperatorId, 10),
		FullName:   serviceResp.Operator.FullName,
		Email:      serviceResp.Operator.Email,
		SecretCode: serviceResp.SecretCode,
		Password:   serviceResp.Password,
	}
	opts := []asynq.Option{
		asynq.MaxRetry(10),
		asynq.ProcessIn(10 * time.Second),
		asynq.Queue(worker.QueueCritical),
		asynq.Retention(24 * time.Hour),
	}
	//logger.Info().Caller().Msg("DistributeTaskSendOperatorVerification called")
	err = u.taskDistributor.DistributeTaskSendOperatorVerification(ctx, taskPayload, opts...)
	if err != nil {
		//logger.Error(err).Caller().Msg("Failed to DistributeTaskSendOperatorVerification")
		return nil, apperror.InternalServerError("failed to DistributeTaskSendOperatorVerification", err)
	}
	return serviceResp, nil
}
