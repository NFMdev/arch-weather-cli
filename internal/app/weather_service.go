package app

import (
	"context"
	"errors"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

var ErrWeatherUnavailable = errors.New("weather data is currently unavailable")

type WeatherService struct {
	locationResolver LocationResolver
	forecastProvider ForecastProvider
	cacheStore       ForecastCacheStore
	options          WeatherServiceOptions
}

type WeatherServiceOptions struct {
	Offline bool
}

func NewWeatherService(
	locationResolver LocationResolver,
	forecastProvider ForecastProvider,
) WeatherService {
	return WeatherService{
		locationResolver: locationResolver,
		forecastProvider: forecastProvider,
	}
}

func NewWeatherServiceWithCache(
	locationResolver LocationResolver,
	forecastProvider ForecastProvider,
	cacheStore ForecastCacheStore,
	options WeatherServiceOptions,
) WeatherService {
	return WeatherService{
		locationResolver: locationResolver,
		forecastProvider: forecastProvider,
		cacheStore:       cacheStore,
		options:          options,
	}
}

func (s WeatherService) GetWeather(
	ctx context.Context,
	city string,
	country string,
) (domain.WeatherReport, error) {
	if s.options.Offline {
		return s.getCachedWeather(city, country)
	}

	location, err := s.locationResolver.Resolve(ctx, city, country)
	if err != nil {
		return s.getCachedWeatherOrOriginalError(city, country, err)
	}

	report, err := s.forecastProvider.GetForecast(ctx, location)
	if err != nil {
		return s.getCachedWeatherOrOriginalError(city, country, err)
	}
	s.writeCache(city, country, report)

	return report, nil
}

func (s WeatherService) getCachedWeather(
	city string,
	country string,
) (domain.WeatherReport, error) {
	if s.cacheStore == nil {
		return domain.WeatherReport{}, ErrCacheStoreRequired
	}

	return s.cacheStore.ReadReport(city, country)
}

func (s WeatherService) getCachedWeatherOrOriginalError(
	city string,
	country string,
	originalErr error,
) (domain.WeatherReport, error) {
	if s.cacheStore == nil {
		return domain.WeatherReport{}, originalErr
	}

	report, err := s.cacheStore.ReadReport(city, country)
	if err != nil {
		return domain.WeatherReport{}, originalErr
	}

	return report, nil
}

func (s WeatherService) writeCache(
	city string,
	country string,
	report domain.WeatherReport,
) {
	if s.cacheStore == nil {
		return
	}
	s.cacheStore.WriteForecast(city, country, report)
}
