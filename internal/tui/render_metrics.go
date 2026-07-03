package tui

import "fmt"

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
