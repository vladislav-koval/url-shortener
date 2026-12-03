package client

import (
	"context"
	"errors"
	"testing"
	"time"

	analyticsv1 "github.com/vladislav-koval/url-shortener/api/gen/analytics/v1"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/client/mocks"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func initTest(t *testing.T) (*mocks.MockAnalyticsServiceClient, *Client) {
	t.Helper()

	ctrl := gomock.NewController(t)

	analyticsClient := mocks.NewMockAnalyticsServiceClient(ctrl)
	client := &Client{client: analyticsClient}

	return analyticsClient, client
}

func TestGetClickCounts(t *testing.T) {
	inputShortCodes := []string{"codeOne", "codeTwo"}

	t.Run("successful", func(t *testing.T) {
		analyticsClient, client := initTest(t)

		analyticsClient.EXPECT().
			GetLinkClickCounts(gomock.Any(), &analyticsv1.GetLinkClickCountsRequest{ShortCodes: inputShortCodes}).
			Return(&analyticsv1.GetLinkClickCountsResponse{
				Counts: []*analyticsv1.LinkClickCount{
					{ShortCode: "codeOne", ClickCount: 3},
					{ShortCode: "codeTwo", ClickCount: 0},
				},
			}, nil).
			Times(1)

		actual, err := client.GetClickCounts(context.Background(), inputShortCodes)

		assert.NoError(t, err)
		assert.Equal(t, []domain.LinkClickCount{
			{ShortCode: "codeOne", ClickCount: 3},
			{ShortCode: "codeTwo", ClickCount: 0},
		}, actual)
	})

	t.Run("skips nil entries in response", func(t *testing.T) {
		analyticsClient, client := initTest(t)

		analyticsClient.EXPECT().
			GetLinkClickCounts(gomock.Any(), &analyticsv1.GetLinkClickCountsRequest{ShortCodes: inputShortCodes}).
			Return(&analyticsv1.GetLinkClickCountsResponse{
				Counts: []*analyticsv1.LinkClickCount{
					{ShortCode: "codeOne", ClickCount: 3},
					nil,
				},
			}, nil).
			Times(1)

		actual, err := client.GetClickCounts(context.Background(), inputShortCodes)

		assert.NoError(t, err)
		assert.Equal(t, []domain.LinkClickCount{{ShortCode: "codeOne", ClickCount: 3}}, actual)
	})

	t.Run("rpc error", func(t *testing.T) {
		analyticsClient, client := initTest(t)

		analyticsClient.EXPECT().
			GetLinkClickCounts(gomock.Any(), &analyticsv1.GetLinkClickCountsRequest{ShortCodes: inputShortCodes}).
			Return(nil, errors.New("rpc error: code = Unavailable")).
			Times(1)

		actual, err := client.GetClickCounts(context.Background(), inputShortCodes)

		assert.Nil(t, actual)
		assert.EqualError(t, err, "could not get link click counts: rpc error: code = Unavailable")
	})
}

func TestGetLinkAnalytics(t *testing.T) {
	query := domain.GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		To:          time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Granularity: domain.GranularityAuto,
	}

	t.Run("maps response including applied granularity", func(t *testing.T) {
		analyticsClient, client := initTest(t)

		analyticsClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), gomock.Any()).
			Return(&analyticsv1.GetLinkAnalyticsResponse{
				Granularity: analyticsv1.Granularity_GRANULARITY_30_MINUTES,
				TotalClicks: 3,
				Timeline: []*analyticsv1.TimelinePoint{
					{BucketStart: timestamppb.New(query.From), Clicks: 3},
				},
			}, nil).
			Times(1)

		actual, err := client.GetLinkAnalytics(context.Background(), query)

		require.NoError(t, err)
		assert.Equal(t, domain.Granularity30Minutes, actual.Granularity)
		assert.Equal(t, 3, actual.TotalClicks)
		require.Len(t, actual.Timeline, 1)
		assert.True(t, query.From.Equal(actual.Timeline[0].BucketStart))
	})

	t.Run("rpc error", func(t *testing.T) {
		analyticsClient, client := initTest(t)

		wantErr := errors.New("rpc error: code = Unavailable")

		analyticsClient.EXPECT().
			GetLinkAnalytics(gomock.Any(), gomock.Any()).
			Return(nil, wantErr).
			Times(1)

		actual, err := client.GetLinkAnalytics(context.Background(), query)

		assert.Equal(t, domain.LinkAnalytics{}, actual)
		assert.ErrorIs(t, err, wantErr)
	})
}

func TestToDomainGranularity(t *testing.T) {
	testCases := []struct {
		proto analyticsv1.Granularity
		want  domain.Granularity
	}{
		{analyticsv1.Granularity_GRANULARITY_5_MINUTES, domain.Granularity5Minutes},
		{analyticsv1.Granularity_GRANULARITY_15_MINUTES, domain.Granularity15Minutes},
		{analyticsv1.Granularity_GRANULARITY_30_MINUTES, domain.Granularity30Minutes},
		{analyticsv1.Granularity_GRANULARITY_1_HOUR, domain.Granularity1Hour},
		{analyticsv1.Granularity_GRANULARITY_6_HOURS, domain.Granularity6Hours},
		{analyticsv1.Granularity_GRANULARITY_12_HOURS, domain.Granularity12Hours},
		{analyticsv1.Granularity_GRANULARITY_1_DAY, domain.Granularity1Day},
		{analyticsv1.Granularity_GRANULARITY_7_DAYS, domain.Granularity7Days},
		{analyticsv1.Granularity_GRANULARITY_UNSPECIFIED, ""},
		{analyticsv1.Granularity_GRANULARITY_AUTO, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.proto.String(), func(t *testing.T) {
			assert.Equal(t, tc.want, toDomainGranularity(tc.proto))
		})
	}
}
