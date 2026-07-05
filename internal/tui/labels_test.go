package tui

import (
	"testing"
	"time"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func TestWeatherSourceLabelFreshOpenMeteo(t *testing.T) {
	t.Parallel()

	report := domain.WeatherReport{
		Source: domain.NewFreshWeatherSource(domain.WeatherProviderOpenMeteo),
	}

	got := weatherSourceLabel(report)

	if got != "Open-Meteo" {
		t.Fatalf("expected Open-Meteo, got %q", got)
	}
}

func TestWeatherSourceLabelCachedOpenMeteo(t *testing.T) {
	t.Parallel()

	cachedAt := time.Date(2026, 6, 21, 14, 30, 0, 0, time.UTC)

	report := domain.WeatherReport{
		Source: domain.NewCachedWeatherSource(
			domain.WeatherProviderOpenMeteo,
			cachedAt,
		),
	}

	got := weatherSourceLabel(report)
	expected := "Cached from Open-Meteo at 2026-06-21 14:30"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestWeatherSourceLabelCachedWithoutTimestamp(t *testing.T) {
	t.Parallel()

	report := domain.WeatherReport{
		Source: domain.WeatherSource{
			Provider: domain.WeatherProviderOpenMeteo,
			Cached:   true,
		},
	}

	got := weatherSourceLabel(report)
	expected := "Cached from Open-Meteo"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestWeatherSourceLabelUnknownFreshSource(t *testing.T) {
	t.Parallel()

	report := domain.WeatherReport{}

	got := weatherSourceLabel(report)

	if got != "Unknown source" {
		t.Fatalf("expected Unknown source, got %q", got)
	}
}

func TestFormatWeatherTimestamp(t *testing.T) {
	t.Parallel()

	value := time.Date(2026, 6, 21, 14, 30, 0, 0, time.UTC)

	got := formatWeatherTimestamp(value)

	if got != "2026-06-21 14:30" {
		t.Fatalf("expected 2026-06-21 14:30, got %q", got)
	}
}

func TestFormatWeatherTimestampZeroValue(t *testing.T) {
	t.Parallel()

	got := formatWeatherTimestamp(time.Time{})

	if got != "unknown time" {
		t.Fatalf("expected unknown time, got %q", got)
	}
}

func TestLocationSearchResultLabel(t *testing.T) {
	t.Parallel()

	result := domain.LocationSearchResult{
		Name:        "Copenhagen",
		Admin1:      "Capital Region",
		CountryCode: "DK",
		Latitude:    55.6761,
		Longitude:   12.5683,
	}

	got := locationSearchResultLabel(result)
	expected := "Copenhagen, Capital Region, DK  55.6761, 12.5683"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestLocationSearchResultLabelWithoutAdmin1(t *testing.T) {
	t.Parallel()

	result := domain.LocationSearchResult{
		Name:        "Madrid",
		CountryCode: "ES",
		Latitude:    40.4168,
		Longitude:   -3.7038,
	}

	got := locationSearchResultLabel(result)
	expected := "Madrid, ES  40.4168, -3.7038"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestLocationSearchResultLabelUnknownLocation(t *testing.T) {
	t.Parallel()

	got := locationSearchResultLabel(domain.LocationSearchResult{})
	expected := "Unknown location"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestSavedLocationLabel(t *testing.T) {
	t.Parallel()

	location := domain.SavedLocation{
		Name:        "Madrid",
		Admin1:      "Community of Madrid",
		CountryCode: "ES",
		Latitude:    40.4168,
		Longitude:   -3.7038,
	}

	got := savedLocationLabel(location)
	expected := "Madrid, Community of Madrid, ES  40.4168, -3.7038"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestSavedLocationLabelWithoutAdmin1(t *testing.T) {
	t.Parallel()

	location := domain.SavedLocation{
		Name:        "Copenhagen",
		CountryCode: "DK",
		Latitude:    55.6761,
		Longitude:   12.5683,
	}

	got := savedLocationLabel(location)
	expected := "Copenhagen, DK  55.6761, 12.5683"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestSavedLocationLabelUnknownLocation(t *testing.T) {
	t.Parallel()

	got := savedLocationLabel(domain.SavedLocation{})
	expected := "Unknown location"

	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}
