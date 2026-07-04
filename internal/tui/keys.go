package tui

import "charm.land/bubbles/v2/key"

type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Refresh key.Binding
	Help    key.Binding
	Quit    key.Binding

	ScrollUp     key.Binding
	ScrollDown   key.Binding
	ScrollTop    key.Binding
	ScrollBottom key.Binding

	Search key.Binding
	Cancel key.Binding
	Submit key.Binding

	AddFavorite    key.Binding
	Favorites      key.Binding
	SetDefault     key.Binding
	RemoveFavorite key.Binding

	singleColumnKeys []key.Binding
	multicolumnKeys  [][]key.Binding
}

func DefaultKeyMap() KeyMap {
	keys := KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑", "previous day"),
		),
		Down: key.NewBinding(
			key.WithKeys("down"),
			key.WithHelp("↓", "next day"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		AddFavorite: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add favorite"),
		),
		Favorites: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "favorites"),
		),
		SetDefault: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "set default"),
		),
		RemoveFavorite: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "remove favorite"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("pgup", "k"),
			key.WithHelp("k/pgup", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("pgdown", "j"),
			key.WithHelp("j/pgdn", "scroll down"),
		),
		ScrollTop: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("g/home", "top"),
		),
		ScrollBottom: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("G/end", "bottom"),
		),
		Search: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "search location"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		Submit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "submit"),
		),
	}

	keys.singleColumnKeys = []key.Binding{
		keys.Up,
		keys.Down,
		keys.Search,
		keys.Favorites,
		keys.Quit,
		keys.Help,
		keys.AddFavorite,
		keys.SetDefault,
		keys.Refresh,
		keys.ScrollUp,
		keys.ScrollDown,
	}

	keys.multicolumnKeys = [][]key.Binding{
		{
			keys.Up,
			keys.Down,
		},
		{
			keys.ScrollUp,
			keys.ScrollDown,
			keys.ScrollTop,
			keys.ScrollBottom,
		},
		{
			keys.Refresh,
			keys.Search,
		},
		{
			keys.Favorites,
			keys.AddFavorite,
		},
		{
			keys.SetDefault,
		},
		{
			keys.Help,
			keys.Quit,
		},
	}

	return keys
}

func (k KeyMap) ShortHelp() []key.Binding {
	return k.singleColumnKeys
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return k.multicolumnKeys
}
