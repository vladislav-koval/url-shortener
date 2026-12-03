package service

import (
	"context"

	"github.com/vladislav-koval/url-shortener/internal/analytics/stats/domain"
)

func (s *Service) GetLinkAnalytics(ctx context.Context, query domain.GetLinkAnalyticsQuery) (domain.GetLinkAnalyticsResult, error) {
	if err := query.Validate(); err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	granularity := domain.ResolveGranularity(query.Granularity, query.From, query.To)

	if err := domain.ValidateGranularity(granularity, query.From, query.To); err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	cities, err := s.repository.GetCities(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	countries, err := s.repository.GetCountries(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	devices, err := s.repository.GetDevices(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	operatingSystems, err := s.repository.GetOperatingSystems(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	browsers, err := s.repository.GetBrowsers(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	referrers, err := s.repository.GetReferers(ctx, query.ShortCode, query.From, query.To)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	timeline, err := s.repository.GetTimeline(
		ctx,
		query.ShortCode,
		query.From,
		query.To,
		granularity.Duration(),
	)
	if err != nil {
		return domain.GetLinkAnalyticsResult{}, err
	}

	return domain.GetLinkAnalyticsResult{
		Granularity:      granularity,
		Cities:           cities,
		Countries:        countries,
		Devices:          devices,
		OperatingSystems: operatingSystems,
		Browsers:         browsers,
		Referrers:        referrers,
		Timeline:         timeline,
		TotalClicks:      cities.TotalClicks(),
	}, nil
}
