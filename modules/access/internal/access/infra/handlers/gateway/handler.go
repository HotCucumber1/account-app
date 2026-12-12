package gateway

import (
	"context"
	"net/http"
	"strings"
	"uuid"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "github.com/distributed-programming-2026/lib/gateway/interceptor"

	appquery "access/internal/access/app/query"
	"access/internal/access/domain/model"
)

const (
	headerAccountID = "X-Account-ID"
	paramResource   = "resource"
	paramAction     = "action"
	paramResources  = "resources"
	paramActions    = "actions"
	separator       = ","
)

type accessCheck struct {
	resource string
	action   string
}

const (
	checkAllowed = "allowed"
	checkDenied  = "denied"
)

func NewHandler(query appquery.AccessQueryService, checks *prometheus.CounterVec) api.InterceptorServer {
	return &handler{
		query:  query,
		checks: checks,
	}
}

type handler struct {
	query  appquery.AccessQueryService
	checks *prometheus.CounterVec
	api.UnimplementedInterceptorServer
}

func (h *handler) Intercept(ctx context.Context, req *api.InterceptRequest) (*api.InterceptResponse, error) {
	if req.GetRequestHeaders() == nil {
		return nil, status.Error(codes.InvalidArgument, "request headers phase required")
	}
	checks, err := accessChecks(req.GetContext().GetParameters())
	if err != nil {
		return nil, err
	}
	accountID, ok := accountID(req.GetRequestHeaders().GetHeaders())
	if !ok {
		h.checks.WithLabelValues(checkDenied).Inc()
		return immediate(http.StatusUnauthorized, `{"code":"unauthorized","message":"authenticated account required"}`), nil
	}
	allowed := false
	for _, check := range checks {
		var err error
		allowed, err = h.query.HasPermission(ctx, model.Subject{Type: model.SubjectUser, ID: accountID}, check.resource, check.action)
		if err != nil {
			return nil, err
		}
		if allowed {
			break
		}
	}
	if !allowed {
		h.checks.WithLabelValues(checkDenied).Inc()
		return immediate(http.StatusForbidden, `{"code":"forbidden","message":"access denied"}`), nil
	}
	h.checks.WithLabelValues(checkAllowed).Inc()
	return &api.InterceptResponse{Result: &api.InterceptResponse_ContinueResponse{
		ContinueResponse: &api.ContinueResponse{},
	}}, nil
}

func accessChecks(parameters map[string]string) ([]accessCheck, error) {
	resources, hasResources := parameters[paramResources]
	actions, hasActions := parameters[paramActions]

	if hasResources || hasActions {
		resourceList := split(resources)
		actionList := split(actions)
		if len(resourceList) == 0 || len(resourceList) != len(actionList) {
			return nil, status.Error(codes.InvalidArgument, "resources and actions must have equal non-empty lists")
		}
		checks := make([]accessCheck, 0, len(resourceList))
		for i, resource := range resourceList {
			checks = append(checks, accessCheck{resource: resource, action: actionList[i]})
		}
		return checks, nil
	}
	resource := parameters[paramResource]
	action := parameters[paramAction]
	if resource == "" || action == "" {
		return nil, status.Error(codes.InvalidArgument, "resource and action parameters required")
	}
	return []accessCheck{{resource: resource, action: action}}, nil
}

func split(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, separator)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		result = append(result, part)
	}
	return result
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
