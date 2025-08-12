package worker

import (
	"context"
	"github.com/hibiken/asynq"
)

type TaskDistributor interface {
	DistributeTaskSendOperatorVerification(ctx context.Context, payload *PayloadSendOperatorVerification, opts ...asynq.Option) error
	DistributeTaskResendOperatorVerification(ctx context.Context, payload *PayloadResendOperatorVerification, opts ...asynq.Option) error
}

type RedisTaskDistributor struct {
	Client *asynq.Client
}

func NewRedisTaskDistributor(redisOpt asynq.RedisClientOpt) TaskDistributor {
	client := asynq.NewClient(redisOpt)
	return &RedisTaskDistributor{
		Client: client,
	}
}
