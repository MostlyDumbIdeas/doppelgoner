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

type Panel int

const (
	PanelGroups Panel = iota
	PanelFiles
	PanelPreview
)

const (
	minGroupPanelWidth   = 22
	minFilePanelWidth    = 30
	minPreviewPanelWidth = 25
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
	fileActions      map[string]scan.FileAction
	viewport         viewport.Model
	width            int
	height           int
	screen           Screen
	screenBeforeHelp Screen
	confirmButton    int
	executing        bool
	execProgress     scan.ExecutionProgress
	execErrors       []scan.ExecutionError
	execErrorPaths   map[string]bool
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

	focusedPanel      Panel
	groupViewport     viewport.Model
	fileViewport      viewport.Model
	previewViewport   viewport.Model
	groupPanelWidth   int
	filePanelWidth    int
	previewPanelWidth int
	previewPath       string
	previewContent    string
	previewRequestID  uint64
	groupScrollOffset int
	fileScrollOffset  int

	searchMode     bool
	searchQuery    string
	filteredGroups []int
	searchActive   bool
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

type previewLoadedMsg struct {
	path      string
	info      *PreviewInfo
	err       error
	requestID uint64
}

func NewModel(result *scan.ScanResult, cfg *config.Config) Model {
	highContrast := cfg.HighContrast || os.Getenv("NO_COLOR") != ""

	homeDir, _ := os.UserHomeDir()

	m := Model{
		phase:          scan.PhaseComplete,
		groups:         result.Groups,
		totalSize:      result.TotalSize,
		reclaimable:    result.Reclaimable,
		cursor:         0,
		fileCursor:     0,
		fileActions:    make(map[string]scan.FileAction),
		screen:         ScreenGroups,
		highContrast:   highContrast,
		styles:         NewStyles(highContrast),
		keys:           DefaultKeyMap(),
		help:           help.New(),
		trasher:        trash.NewTrasher(),
		homeDir:        homeDir,
		clipboard:      newRealClipboard(),
		scanErrors:     result.Errors,
		focusedPanel:   PanelGroups,
		previewContent: "No file selected",
	}

	if len(result.Groups) == 0 {
		return m
	}

	for _, g := range result.Groups {
		for _, f := range g.Files {
			m.fileActions[f.Path] = scan.ActionKeep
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

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 4
		footerHeight := 3
		contentHeight := m.height - headerHeight - footerHeight
		if contentHeight < 1 {
			contentHeight = 1
		}

		m.calculatePanelWidths()

		if !m.ready {
			m.viewport = viewport.New(m.width, contentHeight)
			m.viewport.YPosition = headerHeight

			m.groupViewport = viewport.New(m.groupPanelWidth-2, contentHeight)
			m.fileViewport = viewport.New(m.filePanelWidth-2, contentHeight)
			m.previewViewport = viewport.New(m.previewPanelWidth-2, contentHeight)

			m.ready = true
		} else {
			m.viewport.Width = m.width
			m.viewport.Height = contentHeight

			m.groupViewport.Width = m.groupPanelWidth - 2
			m.groupViewport.Height = contentHeight
			m.fileViewport.Width = m.filePanelWidth - 2
			m.fileViewport.Height = contentHeight
			m.previewViewport.Width = m.previewPanelWidth - 2
			m.previewViewport.Height = contentHeight
		}

		m.help.Width = m.width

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
			if m.execErrorPaths == nil {
				m.execErrorPaths = make(map[string]bool)
			}
			m.execErrorPaths[msg.path] = true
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

	case previewLoadedMsg:
		if msg.requestID == m.previewRequestID && msg.path == m.previewPath {
			if msg.err != nil {
				m.previewContent = "Error: " + msg.err.Error()
			} else if msg.info != nil {
				m.previewContent = m.formatPreview(msg.info)
			}
		}
	}

	return m, tea.Batch(cmds...)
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
	case key.Matches(msg, m.keys.Expand):
		return m.continueAfterExecution()
	}
	return nil
}

func (m *Model) continueAfterExecution() tea.Cmd {
	processedPaths := make(map[string]bool)
	for _, item := range m.execFileQueue {
		if _, hasError := m.execErrorPaths[item.path]; !hasError {
			processedPaths[item.path] = true
		}
	}

	var remainingGroups []scan.DuplicateGroup
	for _, g := range m.groups {
		var remainingFiles []scan.FileInfo
		for _, f := range g.Files {
			if !processedPaths[f.Path] {
				remainingFiles = append(remainingFiles, f)
			}
		}
		if len(remainingFiles) > 1 {
			remainingGroups = append(remainingGroups, scan.DuplicateGroup{Files: remainingFiles})
		}
	}

	if len(remainingGroups) == 0 {
		return tea.Quit
	}

	m.groups = remainingGroups
	m.cursor = 0
	m.fileCursor = 0
	m.groupScrollOffset = 0
	m.fileScrollOffset = 0
	m.searchMode = false
	m.searchActive = false
	m.searchQuery = ""
	m.filteredGroups = nil
	m.executing = false
	m.execFileQueue = nil
	m.execQueueIdx = 0
	m.execErrors = nil
	m.execErrorPaths = nil
	m.execProgress = scan.ExecutionProgress{}

	for path := range m.fileActions {
		if processedPaths[path] {
			delete(m.fileActions, path)
		}
	}

	m.screen = ScreenGroups
	return m.updatePreviewIfNeeded()
}

func (m *Model) handleGroupsKeys(msg tea.KeyMsg) tea.Cmd {
	if m.searchMode {
		cmd, handled := m.handleSearchKeys(msg)
		if handled {
			return cmd
		}
	}

	if m.searchActive && key.Matches(msg, m.keys.Cancel) {
		m.searchActive = false
		m.searchQuery = ""
		m.filteredGroups = nil
		m.cursor = 0
		m.fileCursor = 0
		m.groupScrollOffset = 0
		m.fileScrollOffset = 0
		return nil
	}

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

	case key.Matches(msg, m.keys.Search):
		m.searchMode = true
		m.searchQuery = ""
		return nil

	case key.Matches(msg, m.keys.NextPanel):
		m.focusNextPanel()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.PrevPanel):
		m.focusPreviousPanel()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Left):
		m.focusPreviousPanel()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Right):
		m.focusNextPanel()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Up):
		m.handlePanelUp()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Down):
		m.handlePanelDown()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.PageUp):
		m.pageUp()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.PageDown):
		m.pageDown()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Home):
		m.cursor = 0
		m.fileCursor = 0
		m.groupScrollOffset = 0
		m.fileScrollOffset = 0
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.End):
		m.cursor = len(m.groups) - 1
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.fileCursor = 0
		m.fileScrollOffset = 0
		m.ensureGroupCursorVisible()
		return m.updatePreviewIfNeeded()

	case key.Matches(msg, m.keys.Expand):
		if m.focusedPanel == PanelGroups && m.cursor < len(m.groups) {
			m.focusedPanel = PanelFiles
			m.fileCursor = 0
			m.fileScrollOffset = 0
			return m.updatePreviewIfNeeded()
		}

	case key.Matches(msg, m.keys.Keep):
		return m.setCurrentFileActionForPanel(scan.ActionKeep)

	case key.Matches(msg, m.keys.Trash):
		return m.toggleCurrentFileActionForPanel(scan.ActionTrash)

	case key.Matches(msg, m.keys.Delete):
		return m.toggleCurrentFileActionForPanel(scan.ActionDelete)

	case key.Matches(msg, m.keys.TrashAllGroup):
		m.trashAllInGroup()

	case key.Matches(msg, m.keys.CycleAction):
		return m.cycleCurrentFileActionForPanel()

	case key.Matches(msg, m.keys.ResetGroup):
		m.resetGroupActions()

	case key.Matches(msg, m.keys.CopyPath):
		return m.copyCurrentFilePathForPanel()

	case key.Matches(msg, m.keys.OpenFile):
		return m.openCurrentFileForPanel()

	case key.Matches(msg, m.keys.OpenDir):
		return m.openCurrentFileDirForPanel()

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

//nolint:unparam
func (m *Model) handleSearchKeys(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.Type { //nolint:exhaustive
	case tea.KeyEsc:
		m.searchMode = false
		m.searchQuery = ""
		m.searchActive = false
		m.filteredGroups = nil
		m.cursor = 0
		m.fileCursor = 0
		m.groupScrollOffset = 0
		m.fileScrollOffset = 0
		return nil, true

	case tea.KeyEnter:
		m.searchMode = false
		if len(m.searchQuery) > 0 {
			m.searchActive = true
			m.updateFilteredGroups()
			if len(m.filteredGroups) > 0 {
				m.cursor = 0
				m.fileCursor = 0
				m.groupScrollOffset = 0
				m.fileScrollOffset = 0
			}
		} else {
			m.searchActive = false
			m.filteredGroups = nil
		}
		return nil, true

	case tea.KeyBackspace:
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.updateFilteredGroups()
			m.cursor = 0
			m.fileCursor = 0
			m.groupScrollOffset = 0
		}
		return nil, true

	case tea.KeyRunes:
		m.searchQuery += string(msg.Runes)
		m.updateFilteredGroups()
		m.cursor = 0
		m.fileCursor = 0
		m.groupScrollOffset = 0
		return nil, true

	default:
		return nil, false
	}
}

func (m *Model) updateFilteredGroups() {
	if m.searchQuery == "" {
		m.filteredGroups = nil
		return
	}

	query := strings.ToLower(m.searchQuery)
	m.filteredGroups = nil

	for i, g := range m.groups {
		for _, f := range g.Files {
			if strings.Contains(strings.ToLower(f.Path), query) {
				m.filteredGroups = append(m.filteredGroups, i)
				break
			}
		}
	}
}

func (m *Model) visibleGroups() []scan.DuplicateGroup {
	if !m.searchActive && (!m.searchMode || m.searchQuery == "") {
		return m.groups
	}

	if len(m.filteredGroups) == 0 {
		return nil
	}

	result := make([]scan.DuplicateGroup, len(m.filteredGroups))
	for i, idx := range m.filteredGroups {
		result[i] = m.groups[idx]
	}
	return result
}

func (m *Model) pageUp() {
	pageSize := m.calculatePageSize()
	for i := 0; i < pageSize; i++ {
		m.handlePanelUp()
	}
}

func (m *Model) pageDown() {
	pageSize := m.calculatePageSize()
	for i := 0; i < pageSize; i++ {
		m.handlePanelDown()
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

func (m *Model) currentFile() *scan.FileInfo {
	visible := m.visibleGroups()
	if m.cursor >= len(visible) {
		return nil
	}
	g := visible[m.cursor]
	if m.fileCursor >= len(g.Files) {
		return nil
	}
	return &g.Files[m.fileCursor]
}

func (m *Model) trashAllInGroup() {
	visible := m.visibleGroups()
	if m.cursor >= len(visible) {
		return
	}

	g := visible[m.cursor]
	for i, f := range g.Files {
		if i == 0 {
			m.fileActions[f.Path] = scan.ActionKeep
		} else {
			m.fileActions[f.Path] = scan.ActionTrash
		}
	}
}

func (m *Model) resetGroupActions() {
	visible := m.visibleGroups()
	if m.cursor >= len(visible) {
		return
	}

	g := visible[m.cursor]
	for _, f := range g.Files {
		m.fileActions[f.Path] = scan.ActionKeep
	}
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
			switch m.fileActions[f.Path] { //nolint:exhaustive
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

func (m Model) FocusedPanel() Panel {
	return m.focusedPanel
}

func (m Model) SearchMode() bool {
	return m.searchMode
}

func (m Model) SearchQuery() string {
	return m.searchQuery
}

func (m Model) SearchActive() bool {
	return m.searchActive
}

func (m Model) FilteredGroupCount() int {
	isFiltering := m.searchActive || (m.searchMode && m.searchQuery != "")
	if isFiltering && len(m.filteredGroups) > 0 {
		return len(m.filteredGroups)
	}
	if isFiltering && m.searchQuery != "" {
		return 0
	}
	return len(m.groups)
}

func (m Model) VisibleGroups() []scan.DuplicateGroup {
	return m.visibleGroups()
}

func (p Panel) String() string {
	switch p {
	case PanelGroups:
		return "Groups"
	case PanelFiles:
		return "Files"
	case PanelPreview:
		return "Preview"
	default:
		return "Unknown"
	}
}

func (m *Model) calculatePanelWidths() {
	available := m.width
	minTwoPanel := minGroupPanelWidth + minFilePanelWidth
	minThreePanel := minTwoPanel + minPreviewPanelWidth

	if available < minTwoPanel {
		m.groupPanelWidth = available / 2
		m.filePanelWidth = available - m.groupPanelWidth
		m.previewPanelWidth = 0
		return
	}

	if available < minThreePanel {
		m.groupPanelWidth = minGroupPanelWidth
		m.filePanelWidth = available - m.groupPanelWidth
		m.previewPanelWidth = 0
		return
	}

	m.groupPanelWidth = minGroupPanelWidth
	m.filePanelWidth = minFilePanelWidth
	m.previewPanelWidth = minPreviewPanelWidth

	remaining := available - m.groupPanelWidth - m.filePanelWidth - m.previewPanelWidth
	if remaining > 0 {
		m.groupPanelWidth += remaining * 2 / 9
		m.filePanelWidth += remaining * 4 / 9
		m.previewPanelWidth = available - m.groupPanelWidth - m.filePanelWidth
	}
}

func (m *Model) cycleFocusedPanel() {
	if m.previewPanelWidth > 0 {
		m.focusedPanel = (m.focusedPanel + 1) % 3
	} else {
		m.focusedPanel = (m.focusedPanel + 1) % 2
	}
}

func (m *Model) focusPreviousPanel() {
	if m.previewPanelWidth > 0 {
		m.focusedPanel = (m.focusedPanel + 2) % 3
	} else {
		m.focusedPanel = (m.focusedPanel + 1) % 2
	}
}

func (m *Model) focusNextPanel() {
	m.cycleFocusedPanel()
}

func (m *Model) handlePanelUp() {
	visible := m.visibleGroups()
	switch m.focusedPanel {
	case PanelGroups:
		if m.cursor > 0 {
			m.cursor--
			m.fileCursor = 0
			m.fileScrollOffset = 0
			m.ensureGroupCursorVisible()
		}
	case PanelFiles:
		if m.fileCursor > 0 {
			m.fileCursor--
			m.ensureFileCursorVisible()
		} else if m.cursor > 0 {
			m.cursor--
			m.ensureGroupCursorVisible()
			if m.cursor < len(visible) {
				m.fileCursor = len(visible[m.cursor].Files) - 1
				m.ensureFileCursorVisible()
			}
		}
	case PanelPreview:
		m.previewViewport.ScrollUp(1)
	}
}

func (m *Model) handlePanelDown() {
	visible := m.visibleGroups()
	switch m.focusedPanel {
	case PanelGroups:
		if m.cursor < len(visible)-1 {
			m.cursor++
			m.fileCursor = 0
			m.fileScrollOffset = 0
			m.ensureGroupCursorVisible()
		}
	case PanelFiles:
		if m.cursor < len(visible) {
			g := visible[m.cursor]
			if m.fileCursor < len(g.Files)-1 {
				m.fileCursor++
				m.ensureFileCursorVisible()
			} else if m.cursor < len(visible)-1 {
				m.cursor++
				m.fileCursor = 0
				m.fileScrollOffset = 0
				m.ensureGroupCursorVisible()
			}
		}
	case PanelPreview:
		m.previewViewport.ScrollDown(1)
	}
}

func (m *Model) ensureGroupCursorVisible() {
	contentHeight := m.groupViewport.Height
	if contentHeight < 1 {
		contentHeight = 10
	}

	if m.cursor < m.groupScrollOffset {
		m.groupScrollOffset = m.cursor
	} else if m.cursor >= m.groupScrollOffset+contentHeight {
		m.groupScrollOffset = m.cursor - contentHeight + 1
	}
}

func (m *Model) ensureFileCursorVisible() {
	contentHeight := m.fileViewport.Height
	if contentHeight < 1 {
		contentHeight = 10
	}

	if m.fileCursor < m.fileScrollOffset {
		m.fileScrollOffset = m.fileCursor
	} else if m.fileCursor >= m.fileScrollOffset+contentHeight {
		m.fileScrollOffset = m.fileCursor - contentHeight + 1
	}
}

func (m *Model) setCurrentFileActionForPanel(action scan.FileAction) tea.Cmd {
	f := m.currentFile()
	if f == nil {
		return nil
	}
	m.fileActions[f.Path] = action
	return nil
}

func (m *Model) toggleCurrentFileActionForPanel(action scan.FileAction) tea.Cmd {
	f := m.currentFile()
	if f == nil {
		return nil
	}
	if m.fileActions[f.Path] == action {
		m.fileActions[f.Path] = scan.ActionKeep
	} else {
		m.fileActions[f.Path] = action
	}
	return nil
}

func (m *Model) cycleCurrentFileActionForPanel() tea.Cmd {
	f := m.currentFile()
	if f == nil {
		return nil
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

func (m *Model) getCurrentFilePathForPanel() string {
	f := m.currentFile()
	if f == nil {
		return ""
	}
	return f.Path
}

func (m *Model) copyCurrentFilePathForPanel() tea.Cmd {
	path := m.getCurrentFilePathForPanel()
	if path == "" {
		return nil
	}

	if !m.clipboard.Available() {
		m.statusMsg = "Clipboard not available"
		return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	}

	_ = m.clipboard.Write(path)
	m.statusMsg = "Path copied to clipboard"
	return tea.Tick(statusMessageTimeout, func(time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

func (m *Model) openCurrentFileForPanel() tea.Cmd {
	path := m.getCurrentFilePathForPanel()
	if path == "" {
		return nil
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

func (m *Model) openCurrentFileDirForPanel() tea.Cmd {
	path := m.getCurrentFilePathForPanel()
	if path == "" {
		return nil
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

func (m *Model) updatePreviewIfNeeded() tea.Cmd {
	f := m.currentFile()
	if f == nil {
		m.previewPath = ""
		m.previewContent = "No file selected"
		return nil
	}

	if f.Path == m.previewPath {
		return nil
	}

	m.previewRequestID++
	requestID := m.previewRequestID
	m.previewPath = f.Path
	m.previewContent = "Loading..."

	path := f.Path
	return func() tea.Msg {
		info, err := GeneratePreview(path, 20, 256)
		return previewLoadedMsg{
			path:      path,
			info:      info,
			err:       err,
			requestID: requestID,
		}
	}
}

func (m Model) formatPreview(info *PreviewInfo) string {
	var b strings.Builder

	b.WriteString(m.styles.PreviewLabel.Render("Type: "))
	b.WriteString(m.styles.PreviewValue.Render(info.MimeType))
	b.WriteString("\n")

	b.WriteString(m.styles.PreviewLabel.Render("Size: "))
	b.WriteString(m.styles.PreviewValue.Render(formatBytes(info.Size)))
	b.WriteString("\n")

	b.WriteString(m.styles.PreviewLabel.Render("Modified: "))
	b.WriteString(m.styles.PreviewValue.Render(info.ModTime.Format("2006-01-02 15:04:05")))
	b.WriteString("\n")

	b.WriteString(m.styles.PreviewDivider.Render(strings.Repeat("-", 20)))
	b.WriteString("\n")

	if info.FileType == FileTypeBinary {
		b.WriteString(m.styles.PreviewHex.Render(info.Content))
	} else {
		b.WriteString(info.Content)
	}

	return b.String()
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
