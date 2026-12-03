package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
)

func (s *Service) GetLinkAnalytics(
	ctx context.Context,
	query domain.GetLinkAnalyticsQuery,
	userID uuid.UUID,
) (domain.GetLinkAnalyticsResult, error) {
	link, err := s.repository.GetLinkByShortCodeAndUserID(ctx, query.ShortCode, userID)

	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return domain.GetLinkAnalyticsResult{}, fmt.Errorf("link not found: %w", err)
		}

		return domain.GetLinkAnalyticsResult{}, fmt.Errorf("get link analytics: %w", err)
	}

	analytics, err := s.grpcClient.GetLinkAnalytics(ctx, query)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, fmt.Errorf("get link analytics: %w", err)
	}

	result := domain.GetLinkAnalyticsResult{
		Link:      link,
		Analytics: analytics,
	}

	return result, nil
}
