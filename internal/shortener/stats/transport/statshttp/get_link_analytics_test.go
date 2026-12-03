package statshttp

import (
	"context"
	"encoding/json"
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
	"github.com/stretchr/testify/require"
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

func TestGetLinkAnalytics_GranularityDefaultsToAuto(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()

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

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, domain.GranularityAuto, capturedQuery.Granularity)
}

func TestGetLinkAnalytics_ShortCodeMaxLength(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()

	var capturedQuery domain.GetLinkAnalyticsQuery

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), gomock.Any(), userID).
		DoAndReturn(func(_ context.Context, query domain.GetLinkAnalyticsQuery, _ uuid.UUID) (domain.GetLinkAnalyticsResult, error) {
			capturedQuery = query
			return domain.GetLinkAnalyticsResult{}, nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	r := newAnalyticsTestRequest(userID, "abcDE12345", "from=2026-01-01T00:00:00Z")

	handler.GetLinkAnalytics(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "abcDE12345", capturedQuery.ShortCode)
}

func TestGetLinkAnalytics_InvalidRequest(t *testing.T) {
	testCases := []struct {
		name      string
		shortCode string
		rawQuery  string
	}{
		{
			name:      "missing short code",
			shortCode: "",
			rawQuery:  "from=2026-01-01T00:00:00Z",
		},
		{
			name:      "short code too long",
			shortCode: "abcDE123456",
			rawQuery:  "from=2026-01-01T00:00:00Z",
		},
		{
			name:      "short code with invalid characters",
			shortCode: "abc-123",
			rawQuery:  "from=2026-01-01T00:00:00Z",
		},
		{
			name:      "missing from",
			shortCode: "abc1234",
			rawQuery:  "",
		},
		{
			name:      "invalid from",
			shortCode: "abc1234",
			rawQuery:  "from=not-a-time",
		},
		{
			name:      "invalid to",
			shortCode: "abc1234",
			rawQuery:  "from=2026-01-01T00:00:00Z&to=not-a-time",
		},
		{
			name:      "invalid granularity",
			shortCode: "abc1234",
			rawQuery:  "from=2026-01-01T00:00:00Z&granularity=2m",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			service := mocks.NewMockService(ctrl)
			handler := NewHTTPHandler(service)

			w := httptest.NewRecorder()
			r := newAnalyticsTestRequest(uuid.New(), tc.shortCode, tc.rawQuery)

			handler.GetLinkAnalytics(w, r)

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestGetLinkAnalytics_ResponseIncludesLink(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), gomock.Any(), userID).
		Return(domain.GetLinkAnalyticsResult{
			Link: domain.Link{
				ShortCode:   "abc1234",
				OriginalURL: "https://example.com",
				CreatedAt:   time.Date(2025, 12, 1, 10, 0, 0, 0, time.UTC),
			},
		}, nil).
		Times(1)

	w := httptest.NewRecorder()
	handler.GetLinkAnalytics(w, newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z"))

	require.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Link Link `json:"link"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

	assert.Equal(t, Link{
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		CreatedAt:   "2025-12-01T10:00:00Z",
	}, body.Link)
}

func TestGetLinkAnalytics_ResponseIncludesGranularity(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mocks.NewMockService(ctrl)
	handler := NewHTTPHandler(service)

	userID := uuid.New()

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), gomock.Any(), userID).
		Return(domain.GetLinkAnalyticsResult{
			Analytics: domain.LinkAnalytics{Granularity: domain.Granularity6Hours},
		}, nil).
		Times(1)

	w := httptest.NewRecorder()
	handler.GetLinkAnalytics(w, newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z"))

	require.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Analytics struct {
			Granularity string `json:"granularity"`
		} `json:"analytics"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

	assert.Equal(t, "6h", body.Analytics.Granularity)
}
