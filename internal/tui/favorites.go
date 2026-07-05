package tui

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/nfmdev/meteo-tui/internal/domain"
)

func (m Model) renderFavorites() string {
	lines := []string{
		"Favorites",
		"",
	}

	if m.statusMessage != "" {
		lines = append(lines, m.statusMessage, "")
	}

	if m.favoritesLoading {
		lines = append(lines, m.spinner.View()+" Loading favorites...")
		lines = append(lines, "", "Press Esc to return")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	if m.favoritesErr != nil {
		lines = append(lines, "Error: "+m.favoritesErr.Error())
		lines = append(lines, "", "Press Esc to return")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	if len(m.favorites) == 0 {
		lines = append(lines, "No favorites saved yet")
		lines = append(lines, "", "Press `a` from the dashboard screen to save the current location")
		lines = append(lines, "", "Press Esc to return")
		return panelStyle.
			Width(m.panelWidth()).
			Render(joinTruncatedLines(lines, m.innerPanelWidth()))
	}

	for index, favorite := range m.favorites {
		cursor := " "
		if index == m.selectedFavorite {
			cursor = ">"
		}
		lines = append(
			lines,
			fmt.Sprintf("%s %s", cursor, savedLocationLabel(favorite)),
		)
	}

	lines = append(
		lines,
		"",
		"↑/↓ select favorite • Enter ⏎ load weather • d set default • x remove • Esc back",
	)

	return panelStyle.
		Width(m.panelWidth()).
		Render(joinTruncatedLines(lines, m.innerPanelWidth()))
}

func (m Model) updateFavoritesKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Cancel):
		return m.exitFavoritesMode(), nil

	case key.Matches(msg, m.keys.Up):
		if m.selectedFavorite > 0 {
			m.selectedFavorite--
		}
		return m, nil

	case key.Matches(msg, m.keys.Down):
		if m.selectedFavorite < len(m.favorites)-1 {
			m.selectedFavorite++
		}
		return m, nil

	case key.Matches(msg, m.keys.Submit):
		location, ok := m.selectedSavedLocation()
		if !ok {
			m.favoritesErr = errFavoriteRequired
			return m, nil
		}

		m.city = location.Name
		m.country = location.CountryCode

		m.mode = screenModeDashboard
		m.loading = true
		m.err = nil
		m.statusMessage = ""
		m.selectedDay = 0

		m.favoritesLoading = false
		m.favoritesErr = nil
		m.selectedFavorite = 0

		return m, m.loadWeatherCmd()

	case key.Matches(msg, m.keys.SetDefault):
		location, ok := m.selectedSavedLocation()
		if !ok {
			m.favoritesErr = errFavoriteRequired
			return m, nil
		}

		m.statusMessage = ""
		m.favoritesErr = nil
		return m, m.setDefaultLocationCmd(location)

	case key.Matches(msg, m.keys.RemoveFavorite):
		location, ok := m.selectedSavedLocation()
		if !ok {
			m.favoritesErr = errFavoriteRequired
			return m, nil
		}

		m.statusMessage = ""
		m.favoritesErr = nil
		m.favoritesLoading = true

		return m, m.removeFavoriteCmd(location)
	}

	return m, nil
}

func (m Model) selectedSavedLocation() (domain.SavedLocation, bool) {
	if len(m.favorites) == 0 {
		return domain.SavedLocation{}, false
	}

	if m.selectedFavorite < 0 || m.selectedFavorite >= len(m.favorites) {
		return domain.SavedLocation{}, false
	}

	return m.favorites[m.selectedFavorite], true
}

func (m Model) currentSavedLocation() (domain.SavedLocation, bool) {
	location := domain.SavedLocationFromLocation(m.report.Location)

	if domain.SavedLocationKey(location) == "" {
		return domain.SavedLocation{}, false
	}

	return location, true
}

func (m Model) listFavoritesCmd() tea.Cmd {
	return func() tea.Msg {
		if m.locationPreferencesLoader == nil {
			return favoritesFailedMsg{
				err: errLocationPreferencesLoaderRequired,
			}
		}

		favorites, err := m.locationPreferencesLoader.ListFavorites(context.Background())
		if err != nil {
			return favoritesFailedMsg{
				err: err,
			}
		}

		return favoritesLoadedMsg{
			favorites: favorites,
		}
	}
}

func (m Model) addFavoriteCmd(location domain.SavedLocation) tea.Cmd {
	return func() tea.Msg {
		if m.locationPreferencesLoader == nil {
			return locationPreferenceFailedMsg{
				err: errLocationPreferencesLoaderRequired,
			}
		}

		if err := m.locationPreferencesLoader.AddFavorite(
			context.Background(),
			location,
		); err != nil {
			return locationPreferenceFailedMsg{
				err: err,
			}
		}

		return locationPreferenceUpdatedMsg{
			message: "Favorite saved.",
		}
	}
}

func (m Model) removeFavoriteCmd(location domain.SavedLocation) tea.Cmd {
	return func() tea.Msg {
		if m.locationPreferencesLoader == nil {
			return locationPreferenceFailedMsg{
				err: errLocationPreferencesLoaderRequired,
			}
		}

		if err := m.locationPreferencesLoader.RemoveFavorite(
			context.Background(),
			location,
		); err != nil {
			return locationPreferenceFailedMsg{
				err: err,
			}
		}

		favorites, err := m.locationPreferencesLoader.ListFavorites(context.Background())
		if err != nil {
			return favoritesFailedMsg{
				err: err,
			}
		}

		return favoriteRemovedMsg{
			favorites: favorites,
			message:   "Favorite removed.",
		}
	}
}

func (m Model) setDefaultLocationCmd(location domain.SavedLocation) tea.Cmd {
	return func() tea.Msg {
		if m.locationPreferencesLoader == nil {
			return locationPreferenceFailedMsg{
				err: errLocationPreferencesLoaderRequired,
			}
		}

		if err := m.locationPreferencesLoader.SetDefaultLocation(
			context.Background(),
			location,
		); err != nil {
			return locationPreferenceFailedMsg{
				err: err,
			}
		}

		return locationPreferenceUpdatedMsg{
			message: "Default location updated.",
		}
	}
}
