package postgres

import (
	"time"

	"github.com/vladislav-koval/url-shortener/internal/analytics/stats/domain"
)

type statRow struct {
	shortCode  string
	clickCount int
}

func rowsLinkClickCountToDomain(rows []statRow) []domain.LinkClickCount {
	domainLinkClickCount := make([]domain.LinkClickCount, len(rows))

	for i, row := range rows {
		domainLinkClickCount[i] = domain.LinkClickCount{ShortCode: row.shortCode, ClickCount: row.clickCount}
	}

	return domainLinkClickCount
}

type breakdownItemRow struct {
	breakdownType domain.BreakdownItemType
	value         string
	clicks        int
}

type timelineRow struct {
	bucketStart time.Time
	clicks      int
}

func toDomainBreakdown(rows []breakdownItemRow) domain.Breakdown {
	breakdownItems := make([]domain.BreakdownItem, len(rows))

	for i, row := range rows {
		breakdownItems[i] = domain.BreakdownItem{
			Type:   row.breakdownType,
			Value:  row.value,
			Clicks: row.clicks,
		}
	}

	return domain.Breakdown{
		Items: breakdownItems,
	}
}

func toDomainTimeline(rows []timelineRow) []domain.TimelinePoint {
	timelinePoints := make([]domain.TimelinePoint, len(rows))

	for i, row := range rows {
		timelinePoints[i] = domain.TimelinePoint{
			BucketStart: row.bucketStart,
			Clicks:      row.clicks,
		}
	}

	return timelinePoints
}
