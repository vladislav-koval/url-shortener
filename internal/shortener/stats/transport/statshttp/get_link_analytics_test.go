package statshttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vladislav-koval/url-shortener/internal/platform/authorization"
	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/transport/statshttp/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func newAnalyticsTestRequest(userID uuid.UUID, shortCode string, rawQuery string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/analytics/"+shortCode+"?"+rawQuery, nil)
	r.SetPathValue("code", shortCode)

	ctx := logger.WithLogger(r.Context(), &logger.Logger{Logger: zap.NewNop()})
	ctx = authorization.WithUserID(ctx, userID)

	return r.WithContext(ctx)
}

func TestGetLinkAnalytics_ToDefaultsToNowWhenAbsent(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()
	before := time.Now().UTC()

	var capturedQuery domain.GetLinkAnalyticsQuery

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), gomock.Any(), userID).
		DoAndReturn(func(_ context.Context, query domain.GetLinkAnalyticsQuery, _ uuid.UUID) (domain.GetLinkAnalyticsResult, error) {
			capturedQuery = query
			return domain.GetLinkAnalyticsResult{}, nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	r := newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z")

	handler.GetLinkAnalytics(w, r)

	after := time.Now().UTC()

	assert.Equal(t, http.StatusOK, w.Code)
	assert.WithinRange(t, capturedQuery.To, before, after)
}

func TestGetLinkAnalytics_ExplicitToIsUsedAsIs(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()
	wantTo := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	var capturedQuery domain.GetLinkAnalyticsQuery

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), gomock.Any(), userID).
		DoAndReturn(func(_ context.Context, query domain.GetLinkAnalyticsQuery, _ uuid.UUID) (domain.GetLinkAnalyticsResult, error) {
			capturedQuery = query
			return domain.GetLinkAnalyticsResult{}, nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	r := newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z")

	handler.GetLinkAnalytics(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, capturedQuery.To.Equal(wantTo))
}

func TestGetLinkAnalytics_MissingFrom(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	w := httptest.NewRecorder()
	r := newAnalyticsTestRequest(uuid.New(), "abc1234", "")

	handler.GetLinkAnalytics(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetLinkAnalytics_InvalidTo(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	w := httptest.NewRecorder()
	r := newAnalyticsTestRequest(uuid.New(), "abc1234", "from=2026-01-01T00:00:00Z&to=not-a-time")

	handler.GetLinkAnalytics(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
