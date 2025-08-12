package grpc

import (
	"logging/internal/usecase"
	"logging/pb"
	"logging/token"
)

type RPCServer struct {
	pb.UnimplementedBffSourceServer
	tokenMaker token.Maker
	usecase    usecase.UseCase
}

func NewRPCServer(tokenMaker token.Maker, usecase usecase.UseCase) (*RPCServer, error) {
	server := &RPCServer{
		tokenMaker: tokenMaker,
		usecase:    usecase,
	}
	return server, nil
}
