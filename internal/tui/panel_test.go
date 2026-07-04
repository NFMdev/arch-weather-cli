package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRenderPanelClipsBodyLinesToFixedHeight(t *testing.T) {
	t.Parallel()

	height := panelOuterHeightForBodyLines(2)

	rendered := renderPanel(
		"Forecast",
		[]string{"one", "two", "three"},
		30,
		height,
	)

	if got := lipgloss.Height(rendered); got != height {
		t.Fatalf("expected rendered height %d, got %d", height, got)
	}

	if !strings.Contains(rendered, "one") {
		t.Fatal("expected first body line to be rendered")
	}

	if !strings.Contains(rendered, "…") {
		t.Fatal("expected clipped body lines to render an ellipsis")
	}

	if strings.Contains(rendered, "two") || strings.Contains(rendered, "three") {
		t.Fatalf("expected overflowing body lines to be clipped, got:\n%s", rendered)
	}
}

func TestRenderPanelUsesNaturalHeightWhenHeightIsZero(t *testing.T) {
	t.Parallel()

	lines := []string{"one", "two", "three"}

	rendered := renderPanel("Forecast", lines, 30, 0)

	expectedHeight := panelOuterHeightForBodyLines(len(lines))
	if got := lipgloss.Height(rendered); got != expectedHeight {
		t.Fatalf("expected rendered height %d, got %d", expectedHeight, got)
	}

	for _, line := range lines {
		if !strings.Contains(rendered, line) {
			t.Fatalf("expected %q to be rendered, got:\n%s", line, rendered)
		}
	}
}
