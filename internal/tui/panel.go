package tui

import "strings"

func renderPanel(title string, lines []string, width int, height int) string {
	if height > 0 {
		lines = limitLines(lines, panelBodyLineCapacity(height))
	}

	contentLines := []string{
		title,
		"",
	}

	contentLines = append(contentLines, lines...)

	content := joinTruncatedLines(contentLines, innerWidthFor(width))

	style := panelStyle.Width(width)
	if height > 0 {
		style = style.Height(height)
	}

	return style.Render(content)
}

func renderPanelWithRawContent(content string, width int, height int) string {
	style := panelStyle.Width(width)
	if height > 0 {
		style = style.Height(height)
	}

	return style.Render(content)
}

func panelOuterHeightForBodyLines(lines int) int {
	if lines < 0 {
		lines = 0
	}

	return lines + panelHeaderLines + panelVerticalFrame
}

func panelBodyLineCapacity(panelHeight int) int {
	capacity := panelHeight - panelVerticalFrame - panelHeaderLines
	if capacity < 0 {
		return 0
	}

	return capacity
}

func innerWidthFor(panelWidth int) int {
	width := panelWidth - panelHorizontalFrame
	if width < 1 {
		return 1
	}

	return width
}

func limitLines(lines []string, maxLines int) []string {
	if maxLines <= 0 {
		return nil
	}

	if len(lines) <= maxLines {
		return lines
	}

	limited := make([]string, 0, maxLines)
	limited = append(limited, lines[:maxLines-1]...)
	limited = append(limited, "…")

	return limited
}

func blank(width int) string {
	if width <= 0 {
		return ""
	}

	return strings.Repeat(" ", width)
}
