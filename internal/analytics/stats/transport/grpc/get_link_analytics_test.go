package statsgrpc

import (
	"context"
	"testing"
	"time"

	analyticsv1 "github.com/vladislav-koval/url-shortener/api/gen/analytics/v1"
	"github.com/vladislav-koval/url-shortener/internal/analytics/stats/domain"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var grpcBaseTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestGetLinkAnalytics_InvalidRequest(t *testing.T) {
	validFrom := timestamppb.New(grpcBaseTime)
	validTo := timestamppb.New(grpcBaseTime.Add(time.Hour))
	invalidTimestamp := &timestamppb.Timestamp{Nanos: -1}

	testCases := []struct {
		name string
		req  *analyticsv1.GetLinkAnalyticsRequest
	}{
		{
			name: "missing from",
			req:  &analyticsv1.GetLinkAnalyticsRequest{ShortCode: "abc1234", To: validTo},
		},
		{
			name: "missing to",
			req:  &analyticsv1.GetLinkAnalyticsRequest{ShortCode: "abc1234", From: validFrom},
		},
		{
			name: "invalid from",
			req:  &analyticsv1.GetLinkAnalyticsRequest{ShortCode: "abc1234", From: invalidTimestamp, To: validTo},
		},
		{
			name: "invalid to",
			req:  &analyticsv1.GetLinkAnalyticsRequest{ShortCode: "abc1234", From: validFrom, To: invalidTimestamp},
		},
		{
			name: "unknown granularity",
			req: &analyticsv1.GetLinkAnalyticsRequest{
				ShortCode:   "abc1234",
				From:        validFrom,
				To:          validTo,
				Granularity: analyticsv1.Granularity(999),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, handler := initTest(t)

			_, err := handler.GetLinkAnalytics(context.Background(), tc.req)

			assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
		})
	}
}

func TestGetLinkAnalytics_Successful(t *testing.T) {
	service, handler := initTest(t)

	req := &analyticsv1.GetLinkAnalyticsRequest{
		ShortCode:   "abc1234",
		From:        timestamppb.New(grpcBaseTime),
		To:          timestamppb.New(grpcBaseTime.Add(time.Hour)),
		Granularity: analyticsv1.Granularity_GRANULARITY_AUTO,
	}

	want := domain.GetLinkAnalyticsResult{
		Granularity: domain.Granularity5Minutes,
		TotalClicks: 1,
		Timeline: []domain.TimelinePoint{
			{BucketStart: grpcBaseTime, Clicks: 1},
			{BucketStart: grpcBaseTime.Add(5 * time.Minute), Clicks: 0},
		},
		Countries: domain.Breakdown{Items: []domain.BreakdownItem{
			{Type: domain.BreakdownItemValue, Value: "US", Clicks: 1},
		}},
	}

	service.EXPECT().
		GetLinkAnalytics(gomock.Any(), domain.GetLinkAnalyticsQuery{
			ShortCode:   "abc1234",
			From:        grpcBaseTime,
			To:          grpcBaseTime.Add(time.Hour),
			Granularity: domain.GranularityAuto,
		}).
		Return(want, nil).
		Times(1)

	resp, err := handler.GetLinkAnalytics(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, analyticsv1.Granularity_GRANULARITY_5_MINUTES, resp.GetGranularity())
	assert.Equal(t, int64(1), resp.GetTotalClicks())

	timeline := resp.GetTimeline()
	require.Len(t, timeline, len(want.Timeline))
	for i, point := range want.Timeline {
		assert.True(t, point.BucketStart.Equal(timeline[i].GetBucketStart().AsTime()))
		assert.Equal(t, int64(point.Clicks), timeline[i].GetClicks())
	}

	assert.Len(t, resp.GetCountries().GetItems(), 1)
	assert.Equal(t, "US", resp.GetCountries().GetItems()[0].GetValue())
}

func TestGranularityMapping_RoundTrip(t *testing.T) {
	granularities := []domain.Granularity{
		domain.Granularity5Minutes,
		domain.Granularity15Minutes,
		domain.Granularity30Minutes,
		domain.Granularity1Hour,
		domain.Granularity6Hours,
		domain.Granularity12Hours,
		domain.Granularity1Day,
		domain.Granularity7Days,
	}

	for _, g := range granularities {
		t.Run(string(g), func(t *testing.T) {
			proto := toProtoGranularity(g)

			assert.NotEqual(t, analyticsv1.Granularity_GRANULARITY_UNSPECIFIED, proto)
			assert.NotEqual(t, analyticsv1.Granularity_GRANULARITY_AUTO, proto)

			got, err := toDomainGranularity(proto)

			require.NoError(t, err)
			assert.Equal(t, g, got)
		})
	}
}
