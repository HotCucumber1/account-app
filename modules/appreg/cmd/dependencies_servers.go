package main

import (
	"log/slog"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	"github.com/distributed-programming-2026/lib/runtime/grpc"
	"github.com/distributed-programming-2026/lib/runtime/http"

	internalapi "appreg/api/server/internalapi"
	"appreg/internal/appreg/app/query"
	"appreg/internal/appreg/config"
	internalhandler "appreg/internal/appreg/infra/handlers/internalapi"
	publichandler "appreg/internal/appreg/infra/handlers/public"
)

func newHTTPServer(logger *slog.Logger, conf config.Env, queryService query.ProductQueryService) (*http.Server, error) {
	register, err := publichandler.Register(publichandler.NewHandler(queryService), logger)
	if err != nil {
		return nil, err
	}

	return http.NewServer(http.Config{
		Address:      conf.HTTP.Address,
		GraceTimeout: conf.App.GraceTimeout,
	}, register)
}

func newGRPCServer(logger *slog.Logger, conf config.Env, queryService query.ProductQueryService) (*grpc.Server, error) {
	return grpc.NewServer(grpc.Config{
		Address:      conf.GRPC.Address,
		GraceTimeout: conf.App.GraceTimeout,
		Options: []grpcserver.ServerOption{
			grpcserver.UnaryInterceptor(grpcx.ErrorInterceptor(logger, internalhandler.ErrorCodes()...)),
		},
	}, func(server *grpcserver.Server) error {
		internalapi.RegisterAppRegServiceServer(server, internalhandler.NewHandler(queryService, logger))
		reflection.Register(server)
		return nil
	})
}
