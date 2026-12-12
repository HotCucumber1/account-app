package metrics

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
)

func (m *Metrics) GRPCUnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	logger = logger.With(logging.Target("grpc"))
	return func(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		started := time.Now()
		response, err := handler(ctx, request)
		duration := time.Since(started)

		code := status.Code(err).String()
		outcome := outcomeSuccess
		if err != nil {
			outcome = outcomeError
		}

		m.grpcRequests.WithLabelValues(info.FullMethod, code, outcome).Inc()
		m.grpcRequestDuration.WithLabelValues(info.FullMethod).Observe(duration.Seconds())

		attrs := []any{
			slog.String("rpc", info.FullMethod),
			slog.String("code", code),
			logging.Duration(duration),
			logging.DurationNs(duration),
		}
		if err != nil {
			attrs = append(attrs, logging.Error(err))
			logger.ErrorContext(ctx, "grpc request failed", attrs...)
			return response, err
		}
		logger.InfoContext(ctx, "grpc request completed", attrs...)
		return response, nil
	}
}
