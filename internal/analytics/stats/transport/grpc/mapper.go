package statsgrpc

import (
	"fmt"

	"github.com/vladislav-koval/url-shortener/api/gen/analytics/v1"
	"github.com/vladislav-koval/url-shortener/internal/analytics/stats/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toGetLinkAnalyticsResponse(
	result domain.GetLinkAnalyticsResult,
) *analyticsv1.GetLinkAnalyticsResponse {
	timeline := make([]*analyticsv1.TimelinePoint, 0, len(result.Timeline))

	for _, point := range result.Timeline {
		timeline = append(timeline, &analyticsv1.TimelinePoint{
			BucketStart: timestamppb.New(point.BucketStart),
			Clicks:      int64(point.Clicks),
		})
	}

	return &analyticsv1.GetLinkAnalyticsResponse{
		Granularity:      toProtoGranularity(result.Granularity),
		TotalClicks:      int64(result.TotalClicks),
		Timeline:         timeline,
		Countries:        toBreakdown(result.Countries),
		Cities:           toBreakdown(result.Cities),
		Devices:          toBreakdown(result.Devices),
		OperatingSystems: toBreakdown(result.OperatingSystems),
		Browsers:         toBreakdown(result.Browsers),
		Referrers:        toBreakdown(result.Referrers),
	}
}

func toBreakdown(b domain.Breakdown) *analyticsv1.Breakdown {
	items := make([]*analyticsv1.BreakdownItem, 0, len(b.Items))

	for _, item := range b.Items {
		items = append(items, &analyticsv1.BreakdownItem{
			Type:   toProtoBreakdownItemType(item.Type),
			Value:  item.Value,
			Clicks: int64(item.Clicks),
		})
	}

	return &analyticsv1.Breakdown{
		Items: items,
	}
}

func toProtoBreakdownItemType(t domain.BreakdownItemType) analyticsv1.BreakdownItemType {
	switch t {
	case domain.BreakdownItemValue:
		return analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_VALUE

	case domain.BreakdownItemOther:
		return analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_OTHER

	case domain.BreakdownItemUnknown:
		return analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_UNKNOWN

	default:
		return analyticsv1.BreakdownItemType_BREAKDOWN_ITEM_TYPE_UNSPECIFIED
	}
}

func toProtoGranularity(g domain.Granularity) analyticsv1.Granularity {
	switch g {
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

func toDomainGranularity(
	g analyticsv1.Granularity,
) (domain.Granularity, error) {
	switch g {
	case analyticsv1.Granularity_GRANULARITY_UNSPECIFIED,
		analyticsv1.Granularity_GRANULARITY_AUTO:
		return domain.GranularityAuto, nil

	case analyticsv1.Granularity_GRANULARITY_5_MINUTES:
		return domain.Granularity5Minutes, nil

	case analyticsv1.Granularity_GRANULARITY_15_MINUTES:
		return domain.Granularity15Minutes, nil

	case analyticsv1.Granularity_GRANULARITY_30_MINUTES:
		return domain.Granularity30Minutes, nil

	case analyticsv1.Granularity_GRANULARITY_1_HOUR:
		return domain.Granularity1Hour, nil

	case analyticsv1.Granularity_GRANULARITY_6_HOURS:
		return domain.Granularity6Hours, nil

	case analyticsv1.Granularity_GRANULARITY_12_HOURS:
		return domain.Granularity12Hours, nil

	case analyticsv1.Granularity_GRANULARITY_1_DAY:
		return domain.Granularity1Day, nil

	case analyticsv1.Granularity_GRANULARITY_7_DAYS:
		return domain.Granularity7Days, nil

	default:
		return "", fmt.Errorf("unsupported granularity: %d", g)
	}
}
