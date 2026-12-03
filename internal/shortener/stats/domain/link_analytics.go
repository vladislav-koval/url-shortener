package domain

import "time"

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

type GetLinkAnalyticsQuery struct {
	ShortCode   string
	From        time.Time
	To          time.Time
	Granularity Granularity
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

type BreakdownItem struct {
	Type   BreakdownItemType
	Value  string
	Clicks int
}

type TimelinePoint struct {
	BucketStart time.Time
	Clicks      int
}

type LinkAnalytics struct {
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

type GetLinkAnalyticsResult struct {
	Link      Link
	Analytics LinkAnalytics
}
