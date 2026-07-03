package tui

import "testing"

func TestWeatherCodeSymbol(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		code     int
		expected string
	}{
		{
			name:     "clear sky",
			code:     0,
			expected: "🌣",
		},
		{
			name:     "mainly clear",
			code:     1,
			expected: "🌤",
		},
		{
			name:     "partly cloudy",
			code:     2,
			expected: "🌤",
		},
		{
			name:     "overcast",
			code:     3,
			expected: "🌥",
		},
		{
			name:     "fog",
			code:     45,
			expected: "🌫",
		},
		{
			name:     "rime fog",
			code:     48,
			expected: "🌫",
		},
		{
			name:     "drizzle",
			code:     53,
			expected: "🌦",
		},
		{
			name:     "rain",
			code:     63,
			expected: "🌧",
		},
		{
			name:     "snow",
			code:     73,
			expected: "🌨",
		},
		{
			name:     "rain showers",
			code:     81,
			expected: "🌦",
		},
		{
			name:     "snow showers",
			code:     85,
			expected: "🌨",
		},
		{
			name:     "thunderstorm",
			code:     95,
			expected: "🌩",
		},
		{
			name:     "unknown",
			code:     999,
			expected: "?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := weatherCodeSymbol(tt.code)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestWindDirectionLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		degrees  int
		expected string
	}{
		{
			name:     "north",
			degrees:  0,
			expected: "N",
		},
		{
			name:     "north east",
			degrees:  45,
			expected: "NE",
		},
		{
			name:     "east",
			degrees:  90,
			expected: "E",
		},
		{
			name:     "south east",
			degrees:  135,
			expected: "SE",
		},
		{
			name:     "south",
			degrees:  180,
			expected: "S",
		},
		{
			name:     "south west",
			degrees:  225,
			expected: "SW",
		},
		{
			name:     "west",
			degrees:  270,
			expected: "W",
		},
		{
			name:     "north west",
			degrees:  315,
			expected: "NW",
		},
		{
			name:     "wraps 360 to north",
			degrees:  360,
			expected: "N",
		},
		{
			name:     "wraps 405 to north east",
			degrees:  405,
			expected: "NE",
		},
		{
			name:     "handles negative degrees",
			degrees:  -45,
			expected: "NW",
		},
		{
			name:     "rounds to nearest direction",
			degrees:  44,
			expected: "NE",
		},
		{
			name:     "rounds down near north",
			degrees:  22,
			expected: "N",
		},
		{
			name:     "rounds up near north east",
			degrees:  23,
			expected: "NE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := windDirectionLabel(tt.degrees)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestFormatTemperature(t *testing.T) {
	t.Parallel()

	got := formatTemperature(18.456)
	expected := "18.5°C"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestFormatTemperatureRange(t *testing.T) {
	t.Parallel()

	got := formatTemperatureRange(12.44, 20.16)
	expected := "12.4°C-20.2°C"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestFormatPrecipitation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    float64
		expected string
	}{
		{
			name:     "zero",
			value:    0,
			expected: "0.0mm",
		},
		{
			name:     "small value",
			value:    0.4,
			expected: "0.4mm",
		},
		{
			name:     "whole value",
			value:    3,
			expected: "3.0mm",
		},
		{
			name:     "negative value clamps to zero",
			value:    -1,
			expected: "0.0mm",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := formatPrecipitation(tt.value)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestFormatProbability(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    int
		expected string
	}{
		{
			name:     "normal",
			value:    75,
			expected: "75%",
		},
		{
			name:     "zero",
			value:    0,
			expected: "0%",
		},
		{
			name:     "negative clamps to zero",
			value:    -10,
			expected: "0%",
		},
		{
			name:     "above 100 clamps to 100",
			value:    130,
			expected: "100%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := formatProbability(tt.value)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestFormatWind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		speedKmh     float64
		directionDeg int
		expected     string
	}{
		{
			name:         "south west wind",
			speedKmh:     18.2,
			directionDeg: 225,
			expected:     "SW 18km/h",
		},
		{
			name:         "rounded speed",
			speedKmh:     18.7,
			directionDeg: 90,
			expected:     "E 19km/h",
		},
		{
			name:         "negative speed clamps to zero",
			speedKmh:     -5,
			directionDeg: 0,
			expected:     "N 0km/h",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := formatWind(tt.speedKmh, tt.directionDeg)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}
