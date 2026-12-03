package client

import (
	analyticsv1 "github.com/vladislav-koval/url-shortener/api/gen/analytics/v1"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
)

func toProtoGranularity(g domain.Granularity) analyticsv1.Granularity {
	switch g {
	case domain.GranularityAuto:
		return analyticsv1.Granularity_GRANULARITY_AUTO
	case domain.Granularity5Minutes:
		return analyticsv1.Granularity_GRANULARITY_5_MINUTES
	case domain.Granularity15Minutes:
		return analyticsv1.Granularity_GRANULARITY_15_MINUTES
	case domain.Granularity30Minutes:
		return analyticsv1.Granularity_GRANULARITY_30_MINUTES
	case domain.Granularity1Hour:
		return analyticsv1.Granularity_GRANULARITY_1_HOUR
	case domain.Granularity6Hours:
		return analyticsv1.Granularity_GRANULARITY_6_HOURS
	case domain.Granularity12Hours:
		return analyticsv1.Granularity_GRANULARITY_12_HOURS
	case domain.Granularity1Day:
		return analyticsv1.Granularity_GRANULARITY_1_DAY
	case domain.Granularity7Days:
		return analyticsv1.Granularity_GRANULARITY_7_DAYS
	default:
		return analyticsv1.Granularity_GRANULARITY_UNSPECIFIED
	}
}

func toDomainGranularity(g analyticsv1.Granularity) domain.Granularity {
	switch g {
	case analyticsv1.Granularity_GRANULARITY_5_MINUTES:
		return domain.Granularity5Minutes
	case analyticsv1.Granularity_GRANULARITY_15_MINUTES:
		return domain.Granularity15Minutes
	case analyticsv1.Granularity_GRANULARITY_30_MINUTES:
		return domain.Granularity30Minutes
	case analyticsv1.Granularity_GRANULARITY_1_HOUR:
		return domain.Granularity1Hour
	case analyticsv1.Granularity_GRANULARITY_6_HOURS:
		return domain.Granularity6Hours
	case analyticsv1.Granularity_GRANULARITY_12_HOURS:
		return domain.Granularity12Hours
	case analyticsv1.Granularity_GRANULARITY_1_DAY:
		return domain.Granularity1Day
	case analyticsv1.Granularity_GRANULARITY_7_DAYS:
		return domain.Granularity7Days
	default:
		return ""
	}
}

func toDomainBreakdown(b *analyticsv1.Breakdown) domain.Breakdown {
	if b == nil {
		return domain.Breakdown{}
	}

	items := make([]domain.BreakdownItem, 0, len(b.Items))

	for _, item := range b.Items {
		if item == nil {
			continue
		}

		items = append(items, domain.BreakdownItem{
			Type:   toDomainBreakdownItemType(item.GetType()),
			Value:  item.GetValue(),
			Clicks: int(item.GetClicks()),
		})
	}

	return domain.Breakdown{
		Items: items,
	}
}

func toDomainBreakdownItemType(
	t analyticsv1.BreakdownItemType,
) domain.BreakdownItemType {
	switch t {
	case analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_VALUE:
		return domain.BreakdownItemValue

	case analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_OTHER:
		return domain.BreakdownItemOther

	case analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_UNKNOWN:
		return domain.BreakdownItemUnknown

	default:
		return ""
	}
}

func toDomainTimeline(
	timeline []*analyticsv1.TimelinePoint,
) []domain.TimelinePoint {
	result := make([]domain.TimelinePoint, 0, len(timeline))

	for _, point := range timeline {
		if point == nil {
			continue
		}

		result = append(result, domain.TimelinePoint{
			BucketStart: point.GetBucketStart().AsTime(),
			Clicks:      int(point.GetClicks()),
		})
	}

	return result
}

func analyticsFromProto(analytics *analyticsv1.GetLinkAnalyticsResponse) domain.LinkAnalytics {
	return domain.LinkAnalytics{
		Granularity:      toDomainGranularity(analytics.GetGranularity()),
		TotalClicks:      int(analytics.TotalClicks),
		Timeline:         toDomainTimeline(analytics.Timeline),
		Countries:        toDomainBreakdown(analytics.Countries),
		Cities:           toDomainBreakdown(analytics.Cities),
		Devices:          toDomainBreakdown(analytics.Devices),
		OperatingSystems: toDomainBreakdown(analytics.OperatingSystems),
		Browsers:         toDomainBreakdown(analytics.Browsers),
		Referrers:        toDomainBreakdown(analytics.Referrers),
	}
}
