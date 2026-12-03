package statshttp

import (
	"time"

	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
)

type ClickCount struct {
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
	ClickCount  int    `json:"click_count"`
	CreatedAt   string `json:"created_at"`
}

type ClickCountResponse struct {
	Items []ClickCount `json:"items"`
	Total int          `json:"total"`
}

func domainToResponse(page domain.LinkStatsPage) ClickCountResponse {
	items := make([]ClickCount, len(page.Items))

	for i, item := range page.Items {
		items[i] = ClickCount{
			ShortCode:   item.ShortCode,
			OriginalURL: item.OriginalURL,
			ClickCount:  item.ClickCount,
			CreatedAt:   item.CreatedAt.Format(time.RFC3339),
		}
	}

	return ClickCountResponse{
		Items: items,
		Total: page.Total,
	}
}

type Link struct {
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
	CreatedAt   string `json:"created_at"`
}

type LinkAnalytics struct {
	Granularity      string          `json:"granularity"`
	TotalClicks      int             `json:"total_clicks"`
	Timeline         []TimelinePoint `json:"timeline"`
	Countries        Breakdown       `json:"countries"`
	Cities           Breakdown       `json:"cities"`
	Devices          Breakdown       `json:"devices"`
	OperatingSystems Breakdown       `json:"operating_systems"`
	Browsers         Breakdown       `json:"browsers"`
	Referrers        Breakdown       `json:"referrers"`
}

type GetLinkAnalyticsResponse struct {
	Link      Link          `json:"link"`
	Analytics LinkAnalytics `json:"analytics"`
}

type TimelinePoint struct {
	BucketStart time.Time `json:"bucket_start"`
	Clicks      int       `json:"clicks"`
}

type Breakdown struct {
	Items []BreakdownItem `json:"items"`
}

type BreakdownItem struct {
	Type   string `json:"type"`
	Value  string `json:"value"`
	Clicks int    `json:"clicks"`
}

func serviceToResponse(
	result domain.GetLinkAnalyticsResult,
) GetLinkAnalyticsResponse {
	return GetLinkAnalyticsResponse{
		Link: Link{
			ShortCode:   result.Link.ShortCode,
			OriginalURL: result.Link.OriginalURL,
			CreatedAt:   result.Link.CreatedAt.Format(time.RFC3339),
		},
		Analytics: LinkAnalytics{
			Granularity:      string(result.Analytics.Granularity),
			TotalClicks:      result.Analytics.TotalClicks,
			Timeline:         timelineToResponse(result.Analytics.Timeline),
			Countries:        breakdownToResponse(result.Analytics.Countries),
			Cities:           breakdownToResponse(result.Analytics.Cities),
			Devices:          breakdownToResponse(result.Analytics.Devices),
			OperatingSystems: breakdownToResponse(result.Analytics.OperatingSystems),
			Browsers:         breakdownToResponse(result.Analytics.Browsers),
			Referrers:        breakdownToResponse(result.Analytics.Referrers),
		},
	}
}

func timelineToResponse(
	timeline []domain.TimelinePoint,
) []TimelinePoint {
	result := make([]TimelinePoint, 0, len(timeline))

	for _, point := range timeline {
		result = append(result, TimelinePoint{
			BucketStart: point.BucketStart,
			Clicks:      point.Clicks,
		})
	}

	return result
}

func breakdownToResponse(
	breakdown domain.Breakdown,
) Breakdown {
	items := make([]BreakdownItem, 0, len(breakdown.Items))

	for _, item := range breakdown.Items {
		items = append(items, BreakdownItem{
			Type:   string(item.Type),
			Value:  item.Value,
			Clicks: item.Clicks,
		})
	}

	return Breakdown{
		Items: items,
	}
}
