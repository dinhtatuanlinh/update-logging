package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
	"os"
)

const TaskSendVerifyEmail = "task:send_verify_email"

type PayloadSendOperatorVerification struct {
	OperatorID string `json:"operator_id"`
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	SecretCode string `json:"secret_code"`
	Password   string `json:"password"`
}

func (distributor *RedisTaskDistributor) DistributeTaskSendOperatorVerification(ctx context.Context, payload *PayloadSendOperatorVerification, opts ...asynq.Option) error {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode payload error: %w", err)
	}

	task := asynq.NewTask(TaskSendVerifyEmail, jsonPayload, opts...)
	info, err := distributor.Client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("enqueue task error: %w", err)
	}

	log.Info().Str("type", task.Type()).Bytes("payload", task.Payload()).Str("queue", info.Queue).Int("max_retry", info.MaxRetry).Msg("task send verify email")
	return nil
}

func (processor *RedisTaskProcessor) ProcessTaskSendOperatorVerification(ctx context.Context, task *asynq.Task) error {
	log.Info().Msg("start process task send verify email")
	var Payload PayloadSendOperatorVerification
	if err := json.Unmarshal(task.Payload(), &Payload); err != nil {
		return fmt.Errorf("unmarshal payload error: %w", asynq.SkipRetry)
	}
	env := os.Getenv("ENV")
	subject := "Welcome to fes.hus.vnu.edu.vn"
	if env == "dev" || env == "local" {
		subject = subject + " " + env
	}
	// TODO: replace this URL with an environment variable that points to a front-end page
	verifyUrl := fmt.Sprintf(processor.config.DashboardFrontendAddress+"/operators/verify?operatorId=%s&secretCode=%s",
		Payload.OperatorID, Payload.SecretCode)
	content := fmt.Sprintf(`Hello %s,<br/>
	Thank you for registering with us!<br/>
	Please <a href="%s">click here</a> to verify your email address.<br/>
	Your password is: <mark>%s</mark><br/>
	`, Payload.FullName, verifyUrl, Payload.Password)
	to := []string{Payload.Email}

	err := processor.mailer.SendEmail(subject, content, to, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to send verify email: %w", err)
	}

	log.Info().Str("type", task.Type()).Bytes("payload", task.Payload()).Str("email", Payload.Email).Msg("task send verify email")
	return nil
}
