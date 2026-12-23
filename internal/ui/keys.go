package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up   key.Binding
	Down key.Binding
	// Top / Bottom, HalfDown / HalfUp, and NextDay / PrevDay jump through
	// the list: ends, half pages, and day starts (vim's ]] and [[).
	Top      key.Binding
	Bottom   key.Binding
	HalfDown key.Binding
	HalfUp   key.Binding
	NextDay  key.Binding
	PrevDay  key.Binding
	Enter    key.Binding
	Space    key.Binding
	Create   key.Binding
	Log      key.Binding
	// GapBelow / GapAbove (o / O) log into the gap below / above the
	// selected entry, like vim's open-line.
	GapBelow key.Binding
	GapAbove key.Binding
	Edit     key.Binding
	Delete   key.Binding
	Undo     key.Binding
	Refresh  key.Binding
	Tab      key.Binding
	Help     key.Binding
	Quit     key.Binding

	// Filter (/) opens the list's filter line; ClearFilter (esc) is only
	// for the help line, enabled while a filter is applied.
	Filter      key.Binding
	ClearFilter key.Binding
}

func defaultKeys() keyMap {
	return keyMap{
		Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Top:      key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "first")),
		Bottom:   key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "last")),
		HalfDown: key.NewBinding(key.WithKeys("ctrl+d", "pgdown"), key.WithHelp("ctrl+d", "half page down")),
		HalfUp:   key.NewBinding(key.WithKeys("ctrl+u", "pgup"), key.WithHelp("ctrl+u", "half page up")),
		NextDay:  key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "next day")),
		PrevDay:  key.NewBinding(key.WithKeys("["), key.WithHelp("[", "day start / previous day")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "resume/stop")),
		Space:    key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "pause/resume")),
		Create:   key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "new entry")),
		Log:      key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "log")), // Toggl's manual-mode key
		GapBelow: key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "log gap below")),
		GapAbove: key.NewBinding(key.WithKeys("O"), key.WithHelp("O", "log gap above")),
		Edit:     key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Delete:   key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Undo:     key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "undo delete")),
		Refresh:  key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch panel")),
		Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),

		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter"), key.WithDisabled()),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Space, k.Create, k.Log, k.Enter, k.Edit, k.Delete, k.Help, k.Filter, k.ClearFilter}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Tab},
		{k.Top, k.Bottom, k.HalfDown, k.HalfUp, k.NextDay, k.PrevDay},
		{k.Space, k.Create, k.Log, k.Enter},
		{k.GapBelow, k.GapAbove},
		{k.Edit, k.Delete, k.Undo, k.Refresh},
		{k.Filter, k.ClearFilter},
		{k.Help, k.Quit},
	}
}
