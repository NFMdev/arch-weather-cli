package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type dashboardLayout struct {
	contentWidth  int
	contentHeight int

	leftWidth  int
	rightWidth int
	gap        int

	currentHeight int
	metricsHeight int
	dailyHeight   int
	hourlyHeight  int
}

const (
	dashboardCurrentHeight       = 8
	dashboardMetricsHeight       = 8
	dashboardMinimumDailyBodyRow = 2
)

func (m Model) renderDashboardGrid() string {
	layout := m.dashboardLayout()

	header := m.renderHeader()

	leftColumn := lipgloss.JoinVertical(
		lipgloss.Left,
		m.renderCurrentWeather(layout.leftWidth, layout.currentHeight),
		m.renderMetrics(layout.leftWidth, layout.metricsHeight),
		m.renderDailyForecast(layout.leftWidth, layout.dailyHeight),
	)

	rightColumn := m.renderHourlyForecast(layout.rightWidth, layout.hourlyHeight)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftColumn,
		blank(layout.gap),
		rightColumn,
	)

	help := footerStyle.Render(m.help.View(m.keys))

	return appStyle.Render(strings.Join([]string{
		header,
		"",
		body,
		"",
		help,
	}, "\n"))
}

func (m Model) renderCompactScrollableDashboard() string {
	header := m.renderHeader()

	help := footerStyle.Render(
		m.help.View(m.keys),
	)

	return appStyle.Render(strings.Join([]string{
		header,
		"",
		m.viewport.View(),
		"",
		help,
	}, "\n"))
}

func (m Model) dashboardLayout() dashboardLayout {
	gap := 2

	contentWidth := m.contentWidth()
	contentHeight := m.dashboardContentHeight()

	leftWidth := contentWidth * 45 / 100
	rightWidth := contentWidth - leftWidth - gap

	if leftWidth < 30 {
		leftWidth = 30
	}

	if rightWidth < 40 {
		rightWidth = 40
	}

	currentHeight := dashboardCurrentHeight
	metricsHeight := dashboardMetricsHeight
	dailyHeight := contentHeight - currentHeight - metricsHeight

	hourlyHeight := contentHeight

	return dashboardLayout{
		contentWidth:  contentWidth,
		contentHeight: contentHeight,

		leftWidth:  leftWidth,
		rightWidth: rightWidth,
		gap:        gap,

		currentHeight: currentHeight,
		metricsHeight: metricsHeight,
		dailyHeight:   dailyHeight,
		hourlyHeight:  hourlyHeight,
	}
}

func minimumDashboardGridContentHeight() int {
	return dashboardCurrentHeight +
		dashboardMetricsHeight +
		panelOuterHeightForBodyLines(dashboardMinimumDailyBodyRow)
}

func (m Model) dashboardContentHeight() int {
	if m.height <= 0 {
		return 26
	}

	height := m.height - 10
	if height < 10 {
		return 10
	}

	return height
}

func (m *Model) configureViewport() {
	m.viewport.SetWidth(m.contentWidth())
	m.viewport.SetHeight(m.compactViewportHeight())
}

func (m *Model) rebuildViewportContent() {
	if m.loading || m.err != nil {
		return
	}

	m.configureViewport()

	content := m.compactScrollableContent()

	m.viewport.SetContent(content)
}

func (m Model) compactScrollableContent() string {
	return strings.Join([]string{
		m.renderCurrentWeather(m.panelWidth(), dashboardCurrentHeight),
		"",
		m.renderMetrics(m.panelWidth(), dashboardMetricsHeight),
		"",
		m.renderDailyForecast(m.panelWidth(), 0),
		"",
		m.renderHourlyForecast(m.panelWidth(), 0),
	}, "\n")
}
