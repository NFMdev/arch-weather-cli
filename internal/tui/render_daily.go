package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/nfmdev/meteo/internal/domain"
)

func (m Model) renderDailyForecast(width int, height int) string {
	return renderPanel("Daily Forecast", m.dailyForecastContent(), width, height)
}

func (m Model) dailyForecastContent() []string {
	lines := []string{}

	if len(m.report.Daily) == 0 {
		return append(lines, "No daily forecast available.")
	}

	today := dailyForecastReferenceDay(m.report.Daily)

	for index, forecast := range m.report.Daily {
		lines = append(lines, m.dailyForecastLine(index, forecast, today))
	}

	return lines
}

func dailyForecastReferenceDay(forecasts []domain.DailyForecast) time.Time {
	if len(forecasts) == 0 {
		return time.Now()
	}

	return forecasts[0].Date
}

func (m Model) dailyForecastLine(
	index int,
	forecast domain.DailyForecast,
	today time.Time,
) string {
	cursor := " "
	if index == m.selectedDay {
		cursor = ">"
	}

	parts := []string{
		fmt.Sprintf(
			"%s %-10s",
			cursor,
			forecastDayLabel(forecast.Date, today),
		),
		weatherCodeSymbol(forecast.WeatherCode),
		formatTemperatureRange(
			forecast.MinTemperatureC,
			forecast.MaxTemperatureC,
		),
		formatDailyRain(forecast),
		fmt.Sprintf("Wind %.0fkm/h", safeNonNegativeFloat(forecast.MaxWindKmh)),
	}

	if sunTimeRange := formatSunTimeRange(forecast.Sunrise, forecast.Sunset); sunTimeRange != "" {
		parts = append(parts, "🌣 - ☽  "+sunTimeRange)
	}

	return strings.Join(parts, "  ")
}

func formatDailyRain(forecast domain.DailyForecast) string {
	return fmt.Sprintf(
		"Rain %s / %s",
		formatProbability(forecast.PrecipitationProbabilityPct),
		formatPrecipitation(forecast.PrecipitationMM),
	)
}

func safeNonNegativeFloat(value float64) float64 {
	if value < 0 {
		return 0
	}

	return value
}
