package ui

import (
	"os"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	"github.com/charmbracelet/lipgloss"
)

type Styles struct {
	Title           lipgloss.Style
	Subtitle        lipgloss.Style
	GroupHeader     lipgloss.Style
	GroupSelected   lipgloss.Style
	FileKeep        lipgloss.Style
	FileTrash       lipgloss.Style
	FileDelete      lipgloss.Style
	FileSuggested   lipgloss.Style
	FilePath        lipgloss.Style
	FileSize        lipgloss.Style
	FileDate        lipgloss.Style
	StatusBar       lipgloss.Style
	HelpKey         lipgloss.Style
	HelpDesc        lipgloss.Style
	ProgressBar     lipgloss.Style
	ProgressFill    lipgloss.Style
	ProgressEmpty   lipgloss.Style
	Error           lipgloss.Style
	Warning         lipgloss.Style
	Success         lipgloss.Style
	Muted           lipgloss.Style
	Border          lipgloss.Style
	DialogBox       lipgloss.Style
	DialogButton    lipgloss.Style
	DialogButtonSel lipgloss.Style
	Cursor          lipgloss.Style
	HighContrast    bool

	PanelBorder        lipgloss.Style
	PanelBorderFocused lipgloss.Style
	PanelTitle         lipgloss.Style
	PanelTitleFocused  lipgloss.Style
	FileSelected       lipgloss.Style
	PreviewLabel       lipgloss.Style
	PreviewValue       lipgloss.Style
	PreviewDivider     lipgloss.Style
	PreviewHex         lipgloss.Style
	SearchInput        lipgloss.Style
	SearchPrompt       lipgloss.Style
	SearchNoMatch      lipgloss.Style
}

func NewStyles(highContrast bool) *Styles {
	s := &Styles{HighContrast: highContrast}

	if highContrast || os.Getenv("NO_COLOR") != "" {
		s.initHighContrastStyles()
	} else {
		s.initColorStyles()
	}

	return s
}

func (s *Styles) initColorStyles() {
	green := lipgloss.Color("42")
	yellow := lipgloss.Color("214")
	red := lipgloss.Color("196")
	blue := lipgloss.Color("39")
	cyan := lipgloss.Color("51")
	gray := lipgloss.Color("240")
	white := lipgloss.Color("255")
	darkGray := lipgloss.Color("236")

	s.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(cyan).
		MarginBottom(1)

	s.Subtitle = lipgloss.NewStyle().
		Foreground(gray)

	s.GroupHeader = lipgloss.NewStyle().
		Bold(true).
		Foreground(white).
		Background(darkGray).
		Padding(0, 1)

	s.GroupSelected = lipgloss.NewStyle().
		Bold(true).
		Foreground(white).
		Background(blue).
		Padding(0, 1)

	s.FileKeep = lipgloss.NewStyle().
		Foreground(green).
		Bold(true)

	s.FileTrash = lipgloss.NewStyle().
		Foreground(yellow).
		Bold(true)

	s.FileDelete = lipgloss.NewStyle().
		Foreground(red).
		Bold(true)

	s.FileSuggested = lipgloss.NewStyle().
		Foreground(green)

	s.FilePath = lipgloss.NewStyle().
		Foreground(white)

	s.FileSize = lipgloss.NewStyle().
		Foreground(gray)

	s.FileDate = lipgloss.NewStyle().
		Foreground(gray)

	s.StatusBar = lipgloss.NewStyle().
		Foreground(gray).
		Background(darkGray).
		Padding(0, 1)

	s.HelpKey = lipgloss.NewStyle().
		Foreground(cyan).
		Bold(true)

	s.HelpDesc = lipgloss.NewStyle().
		Foreground(gray)

	s.ProgressBar = lipgloss.NewStyle().
		Foreground(gray)

	s.ProgressFill = lipgloss.NewStyle().
		Foreground(green)

	s.ProgressEmpty = lipgloss.NewStyle().
		Foreground(darkGray)

	s.Error = lipgloss.NewStyle().
		Foreground(red).
		Bold(true)

	s.Warning = lipgloss.NewStyle().
		Foreground(yellow).
		Bold(true)

	s.Success = lipgloss.NewStyle().
		Foreground(green).
		Bold(true)

	s.Muted = lipgloss.NewStyle().
		Foreground(gray)

	s.Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(gray).
		Padding(1)

	s.DialogBox = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(cyan).
		Padding(1, 2).
		Align(lipgloss.Center)

	s.DialogButton = lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(1).
		Background(gray).
		Foreground(white)

	s.DialogButtonSel = lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(1).
		Background(blue).
		Foreground(white).
		Bold(true)

	s.Cursor = lipgloss.NewStyle().
		Foreground(cyan).
		Bold(true)

	s.PanelBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(gray)

	s.PanelBorderFocused = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(cyan)

	s.PanelTitle = lipgloss.NewStyle().
		Foreground(gray).
		Bold(true).
		Padding(0, 1)

	s.PanelTitleFocused = lipgloss.NewStyle().
		Foreground(cyan).
		Bold(true).
		Padding(0, 1)

	s.FileSelected = lipgloss.NewStyle().
		Background(blue).
		Foreground(white)

	s.PreviewLabel = lipgloss.NewStyle().
		Foreground(gray).
		Bold(true)

	s.PreviewValue = lipgloss.NewStyle().
		Foreground(white)

	s.PreviewDivider = lipgloss.NewStyle().
		Foreground(gray)

	s.PreviewHex = lipgloss.NewStyle().
		Foreground(gray)

	s.SearchInput = lipgloss.NewStyle().
		Foreground(white).
		Background(darkGray).
		Padding(0, 1)

	s.SearchPrompt = lipgloss.NewStyle().
		Foreground(cyan).
		Bold(true)

	s.SearchNoMatch = lipgloss.NewStyle().
		Foreground(yellow).
		Italic(true)
}

func (s *Styles) initHighContrastStyles() {
	s.Title = lipgloss.NewStyle().
		Bold(true).
		MarginBottom(1)

	s.Subtitle = lipgloss.NewStyle()

	s.GroupHeader = lipgloss.NewStyle().
		Bold(true).
		Padding(0, 1)

	s.GroupSelected = lipgloss.NewStyle().
		Bold(true).
		Reverse(true).
		Padding(0, 1)

	s.FileKeep = lipgloss.NewStyle().
		Bold(true)

	s.FileTrash = lipgloss.NewStyle().
		Italic(true)

	s.FileDelete = lipgloss.NewStyle().
		Bold(true).
		Underline(true)

	s.FileSuggested = lipgloss.NewStyle()

	s.FilePath = lipgloss.NewStyle()

	s.FileSize = lipgloss.NewStyle()

	s.FileDate = lipgloss.NewStyle()

	s.StatusBar = lipgloss.NewStyle().
		Reverse(true).
		Padding(0, 1)

	s.HelpKey = lipgloss.NewStyle().
		Bold(true)

	s.HelpDesc = lipgloss.NewStyle()

	s.ProgressBar = lipgloss.NewStyle()

	s.ProgressFill = lipgloss.NewStyle()

	s.ProgressEmpty = lipgloss.NewStyle()

	s.Error = lipgloss.NewStyle().
		Bold(true).
		Underline(true)

	s.Warning = lipgloss.NewStyle().
		Bold(true)

	s.Success = lipgloss.NewStyle().
		Bold(true)

	s.Muted = lipgloss.NewStyle()

	s.Border = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		Padding(1)

	s.DialogBox = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		Padding(1, 2).
		Align(lipgloss.Center)

	s.DialogButton = lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(1)

	s.DialogButtonSel = lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(1).
		Reverse(true).
		Bold(true)

	s.Cursor = lipgloss.NewStyle().
		Bold(true)

	s.PanelBorder = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder())

	s.PanelBorderFocused = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		Bold(true)

	s.PanelTitle = lipgloss.NewStyle().
		Bold(true).
		Padding(0, 1)

	s.PanelTitleFocused = lipgloss.NewStyle().
		Bold(true).
		Reverse(true).
		Padding(0, 1)

	s.FileSelected = lipgloss.NewStyle().
		Reverse(true)

	s.PreviewLabel = lipgloss.NewStyle().
		Bold(true)

	s.PreviewValue = lipgloss.NewStyle()

	s.PreviewDivider = lipgloss.NewStyle()

	s.PreviewHex = lipgloss.NewStyle()

	s.SearchInput = lipgloss.NewStyle().
		Reverse(true).
		Padding(0, 1)

	s.SearchPrompt = lipgloss.NewStyle().
		Bold(true)

	s.SearchNoMatch = lipgloss.NewStyle().
		Italic(true)
}

func (s *Styles) ActionStyle(action scan.FileAction) lipgloss.Style {
	switch action {
	case scan.ActionKeep:
		return s.FileKeep
	case scan.ActionTrash:
		return s.FileTrash
	case scan.ActionDelete:
		return s.FileDelete
	default:
		return s.FilePath
	}
}

func (s *Styles) ActionPrefix(action scan.FileAction) string {
	if s.HighContrast {
		switch action {
		case scan.ActionKeep:
			return "[KEEP]  "
		case scan.ActionTrash:
			return "[TRASH] "
		case scan.ActionDelete:
			return "[DEL]   "
		default:
			return "        "
		}
	}

	switch action {
	case scan.ActionKeep:
		return "  [K] "
	case scan.ActionTrash:
		return "  [T] "
	case scan.ActionDelete:
		return "  [D] "
	default:
		return "      "
	}
}
