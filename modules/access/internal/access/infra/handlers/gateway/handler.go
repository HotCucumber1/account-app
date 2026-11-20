package gateway

import (
	"context"
	"net/http"
	"strings"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "github.com/distributed-programming-2026/lib/gateway/interceptor"

	appservice "access/internal/access/app/service"
)

const (
	headerAccountID = "X-Account-ID"
	paramResource   = "resource"
	paramAction     = "action"
)

func NewHandler(checker *appservice.AccessChecker) api.InterceptorServer {
	return &handler{
		checker: checker,
	}
}

type handler struct {
	checker *appservice.AccessChecker
	api.UnimplementedInterceptorServer
}

func (h *handler) Intercept(ctx context.Context, req *api.InterceptRequest) (*api.InterceptResponse, error) {
	if req.GetRequestHeaders() == nil {
		return nil, status.Error(codes.InvalidArgument, "request headers phase required")
	}
	resource := req.GetContext().GetParameters()[paramResource]
	action := req.GetContext().GetParameters()[paramAction]
	if resource == "" || action == "" {
		return nil, status.Error(codes.InvalidArgument, "resource and action parameters required")
	}
	accountID, ok := accountID(req.GetRequestHeaders().GetHeaders())
	if !ok {
		return immediate(http.StatusUnauthorized, `{"code":"unauthorized","message":"authenticated account required"}`), nil
	}
	allowed, err := h.checker.CheckAccess(ctx, accountID, resource, action)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return immediate(http.StatusForbidden, `{"code":"forbidden","message":"access denied"}`), nil
	}
	return &api.InterceptResponse{Result: &api.InterceptResponse_ContinueResponse{
		ContinueResponse: &api.ContinueResponse{},
	}}, nil
}

func accountID(headers []*api.Header) (uuid.UUID, bool) {
	for _, header := range headers {
		if !strings.EqualFold(header.GetKey(), headerAccountID) {
			continue
		}
		id, err := uuid.Parse(header.GetValue())
		return id, err == nil
	}
	return uuid.Nil(), false
}

func immediate(statusCode int32, body string) *api.InterceptResponse {
	return &api.InterceptResponse{Result: &api.InterceptResponse_ImmediateResponse{
		ImmediateResponse: &api.ImmediateResponse{
			StatusCode: statusCode,
			Headers:    []*api.Header{{Key: "Content-Type", Value: "application/json"}},
			Body:       []byte(body),
		},
	}}
}
