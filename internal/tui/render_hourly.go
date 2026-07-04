package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/nfmdev/meteo/internal/domain"
)

func (m Model) renderHourlyForecast(width int, height int) string {
	selectedDay, ok := m.selectedDailyForecast()
	if !ok {
		return renderPanel("Hourly Forecast", []string{"No selected day."}, width, height)
	}

	return renderPanel(
		fmt.Sprintf("Hourly Forecast — %s", forecastDayLabel(selectedDay.Date, dailyForecastReferenceDay(m.report.Daily))),
		m.hourlyForecastContent(),
		width,
		height,
	)
}

func (m Model) hourlyForecastContent() []string {
	lines := []string{}
	if len(m.report.Hourly) == 0 {
		return append(lines, "No hourly forecast available.")
	}

	forecasts := m.hourlyForecastsForSelectedDay()
	if len(forecasts) == 0 {
		return append(lines, "No hourly forecast available for selected day.")
	}

	for _, forecast := range forecasts {
		lines = append(lines, hourlyForecastLine(forecast))
	}

	return lines
}

func (m Model) selectedDailyForecastDate() (time.Time, bool) {
	if len(m.report.Daily) == 0 {
		return time.Time{}, false
	}

	if m.selectedDay < 0 || m.selectedDay >= len(m.report.Daily) {
		return time.Time{}, false
	}

	return m.report.Daily[m.selectedDay].Date, true
}

func (m Model) hourlyForecastsForSelectedDay() []domain.HourlyForecast {
	selectedDate, ok := m.selectedDailyForecastDate()
	if !ok {
		return m.report.Hourly
	}

	forecasts := make([]domain.HourlyForecast, 0)

	for _, forecast := range m.report.Hourly {
		if sameForecastDay(forecast.Time, selectedDate) {
			forecasts = append(forecasts, forecast)
		}
	}

	return forecasts
}

func sameForecastDay(left time.Time, right time.Time) bool {
	return truncateToDay(left).Equal(truncateToDay(right))
}

func hourlyForecastLine(forecast domain.HourlyForecast) string {
	parts := []string{
		forecast.Time.Format("15:04"),
		weatherCodeSymbol(forecast.WeatherCode),
		formatTemperature(forecast.TemperatureC),
		"feels " + formatTemperature(forecast.FeelsLikeC),
		formatHourlyRain(forecast),
		fmt.Sprintf("wind %.0fkm/h", safeNonNegativeFloat(forecast.WindSpeedKmh)),
	}

	return strings.Join(parts, "  ")
}

func formatHourlyRain(forecast domain.HourlyForecast) string {
	return fmt.Sprintf(
		"rain %s / %s",
		formatProbability(forecast.PrecipitationProbabilityPct),
		formatPrecipitation(forecast.PrecipitationMM),
	)
}
