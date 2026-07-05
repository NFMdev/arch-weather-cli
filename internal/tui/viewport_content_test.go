package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func TestCompactScrollableContentDoesNotClipForecastPanels(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)
	model := Model{
		width: 160,
		report: domain.WeatherReport{
			Daily: []domain.DailyForecast{
				testDailyForecast(start),
				testDailyForecast(start.AddDate(0, 0, 1)),
				testDailyForecast(start.AddDate(0, 0, 2)),
			},
			Hourly: []domain.HourlyForecast{
				testHourlyForecast(start),
				testHourlyForecast(start.Add(1 * time.Hour)),
				testHourlyForecast(start.Add(2 * time.Hour)),
				testHourlyForecast(start.Add(3 * time.Hour)),
			},
		},
	}

	content := model.compactScrollableContent()

	if strings.Contains(content, "…") {
		t.Fatalf("expected compact forecast panels not to be clipped, got:\n%s", content)
	}

	if !strings.Contains(content, "Wednesday") {
		t.Fatalf("expected final daily forecast row to be rendered, got:\n%s", content)
	}

	if !strings.Contains(content, "03:00") {
		t.Fatalf("expected final hourly forecast row to be rendered, got:\n%s", content)
	}
}

func testDailyForecast(date time.Time) domain.DailyForecast {
	return domain.DailyForecast{
		Date:            date,
		MinTemperatureC: 10,
		MaxTemperatureC: 14,
		WeatherCode:     0,
		MaxWindKmh:      8,
	}
}

func testHourlyForecast(forecastTime time.Time) domain.HourlyForecast {
	return domain.HourlyForecast{
		Time:         forecastTime,
		TemperatureC: 12,
		FeelsLikeC:   11,
		WeatherCode:  0,
		WindSpeedKmh: 6,
	}
}
