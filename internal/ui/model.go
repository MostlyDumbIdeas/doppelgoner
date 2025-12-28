package ui

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/hash"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/logging"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/trash"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/dustin/go-humanize"
	"github.com/pkg/browser"
	"golang.design/x/clipboard"
)

type Screen int

const (
	ScreenGroups Screen = iota
	ScreenConfirm
	ScreenExecuting
	ScreenComplete
	ScreenHelp
)

type ClipboardWriter interface {
	Available() bool
	Write(text string) error
}

type realClipboard struct {
	available bool
}

func newRealClipboard() *realClipboard {
	err := clipboard.Init()
	return &realClipboard{available: err == nil}
}

func (c *realClipboard) Available() bool {
	return c.available
}

func (c *realClipboard) Write(text string) error {
	clipboard.Write(clipboard.FmtText, []byte(text))
	return nil
}

const statusMessageTimeout = 3 * time.Second

type Model struct {
	phase            scan.ScanPhase
	groups           []scan.DuplicateGroup
	totalSize        int64
	reclaimable      int64
	cursor           int
	fileCursor       int
	expanded         map[int]bool
	fileActions      map[string]scan.FileAction
	viewport         viewport.Model
	viewportContent  string
	width            int
	height           int
	screen           Screen
	screenBeforeHelp Screen
	confirmButton    int
	executing        bool
	execProgress     scan.ExecutionProgress
	execErrors       []scan.ExecutionError
	execFileQueue    []execQueueItem
	execQueueIdx     int
	highContrast     bool
	ready            bool
	styles           *Styles
	keys             KeyMap
	help             help.Model
	trasher          trash.Trasher
	homeDir          string
	statusMsg        string
	clipboard        ClipboardWriter
	scanErrors       []scan.ScanError
}

type execQueueItem struct {
	path   string
	size   int64
	action scan.FileAction
}

type execProgressMsg scan.ExecutionProgress
type execCompleteMsg struct {
	errors []scan.ExecutionError
}
type fileOpResultMsg struct {
	path       string
	action     scan.FileAction
	size       int64
	err        error
	wasTrashOp bool
}
type clearStatusMsg struct{}

func NewModel(result *scan.ScanResult, cfg *config.Config) Model {
	highContrast := cfg.HighContrast || os.Getenv("NO_COLOR") != ""

	homeDir, _ := os.UserHomeDir()

	m := Model{
		phase:        scan.PhaseComplete,
		groups:       result.Groups,
		totalSize:    result.TotalSize,
		reclaimable:  result.Reclaimable,
		cursor:       0,
		fileCursor:   0,
		expanded:     make(map[int]bool),
		fileActions:  make(map[string]scan.FileAction),
		screen:       ScreenGroups,
		highContrast: highContrast,
		styles:       NewStyles(highContrast),
		keys:         DefaultKeyMap(),
		help:         help.New(),
		trasher:      trash.NewTrasher(),
		homeDir:      homeDir,
		clipboard:    newRealClipboard(),
		scanErrors:   result.Errors,
	}

	if len(result.Groups) == 0 {
		return m
	}

	for i, g := range result.Groups {
		m.expanded[i] = false
		for _, f := range g.Files {
			if f.IsSuggestedKeep {
				m.fileActions[f.Path] = scan.ActionKeep
			} else {
				m.fileActions[f.Path] = scan.ActionTrash
			}
		}
	}

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		cmd := m.handleKeyMsg(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		m.updateViewportContent()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 4
		footerHeight := 3
		contentHeight := m.height - headerHeight - footerHeight
		if contentHeight < 1 {
			contentHeight = 1
		}

		if !m.ready {
			m.viewport = viewport.New(m.width, contentHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
		} else {
			m.viewport.Width = m.width
			m.viewport.Height = contentHeight
		}

		m.help.Width = m.width
		m.updateViewportContent()

	case execProgressMsg:
		m.execProgress = scan.ExecutionProgress(msg)

	case fileOpResultMsg:
		m.execProgress.Completed++
		if msg.err != nil {
			m.execProgress.Errors++
			m.execErrors = append(m.execErrors, scan.ExecutionError{
				Path:     msg.path,
				Action:   msg.action,
				Category: hash.CategorizeError(msg.err),
				Err:      msg.err,
				Time:     time.Now(),
			})
		} else {
			if msg.wasTrashOp {
				m.execProgress.Trashed++
				m.execProgress.TrashedBytes += msg.size
			} else {
				m.execProgress.Deleted++
				m.execProgress.DeletedBytes += msg.size
			}
		}
		m.execQueueIdx++
		if m.execQueueIdx >= len(m.execFileQueue) {
			m.executing = false
			m.screen = ScreenComplete
			return m, nil
		}
		return m, m.processNextFile()

	case execCompleteMsg:
		m.execErrors = msg.errors
		m.executing = false
		m.screen = ScreenComplete

	case clearStatusMsg:
		m.statusMsg = ""
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updateViewportContent() {
	if !m.ready || m.screen != ScreenGroups {
		return
	}
	content := m.renderGroupList()
	if content != m.viewportContent {
		cursorLine := m.calculateCursorLine()
		m.viewportContent = content
		m.viewport.SetContent(content)
		m.ensureCursorVisible(cursorLine)
	}
}

func (m *Model) calculateCursorLine() int {
	line := 0
	for i := 0; i < m.cursor && i < len(m.groups); i++ {
		line++
		if m.expanded[i] {
			line += len(m.groups[i].Files)
		}
	}
	if m.cursor < len(m.groups) {
		line++
		if m.expanded[m.cursor] {
			line += m.fileCursor
		}
	}
	return line
}

func (m *Model) ensureCursorVisible(cursorLine int) {
	if cursorLine < m.viewport.YOffset {
		m.viewport.SetYOffset(cursorLine)
	} else if cursorLine >= m.viewport.YOffset+m.viewport.Height {
		m.viewport.SetYOffset(cursorLine - m.viewport.Height + 1)
	}
}

func (m *Model) handleKeyMsg(msg tea.KeyMsg) tea.Cmd {
	switch m.screen {
	case ScreenGroups:
		return m.handleGroupsKeys(msg)
	case ScreenHelp:
		return m.handleHelpKeys(msg)
	case ScreenConfirm:
		return m.handleConfirmKeys(msg)
	case ScreenComplete:
		return m.handleCompleteKeys(msg)
	case ScreenExecuting:
		return nil
	}
	return nil
}

func (m *Model) handleHelpKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.Help), key.Matches(msg, m.keys.Quit), key.Matches(msg, m.keys.Cancel):
		m.screen = m.screenBeforeHelp
	}
	return nil
}

func (m *Model) handleConfirmKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.Cancel):
		m.screen = ScreenGroups

	case key.Matches(msg, m.keys.Confirm):
		return m.startExecution()

	case key.Matches(msg, m.keys.Up), key.Matches(msg, m.keys.Down),
		key.Matches(msg, m.keys.Left), key.Matches(msg, m.keys.Right):
		m.confirmButton = 1 - m.confirmButton

	case key.Matches(msg, m.keys.Expand):
		if m.confirmButton == 0 {
			return m.startExecution()
		}
		m.screen = ScreenGroups
	}
	return nil
}

func (m *Model) handleCompleteKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.Quit), key.Matches(msg, m.keys.Cancel):
		return tea.Quit
	}
	return nil
}

func (m *Model) handleGroupsKeys(msg tea.KeyMsg) tea.Cmd {
	if len(m.groups) == 0 {
		switch {
		case key.Matches(msg, m.keys.Quit):
			return tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.screenBeforeHelp = m.screen
			m.screen = ScreenHelp
		}
		return nil
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		return tea.Quit

	case key.Matches(msg, m.keys.Help):
		m.screenBeforeHelp = m.screen
		m.screen = ScreenHelp

	case key.Matches(msg, m.keys.Up):
		m.moveCursorUp()

	case key.Matches(msg, m.keys.Down):
		m.moveCursorDown()

	case key.Matches(msg, m.keys.PageUp):
		m.pageUp()

	case key.Matches(msg, m.keys.PageDown):
		m.pageDown()

	case key.Matches(msg, m.keys.Home):
		m.cursor = 0
		m.fileCursor = 0

	case key.Matches(msg, m.keys.End):
		m.cursor = len(m.groups) - 1
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.fileCursor = 0

	case key.Matches(msg, m.keys.Expand):
		if m.cursor < len(m.groups) {
			m.expanded[m.cursor] = !m.expanded[m.cursor]
			m.fileCursor = 0
		}

	case key.Matches(msg, m.keys.NextFile):
		m.nextFile()

	case key.Matches(msg, m.keys.PrevFile):
		m.prevFile()

	case key.Matches(msg, m.keys.Keep):
		return m.setCurrentFileAction(scan.ActionKeep)

	case key.Matches(msg, m.keys.Trash):
		return m.toggleCurrentFileAction(scan.ActionTrash)

	case key.Matches(msg, m.keys.Delete):
		return m.toggleCurrentFileAction(scan.ActionDelete)

	case key.Matches(msg, m.keys.TrashAllGroup):
		m.trashAllInGroup()

	case key.Matches(msg, m.keys.CycleAction):
		return m.cycleCurrentFileAction()

	case key.Matches(msg, m.keys.ResetGroup):
		m.resetGroupActions()

	case key.Matches(msg, m.keys.CopyPath):
		return m.copyCurrentFilePath()

	case key.Matches(msg, m.keys.OpenFile):
		return m.openCurrentFile()

	case key.Matches(msg, m.keys.OpenDir):
		return m.openCurrentFileDir()

	case key.Matches(msg, m.keys.Apply):
		if m.validateActions() {
			m.screen = ScreenConfirm
			m.confirmButton = 0
		} else {
			m.statusMsg = "Each group must have at least one file marked as KEEP"
			return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
				return clearStatusMsg{}
			})
		}
	}
	return nil
}

func (m *Model) moveCursorUp() {
	if m.expanded[m.cursor] && m.fileCursor > 0 {
		m.fileCursor--
		return
	}

	if m.cursor > 0 {
		m.cursor--
		if m.expanded[m.cursor] {
			m.fileCursor = len(m.groups[m.cursor].Files) - 1
		} else {
			m.fileCursor = 0
		}
	}
}

func (m *Model) moveCursorDown() {
	if m.cursor >= len(m.groups) {
		return
	}

	if m.expanded[m.cursor] && m.fileCursor < len(m.groups[m.cursor].Files)-1 {
		m.fileCursor++
		return
	}

	if m.cursor < len(m.groups)-1 {
		m.cursor++
		m.fileCursor = 0
	}
}

func (m *Model) pageUp() {
	pageSize := m.calculatePageSize()
	for i := 0; i < pageSize; i++ {
		m.moveCursorUp()
	}
}

func (m *Model) pageDown() {
	pageSize := m.calculatePageSize()
	for i := 0; i < pageSize; i++ {
		m.moveCursorDown()
	}
}

func (m *Model) calculatePageSize() int {
	if m.viewport.Height <= 0 {
		return 10
	}
	pageSize := m.viewport.Height / 3
	if pageSize < 1 {
		pageSize = 1
	}
	return pageSize
}

func (m *Model) nextFile() {
	if m.cursor >= len(m.groups) {
		return
	}

	if !m.expanded[m.cursor] {
		m.expanded[m.cursor] = true
		m.fileCursor = 0
		return
	}

	if m.fileCursor < len(m.groups[m.cursor].Files)-1 {
		m.fileCursor++
	}
}

func (m *Model) prevFile() {
	if m.cursor >= len(m.groups) {
		return
	}

	if !m.expanded[m.cursor] {
		return
	}

	if m.fileCursor > 0 {
		m.fileCursor--
	}
}

func (m *Model) currentFile() *scan.FileInfo {
	if m.cursor >= len(m.groups) || !m.expanded[m.cursor] {
		return nil
	}
	g := m.groups[m.cursor]
	if m.fileCursor >= len(g.Files) {
		return nil
	}
	return &g.Files[m.fileCursor]
}

func (m *Model) setCurrentFileAction(action scan.FileAction) tea.Cmd {
	f := m.currentFile()
	if f == nil {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}
	m.fileActions[f.Path] = action
	return nil
}

func (m *Model) toggleCurrentFileAction(action scan.FileAction) tea.Cmd {
	f := m.currentFile()
	if f == nil {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}
	if m.fileActions[f.Path] == action {
		m.fileActions[f.Path] = scan.ActionKeep
	} else {
		m.fileActions[f.Path] = action
	}
	return nil
}

func (m *Model) trashAllInGroup() {
	if m.cursor >= len(m.groups) {
		return
	}

	g := m.groups[m.cursor]
	for _, f := range g.Files {
		if m.fileActions[f.Path] != scan.ActionKeep {
			m.fileActions[f.Path] = scan.ActionTrash
		}
	}
}

func (m *Model) resetGroupActions() {
	if m.cursor >= len(m.groups) {
		return
	}

	g := m.groups[m.cursor]
	for _, f := range g.Files {
		if f.IsSuggestedKeep {
			m.fileActions[f.Path] = scan.ActionKeep
		} else {
			m.fileActions[f.Path] = scan.ActionTrash
		}
	}
}

func (m *Model) cycleCurrentFileAction() tea.Cmd {
	f := m.currentFile()
	if f == nil {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}
	current := m.fileActions[f.Path]
	switch current {
	case scan.ActionKeep:
		m.fileActions[f.Path] = scan.ActionTrash
	case scan.ActionTrash:
		m.fileActions[f.Path] = scan.ActionDelete
	case scan.ActionDelete:
		m.fileActions[f.Path] = scan.ActionKeep
	}
	return nil
}

func (m *Model) getCurrentFilePath() string {
	f := m.currentFile()
	if f == nil {
		return ""
	}
	return f.Path
}

func (m *Model) copyCurrentFilePath() tea.Cmd {
	path := m.getCurrentFilePath()
	if path == "" {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	if !m.clipboard.Available() {
		m.statusMsg = "Clipboard not available"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	m.clipboard.Write(path)
	m.statusMsg = "Path copied to clipboard"
	return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

func (m *Model) openCurrentFile() tea.Cmd {
	path := m.getCurrentFilePath()
	if path == "" {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		m.statusMsg = "File no longer exists"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	err := browser.OpenFile(path)
	if err != nil {
		m.statusMsg = "Failed to open file: " + err.Error()
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}
	return nil
}

func (m *Model) openCurrentFileDir() tea.Cmd {
	path := m.getCurrentFilePath()
	if path == "" {
		m.statusMsg = "Expand group to modify files"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		m.statusMsg = "Directory no longer exists"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	err := browser.OpenFile(dir)
	if err != nil {
		m.statusMsg = "Failed to open directory: " + err.Error()
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}
	return nil
}

func (m *Model) validateActions() bool {
	for _, g := range m.groups {
		hasKeep := false
		for _, f := range g.Files {
			if m.fileActions[f.Path] == scan.ActionKeep {
				hasKeep = true
				break
			}
		}
		if !hasKeep {
			return false
		}
	}
	return true
}

func (m *Model) countActions() (trashCount, deleteCount int, trashBytes, deleteBytes int64) {
	for _, g := range m.groups {
		for _, f := range g.Files {
			switch m.fileActions[f.Path] {
			case scan.ActionTrash:
				trashCount++
				trashBytes += f.Size
			case scan.ActionDelete:
				deleteCount++
				deleteBytes += f.Size
			}
		}
	}
	return
}

func (m *Model) startExecution() tea.Cmd {
	m.executing = true
	m.screen = ScreenExecuting
	m.execErrors = nil
	m.execFileQueue = nil
	m.execQueueIdx = 0
	m.execProgress = scan.ExecutionProgress{}

	for _, g := range m.groups {
		for _, f := range g.Files {
			action := m.fileActions[f.Path]
			if action == scan.ActionKeep {
				continue
			}
			m.execFileQueue = append(m.execFileQueue, execQueueItem{
				path:   f.Path,
				size:   f.Size,
				action: action,
			})
		}
	}

	m.execProgress.Total = len(m.execFileQueue)
	m.execProgress.TotalBytes = m.countTotalActionBytes()

	if len(m.execFileQueue) == 0 {
		m.executing = false
		m.screen = ScreenComplete
		return nil
	}

	return m.processNextFile()
}

func (m *Model) processNextFile() tea.Cmd {
	if m.execQueueIdx >= len(m.execFileQueue) {
		return nil
	}

	item := m.execFileQueue[m.execQueueIdx]
	m.execProgress.Current = m.shortenPathWithCache(item.path)

	trasher := m.trasher

	return func() tea.Msg {
		var err error
		wasTrashOp := false
		switch item.action {
		case scan.ActionKeep:
		case scan.ActionTrash:
			if !trasher.Supported() {
				err = os.Remove(item.path)
			} else {
				_, err = trasher.Trash(item.path)
				wasTrashOp = true
			}
		case scan.ActionDelete:
			err = os.Remove(item.path)
		}

		logging.LogDeletion(item.path, item.action.String(), item.size, err)

		return fileOpResultMsg{
			path:       item.path,
			action:     item.action,
			size:       item.size,
			err:        err,
			wasTrashOp: wasTrashOp,
		}
	}
}

func (m *Model) countTotalActionBytes() int64 {
	var total int64
	for _, g := range m.groups {
		for _, f := range g.Files {
			if m.fileActions[f.Path] != scan.ActionKeep {
				total += f.Size
			}
		}
	}
	return total
}

func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	switch m.screen {
	case ScreenGroups:
		return m.viewGroups()
	case ScreenHelp:
		return m.viewHelp()
	case ScreenConfirm:
		return m.viewConfirm()
	case ScreenExecuting:
		return m.viewExecuting()
	case ScreenComplete:
		return m.viewComplete()
	}
	return m.viewGroups()
}

func (m Model) GetFileAction(path string) scan.FileAction {
	return m.fileActions[path]
}

func (m Model) IsExpanded(groupIdx int) bool {
	return m.expanded[groupIdx]
}

func (m Model) Cursor() int {
	return m.cursor
}

func (m Model) FileCursor() int {
	return m.fileCursor
}

func (m Model) Groups() []scan.DuplicateGroup {
	return m.groups
}

func (m Model) Screen() Screen {
	return m.screen
}

func (m *Model) SetScreen(s Screen) {
	m.screen = s
}

func (m Model) ValidateActions() bool {
	return m.validateActions()
}

func (m Model) shortenPathWithCache(path string) string {
	if m.homeDir == "" {
		return path
	}
	if path == m.homeDir {
		return "~"
	}
	homeWithSep := m.homeDir + string(filepath.Separator)
	if strings.HasPrefix(path, homeWithSep) {
		return "~" + path[len(m.homeDir):]
	}
	return path
}

func formatBytes(b int64) string {
	return humanize.IBytes(uint64(b))
}
