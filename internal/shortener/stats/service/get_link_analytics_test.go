package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
	"go.uber.org/mock/gomock"
)

func TestService_GetLinkAnalytics(t *testing.T) {
	userID := uuid.New()
	query := domain.GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		To:          time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Granularity: domain.GranularityAuto,
	}

	t.Run("successful", func(t *testing.T) {
		repository, grpcClient, svc := initTest(t)

		link := domain.Link{
			ShortCode:   query.ShortCode,
			OriginalURL: "https://example.com",
			CreatedAt:   time.Date(2025, 12, 1, 10, 0, 0, 0, time.UTC),
		}

		analytics := domain.LinkAnalytics{
			TotalClicks: 3,
			Timeline:    []domain.TimelinePoint{{BucketStart: query.From, Clicks: 3}},
		}

		repository.EXPECT().
			GetLinkByShortCodeAndUserID(gomock.Any(), query.ShortCode, userID).
			Return(link, nil).
			Times(1)

		grpcClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), query).
			Return(analytics, nil).
			Times(1)

		actual, err := svc.GetLinkAnalytics(context.Background(), query, userID)

		want := domain.GetLinkAnalyticsResult{Link: link, Analytics: analytics}

		require.NoError(t, err)
		assert.Equal(t, want, actual)
	})

	t.Run("link not found or owned by another user", func(t *testing.T) {
		repository, grpcClient, svc := initTest(t)

		repository.EXPECT().
			GetLinkByShortCodeAndUserID(gomock.Any(), query.ShortCode, userID).
			Return(domain.Link{}, apperrors.ErrNotFound).
			Times(1)

		grpcClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), gomock.Any()).
			Times(0)

		actual, err := svc.GetLinkAnalytics(context.Background(), query, userID)

		assert.Equal(t, domain.GetLinkAnalyticsResult{}, actual)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		repository, grpcClient, svc := initTest(t)

		expectedErr := errors.New("connection refused")

		repository.EXPECT().
			GetLinkByShortCodeAndUserID(gomock.Any(), query.ShortCode, userID).
			Return(domain.Link{}, expectedErr).
			Times(1)

		grpcClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), gomock.Any()).
			Times(0)

		actual, err := svc.GetLinkAnalytics(context.Background(), query, userID)

		assert.Equal(t, domain.GetLinkAnalyticsResult{}, actual)
		assert.ErrorIs(t, err, expectedErr)
		assert.NotErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("grpc client error", func(t *testing.T) {
		repository, grpcClient, svc := initTest(t)

		expectedErr := errors.New("analytics unavailable")

		repository.EXPECT().
			GetLinkByShortCodeAndUserID(gomock.Any(), query.ShortCode, userID).
			Return(domain.Link{ShortCode: query.ShortCode}, nil).
			Times(1)

		grpcClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), query).
			Return(domain.LinkAnalytics{}, expectedErr).
			Times(1)

		actual, err := svc.GetLinkAnalytics(context.Background(), query, userID)

		assert.Equal(t, domain.GetLinkAnalyticsResult{}, actual)
		assert.ErrorIs(t, err, expectedErr)
	})
}
