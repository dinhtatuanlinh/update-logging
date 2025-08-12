package operator

import (
	"context"
	operatorpb "github.com/dinhtatuanlinh/source_proto/pkg/operatorpb"
	"logging/config"
	"logging/infrastructure/redis"
	rpcmodule "logging/infrastructure/service"
	"logging/token"
	"logging/worker"
)

type OperatorRepository interface {
	CreateOperator(ctx context.Context, req *BFF000004CreateOperatorModel) (*operatorpb.CreateOperatorResponse, error)
	CreateAdmin(ctx context.Context, req *BFF000001CreateAdminModel) (*operatorpb.CreateOperatorResponse, error)
}
type UseCaseOperator struct {
	config          config.Config
	taskDistributor worker.TaskDistributor
	client          *rpcmodule.RPCModule
	tokenMaker      token.Maker
	redisStore      redis.RedisClienter
}

func NewUseCaseOperator(config config.Config, taskDistributor worker.TaskDistributor, client *rpcmodule.RPCModule, tokenMaker token.Maker, redisStore redis.RedisClienter) OperatorRepository {

	return &UseCaseOperator{
		config:          config,
		taskDistributor: taskDistributor,
		client:          client,
		tokenMaker:      tokenMaker,
		redisStore:      redisStore,
	}
}
