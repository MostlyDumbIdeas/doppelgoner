package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

var _ help.KeyMap = KeyMap{}

type KeyMap struct {
	Up            key.Binding
	Down          key.Binding
	Left          key.Binding
	Right         key.Binding
	Expand        key.Binding
	Keep          key.Binding
	Trash         key.Binding
	Delete        key.Binding
	TrashAllGroup key.Binding
	CycleAction   key.Binding
	ResetGroup    key.Binding
	CopyPath      key.Binding
	OpenFile      key.Binding
	OpenDir       key.Binding
	Apply         key.Binding
	Confirm       key.Binding
	Cancel        key.Binding
	Help          key.Binding
	Quit          key.Binding
	NextPanel     key.Binding
	PrevPanel     key.Binding
	PageUp        key.Binding
	PageDown      key.Binding
	Home          key.Binding
	End           key.Binding
	Search        key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("k/up", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("j/down", "move down"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("h/left", "move left"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("l/right", "move right"),
		),
		Expand: key.NewBinding(
			key.WithKeys("enter", " "),
			key.WithHelp("enter/space", "focus files panel"),
		),
		Keep: key.NewBinding(
			key.WithKeys("K"),
			key.WithHelp("K", "mark as keep"),
		),
		Trash: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "toggle trash"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "toggle delete"),
		),
		TrashAllGroup: key.NewBinding(
			key.WithKeys("T"),
			key.WithHelp("T", "select all (trash dupes)"),
		),
		CycleAction: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "cycle keep/trash/delete"),
		),
		ResetGroup: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "deselect all (keep all)"),
		),
		CopyPath: key.NewBinding(
			key.WithKeys("Y"),
			key.WithHelp("Y", "copy path"),
		),
		OpenFile: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "open file"),
		),
		OpenDir: key.NewBinding(
			key.WithKeys("O"),
			key.WithHelp("O", "open directory"),
		),
		Apply: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "apply actions"),
		),
		Confirm: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y", "confirm"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("n", "N", "esc"),
			key.WithHelp("n/esc", "cancel"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		NextPanel: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next panel"),
		),
		PrevPanel: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev panel"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+u"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+d"),
			key.WithHelp("pgdn", "page down"),
		),
		Home: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("home/g", "go to top"),
		),
		End: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("end/G", "go to bottom"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search groups"),
		),
	}
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.NextPanel, k.Trash, k.CycleAction, k.Apply, k.Help, k.Quit}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right, k.PageUp, k.PageDown, k.Home, k.End},
		{k.NextPanel, k.PrevPanel, k.Expand, k.Search},
		{k.Keep, k.Trash, k.Delete, k.CycleAction, k.TrashAllGroup, k.ResetGroup},
		{k.CopyPath, k.OpenFile, k.OpenDir},
		{k.Apply, k.Help, k.Quit},
	}
}
