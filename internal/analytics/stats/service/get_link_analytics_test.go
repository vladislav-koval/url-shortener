package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vladislav-koval/url-shortener/internal/analytics/stats/domain"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"go.uber.org/mock/gomock"
)

var (
	analyticsBaseTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	farPast           = time.Date(1, 1, 1, 0, 0, 1, 0, time.UTC)
)

func TestGetLinkAnalytics_InvalidQuery_NeverCallsRepository(t *testing.T) {
	validQuery := domain.GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        analyticsBaseTime,
		To:          analyticsBaseTime.Add(time.Hour),
		Granularity: domain.GranularityAuto,
	}

	testCases := []struct {
		name   string
		mutate func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery
	}{
		{
			name: "missing short code",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.ShortCode = ""
				return q
			},
		},
		{
			name: "zero from",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.From = time.Time{}
				return q
			},
		},
		{
			name: "zero to",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.To = time.Time{}
				return q
			},
		},
		{
			name: "from not before to",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.From, q.To = q.To, q.From
				return q
			},
		},
		{
			name: "unknown granularity",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.Granularity("bogus")
				return q
			},
		},
		{
			name: "explicit granularity exceeds max points",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.Granularity1Hour
				q.To = q.From.Add(domain.MaxTimelinePoints*time.Hour + time.Microsecond)
				return q
			},
		},
		{
			name: "auto exceeds max duration",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.GranularityAuto
				q.To = q.From.Add(domain.MaxAnalyticsDuration + time.Microsecond)
				return q
			},
		},
		{
			name: "explicit granularity exceeds max duration",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.Granularity7Days
				q.To = q.From.Add(domain.MaxAnalyticsDuration + time.Microsecond)
				return q
			},
		},
		{
			name: "auto very large range",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.GranularityAuto
				q.From = farPast
				return q
			},
		},
		{
			name: "explicit granularity very large range",
			mutate: func(q domain.GetLinkAnalyticsQuery) domain.GetLinkAnalyticsQuery {
				q.Granularity = domain.Granularity5Minutes
				q.From = farPast
				return q
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, svc := initTest(t)

			_, err := svc.GetLinkAnalytics(context.Background(), tc.mutate(validQuery))

			assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
		})
	}
}

func TestGetLinkAnalytics_Successful(t *testing.T) {
	repository, svc := initTest(t)

	query := domain.GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        analyticsBaseTime,
		To:          analyticsBaseTime.Add(time.Hour),
		Granularity: domain.GranularityAuto,
	}

	wantGranularity := domain.Granularity5Minutes

	cities := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemValue, Value: "New York", Clicks: 5}}}
	countries := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemValue, Value: "US", Clicks: 5}}}
	devices := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemValue, Value: "desktop", Clicks: 5}}}
	operatingSystems := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemValue, Value: "Windows", Clicks: 5}}}
	browsers := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemValue, Value: "Chrome", Clicks: 5}}}
	referrers := domain.Breakdown{Items: []domain.BreakdownItem{{Type: domain.BreakdownItemUnknown, Clicks: 5}}}
	timeline := []domain.TimelinePoint{{BucketStart: query.From, Clicks: 5}}

	repository.EXPECT().GetCities(gomock.Any(), query.ShortCode, query.From, query.To).Return(cities, nil).Times(1)
	repository.EXPECT().GetCountries(gomock.Any(), query.ShortCode, query.From, query.To).Return(countries, nil).Times(1)
	repository.EXPECT().GetDevices(gomock.Any(), query.ShortCode, query.From, query.To).Return(devices, nil).Times(1)
	repository.EXPECT().GetOperatingSystems(gomock.Any(), query.ShortCode, query.From, query.To).Return(operatingSystems, nil).Times(1)
	repository.EXPECT().GetBrowsers(gomock.Any(), query.ShortCode, query.From, query.To).Return(browsers, nil).Times(1)
	repository.EXPECT().GetReferers(gomock.Any(), query.ShortCode, query.From, query.To).Return(referrers, nil).Times(1)
	repository.EXPECT().
		GetTimeline(gomock.Any(), query.ShortCode, query.From, query.To, wantGranularity.Duration()).
		Return(timeline, nil).
		Times(1)

	result, err := svc.GetLinkAnalytics(context.Background(), query)

	assert.NoError(t, err)
	assert.Equal(t, domain.GetLinkAnalyticsResult{
		TotalClicks:      cities.TotalClicks(),
		Timeline:         timeline,
		Countries:        countries,
		Cities:           cities,
		Devices:          devices,
		OperatingSystems: operatingSystems,
		Browsers:         browsers,
		Referrers:        referrers,
	}, result)
}

func TestGetLinkAnalytics_RepositoryError_StopsEarly(t *testing.T) {
	repository, svc := initTest(t)

	query := domain.GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        analyticsBaseTime,
		To:          analyticsBaseTime.Add(time.Hour),
		Granularity: domain.GranularityAuto,
	}

	wantErr := errors.New("connection reset")

	repository.EXPECT().GetCities(gomock.Any(), query.ShortCode, query.From, query.To).Return(domain.Breakdown{}, wantErr).Times(1)

	_, err := svc.GetLinkAnalytics(context.Background(), query)

	assert.ErrorIs(t, err, wantErr)
}
