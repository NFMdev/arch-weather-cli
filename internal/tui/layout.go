package tui

const (
	minTerminalWidth  = 80
	minTerminalHeight = 24

	defaultTerminalWidth = 100

	appHorizontalPadding = 4
	panelHorizontalFrame = 6
	panelVerticalFrame   = 4
	panelHeaderLines     = 2
)

type layoutMode int

const (
	layoutModeTooSmall layoutMode = iota
	layoutModeGrid
	layoutModeCompactScrollable
)

func (m Model) terminalWidth() int {
	if m.width <= 0 {
		return defaultTerminalWidth
	}

	return m.width
}

func (m Model) contentWidth() int {
	width := m.terminalWidth() - appHorizontalPadding
	if width < 1 {
		return 1
	}

	return width
}

func (m Model) panelWidth() int {
	width := m.contentWidth()
	if width < 1 {
		return 1
	}

	return width
}

func (m Model) innerPanelWidth() int {
	width := m.panelWidth() - panelHorizontalFrame
	if width < 1 {
		return 1
	}

	return width
}

func (m Model) compactViewportHeight() int {
	if m.height <= 0 {
		return 20
	}

	// Approx:
	// app vertical padding + header + blank lines + help/footer.
	height := m.height - 7

	if height < 5 {
		return 5
	}

	return height
}

func (m Model) layoutMode() layoutMode {
	if m.width > 0 && m.height > 0 {
		if m.width < minTerminalWidth || m.height < minTerminalHeight {
			return layoutModeTooSmall
		}
	}

	if m.width >= 100 &&
		m.height > 0 &&
		m.dashboardContentHeight() >= minimumDashboardGridContentHeight() {
		return layoutModeGrid
	}

	return layoutModeCompactScrollable
}
