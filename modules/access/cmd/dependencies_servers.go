package main

import (
	"log/slog"
	stdhttp "net/http"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	gatewayapi "github.com/distributed-programming-2026/lib/gateway/interceptor"
	"github.com/distributed-programming-2026/lib/runtime/grpc"
	runtimehttp "github.com/distributed-programming-2026/lib/runtime/http"

	internalapi "access/api/server/internalapi"
	"access/internal/access/config"
	gatewayhandler "access/internal/access/infra/handlers/gateway"
	internalhandler "access/internal/access/infra/handlers/internalapi"
	publichandler "access/internal/access/infra/handlers/public"
)

func newHTTPServer(logger *slog.Logger, conf config.Env, obs *observability, s *services) (*runtimehttp.Server, error) {
	register, err := publichandler.Register(publichandler.NewHandler(s.service, s.queryService), logger)
	if err != nil {
		return nil, err
	}

	return runtimehttp.NewServer(runtimehttp.Config{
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
		internalapi.RegisterAccessServiceServer(server, internalhandler.NewHandler(s.service, s.queryService))
		gatewayapi.RegisterInterceptorServer(server, gatewayhandler.NewHandler(s.queryService, obs.checks))
		reflection.Register(server)
		return nil
	})
}
