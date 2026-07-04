package tui

import "testing"

func TestIsTerminalTooSmall(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		width    int
		height   int
		expected layoutMode
	}{
		{
			name:     "unknown size is not considered too small",
			width:    0,
			height:   0,
			expected: layoutModeCompactScrollable,
		},
		{
			name:     "grid terminal",
			width:    100,
			height:   34,
			expected: layoutModeGrid,
		},
		{
			name:     "wide but not tall enough for grid",
			width:    100,
			height:   33,
			expected: layoutModeCompactScrollable,
		},
		{
			name:     "too narrow",
			width:    minTerminalWidth - 1,
			height:   minTerminalHeight,
			expected: layoutModeTooSmall,
		},
		{
			name:     "too short",
			width:    minTerminalWidth,
			height:   minTerminalHeight - 1,
			expected: layoutModeTooSmall,
		},
		{
			name:     "minimum size",
			width:    minTerminalWidth,
			height:   minTerminalHeight,
			expected: layoutModeCompactScrollable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := Model{
				width:  tt.width,
				height: tt.height,
			}

			got := model.layoutMode()

			if got != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}

func TestDashboardLayoutKeepsGridColumnsEqualHeight(t *testing.T) {
	t.Parallel()

	model := Model{
		width:  120,
		height: 40,
	}

	layout := model.dashboardLayout()
	leftHeight := layout.currentHeight + layout.metricsHeight + layout.dailyHeight

	if leftHeight != layout.hourlyHeight {
		t.Fatalf(
			"expected left column height %d to equal right column height %d",
			leftHeight,
			layout.hourlyHeight,
		)
	}

	if layout.hourlyHeight != layout.contentHeight {
		t.Fatalf(
			"expected hourly height %d to equal content height %d",
			layout.hourlyHeight,
			layout.contentHeight,
		)
	}
}

func TestContentWidthUsesDefaultWhenUnknown(t *testing.T) {
	t.Parallel()

	model := Model{}

	got := model.contentWidth()

	if got != defaultTerminalWidth-appHorizontalPadding {
		t.Fatalf("unexpected content width: %d", got)
	}
}

func TestContentWidthUsesTerminalWidth(t *testing.T) {
	t.Parallel()

	model := Model{
		width: 100,
	}

	got := model.contentWidth()

	if got != 96 {
		t.Fatalf("expected content width 96, got %d", got)
	}
}
