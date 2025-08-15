package operator

import (
	"context"
	operatorpb "github.com/dinhtatuanlinh/source_proto/pkg/operatorpb"
	"logging/logger"
)

type BFF000001CreateAdminModel struct {
	Username    string
	FullName    string
	Email       string
	PhoneNumber string
	Password    string
}

func (u *UseCaseOperator) CreateAdmin(ctx context.Context, req *BFF000001CreateAdminModel) (*operatorpb.CreateOperatorResponse, error) {
	//logger := slogging.New(ctx)
	//logger.Info().Caller().Msg("CreateAdmin called")
	log := logger.From(ctx)
	log.Info().Msg("CreateAdmin called")
	serviceReq := &operatorpb.CreateOperatorRequest{
		Username:    req.Username,
		FullName:    req.FullName,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		Password:    req.Password,
	}
	//logger.Info().Caller().Msg("CreateAdmin called")
	log.Info().Msg("CreateAdmin called")
	serviceResp, err := u.client.OperatorAPI.CreateAdmin(ctx, serviceReq)
	if err != nil {
		//logger.Error(err).Caller().Msg("Failed to CreateAdmin")
		log.Error().Err(err).Msg("Failed to CreateAdmin")
		return nil, err
	}
	return serviceResp, nil
}
