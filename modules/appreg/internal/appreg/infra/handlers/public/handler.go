package public

import (
	"context"
	"errors"

	"appreg/api/server/publicapi"
	"appreg/internal/appreg/app/query"
	"appreg/internal/appreg/domain"
)

func NewHandler(queryService query.ProductQueryService) publicapi.StrictServerInterface {
	return &handler{
		queryService: queryService,
	}
}

type handler struct {
	queryService query.ProductQueryService
}

func (h handler) ListProducts(ctx context.Context, _ publicapi.ListProductsRequestObject) (publicapi.ListProductsResponseObject, error) {
	products := h.queryService.ListProducts(ctx)
	response := make(publicapi.ListProducts200JSONResponse, 0, len(products))
	for _, product := range products {
		response = append(response, toProductResponse(product))
	}
	return response, nil
}

func (h handler) GetProduct(ctx context.Context, req publicapi.GetProductRequestObject) (publicapi.GetProductResponseObject, error) {
	product, err := h.queryService.GetProduct(ctx, req.ProductId)
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return publicapi.GetProduct404Response{}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.GetProduct200JSONResponse{ProductJSONResponse: publicapi.ProductJSONResponse(toProductResponse(product))}, nil
}

func toProductResponse(product domain.Product) publicapi.Product {
	icon := product.Icon()
	entrypoint := product.Entrypoint()
	actions := product.Actions()
	return publicapi.Product{
		Id:          product.ID(),
		Name:        product.Name(),
		Description: product.Description(),
		Icon:        &icon,
		Entrypoint:  &entrypoint,
		Resource:    product.Resource(),
		Actions:     &actions,
	}
}
