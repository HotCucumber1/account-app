package main

import (
	"log/slog"
	stdhttp "net/http"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/runtime/grpc"
	"github.com/distributed-programming-2026/lib/runtime/http"

	internalapi "notification/api/server/internalapi"
	"notification/internal/notification/app"
	"notification/internal/notification/config"
	internalhandler "notification/internal/notification/infra/handlers/internalapi"
	publichandler "notification/internal/notification/infra/handlers/public"
)

func newHTTPServer(logger *slog.Logger, conf config.Env, obs *observability, svc *app.Service) (*http.Server, error) {
	register, err := publichandler.Register(svc, logger)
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

func newGRPCServer(logger *slog.Logger, conf config.Env, obs *observability, svc *app.Service) (*grpc.Server, error) {
	return grpc.NewServer(grpc.Config{
		Address:      conf.GRPC.Address,
		GraceTimeout: conf.App.GraceTimeout,
		Options: []grpcserver.ServerOption{
			grpcserver.UnaryInterceptor(obs.metrics.GRPCUnaryInterceptor(logger)),
		},
	}, func(server *grpcserver.Server) error {
		internalapi.RegisterNotificationServiceServer(server, internalhandler.NewHandler(svc, logger))
		reflection.Register(server)
		return nil
	})
}
