package gateway

import (
	"context"
	"net/http"
	"strings"

	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "github.com/distributed-programming-2026/lib/gateway/interceptor"

	"auth/internal/auth/app"
	appservice "auth/internal/auth/app/service"
)

const (
	headerAuthorization = "Authorization"
	headerCookie        = "Cookie"
	headerAccept        = "Accept"
	headerAccountID     = "X-Account-ID"
	headerSessionID     = "X-Session-ID"
	bearerPrefix        = "bearer "
	cookieAccessToken   = "access_token"
	loginPath           = "/login"
)

func NewHandler(service *appservice.AuthService) api.InterceptorServer {
	return &handler{
		service: service,
	}
}

type handler struct {
	service *appservice.AuthService
	api.UnimplementedInterceptorServer
}

func (h *handler) Intercept(ctx context.Context, req *api.InterceptRequest) (*api.InterceptResponse, error) {
	if req.GetRequestHeaders() == nil {
		return nil, status.Error(codes.InvalidArgument, "request headers phase required")
	}
	token, ok := bearerToken(req.GetRequestHeaders().GetHeaders())
	if !ok {
		// Браузерная навигация не отправляет Authorization: токен берём из куки,
		// которую фронтенд выставляет при логине.
		token, ok = cookieToken(req.GetRequestHeaders().GetHeaders())
	}
	if !ok {
		return unauthenticated(req.GetRequestHeaders().GetHeaders()), nil
	}
	claims, err := h.service.AuthenticateRequest(ctx, token)
	if errors.Is(err, app.ErrInvalidToken) || errors.Is(err, app.ErrSessionNotFound) {
		return unauthorized(), nil
	}
	if err != nil {
		return nil, err
	}
	return &api.InterceptResponse{Result: &api.InterceptResponse_ContinueResponse{
		ContinueResponse: &api.ContinueResponse{HeaderMutation: &api.HeaderMutation{
			Remove: []string{headerAuthorization},
			Set: []*api.HeaderValues{
				{Key: headerAccountID, Values: []string{claims.AccountID.String()}},
				{Key: headerSessionID, Values: []string{claims.SessionID.String()}},
			},
		}},
	}}, nil
}

// TODO давай в куку
func bearerToken(headers []*api.Header) (string, bool) {
	for _, header := range headers {
		if !strings.EqualFold(header.GetKey(), headerAuthorization) {
			continue
		}
		value := header.GetValue()
		if len(value) <= len(bearerPrefix) || !strings.EqualFold(value[:len(bearerPrefix)], bearerPrefix) {
			return "", false
		}
		return strings.TrimSpace(value[len(bearerPrefix):]), true
	}
	return "", false
}

func cookieToken(headers []*api.Header) (string, bool) {
	for _, header := range headers {
		if !strings.EqualFold(header.GetKey(), headerCookie) {
			continue
		}
		for _, pair := range strings.Split(header.GetValue(), ";") {
			name, value, found := strings.Cut(strings.TrimSpace(pair), "=")
			if found && name == cookieAccessToken && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value), true
			}
		}
	}
	return "", false
}

// unauthenticated отвечает 302 на /login для браузерных навигаций (Accept: text/html),
// чтобы пользователь попадал на форму входа, и 401 JSON для API-запросов.
func unauthenticated(headers []*api.Header) *api.InterceptResponse {
	for _, header := range headers {
		if strings.EqualFold(header.GetKey(), headerAccept) && strings.Contains(header.GetValue(), "text/html") {
			return redirect(loginPath)
		}
	}
	return unauthorized()
}

func redirect(location string) *api.InterceptResponse {
	return &api.InterceptResponse{Result: &api.InterceptResponse_ImmediateResponse{
		ImmediateResponse: &api.ImmediateResponse{
			StatusCode: http.StatusFound,
			Headers: []*api.Header{
				{Key: "Location", Value: location},
			},
		},
	}}
}

func unauthorized() *api.InterceptResponse {
	return &api.InterceptResponse{Result: &api.InterceptResponse_ImmediateResponse{
		ImmediateResponse: &api.ImmediateResponse{
			StatusCode: http.StatusUnauthorized,
			Headers: []*api.Header{
				{
					Key:   "Content-Type",
					Value: "application/json",
				},
			},
			Body: []byte(`{"code":"unauthorized","message":"valid access token required"}`),
		},
	}}
}
