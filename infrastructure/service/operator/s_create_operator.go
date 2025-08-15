package operator

import (
	"context"
	"encoding/json"
	"errors"
	"logging/config"
	"logging/internal/apperror"
	"logging/token"
	"time"

	operatorpb "github.com/dinhtatuanlinh/source_proto/pkg/operatorpb"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/metadata"
)

func (o *Operator) CreateOperator(ctx context.Context, req *operatorpb.CreateOperatorRequest) (*operatorpb.CreateOperatorResponse, error) {
	//logger := slogging.New(ctx)
	//logger.Info().Caller().Msg("CreateOperator called")
	requestID, _ := ctx.Value(config.XRequestID).(string)
	operator, _ := ctx.Value(config.XOperator).(string)
	role, _ := ctx.Value(config.XRole).(*token.Role)

	client := operatorpb.NewOperatorServiceClient(o.Conn)
	// Wait for the connection to be ready
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	for o.Conn.GetState() != connectivity.Ready {
		if !o.Conn.WaitForStateChange(ctx, o.Conn.GetState()) {
			//logger.Error(ctx.Err()).Caller().Msg("connection state did not change")
			return nil, ctx.Err()
		}
	}

	roleJson, err := json.Marshal(&role)
	if err != nil {
		//logger.Error(err).Caller().Msg("Failed to marshaling JSON")
		return nil, err
	}
	// Prepare metadata
	md := metadata.New(map[string]string{
		config.XRequestID: requestID,
		config.XOperator:  operator,
		config.XRole:      string(roleJson),
	})
	ctx = metadata.NewOutgoingContext(ctx, md)
	resp, err := client.RPCCreateOperator(ctx, req)
	if err != nil {
		if errDetail, extractErr := extractErrorDetails(err); extractErr == nil {
			//logger.Error(err).Caller().Msg("Failed to client.RPCCreateOperator")
			return nil, apperror.HandleGRPCServiceError(errors.New(errDetail.InternalError), errDetail.Message, errDetail.GrpcCode)
		}
		// If we can't extract error details, return the original error
		return nil, err
	}
	return resp, nil
}
