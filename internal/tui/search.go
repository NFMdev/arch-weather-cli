package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func (m Model) renderSearchInput() string {
	lines := []string{
		"Search location",
		"",
		m.searchInput.View(),
		"",
		"Type a city name and press Enter",
		"Press Esc to cancel",
	}

	if m.searchErr != nil {
		lines = append(lines, "", "Error: "+m.searchErr.Error())
	}

	return panelStyle.Width(m.panelWidth()).Render(joinTruncatedLines(lines, m.innerPanelWidth()))
}

func (m Model) renderSearchResults() string {
	lines := []string{
		"Search Results",
		"",
	}

	if m.statusMessage != "" {
		lines = append(lines, m.statusMessage, "")
	}

	if m.searching {
		lines = append(lines, m.spinner.View()+" Searching locations...")
		lines = append(lines, "", "Press Esc to cancel")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	if m.searchErr != nil {
		lines = append(lines, "Error: "+m.searchErr.Error())
		lines = append(lines, "", "Press Esc to return")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	if len(m.searchResults) == 0 {
		lines = append(lines, "No results found.")
		lines = append(lines, "", "Press Esc to search again")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	for index, result := range m.searchResults {
		cursor := " "
		if index == m.selectedSearchResult {
			cursor = ">"
		}

		lines = append(
			lines,
			fmt.Sprintf("%s %s", cursor, locationSearchResultLabel(result)),
		)
	}

	lines = append(
		lines,
		"",
		"↑/↓ select result • Enter ⏎ load weather • a add favorite • d set default • Esc back",
	)
	return panelStyle.
		Width(m.panelWidth()).
		Render(joinTruncatedLines(lines, m.innerPanelWidth()))
}

func (m Model) updateSearchInputKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Cancel):
		return m.exitSearchMode(), nil

	case key.Matches(msg, m.keys.Submit):
		query := strings.TrimSpace(m.searchInput.Value())
		if query == "" {
			m.searchErr = errSearchQueryRequired
			return m, nil
		}

		m.mode = screenModeSearchResults
		m.searching = true
		m.searchErr = nil
		m.searchResults = nil
		m.selectedSearchResult = 0
		m.searchInput.Blur()

		return m, m.searchLocationsCmd(query)
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)

	return m, cmd
}

func (m Model) updateSearchResultKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Cancel):
		m.mode = screenModeSearchInput
		m.searching = false
		m.searchErr = nil
		return m, m.searchInput.Focus()

	case key.Matches(msg, m.keys.Up):
		if m.selectedSearchResult > 0 {
			m.selectedSearchResult--
		}
		return m, nil

	case key.Matches(msg, m.keys.Down):
		if m.selectedSearchResult < len(m.searchResults)-1 {
			m.selectedSearchResult++
		}
		return m, nil

	case key.Matches(msg, m.keys.Submit):
		result, ok := m.selectedLocationSearchResult()
		if !ok {
			m.searchErr = errSearchResultRequired
			return m, nil
		}

		m.city = result.Name
		m.country = result.CountryCode
		m.mode = screenModeDashboard
		m.loading = true
		m.err = nil
		m.selectedSearchResult = 0
		m.searchInput.SetValue("")
		m.searchInput.Blur()

		return m, m.loadWeatherCmd()

	case key.Matches(msg, m.keys.AddFavorite):
		location, ok := m.selectedSearchResultSavedLocation()
		if !ok {
			m.searchErr = errSearchResultRequired
			return m, nil
		}

		m.statusMessage = ""
		m.searchErr = nil
		return m, m.addFavoriteCmd(location)

	case key.Matches(msg, m.keys.SetDefault):
		location, ok := m.selectedSearchResultSavedLocation()
		if !ok {
			m.searchErr = errSearchResultRequired
			return m, nil
		}

		m.statusMessage = ""
		m.searchErr = nil
		return m, m.setDefaultLocationCmd(location)
	}
	return m, nil
}

func (m Model) searchLocationsCmd(query string) tea.Cmd {
	query = strings.TrimSpace(query)

	return func() tea.Msg {
		if m.locationSearchLoader == nil {
			return locationSearchFailedMsg{
				err: errLocationSearchLoaderRequired,
			}
		}

		results, err := m.locationSearchLoader.SearchLocations(
			context.Background(),
			query,
		)
		if err != nil {
			return locationSearchFailedMsg{err: err}
		}

		return locationSearchLoadedMsg{results: results}
	}
}

func (m Model) selectedLocationSearchResult() (domain.LocationSearchResult, bool) {
	if len(m.searchResults) == 0 ||
		m.selectedSearchResult < 0 ||
		m.selectedSearchResult >= len(m.searchResults) {
		return domain.LocationSearchResult{}, false
	}

	return m.searchResults[m.selectedSearchResult], true
}

func (m Model) selectedSearchResultSavedLocation() (domain.SavedLocation, bool) {
	result, ok := m.selectedLocationSearchResult()
	if !ok {
		return domain.SavedLocation{}, false
	}

	location := domain.SavedLocationFromSearchResult(result)

	if domain.SavedLocationKey(location) == "" {
		return domain.SavedLocation{}, false
	}

	return location, true
}
