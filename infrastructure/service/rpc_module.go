package service

import (
	"context"
	"logging/config"
	"logging/infrastructure/service/operator"

	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/keepalive"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RPCModule struct {
	OperatorConn *grpc.ClientConn
	OperatorAPI  operator.OperatorAPI
	ContentConn  *grpc.ClientConn
}

func (r *RPCModule) Close() error {
	if err := r.OperatorConn.Close(); err != nil {
		return err
	}
	if err := r.ContentConn.Close(); err != nil {
		return err
	}
	return nil
}

func NewRPCModule(config config.Config) *RPCModule {
	retryOpts := []grpc_retry.CallOption{
		grpc_retry.WithMax(10),
		grpc_retry.WithBackoff(grpc_retry.BackoffExponential(1 * time.Second)),
	}

	keepAliveConfig := grpc.WithKeepaliveParams(keepalive.ClientParameters{
		Time:                30 * time.Second,
		Timeout:             10 * time.Second,
		PermitWithoutStream: true,
	})

	dialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		keepAliveConfig,
		grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(retryOpts...)),
	}

	// Operator service
	operatorConn, err := grpc.NewClient(config.OperatorServerAddress, dialOptions...)
	if err != nil {
		log.Fatalf("failed to create operator gRPC client: %v", err)
	}
	operatorConn.Connect()
	//go monitorReconnect(operatorConn, "Operator")
	operatorClient := &operator.Operator{Conn: operatorConn}

	return &RPCModule{
		OperatorConn: operatorConn,
		OperatorAPI:  operatorClient,
	}
}

func monitorReconnect(conn *grpc.ClientConn, name string) {
	for {
		state := conn.GetState()
		log.Printf("[%s] gRPC connection state: %v", name, state)

		if state == connectivity.Shutdown {
			return
		}

		// Wait until state changes or context timeout
		conn.WaitForStateChange(context.Background(), state)

		// 🔥 If we enter IDLE, force Connect to start reconnection attempts
		if conn.GetState() == connectivity.Idle || conn.GetState() == connectivity.TransientFailure {
			log.Printf("[%s] Forcing reconnect due to state: %v", name, conn.GetState())
			conn.Connect()
		}
	}
}
