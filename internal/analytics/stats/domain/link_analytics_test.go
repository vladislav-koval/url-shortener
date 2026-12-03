package domain

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
)

var (
	baseTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	farPast  = time.Date(1, 1, 1, 0, 0, 1, 0, time.UTC)
)

func TestCeilBuckets(t *testing.T) {
	testCases := []struct {
		name     string
		duration time.Duration
		width    time.Duration
		want     int64
	}{
		{
			name:     "shorter than one bucket",
			duration: 5 * time.Second,
			width:    10 * time.Second,
			want:     1,
		},
		{
			name:     "exact multiple",
			duration: 100 * time.Second,
			width:    10 * time.Second,
			want:     10,
		},
		{
			name:     "not a multiple",
			duration: 95 * time.Second,
			width:    10 * time.Second,
			want:     10,
		},
		{
			name:     "one incomplete bucket over (ns)",
			duration: 10*time.Second + time.Nanosecond,
			width:    10 * time.Second,
			want:     2,
		},
		{
			name:     "one incomplete bucket over (µs)",
			duration: 10*time.Second + time.Microsecond,
			width:    10 * time.Second,
			want:     2,
		},
		{
			name:     "max duration",
			duration: time.Duration(math.MaxInt64),
			width:    5 * time.Minute,
			want:     30744574,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ceilBuckets(tc.duration, tc.width))
		})
	}
}

func TestResolveGranularity(t *testing.T) {
	testCases := []struct {
		name string
		to   time.Time
		want Granularity
	}{
		{
			name: "shorter than smallest bucket",
			to:   baseTime.Add(time.Minute),
			want: Granularity5Minutes,
		},
		{
			name: "exactly target points",
			to:   baseTime.Add(TargetAutoTimelinePoints * Granularity5Minutes.Duration()),
			want: Granularity5Minutes,
		},
		{
			name: "target points plus incomplete bucket (ns)",
			to:   baseTime.Add(TargetAutoTimelinePoints*Granularity5Minutes.Duration() + time.Nanosecond),
			want: Granularity15Minutes,
		},
		{
			name: "target points plus incomplete bucket (µs)",
			to:   baseTime.Add(TargetAutoTimelinePoints*Granularity5Minutes.Duration() + time.Microsecond),
			want: Granularity15Minutes,
		},
		{
			name: "beyond coarsest falls back to 7d",
			to:   baseTime.Add(10000 * 24 * time.Hour),
			want: Granularity7Days,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveGranularity(GranularityAuto, baseTime, tc.to)
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("explicit granularity passes through", func(t *testing.T) {
		got := ResolveGranularity(Granularity1Day, baseTime, baseTime.Add(time.Minute))
		assert.Equal(t, Granularity1Day, got)
	})

	t.Run("unknown granularity passes through", func(t *testing.T) {
		got := ResolveGranularity(Granularity("bogus"), baseTime, baseTime.Add(time.Minute))
		assert.Equal(t, Granularity("bogus"), got)
	})
}

func TestGetLinkAnalyticsQuery_Validate(t *testing.T) {
	validQuery := GetLinkAnalyticsQuery{
		ShortCode:   "abc1234",
		From:        baseTime,
		To:          baseTime.Add(time.Hour),
		Granularity: GranularityAuto,
	}

	t.Run("valid query", func(t *testing.T) {
		assert.NoError(t, validQuery.Validate())
	})

	t.Run("missing short code", func(t *testing.T) {
		q := validQuery
		q.ShortCode = ""

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("zero from", func(t *testing.T) {
		q := validQuery
		q.From = time.Time{}

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("zero to", func(t *testing.T) {
		q := validQuery
		q.To = time.Time{}

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("zero from and to", func(t *testing.T) {
		q := validQuery
		q.From = time.Time{}
		q.To = time.Time{}

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("from equals to", func(t *testing.T) {
		q := validQuery
		q.To = q.From

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("from after to", func(t *testing.T) {
		q := validQuery
		q.From = baseTime.Add(time.Hour)
		q.To = baseTime

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("exactly max duration", func(t *testing.T) {
		q := validQuery
		q.To = q.From.Add(MaxAnalyticsDuration)

		assert.NoError(t, q.Validate())
	})

	t.Run("max duration plus 1µs", func(t *testing.T) {
		q := validQuery
		q.To = q.From.Add(MaxAnalyticsDuration + time.Microsecond)

		assert.ErrorIs(t, q.Validate(), apperrors.ErrInvalidArgument)
	})

	t.Run("granularity not checked", func(t *testing.T) {
		q := validQuery
		q.Granularity = Granularity("bogus")

		assert.NoError(t, q.Validate())
	})
}

func TestValidateGranularity(t *testing.T) {
	t.Run("shorter than one bucket", func(t *testing.T) {
		err := ValidateGranularity(Granularity1Hour, baseTime, baseTime.Add(30*time.Minute))
		assert.NoError(t, err)
	})

	t.Run("exactly max points", func(t *testing.T) {
		err := ValidateGranularity(Granularity1Hour, baseTime, baseTime.Add(MaxTimelinePoints*time.Hour))
		assert.NoError(t, err)
	})

	t.Run("max points plus incomplete bucket (ns)", func(t *testing.T) {
		err := ValidateGranularity(Granularity1Hour, baseTime, baseTime.Add(MaxTimelinePoints*time.Hour+time.Nanosecond))
		assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
	})

	t.Run("max points plus incomplete bucket (µs)", func(t *testing.T) {
		err := ValidateGranularity(Granularity1Hour, baseTime, baseTime.Add(MaxTimelinePoints*time.Hour+time.Microsecond))
		assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
	})

	t.Run("unknown granularity", func(t *testing.T) {
		err := ValidateGranularity(Granularity("bogus"), baseTime, baseTime.Add(time.Hour))
		assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
	})

	t.Run("very large range", func(t *testing.T) {
		err := ValidateGranularity(Granularity5Minutes, farPast, baseTime)
		assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
	})
}

func TestAutoGranularity_RespectsMaxTimelinePoints(t *testing.T) {
	t.Run("exactly max points", func(t *testing.T) {
		to := baseTime.Add(MaxTimelinePoints * Granularity7Days.Duration())

		granularity := ResolveGranularity(GranularityAuto, baseTime, to)
		assert.Equal(t, Granularity7Days, granularity)

		assert.NoError(t, ValidateGranularity(granularity, baseTime, to))
	})

	t.Run("max points plus incomplete bucket", func(t *testing.T) {
		to := baseTime.Add(MaxTimelinePoints*Granularity7Days.Duration() + time.Microsecond)

		granularity := ResolveGranularity(GranularityAuto, baseTime, to)
		assert.Equal(t, Granularity7Days, granularity)

		assert.ErrorIs(t, ValidateGranularity(granularity, baseTime, to), apperrors.ErrInvalidArgument)
	})

	t.Run("very large range", func(t *testing.T) {
		granularity := ResolveGranularity(GranularityAuto, farPast, baseTime)
		assert.Equal(t, Granularity7Days, granularity)

		assert.ErrorIs(t, ValidateGranularity(granularity, farPast, baseTime), apperrors.ErrInvalidArgument)
	})
}

func TestBreakdown_TotalClicks(t *testing.T) {
	b := Breakdown{
		Items: []BreakdownItem{
			{Type: BreakdownItemValue, Value: "US", Clicks: 3},
			{Type: BreakdownItemValue, Value: "DE", Clicks: 2},
			{Type: BreakdownItemOther, Clicks: 1},
		},
	}

	assert.Equal(t, 6, b.TotalClicks())
}
