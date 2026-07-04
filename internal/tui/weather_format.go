package tui

import (
	"fmt"
	"math"
)

func weatherCodeSymbol(code int) string {
	switch code {
	case 0:
		return "🌣"
	case 1, 2:
		return "🌤"
	case 3:
		return "🌥"
	case 45, 48:
		return "🌫"
	case 51, 53, 55, 56, 57, 80, 81, 82:
		return "🌦"
	case 61, 63, 65, 66, 67:
		return "🌧"
	case 71, 73, 75, 77, 85, 86:
		return "🌨"
	case 95, 96, 99:
		return "🌩"
	default:
		return "?"
	}
}

func windDirectionLabel(degrees int) string {
	normalized := degrees % 360
	if normalized < 0 {
		normalized += 360
	}

	directions := []string{
		"N",
		"NE",
		"E",
		"SE",
		"S",
		"SW",
		"W",
		"NW",
	}

	index := int(math.Round(float64(normalized)/45.0)) % len(directions)

	return directions[index]
}

func formatTemperature(value float64) string {
	return fmt.Sprintf("%.1f°C", value)
}

func formatTemperatureRange(minValue float64, maxValue float64) string {
	return fmt.Sprintf(
		"%s-%s",
		formatTemperature(minValue),
		formatTemperature(maxValue),
	)
}

func formatPrecipitation(value float64) string {
	if value <= 0 {
		return "0.0mm"
	} else {
		return fmt.Sprintf("%.1fmm", value)
	}
}

func formatProbability(value int) string {
	if value < 0 {
		value = 0
	}

	if value > 100 {
		value = 100
	}

	return fmt.Sprintf("%d%%", value)
}

func formatWind(speedKmh float64, directionDeg int) string {
	if speedKmh < 0 {
		speedKmh = 0
	}

	return fmt.Sprintf(
		"%s %.0fkm/h",
		windDirectionLabel(directionDeg),
		speedKmh,
	)
}
