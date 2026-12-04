package main

import (
	"log/slog"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/runtime/grpc"
	"github.com/distributed-programming-2026/lib/runtime/http"

	internalapi "explorer/api/server/internalapi"
	"explorer/internal/explorer/config"
	internalhandler "explorer/internal/explorer/infra/handlers/internalapi"
	publichandler "explorer/internal/explorer/infra/handlers/public"
)

func newHTTPServer(logger *slog.Logger, conf config.Env, svc *services) (*http.Server, error) {
	register, err := publichandler.Register(svc.service, svc.queryService, logger)
	if err != nil {
		return nil, err
	}

	return http.NewServer(http.Config{
		Address:      conf.HTTP.Address,
		GraceTimeout: conf.App.GraceTimeout,
	}, register)
}

func newGRPCServer(logger *slog.Logger, conf config.Env, svc *services) (*grpc.Server, error) {
	return grpc.NewServer(grpc.Config{
		Address:      conf.GRPC.Address,
		GraceTimeout: conf.App.GraceTimeout,
	}, func(server *grpcserver.Server) error {
		internalapi.RegisterExplorerServiceServer(server, internalhandler.NewHandler(svc.queryService, logger))
		reflection.Register(server)
		return nil
	})
}
