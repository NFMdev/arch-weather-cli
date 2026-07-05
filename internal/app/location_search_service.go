package app

import (
	"context"
	"strings"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

type LocationSearcher interface {
	Search(
		ctx context.Context,
		query string,
	) ([]domain.LocationSearchResult, error)
}

type LocationSearchService struct {
	searcher LocationSearcher
}

func NewLocationSearchService(
	searcher LocationSearcher,
) LocationSearchService {
	return LocationSearchService{
		searcher: searcher,
	}
}

func (s LocationSearchService) SearchLocations(
	ctx context.Context,
	query string,
) ([]domain.LocationSearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, ErrLocationSearchQueryRequired
	}
	if s.searcher == nil {
		return nil, ErrLocationSearcherRequired
	}

	return s.searcher.Search(ctx, query)
}
