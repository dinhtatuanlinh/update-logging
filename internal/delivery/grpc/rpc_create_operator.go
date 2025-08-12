package grpc

import (
	"context"
	"fmt"
	"logging/internal/usecase/operator"
	"logging/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	internalError "logging/internal/error"
)

func (handler *RPCServer) RPCCreateOperator(ctx context.Context, req *pb.BffCreateOperatorRequest) (*pb.BffCreateOperatorResponse, error) {
	metadata := handler.extractMetadata(ctx)
	fmt.Println(metadata)
	request := operator.BFF000004CreateOperatorModel{
		Username:    req.GetUsername(),
		FullName:    req.GetFullName(),
		Email:       req.GetEmail(),
		PhoneNumber: req.GetPhoneNumber(),
		Role: operator.BFF000004RoleModel{
			Admin:        req.Role.Admin,
			Operator:     req.Role.Operator,
			Post:         req.Role.Post,
			Notification: req.Role.Notification,
		},
	}
	operatorResult, err := handler.usecase.UseCaseOperator.CreateOperator(ctx, &request)
	if err != nil {
		if appErr, ok := err.(*internalError.AppError); ok {
			return nil, status.Error(appErr.GRPCCode, appErr.Error())
		}
		return nil, status.Error(codes.Internal, "internal server error")
	}
	if operatorResult == nil {
		return &pb.BffCreateOperatorResponse{}, nil
	}
	return &pb.BffCreateOperatorResponse{
		Operator: &pb.OperatorBff{
			OperatorId:        operatorResult.Operator.OperatorId,
			Username:          operatorResult.Operator.Username,
			FullName:          operatorResult.Operator.FullName,
			Email:             operatorResult.Operator.Email,
			PasswordChangedAt: operatorResult.Operator.PasswordChangedAt,
			Role: &pb.RoleBff{
				RoleId:       operatorResult.Operator.Role.RoleId,
				Admin:        operatorResult.Operator.Role.Admin,
				Operator:     operatorResult.Operator.Role.Operator,
				Post:         operatorResult.Operator.Role.Post,
				Notification: operatorResult.Operator.Role.Notification,
			},
		},
	}, nil
}
