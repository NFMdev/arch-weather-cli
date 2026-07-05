package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func weatherSourceLabel(report domain.WeatherReport) string {
	source := report.Source

	provider := strings.TrimSpace(source.Provider)
	if provider == "" || provider == domain.WeatherProviderUnknown {
		provider = "unknown provider"
	}

	if source.Cached {
		if source.CachedAt.IsZero() {
			return fmt.Sprintf("Cached from %s", provider)
		}

		return fmt.Sprintf("Cached from %s at %s", provider, formatWeatherTimestamp(source.CachedAt))
	}

	if provider == "unknown provider" {
		return "Unknown source"
	}

	return provider
}

func formatWeatherTimestamp(value time.Time) string {
	if value.IsZero() {
		return "unknown time"
	}
	return value.Format("2006-01-02 15:04")
}

func locationSearchResultLabel(result domain.LocationSearchResult) string {
	parts := []string{
		strings.TrimSpace(result.Name),
		strings.TrimSpace(result.Admin1),
		strings.TrimSpace(result.CountryCode),
	}

	label := locationLabel(parts)
	if result.Latitude == 0 && result.Longitude == 0 {
		return label
	}

	return fmt.Sprintf(
		"%s  %.4f, %.4f",
		label,
		result.Latitude,
		result.Longitude,
	)
}

func savedLocationLabel(location domain.SavedLocation) string {
	parts := []string{
		strings.TrimSpace(location.Name),
		strings.TrimSpace(location.Admin1),
		strings.TrimSpace(location.CountryCode),
	}

	label := locationLabel(parts)
	if location.Latitude == 0 && location.Longitude == 0 {
		return label
	}

	return fmt.Sprintf(
		"%s  %.4f, %.4f",
		label,
		location.Latitude,
		location.Longitude,
	)
}

func locationLabel(parts []string) string {
	visibleParts := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			visibleParts = append(visibleParts, part)
		}
	}

	label := strings.Join(visibleParts, ", ")
	if label == "" {
		label = "Unknown location"
	}

	return label
}
