package tui

import "time"

func forecastDayLabel(date time.Time, today time.Time) string {
	date = truncateToDay(date)
	today = truncateToDay(today)

	switch {
	case date.Equal(today):
		return "Today"
	case date.Equal(today.AddDate(0, 0, 1)):
		return "Tomorrow"
	default:
		return date.Format("Monday")
	}
}

func truncateToDay(value time.Time) time.Time {
	return time.Date(
		value.Year(),
		value.Month(),
		value.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)
}

func formatSunTimeRange(sunrise time.Time, sunset time.Time) string {
	if sunrise.IsZero() || sunset.IsZero() {
		return ""
	}

	return sunrise.Format("15:04") + "-" + sunset.Format("15:04")
}
