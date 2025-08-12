package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
	"os"
)

const TaskResendVerifyEmail = "task:resend_verify_email"

type PayloadResendOperatorVerification struct {
	OperatorID string `json:"operator_id"`
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	SecretCode string `json:"secret_code"`
}

func (distributor *RedisTaskDistributor) DistributeTaskResendOperatorVerification(ctx context.Context, payload *PayloadResendOperatorVerification, opts ...asynq.Option) error {
	jsonPayload, err := json.Marshal(&payload)
	if err != nil {
		return fmt.Errorf("encode payload error: %w", err)
	}

	task := asynq.NewTask(TaskResendVerifyEmail, jsonPayload, opts...)
	info, err := distributor.Client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("enqueue task error: %w", err)
	}

	log.Info().Str("type", task.Type()).Bytes("payload", task.Payload()).Str("queue", info.Queue).Int("max_retry", info.MaxRetry).Msg("task resend verify email")
	return nil
}

func (processor *RedisTaskProcessor) ProcessTaskResendOperatorVerification(ctx context.Context, task *asynq.Task) error {
	log.Info().Msg("start process task resend verify email")
	var Payload PayloadResendOperatorVerification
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
	`, Payload.FullName, verifyUrl)
	to := []string{Payload.Email}

	err := processor.mailer.SendEmail(subject, content, to, nil, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to send verify email: %w", err)
	}

	log.Info().Str("type", task.Type()).Bytes("payload", task.Payload()).Str("email", Payload.Email).Msg("task send verify email")
	return nil
}
