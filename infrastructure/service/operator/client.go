package operator

import (
	"context"
	"fmt"
	errordetailpb "github.com/dinhtatuanlinh/source_proto/pkg/error_detailpb"
	operatorpb "github.com/dinhtatuanlinh/source_proto/pkg/operatorpb"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
)

type OperatorAPI interface {
	CreateAdmin(ctx context.Context, req *operatorpb.CreateOperatorRequest) (*operatorpb.CreateOperatorResponse, error)
	CreateOperator(ctx context.Context, req *operatorpb.CreateOperatorRequest) (*operatorpb.CreateOperatorResponse, error)
}

type Operator struct {
	Conn *grpc.ClientConn
}

type ErrorDetails struct {
	GrpcCode      codes.Code
	Message       string
	InternalError string
}

func extractErrorDetails(err error) (*ErrorDetails, error) {
	st, ok := status.FromError(err)
	if !ok {
		return nil, fmt.Errorf("not a gRPC error: %v", err)
	}

	log.Info().
		Int("status_code", int(st.Code())).
		Str("status_message", st.Message()).
		Int("details_count", len(st.Details())).
		Msg("Received gRPC error status")

	for i, detail := range st.Details() {
		log.Info().
			Int("detail_index", i).
			Str("detail_type", fmt.Sprintf("%T", detail)).
			Msg("Processing error detail")

		if anyDetail, ok := detail.(*anypb.Any); ok {
			log.Info().
				Str("type_url", anyDetail.TypeUrl).
				Msg("Found anypb.Any detail")

			errDetails := &errordetailpb.ErrorDetails{}
			if err := anyDetail.UnmarshalTo(errDetails); err == nil {
				log.Info().
					Int32("grpc_code", errDetails.GrpcCode).
					Str("message", errDetails.Message).
					Str("internal_error", errDetails.InternalError).
					Msg("Successfully unmarshaled error details")

				return &ErrorDetails{
					GrpcCode:      codes.Code(errDetails.GrpcCode),
					Message:       errDetails.Message,
					InternalError: errDetails.InternalError,
				}, nil
			} else {
				log.Error().
					Err(err).
					Str("type_url", anyDetail.TypeUrl).
					Msg("Failed to unmarshal error details")
			}
		}
	}

	log.Error().Msg("No error details found in the status")
	return nil, fmt.Errorf("no error details found")
}
