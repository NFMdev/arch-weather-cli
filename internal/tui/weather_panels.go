package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func (m Model) renderCurrentWeather(width int, height int) string {
	return renderPanel("Current", m.currentWeatherContent(), width, height)
}

func (m Model) currentWeatherContent() []string {
	current := m.report.Current

	return []string{
		fmt.Sprintf(
			"%s  %s, feels like %s",
			weatherCodeSymbol(current.WeatherCode),
			formatTemperature(current.TemperatureC),
			formatTemperature(current.FeelsLikeC),
		),
		current.Condition,
	}
}

func (m Model) renderMetrics(width int, height int) string {
	return renderPanel("Metrics", m.weatherMetricsContent(), width, height)
}

func (m Model) weatherMetricsContent() []string {
	metrics := m.report.Metrics

	return []string{
		fmt.Sprintf(
			"Wind %s • Humidity %d%% • Pressure %.0fhPa",
			formatWind(metrics.WindSpeedKmh, metrics.WindDirectionDeg),
			metrics.HumidityPercent,
			metrics.PressureHPa,
		),
		fmt.Sprintf(
			"Rain %s • Cloud cover %d%%",
			formatPrecipitation(metrics.PrecipitationMM),
			metrics.CloudCoverPercent,
		),
	}
}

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

func (m Model) selectedDailyForecast() (domain.DailyForecast, bool) {
	if m.selectedDay < 0 || m.selectedDay >= len(m.report.Daily) {
		return domain.DailyForecast{}, false
	}

	return m.report.Daily[m.selectedDay], true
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
