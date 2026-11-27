package public

import (
	"log/slog"

	"github.com/go-chi/chi/v5"

	"github.com/distributed-programming-2026/lib/common/openapix"
	runtimehttp "github.com/distributed-programming-2026/lib/runtime/http"

	publicapi "cinemareg/api/server/publicapi"
	"cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
)

func Register(
	service *app.Service,
	queryService appquery.MovieQueryService,
	logger *slog.Logger,
) (runtimehttp.RegisterFunc, error) {
	spec, err := publicapi.GetSwagger()
	if err != nil {
		return nil, err
	}
	validator, err := openapix.ValidationMiddleware(spec)
	if err != nil {
		return nil, err
	}
	return func(router chi.Router) error {
		router.Group(func(router chi.Router) {
			router.Use(validator)
			strict := publicapi.NewStrictHandlerWithOptions(
				NewHandler(service, queryService),
				nil,
				publicapi.StrictHTTPServerOptions{
					RequestErrorHandlerFunc:  openapix.RequestErrorHandler,
					ResponseErrorHandlerFunc: openapix.ResponseErrorHandler(logger),
				},
			)
			publicapi.HandlerFromMux(strict, router)
		})
		return nil
	}, nil
}
