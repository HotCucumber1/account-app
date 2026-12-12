package main

import (
	"log/slog"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/distributed-programming-2026/lib/runtime/grpc"
	"github.com/distributed-programming-2026/lib/runtime/http"

	"storage/internal/storage/config"
)

func newHTTPServer(conf config.Env, obs *observability) (*http.Server, error) {
	return http.NewServer(http.Config{
		Address:      conf.HTTP.Address,
		GraceTimeout: conf.App.GraceTimeout,
	}, obs.metrics.RegisterEndpoint())
}

func newGRPCServer(logger *slog.Logger, conf config.Env, obs *observability) (*grpc.Server, error) {
	return grpc.NewServer(grpc.Config{
		Address:      conf.GRPC.Address,
		GraceTimeout: conf.App.GraceTimeout,
		Options: []grpcserver.ServerOption{
			grpcserver.UnaryInterceptor(obs.metrics.GRPCUnaryInterceptor(logger)),
		},
	}, func(server *grpcserver.Server) error {
		reflection.Register(server)
		return nil
	})
}
