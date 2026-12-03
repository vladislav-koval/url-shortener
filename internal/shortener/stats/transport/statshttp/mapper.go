package statshttp

import (
	"fmt"

	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
)

func parseGranularity(value string) (domain.Granularity, error) {
	switch value {
	case "", "auto":
		return domain.GranularityAuto, nil

	case "5m":
		return domain.Granularity5Minutes, nil

	case "15m":
		return domain.Granularity15Minutes, nil

	case "30m":
		return domain.Granularity30Minutes, nil

	case "1h":
		return domain.Granularity1Hour, nil

	case "6h":
		return domain.Granularity6Hours, nil

	case "12h":
		return domain.Granularity12Hours, nil

	case "1d":
		return domain.Granularity1Day, nil

	case "7d":
		return domain.Granularity7Days, nil

	default:
		return "", fmt.Errorf(
			"invalid granularity %q: %w",
			value,
			apperrors.ErrInvalidArgument,
		)
	}
}
