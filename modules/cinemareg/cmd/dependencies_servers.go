package main

import (
	"log/slog"
	stdhttp "net/http"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	"github.com/distributed-programming-2026/lib/runtime/grpc"
	"github.com/distributed-programming-2026/lib/runtime/http"

	internalapi "cinemareg/api/server/internalapi"
	"cinemareg/internal/cinemareg/config"
	internalhandler "cinemareg/internal/cinemareg/infra/handlers/internalapi"
	publichandler "cinemareg/internal/cinemareg/infra/handlers/public"
)

func newHTTPServer(logger *slog.Logger, conf config.Env, obs *observability, s *services) (*http.Server, error) {
	register, err := publichandler.Register(s.service, s.queryService, logger)
	if err != nil {
		return nil, err
	}

	return http.NewServer(http.Config{
		Address:      conf.HTTP.Address,
		GraceTimeout: conf.App.GraceTimeout,
		Middlewares: []func(h stdhttp.Handler) stdhttp.Handler{
			obs.metrics.HTTPMiddleware(logger),
		},
	}, register, obs.metrics.RegisterEndpoint())
}

func newGRPCServer(logger *slog.Logger, conf config.Env, obs *observability, s *services) (*grpc.Server, error) {
	return grpc.NewServer(grpc.Config{
		Address:      conf.GRPC.Address,
		GraceTimeout: conf.App.GraceTimeout,
		Options: []grpcserver.ServerOption{
			grpcserver.ChainUnaryInterceptor(
				obs.metrics.GRPCUnaryInterceptor(logger),
				grpcx.ErrorInterceptor(logger, internalhandler.ErrorCodes()...),
			),
		},
	}, func(server *grpcserver.Server) error {
		internalapi.RegisterCinemaregServiceServer(server, internalhandler.NewHandler(s.queryService, logger))
		reflection.Register(server)
		return nil
	})
}
