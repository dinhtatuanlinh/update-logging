package main

import (
	"context"
	"errors"
	"golang.org/x/sync/errgroup"
	"logging/config"
	"logging/infrastructure/mail"
	"logging/infrastructure/redis"
	rpcmodule "logging/infrastructure/service"
	"logging/internal/delivery/grpc/interceptor"
	"logging/internal/usecase"
	"logging/logger"
	"logging/pb"
	"logging/token"
	"logging/worker"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	ucoperator "logging/internal/usecase/operator"

	deliverygrpc "logging/internal/delivery/grpc"
	deliveryapi "logging/internal/delivery/restful"
)

var interruptSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGINT}

//func main() {
//	logger.Init(logger.Options{
//		Service:     "user-api",
//		Environment: "local",
//		Version:     "1.0.0",
//		Pretty:      true,
//		Level:       "debug",
//		WithCaller:  true,
//		FilePath:    "logs/app.log",
//		AlsoStdout:  true,
//	})
//
//	//ctx := context.Background()
//	//
//	//// Create a child logger with request_id
//	//loggerWithReqID := log.Logger.With().Str("request_id", "example-req-123").Logger()
//	//
//	//// Store it in ctx under zerolog's internal ctxKey{}
//	//ctx = loggerWithReqID.WithContext(ctx)
//	//l := zerolog.Ctx(ctx)
//	//l.Info().Msg("Hello from context logger")
//
//	// Global log
//	//log.Info().Msg("Global log line")
//	//// Contextual log with request_id
//	//ctx := context.Background()
//	//ctx = logger.WithRequestID(ctx, "example-req-123")
//	//l := logger.From(ctx)
//	//l.Info().Interface("logger_debug", l).Msg("logger structure")
//
//	// 2) Build the context
//	ctx := context.Background()
//	ctx = logger.WithRequestID(ctx, "example-req-123")
//
//	// 3) Log using the CONTEXTUAL logger (not the global log.Info)
//	logger.From(ctx).Info().Msg("via logger.From(ctx)")
//	log.Ctx(ctx).Info().Msg("via zerolog.Ctx(ctx)")
//
//}

func main() {
	config, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal().Msgf("cannot load config %s", err)
	}

	env := "prod"
	alsoStdout := false
	//pretty := false
	if config.Environment == "local" {
		env = "local"
		alsoStdout = true
		//pretty = true
	}

	// Make sure logs folder exists
	os.MkdirAll("logs", 0755)
	// 1. Initialize the global logger
	logger.Init(logger.Options{
		Service:     "user-api",
		Environment: env,
		Version:     "1.2.3",
		Pretty:      false, // JSON in prod
		Level:       "info",
		WithCaller:  true,

		FilePath:   "logs/app.log",
		MaxSizeMB:  100,        // rotate after 100MB
		MaxBackups: 10,         // keep 10 old files
		MaxAgeDays: 14,         // or use 0 to disable age-based deletion
		Compress:   true,       // gzip old logs
		AlsoStdout: alsoStdout, // set true if you also want stdout
	})

	//// 2. Create a base context
	//ctx := context.Background()
	//
	//// 3. Add request_id to the context
	//ctx = logger.WithRequestID(ctx, "example-req-12345")
	//
	//// 4. Get the logger from context
	//l := logger.From(ctx)
	//log.Info().Msg("11111111111")
	//// 5. Log something
	//l.Info().Msg("@@@@@@@@@@@@@@@@@@@@@@")

	createUploadDirectories(config)

	ctx, stop := signal.NotifyContext(context.Background(), interruptSignals...)
	defer stop()

	tokenMaker, err := token.NewPasetoMaker(config.TokenSymmetricKey)
	if err != nil {
		log.Fatal().Msgf("cannot create token maker: %s", err)
	}
	waitGroup, ctx := errgroup.WithContext(ctx)

	redisStore := redis.NewRedisStoreClient(config)

	redisOpt := asynq.RedisClientOpt{
		Addr: config.RedisAddress,
	}
	taskDistributor := worker.NewRedisTaskDistributor(redisOpt)

	client := rpcmodule.NewRPCModule(config)
	waitGroup.Go(func() error {
		<-ctx.Done()
		log.Info().Msg("closing gRPC client...")
		return client.Close()
	})

	useCaseOperator := ucoperator.NewUseCaseOperator(config, taskDistributor, client, tokenMaker, redisStore)

	useCase := usecase.NewUseCase(useCaseOperator)

	runTaskProcessor(ctx, waitGroup, config, redisOpt)
	runGinServer(ctx, waitGroup, config, tokenMaker, useCase, redisStore)
	runGrpcServer(ctx, waitGroup, config, tokenMaker, useCase)
	//runKeepAliveCronJob(ctx, waitGroup, config, client)

	err = waitGroup.Wait()
	if err != nil {
		log.Fatal().Err(err).Msgf("wait group finished with error: %s", err)
	}
}

func runGrpcServer(ctx context.Context, waitGroup *errgroup.Group, config config.Config, tokenMaker token.Maker, usecase usecase.UseCase) {

	server, err := deliverygrpc.NewRPCServer(tokenMaker, usecase)
	if err != nil {
		log.Fatal().Msgf("cannot create server: %s", err)
	}

	grpcLogger := grpc.UnaryInterceptor(interceptor.GrpcLogger)
	grpcServer := grpc.NewServer(grpcLogger)
	pb.RegisterBffSourceServer(grpcServer, server)
	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", config.GRPCServerAddress)
	if err != nil {
		log.Fatal().Msgf("cannot listen: %s", err)
	}

	waitGroup.Go(func() error {
		log.Info().Msgf("grpc server listening on %s", config.GRPCServerAddress)
		err = grpcServer.Serve(listener)
		if err != nil {
			if errors.Is(err, grpc.ErrServerStopped) {
				return nil
			}

			log.Error().Err(err).Msg("grpc server failed to serve")
			return err
		}
		return nil
	})

	waitGroup.Go(func() error {
		<-ctx.Done()
		log.Info().Msgf("grpc server gracefully shutting down")

		grpcServer.GracefulStop()
		log.Info().Msgf("grpc server stopped")

		return nil
	})
	//log.Info().Msgf("start gPRC server at %s", config.GRPCServerAddress)
	//if err := grpcServer.Serve(listener); err != nil {
	//	log.Fatal().Msgf("cannot start gRPC server: %s", err)
	//}
}

func runGinServer(ctx context.Context, waitGroup *errgroup.Group, config config.Config, tokenMaker token.Maker, usecase usecase.UseCase, redisStore redis.RedisClienter) {
	server, err := deliveryapi.NewServer(tokenMaker, usecase, redisStore, config)
	if err != nil {
		log.Fatal().Msgf("cannot create server: %s", err)
	}

	httpServer := &http.Server{
		Addr:    config.HTTPServerAddress,
		Handler: server.Router,
	}

	waitGroup.Go(func() error {
		log.Info().Msgf("start HTTP server at %s", config.HTTPServerAddress)
		err = httpServer.ListenAndServe()
		if err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			log.Error().Err(err).Msg("HTTP server failed to serve")
			return err
		}
		return nil
	})

	waitGroup.Go(func() error {
		<-ctx.Done()
		log.Info().Msgf("HTTP server gracefully shutting down")

		if err := httpServer.Shutdown(context.Background()); err != nil {
			log.Error().Err(err).Msg("failed to shutdown HTTP server gracefully")
			return err
		}

		log.Info().Msgf("HTTP server stopped")
		return nil
	})
}

func runTaskProcessor(ctx context.Context, waitGroup *errgroup.Group, config config.Config, redisOpt asynq.RedisClientOpt) {
	mailer := mail.NewGmailSender(config.EmailSenderName, config.EmailSenderAddress, config.EmailSenderPassword)
	taskProcessor := worker.NewRedisTaskProcessor(redisOpt, mailer, config)
	log.Info().Msg("start task processor")
	err := taskProcessor.Start()
	if err != nil {
		log.Fatal().Msg("cannot start task processor")
	}

	waitGroup.Go(func() error {
		<-ctx.Done()
		log.Info().Msgf("task processor gracefully shutting down")

		taskProcessor.Shutdown()
		log.Info().Msgf("task processor stopped")

		return nil
	})
}

// runKeepAliveCronJob sets up and runs a cron job to periodically ping the operator service.
//func runKeepAliveCronJob(ctx context.Context, waitGroup *errgroup.Group, config config.Config, rpcServiceClient *rpcmodule.RPCModule) {
//	if config.PingServicesInterval == "" {
//		log.Info().Msg("OperatorKeepAliveCronSpec is not configured. Operator keep-alive cron job will not start.")
//		return
//	}
//
//	c := cron.New()
//
//	_, err := c.AddFunc(config.PingServicesInterval, func() {
//		// TODO: Replace this log message with the actual gRPC call to your operator service.
//		_, err := rpcServiceClient.ContentAPI.HealthCheck(ctx, &contentpb.ContentHealthCheckRequest{})
//		if err != nil {
//			log.Error().Err(err).Msg("cannot check health check for content service")
//		}
//		_, err = rpcServiceClient.OperatorAPI.HealthCheck(ctx, &operatorpb.OperatorHealthCheckRequest{})
//		if err != nil {
//			log.Error().Err(err).Msg("cannot check health check for operator service")
//		}
//		//log.Info().Msgf("Cron job: Sending keepalive to operator service (spec: %s). Implement actual call.", config.PingServicesInterval)
//	})
//
//	if err != nil {
//		log.Error().Err(err).Msgf("Failed to add operator keepalive cron job with spec '%s'", config.PingServicesInterval)
//		return // Do not proceed if the job can't be added
//	}
//
//	c.Start()
//	//log.Info().Msgf("Operator keepalive cron job started with spec: %s", config.PingServicesInterval)
//
//	waitGroup.Go(func() error {
//		<-ctx.Done()
//		log.Info().Msg("Operator keepalive cron job shutting down")
//		cronStopCtx := c.Stop() // cron.Stop() returns a context that is done when all running jobs have completed.
//		<-cronStopCtx.Done()
//		log.Info().Msg("Operator keepalive cron job stopped")
//		return nil
//	})
//}

func createUploadDirectories(config config.Config) {
	log.Info().Msg("create upload folder")
	if _, err := os.Stat(config.UploadDirectory); os.IsNotExist(err) {
		err := os.Mkdir(config.UploadDirectory, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create upload folder")
		}
	}

	fileFolder := config.UploadDirectory + "/files"
	log.Info().Msg("create image folder")
	if _, err := os.Stat(fileFolder); os.IsNotExist(err) {
		err := os.Mkdir(fileFolder, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create image folder")
		}
	}

	imageFolder := config.UploadDirectory + "/images"
	log.Info().Msg("create image folder")
	if _, err := os.Stat(imageFolder); os.IsNotExist(err) {
		err := os.Mkdir(imageFolder, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create image folder")
		}
	}

	postFolder := imageFolder + "/post"
	log.Info().Msg("create post folder")
	if _, err := os.Stat(postFolder); os.IsNotExist(err) {
		err := os.Mkdir(postFolder, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create post folder")
		}
	}

	categoryFolder := imageFolder + "/category"
	log.Info().Msg("create category folder")
	if _, err := os.Stat(categoryFolder); os.IsNotExist(err) {
		err := os.Mkdir(categoryFolder, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create category folder")
		}
	}

	tagFolder := imageFolder + "/tag"
	log.Info().Msg("create tag folder")
	if _, err := os.Stat(tagFolder); os.IsNotExist(err) {
		err := os.Mkdir(tagFolder, os.ModePerm)
		if err != nil {
			log.Fatal().Msg("cannot create tag folder")
		}
	}
}
