package internalapi

import (
	"context"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"github.com/distributed-programming-2026/lib/common/grpcx"
	"google.golang.org/grpc/codes"

	appreginternalapi "appreg/api/server/internalapi"
	"appreg/internal/appreg/app/query"
	"appreg/internal/appreg/domain"
)

func ErrorCodes() []grpcx.ErrorCode {
	return []grpcx.ErrorCode{
		{Err: domain.ErrProductNotFound, Code: codes.NotFound},
		{Err: domain.ErrInvalidProduct, Code: codes.InvalidArgument},
		{Err: domain.ErrInvalidRegistry, Code: codes.Internal},
	}
}

func NewHandler(queryService query.ProductQueryService, logger *slog.Logger) appreginternalapi.AppRegServiceServer {
	return &handler{
		queryService: queryService,
		logger:       logger,
	}
}

type handler struct {
	queryService query.ProductQueryService
	logger       *slog.Logger
	appreginternalapi.UnimplementedAppRegServiceServer
}

func (h handler) ListProducts(ctx context.Context, _ *appreginternalapi.ListProductsRequest) (*appreginternalapi.ListProductsResponse, error) {
	products := h.queryService.ListProducts(ctx)
	response := &appreginternalapi.ListProductsResponse{
		Products: make([]*appreginternalapi.Product, 0, len(products)),
	}
	for _, product := range products {
		response.Products = append(response.Products, toProduct(product))
	}
	return response, nil
}

func (h handler) GetProduct(ctx context.Context, req *appreginternalapi.GetProductRequest) (*appreginternalapi.Product, error) {
	product, err := h.queryService.GetProduct(ctx, req.ProductID)
	if err != nil {
		h.logger.ErrorContext(ctx, "get product failed", logging.Error(err))
		return nil, err
	}
	return toProduct(product), nil
}

func toProduct(product domain.Product) *appreginternalapi.Product {
	return &appreginternalapi.Product{
		ID:          product.ID(),
		Name:        product.Name(),
		Description: product.Description(),
		Icon:        product.Icon(),
		Entrypoint:  product.Entrypoint(),
		Resource:    product.Resource(),
		Actions:     product.Actions(),
	}
}
