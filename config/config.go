package config

import (
	"github.com/spf13/viper"
	"os"
	"time"
)

type Config struct {
	Environment              string        `mapstructure:"ENV"`
	RedisAddress             string        `mapstructure:"REDIS_ADDRESS"`
	HTTPServerAddress        string        `mapstructure:"HTTP_SERVER_ADDRESS"`
	GRPCServerAddress        string        `mapstructure:"GRPC_SERVER_ADDRESS"`
	DashboardFrontendAddress string        `mapstructure:"DASHBOARD_FRONTEND_ADDRESS"`
	UserFrontendAddress      string        `mapstructure:"USER_FRONTEND_ADDRESS"`
	OperatorServerAddress    string        `mapstructure:"OPERATOR_SERVER_ADDRESS"`
	ContentServerAddress     string        `mapstructure:"CONTENT_SERVER_ADDRESS"`
	TokenSymmetricKey        string        `mapstructure:"TOKEN_SYMMETRIC_KEY"`
	AccessTokenDuration      time.Duration `mapstructure:"ACCESS_TOKEN_DURATION"`
	RefreshTokenDuration     time.Duration `mapstructure:"REFRESH_TOKEN_DURATION"`
	EmailSenderName          string        `mapstructure:"EMAIL_SENDER_NAME"`
	EmailSenderAddress       string        `mapstructure:"EMAIL_SENDER_ADDRESS"`
	EmailSenderPassword      string        `mapstructure:"EMAIL_SENDER_PASSWORD"`
	PingServicesInterval     string        `mapstructure:"PING_SERVICES_INTERVAL"`
	UploadDirectory          string        `mapstructure:"UPLOAD_DIRECTORY"`
}

var envKeys = []string{
	"ENV",
	"DB_SOURCE",
}

func LoadConfig(path string) (config Config, err error) {
	env := os.Getenv("ENV")
	switch env {
	case "prod":
		viper.AddConfigPath(path)
		viper.SetConfigName("prod.env")
		viper.SetConfigType("env")
	case "dev":
		viper.AddConfigPath(path)
		viper.SetConfigName("dev.env")
		viper.SetConfigType("env")
	default:
		viper.AddConfigPath(path)
		viper.SetConfigName("local.env")
		viper.SetConfigType("env")
	}

	viper.AutomaticEnv()
	for _, key := range envKeys {
		_ = viper.BindEnv(key)
	}

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	config.EmailSenderAddress = os.Getenv("EMAIL_SENDER_ADDRESS")
	config.EmailSenderPassword = os.Getenv("EMAIL_SENDER_PASSWORD")
	config.EmailSenderName = os.Getenv("EMAIL_SENDER_NAME")
	config.TokenSymmetricKey = os.Getenv("TOKEN_SYMMETRIC_KEY")
	config.DashboardFrontendAddress = os.Getenv("DASHBOARD_FRONTEND_ADDRESS")
	config.UserFrontendAddress = os.Getenv("USER_FRONTEND_ADDRESS")

	return
}
