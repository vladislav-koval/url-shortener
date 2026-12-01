package statshttp

import (
	"context"

	"github.com/google/uuid"
	"github.com/vladislav-koval/url-shortener/internal/platform/authorization"
	"github.com/vladislav-koval/url-shortener/internal/platform/pagination"
	"github.com/vladislav-koval/url-shortener/internal/platform/transport/http/middleware"
	"github.com/vladislav-koval/url-shortener/internal/platform/transport/http/server"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
)

type Handler struct {
	statsService Service
}

//go:generate mockgen -source=./handler.go -destination=mocks/mock_service.go -package=mocks
type Service interface {
	GetLinkStats(ctx context.Context, userID uuid.UUID, pagination pagination.Pagination) (domain.LinkStatsPage, error)
	GetLinkAnalytics(ctx context.Context, query domain.GetLinkAnalyticsQuery, userID uuid.UUID) (domain.GetLinkAnalyticsResult, error)
}

func NewHTTPHandler(s Service) *Handler {
	return &Handler{
		statsService: s,
	}
}

func (h *Handler) APIRoutes(resolver authorization.Resolver, cookieSecure bool) []server.Route {
	return []server.Route{
		{
			Method:     "GET",
			Path:       "/clicks",
			Handler:    h.GetLinkStats,
			Middleware: []middleware.Middleware{middleware.CurrentUser(resolver, cookieSecure), middleware.RequireUser()},
		},
		{
			Method:     "GET",
			Path:       "/analytics/{code}",
			Handler:    h.GetLinkAnalytics,
			Middleware: []middleware.Middleware{middleware.CurrentUser(resolver, cookieSecure), middleware.RequireUser()},
		},
	}
}
