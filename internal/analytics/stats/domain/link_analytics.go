package domain

import (
	"fmt"
	"time"

	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
)

// TargetAutoTimelinePoints — сколько точек стремится подобрать ResolveGranularity для
// GranularityAuto (чем мельче гранулярность, тем читаемее график, но тем больше бакетов).
// MaxTimelinePoints — жёсткий потолок, применяется одинаково к auto и явно заданной
// гранулярности (см. ValidateGranularity) — защита от неадекватно большого таймлайна,
// а не ориентир для auto.
const (
	TargetAutoTimelinePoints = 200
	MaxTimelinePoints        = 500
)

// MaxAnalyticsDuration ограничивает длительность запрашиваемого периода независимо от
// гранулярности (см. GetLinkAnalyticsQuery.Validate).
const MaxAnalyticsDuration = 365 * 24 * time.Hour

type Granularity string

const (
	GranularityAuto      Granularity = "auto"
	Granularity5Minutes  Granularity = "5m"
	Granularity15Minutes Granularity = "15m"
	Granularity30Minutes Granularity = "30m"
	Granularity1Hour     Granularity = "1h"
	Granularity6Hours    Granularity = "6h"
	Granularity12Hours   Granularity = "12h"
	Granularity1Day      Granularity = "1d"
	Granularity7Days     Granularity = "7d"
)

// ceilBuckets считает число бакетов ровно так же, как их фактически вернёт SQL-запрос
// таймлайна (generate_series с верхней границей "to - 1 микросекунда", см.
// repository/postgres/get_link_analytics.go): последний неполный бакет считается за
// целый. Обычное целочисленное деление duration/width — это floor, а не ceil, и даёт
// число бакетов на 1 меньше фактического всякий раз, когда период не кратен ширине
// бакета — из-за этого границы "не больше 200/500 точек" пропускали ровно на один
// неполный бакет больше, чем задумано.
// Не через (duration + width - 1) / width: to.Sub(from) на диапазонах длиннее ~292 лет
// упирается в максимум time.Duration, сумма переполняется и уходит в минус — такой
// запрос проходил и ResolveGranularity, и ValidateGranularity.
func ceilBuckets(duration, width time.Duration) int64 {
	buckets := duration / width
	if duration%width != 0 {
		buckets++
	}

	return int64(buckets)
}

func (g Granularity) Duration() time.Duration {
	switch g {
	case Granularity5Minutes:
		return 5 * time.Minute
	case Granularity15Minutes:
		return 15 * time.Minute
	case Granularity30Minutes:
		return 30 * time.Minute
	case Granularity1Hour:
		return time.Hour
	case Granularity6Hours:
		return 6 * time.Hour
	case Granularity12Hours:
		return 12 * time.Hour
	case Granularity1Day:
		return 24 * time.Hour
	case Granularity7Days:
		return 7 * 24 * time.Hour
	default:
		return 0
	}
}

func ResolveGranularity(
	g Granularity,
	from, to time.Time,
) Granularity {
	if g != GranularityAuto {
		return g
	}

	duration := to.Sub(from)

	granularities := []Granularity{
		Granularity5Minutes,
		Granularity15Minutes,
		Granularity30Minutes,
		Granularity1Hour,
		Granularity6Hours,
		Granularity12Hours,
		Granularity1Day,
		Granularity7Days,
	}

	for _, candidate := range granularities {
		points := ceilBuckets(duration, candidate.Duration())

		if points <= TargetAutoTimelinePoints {
			return candidate
		}
	}

	return Granularity7Days
}

type GetLinkAnalyticsQuery struct {
	ShortCode   string
	From        time.Time
	To          time.Time
	Granularity Granularity
}

// Validate проверяет запрос без учёта гранулярности — ShortCode, From/To заданы, From
// раньше To и период не длиннее MaxAnalyticsDuration. Проверка гранулярности сюда
// намеренно не входит: Granularity в
// запросе может быть GranularityAuto, у которого самого по себе нет длительности бакета,
// сравнивать не с чем, пока ResolveGranularity её не разрешит. См. ValidateGranularity,
// которая проверяет уже разрешённую гранулярность и вызывается отдельным шагом в service
// после ResolveGranularity.
func (q GetLinkAnalyticsQuery) Validate() error {
	if q.ShortCode == "" {
		return fmt.Errorf("short code is required: %w", apperrors.ErrInvalidArgument)
	}

	if q.From.IsZero() {
		return fmt.Errorf("from is required: %w", apperrors.ErrInvalidArgument)
	}

	if q.To.IsZero() {
		return fmt.Errorf("to is required: %w", apperrors.ErrInvalidArgument)
	}

	if !q.From.Before(q.To) {
		return fmt.Errorf("from must be before to: %w", apperrors.ErrInvalidArgument)
	}

	if q.To.Sub(q.From) > MaxAnalyticsDuration {
		return fmt.Errorf(
			"period must not exceed %d days: %w",
			MaxAnalyticsDuration/(24*time.Hour),
			apperrors.ErrInvalidArgument,
		)
	}

	return nil
}

// ValidateGranularity проверяет уже РАЗРЕШЁННУЮ (не GranularityAuto) гранулярность против
// MaxTimelinePoints. Вызывается в service после ResolveGranularity — поэтому лимит
// применяется одинаково и к auto, и к явно заданной гранулярности, независимо от того,
// как мы до неё добрались.
func ValidateGranularity(granularity Granularity, from, to time.Time) error {
	duration := granularity.Duration()
	if duration <= 0 {
		return fmt.Errorf("invalid granularity: %w", apperrors.ErrInvalidArgument)
	}

	if ceilBuckets(to.Sub(from), duration) > MaxTimelinePoints {
		return fmt.Errorf(
			"granularity is too small for selected range: %w",
			apperrors.ErrInvalidArgument,
		)
	}

	return nil
}

type GetLinkAnalyticsResult struct {
	Granularity      Granularity
	TotalClicks      int
	Timeline         []TimelinePoint
	Countries        Breakdown
	Cities           Breakdown
	Devices          Breakdown
	OperatingSystems Breakdown
	Browsers         Breakdown
	Referrers        Breakdown
}

type TimelinePoint struct {
	BucketStart time.Time
	Clicks      int
}

type BreakdownItemType string

const (
	BreakdownItemValue   BreakdownItemType = "value"
	BreakdownItemOther   BreakdownItemType = "other"
	BreakdownItemUnknown BreakdownItemType = "unknown"
)

type Breakdown struct {
	Items []BreakdownItem
}

func (b Breakdown) TotalClicks() int {
	var total int

	for _, item := range b.Items {
		total += item.Clicks
	}

	return total
}

type BreakdownItem struct {
	Type   BreakdownItemType
	Value  string
	Clicks int
}
