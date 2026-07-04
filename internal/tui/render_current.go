package tui

import "fmt"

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
