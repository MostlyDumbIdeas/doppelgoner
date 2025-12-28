package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	tea "github.com/charmbracelet/bubbletea"
)

func TestModelInit(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/path/to/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/path/to/file2.txt", Size: 1024, IsSuggestedKeep: false},
				},
			},
		},
		TotalSize:   2048,
		Reclaimable: 1024,
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	if m.cursor != 0 {
		t.Errorf("expected cursor = 0, got %d", m.cursor)
	}

	if m.screen != ScreenGroups {
		t.Errorf("expected screen = ScreenGroups, got %v", m.screen)
	}

	if len(m.groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(m.groups))
	}

	action1 := m.fileActions["/path/to/file1.txt"]
	if action1 != scan.ActionKeep {
		t.Errorf("expected file1 to be ActionKeep, got %v", action1)
	}

	action2 := m.fileActions["/path/to/file2.txt"]
	if action2 != scan.ActionKeep {
		t.Errorf("expected file2 to be ActionKeep (conservative default), got %v", action2)
	}
}

func TestModelUpdate_CursorMovement(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/file1.txt", Size: 2048, IsSuggestedKeep: true},
					{Path: "/b/file2.txt", Size: 2048},
				},
			},
			{
				Size: 4096,
				Files: []scan.FileInfo{
					{Path: "/c/file1.txt", Size: 4096, IsSuggestedKeep: true},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.width = 80
	m.height = 24

	if m.cursor != 0 {
		t.Errorf("expected initial cursor = 0, got %d", m.cursor)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.cursor != 1 {
		t.Errorf("expected cursor = 1 after down, got %d", m.cursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.cursor != 2 {
		t.Errorf("expected cursor = 2 after second down, got %d", m.cursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.cursor != 2 {
		t.Errorf("expected cursor = 2 (at end), got %d", m.cursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = updated.(Model)
	if m.cursor != 1 {
		t.Errorf("expected cursor = 1 after up, got %d", m.cursor)
	}
}

func TestModelUpdate_PanelFocusChange(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.focusedPanel != PanelGroups {
		t.Error("expected initial focus on Groups panel")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.focusedPanel != PanelFiles {
		t.Error("expected focus on Files panel after enter in Groups panel")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.focusedPanel != PanelPreview && m.focusedPanel != PanelGroups {
		t.Error("expected focus to cycle after tab")
	}
}

func TestModelUpdate_ActionToggling(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected file2 to be ActionKeep initially (conservative default), got %v", m.fileActions["/a/file2.txt"])
	}

	m.fileCursor = 1

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionDelete {
		t.Errorf("expected file2 to be ActionDelete after 'd', got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected file2 to be ActionKeep after second 'd', got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionTrash {
		t.Errorf("expected file2 to be ActionTrash after 't', got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected file2 to be ActionKeep after 'K', got %v", m.fileActions["/a/file2.txt"])
	}
}

func TestModelValidateActions(t *testing.T) {
	tests := []struct {
		name     string
		actions  map[string]scan.FileAction
		expected bool
	}{
		{
			name: "valid - one keep per group",
			actions: map[string]scan.FileAction{
				"/a/file1.txt": scan.ActionKeep,
				"/a/file2.txt": scan.ActionTrash,
			},
			expected: true,
		},
		{
			name: "invalid - no keep in group",
			actions: map[string]scan.FileAction{
				"/a/file1.txt": scan.ActionTrash,
				"/a/file2.txt": scan.ActionDelete,
			},
			expected: false,
		},
		{
			name: "valid - multiple keeps",
			actions: map[string]scan.FileAction{
				"/a/file1.txt": scan.ActionKeep,
				"/a/file2.txt": scan.ActionKeep,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &scan.ScanResult{
				Groups: []scan.DuplicateGroup{
					{
						Size: 1024,
						Files: []scan.FileInfo{
							{Path: "/a/file1.txt", Size: 1024},
							{Path: "/a/file2.txt", Size: 1024},
						},
					},
				},
			}

			cfg := config.DefaultConfig()
			m := NewModel(result, cfg)
			m.fileActions = tt.actions

			got := m.ValidateActions()
			if got != tt.expected {
				t.Errorf("ValidateActions() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestModelValidateActions_MultipleGroups(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/file1.txt", Size: 2048},
					{Path: "/b/file2.txt", Size: 2048},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	m.fileActions = map[string]scan.FileAction{
		"/a/file1.txt": scan.ActionKeep,
		"/a/file2.txt": scan.ActionTrash,
		"/b/file1.txt": scan.ActionTrash,
		"/b/file2.txt": scan.ActionDelete,
	}

	if m.ValidateActions() {
		t.Error("expected validation to fail when group 2 has no keep")
	}

	m.fileActions["/b/file1.txt"] = scan.ActionKeep
	if !m.ValidateActions() {
		t.Error("expected validation to pass when all groups have at least one keep")
	}
}

func TestHighContrastMode(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/test.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	cfg.HighContrast = true
	m := NewModel(result, cfg)

	if !m.highContrast {
		t.Error("expected highContrast to be true when config has HighContrast=true")
	}

	if !m.styles.HighContrast {
		t.Error("expected styles.HighContrast to be true")
	}
}

func TestHighContrastModeFromEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/test.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	if !m.highContrast {
		t.Error("expected highContrast to be true when NO_COLOR is set")
	}
}

func TestTrashAllInGroup(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
					{Path: "/a/file3.txt", Size: 1024},
					{Path: "/a/file4.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'T'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected first file to be KEEP after T, got %v", m.fileActions["/a/file1.txt"])
	}
	if m.fileActions["/a/file2.txt"] != scan.ActionTrash {
		t.Errorf("expected file2 to be TRASH after T, got %v", m.fileActions["/a/file2.txt"])
	}
	if m.fileActions["/a/file3.txt"] != scan.ActionTrash {
		t.Errorf("expected file3 to be TRASH after T, got %v", m.fileActions["/a/file3.txt"])
	}
	if m.fileActions["/a/file4.txt"] != scan.ActionTrash {
		t.Errorf("expected file4 to be TRASH after T, got %v", m.fileActions["/a/file4.txt"])
	}
}

func TestCountActions(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
					{Path: "/a/file3.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	m.fileActions = map[string]scan.FileAction{
		"/a/file1.txt": scan.ActionKeep,
		"/a/file2.txt": scan.ActionTrash,
		"/a/file3.txt": scan.ActionDelete,
	}

	trashCount, deleteCount, trashBytes, deleteBytes := m.countActions()

	if trashCount != 1 {
		t.Errorf("expected trashCount = 1, got %d", trashCount)
	}
	if deleteCount != 1 {
		t.Errorf("expected deleteCount = 1, got %d", deleteCount)
	}
	if trashBytes != 1024 {
		t.Errorf("expected trashBytes = 1024, got %d", trashBytes)
	}
	if deleteBytes != 1024 {
		t.Errorf("expected deleteBytes = 1024, got %d", deleteBytes)
	}
}

func TestScreenTransitions(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.screen != ScreenGroups {
		t.Errorf("expected initial screen = ScreenGroups, got %v", m.screen)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)
	if m.screen != ScreenHelp {
		t.Errorf("expected screen = ScreenHelp after ?, got %v", m.screen)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)
	if m.screen != ScreenGroups {
		t.Errorf("expected screen = ScreenGroups after closing help, got %v", m.screen)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)
	if m.screen != ScreenConfirm {
		t.Errorf("expected screen = ScreenConfirm after 'a', got %v", m.screen)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.screen != ScreenGroups {
		t.Errorf("expected screen = ScreenGroups after cancel, got %v", m.screen)
	}
}

func TestWindowResize(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/test.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	if m.ready {
		t.Error("expected ready = false before window size")
	}

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = updated.(Model)

	if !m.ready {
		t.Error("expected ready = true after window size")
	}
	if m.width != 120 {
		t.Errorf("expected width = 120, got %d", m.width)
	}
	if m.height != 40 {
		t.Errorf("expected height = 40, got %d", m.height)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{100, "100 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1048576, "1.0 MiB"},
		{1073741824, "1.0 GiB"},
		{1099511627776, "1.0 TiB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := formatBytes(tt.input)
			if got != tt.expected {
				t.Errorf("formatBytes(%d) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestShortenPathWithCache(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{},
	}
	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	path := m.shortenPathWithCache("/some/absolute/path")
	if path != "/some/absolute/path" {
		t.Errorf("non-home path should be unchanged, got %q", path)
	}

	if m.homeDir != "" {
		homePath := m.shortenPathWithCache(m.homeDir + "/test/file.txt")
		if homePath != "~/test/file.txt" {
			t.Errorf("home path should be shortened, got %q", homePath)
		}

		exactHome := m.shortenPathWithCache(m.homeDir)
		if exactHome != "~" {
			t.Errorf("exact home should be ~, got %q", exactHome)
		}
	}
}

func TestEmptyResult(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	if len(m.groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(m.groups))
	}

	if !m.validateActions() {
		t.Error("expected empty result to validate")
	}
}

func TestFileCursorNavigation(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, ModTime: time.Now()},
					{Path: "/a/file2.txt", Size: 1024, ModTime: time.Now()},
					{Path: "/a/file3.txt", Size: 1024, ModTime: time.Now()},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.fileCursor != 0 {
		t.Errorf("expected fileCursor = 0 after focus Files panel, got %d", m.fileCursor)
	}
	if m.focusedPanel != PanelFiles {
		t.Errorf("expected focusedPanel = PanelFiles, got %v", m.focusedPanel)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.fileCursor != 1 {
		t.Errorf("expected fileCursor = 1 after down, got %d", m.fileCursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.fileCursor != 2 {
		t.Errorf("expected fileCursor = 2 after second down, got %d", m.fileCursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.fileCursor != 2 {
		t.Errorf("expected fileCursor = 2 (at end), got %d", m.fileCursor)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = updated.(Model)
	if m.fileCursor != 1 {
		t.Errorf("expected fileCursor = 1 after up, got %d", m.fileCursor)
	}
}

func TestGettersExposed(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/test.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	if m.Cursor() != 0 {
		t.Errorf("Cursor() = %d, want 0", m.Cursor())
	}

	if m.FileCursor() != 0 {
		t.Errorf("FileCursor() = %d, want 0", m.FileCursor())
	}

	if len(m.Groups()) != 1 {
		t.Errorf("len(Groups()) = %d, want 1", len(m.Groups()))
	}

	if m.Screen() != ScreenGroups {
		t.Errorf("Screen() = %v, want ScreenGroups", m.Screen())
	}

	action := m.GetFileAction("/test.txt")
	if action != scan.ActionKeep {
		t.Errorf("GetFileAction() = %v, want ActionKeep (conservative default)", action)
	}
}

func TestScreenExecutingState(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file2.txt"] = scan.ActionTrash

	m.startExecution()

	if m.screen != ScreenExecuting {
		t.Errorf("expected screen = ScreenExecuting, got %v", m.screen)
	}

	if !m.executing {
		t.Error("expected executing = true")
	}

	if m.execProgress.Total != 1 {
		t.Errorf("expected Total = 1 (only non-keep file), got %d", m.execProgress.Total)
	}
}

func TestEmptyGroupsNavigation(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	if m.cursor != 0 {
		t.Errorf("cursor should stay at 0 for empty groups, got %d", m.cursor)
	}

	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)
	if m.screen != ScreenHelp {
		t.Errorf("should be able to open help with empty groups, got %v", m.screen)
	}

	_ = cmd
}

func TestConfirmDialogLeftRight(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.screen = ScreenConfirm
	m.confirmButton = 0

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = updated.(Model)
	if m.confirmButton != 1 {
		t.Errorf("expected confirmButton = 1 after left, got %d", m.confirmButton)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	if m.confirmButton != 0 {
		t.Errorf("expected confirmButton = 0 after right, got %d", m.confirmButton)
	}
}

func TestApplyBlockedShowsStatus(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file1.txt"] = scan.ActionTrash
	m.fileActions["/a/file2.txt"] = scan.ActionTrash

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)

	if m.screen != ScreenGroups {
		t.Errorf("should stay on ScreenGroups when validation fails, got %v", m.screen)
	}

	if m.statusMsg == "" {
		t.Error("expected statusMsg to be set when Apply is blocked")
	}

	if cmd == nil {
		t.Error("expected a command to clear status message")
	}
}

func TestCalculatePageSize(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{},
	}
	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	pageSize := m.calculatePageSize()
	if pageSize != 10 {
		t.Errorf("expected default pageSize = 10 when viewport not ready, got %d", pageSize)
	}

	m.viewport.Height = 30
	pageSize = m.calculatePageSize()
	if pageSize != 10 {
		t.Errorf("expected pageSize = 10 for height 30, got %d", pageSize)
	}

	m.viewport.Height = 6
	pageSize = m.calculatePageSize()
	if pageSize != 2 {
		t.Errorf("expected pageSize = 2 for height 6, got %d", pageSize)
	}

	m.viewport.Height = 2
	pageSize = m.calculatePageSize()
	if pageSize < 1 {
		t.Errorf("pageSize should be at least 1, got %d", pageSize)
	}
}

func TestScreenBeforeHelpRename(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/test.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.screen = ScreenGroups

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)

	if m.screenBeforeHelp != ScreenGroups {
		t.Errorf("expected screenBeforeHelp = ScreenGroups, got %v", m.screenBeforeHelp)
	}

	if m.screen != ScreenHelp {
		t.Errorf("expected screen = ScreenHelp, got %v", m.screen)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)

	if m.screen != ScreenGroups {
		t.Errorf("expected screen = ScreenGroups after closing help, got %v", m.screen)
	}
}

type mockTrasher struct {
	supported   bool
	trashCalled bool
	trashErr    error
}

type mockClipboard struct {
	available   bool
	writeCalled bool
	writtenText string
	writeErr    error
}

func (c *mockClipboard) Available() bool {
	return c.available
}

func (c *mockClipboard) Write(text string) error {
	c.writeCalled = true
	c.writtenText = text
	return c.writeErr
}

func (m *mockTrasher) Trash(path string) (string, error) {
	m.trashCalled = true
	return "/trash/" + path, m.trashErr
}

func (m *mockTrasher) Supported() bool {
	return m.supported
}

func TestTrasherSupportedCheck(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)

	m.fileActions["/a/file2.txt"] = scan.ActionTrash

	mock := &mockTrasher{supported: false}
	m.trasher = mock

	m.startExecution()

	if m.execProgress.Total != 1 {
		t.Errorf("expected 1 file to process, got %d", m.execProgress.Total)
	}
}

func TestFileOpResultMsg(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
					{Path: "/a/file3.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file2.txt"] = scan.ActionTrash
	m.fileActions["/a/file3.txt"] = scan.ActionDelete

	m.startExecution()

	if m.execProgress.Total != 2 {
		t.Errorf("expected 2 files to process, got %d", m.execProgress.Total)
	}

	updated, cmd := m.Update(fileOpResultMsg{
		path:       "/a/file2.txt",
		action:     scan.ActionTrash,
		size:       1024,
		err:        nil,
		wasTrashOp: true,
	})
	m = updated.(Model)

	if m.execProgress.Completed != 1 {
		t.Errorf("expected Completed = 1, got %d", m.execProgress.Completed)
	}
	if m.execProgress.Trashed != 1 {
		t.Errorf("expected Trashed = 1, got %d", m.execProgress.Trashed)
	}
	if m.execProgress.TrashedBytes != 1024 {
		t.Errorf("expected TrashedBytes = 1024, got %d", m.execProgress.TrashedBytes)
	}
	if m.execQueueIdx != 1 {
		t.Errorf("expected execQueueIdx = 1, got %d", m.execQueueIdx)
	}
	if m.screen != ScreenExecuting {
		t.Errorf("expected screen = ScreenExecuting, got %v", m.screen)
	}
	if cmd == nil {
		t.Error("expected cmd to be non-nil (to process next file)")
	}

	updated, cmd = m.Update(fileOpResultMsg{
		path:       "/a/file3.txt",
		action:     scan.ActionDelete,
		size:       1024,
		err:        nil,
		wasTrashOp: false,
	})
	m = updated.(Model)

	if m.execProgress.Completed != 2 {
		t.Errorf("expected Completed = 2, got %d", m.execProgress.Completed)
	}
	if m.execProgress.Deleted != 1 {
		t.Errorf("expected Deleted = 1, got %d", m.execProgress.Deleted)
	}
	if m.execProgress.DeletedBytes != 1024 {
		t.Errorf("expected DeletedBytes = 1024, got %d", m.execProgress.DeletedBytes)
	}
	if m.screen != ScreenComplete {
		t.Errorf("expected screen = ScreenComplete after last file, got %v", m.screen)
	}
	if m.executing {
		t.Error("expected executing = false after completion")
	}
	if cmd != nil {
		t.Error("expected cmd to be nil after all files processed")
	}
}

func TestFileOpResultMsgWithError(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.startExecution()

	testErr := &testError{msg: "permission denied"}
	updated, _ := m.Update(fileOpResultMsg{
		path:       "/a/file2.txt",
		action:     scan.ActionTrash,
		size:       1024,
		err:        testErr,
		wasTrashOp: true,
	})
	m = updated.(Model)

	if m.execProgress.Errors != 1 {
		t.Errorf("expected Errors = 1, got %d", m.execProgress.Errors)
	}
	if m.execProgress.Trashed != 0 {
		t.Errorf("expected Trashed = 0 on error, got %d", m.execProgress.Trashed)
	}
	if len(m.execErrors) != 1 {
		t.Errorf("expected 1 exec error, got %d", len(m.execErrors))
	}
	if m.execErrors[0].Path != "/a/file2.txt" {
		t.Errorf("expected error path = /a/file2.txt, got %s", m.execErrors[0].Path)
	}
	if m.execErrors[0].Action != scan.ActionTrash {
		t.Errorf("expected error action = ActionTrash, got %v", m.execErrors[0].Action)
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestEmptyExecQueue(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024, IsSuggestedKeep: true},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file1.txt"] = scan.ActionKeep
	m.fileActions["/a/file2.txt"] = scan.ActionKeep

	cmd := m.startExecution()

	if cmd != nil {
		t.Error("expected nil cmd when no files to process")
	}
	if m.screen != ScreenComplete {
		t.Errorf("expected screen = ScreenComplete, got %v", m.screen)
	}
	if m.executing {
		t.Error("expected executing = false")
	}
}

func TestCycleCurrentFileAction(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileCursor = 1

	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected initial action = ActionKeep, got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionTrash {
		t.Errorf("expected action = ActionTrash after first cycle, got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionDelete {
		t.Errorf("expected action = ActionDelete after second cycle, got %v", m.fileActions["/a/file2.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)
	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected action = ActionKeep after third cycle, got %v", m.fileActions["/a/file2.txt"])
	}
}

func TestCycleActionWorksWithoutExpand(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected initial action = ActionKeep, got %v", m.fileActions["/a/file1.txt"])
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionTrash {
		t.Errorf("cycle should work without expand, expected ActionTrash, got %v", m.fileActions["/a/file1.txt"])
	}
}

func TestResetGroupActions(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
					{Path: "/a/file3.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file1.txt"] = scan.ActionDelete
	m.fileActions["/a/file2.txt"] = scan.ActionTrash
	m.fileActions["/a/file3.txt"] = scan.ActionTrash

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected file1 to be ActionKeep after reset, got %v", m.fileActions["/a/file1.txt"])
	}
	if m.fileActions["/a/file2.txt"] != scan.ActionKeep {
		t.Errorf("expected file2 to be ActionKeep after reset, got %v", m.fileActions["/a/file2.txt"])
	}
	if m.fileActions["/a/file3.txt"] != scan.ActionKeep {
		t.Errorf("expected file3 to be ActionKeep after reset, got %v", m.fileActions["/a/file3.txt"])
	}
}

func TestCycleFromKeep(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	m.fileActions["/a/file1.txt"] = scan.ActionKeep
	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected initial action = ActionKeep, got %v", m.fileActions["/a/file1.txt"])
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)
	if m.fileActions["/a/file1.txt"] != scan.ActionTrash {
		t.Errorf("expected action = ActionTrash after cycling from Keep, got %v", m.fileActions["/a/file1.txt"])
	}
}

func TestClipboardCopySuccess(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	mock := &mockClipboard{available: true}
	m.clipboard = mock

	m.fileCursor = 0

	cmd := m.copyCurrentFilePathForPanel()

	if !mock.writeCalled {
		t.Error("expected clipboard.Write to be called")
	}
	if mock.writtenText != "/a/file1.txt" {
		t.Errorf("expected written text = /a/file1.txt, got %q", mock.writtenText)
	}
	if m.statusMsg != "Path copied to clipboard" {
		t.Errorf("expected status message, got %q", m.statusMsg)
	}
	if cmd == nil {
		t.Error("expected cmd for clearing status")
	}
}

func TestClipboardNotAvailable(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	mock := &mockClipboard{available: false}
	m.clipboard = mock

	m.fileCursor = 0

	cmd := m.copyCurrentFilePathForPanel()

	if mock.writeCalled {
		t.Error("expected clipboard.Write NOT to be called when unavailable")
	}
	if m.statusMsg != "Clipboard not available" {
		t.Errorf("expected 'Clipboard not available' status, got %q", m.statusMsg)
	}
	if cmd == nil {
		t.Error("expected cmd for clearing status")
	}
}

func TestActionsWorkFromAnyPanel(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected initial action = ActionKeep, got %v", m.fileActions["/a/file1.txt"])
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionTrash {
		t.Errorf("expected action = ActionTrash after cycle, got %v", m.fileActions["/a/file1.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionKeep {
		t.Errorf("expected action = ActionKeep after K, got %v", m.fileActions["/a/file1.txt"])
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = updated.(Model)

	if m.fileActions["/a/file1.txt"] != scan.ActionTrash {
		t.Errorf("expected action = ActionTrash after t, got %v", m.fileActions["/a/file1.txt"])
	}
}

func TestGetCurrentFilePath(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024, IsSuggestedKeep: true},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	path := m.getCurrentFilePathForPanel()
	if path != "/a/file1.txt" {
		t.Errorf("expected /a/file1.txt (first file of first group), got %q", path)
	}

	m.fileCursor = 1
	path = m.getCurrentFilePathForPanel()
	if path != "/a/file2.txt" {
		t.Errorf("expected /a/file2.txt, got %q", path)
	}
}

func TestGetCurrentFilePathEdgeCases(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	path := m.getCurrentFilePathForPanel()
	if path != "" {
		t.Errorf("expected empty path for empty groups, got %q", path)
	}
}

func TestOpenFileNonExistent(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/nonexistent/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	cmd := m.openCurrentFileForPanel()
	if cmd == nil {
		t.Error("expected cmd for status message")
	}
	if m.statusMsg != "File no longer exists" {
		t.Errorf("expected 'File no longer exists' status, got %q", m.statusMsg)
	}

	m.statusMsg = ""

	cmd = m.openCurrentFileDirForPanel()
	if cmd == nil {
		t.Error("expected cmd for status message for dir")
	}
	if m.statusMsg != "Directory no longer exists" {
		t.Errorf("expected 'Directory no longer exists' status, got %q", m.statusMsg)
	}
}

func TestCopyPathWorksWithFile(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	mock := &mockClipboard{available: true}
	m.clipboard = mock

	cmd := m.copyCurrentFilePathForPanel()
	if cmd == nil {
		t.Error("expected cmd for status message")
	}
	if m.statusMsg != "Path copied to clipboard" {
		t.Errorf("expected 'Path copied to clipboard' status, got %q", m.statusMsg)
	}
	if mock.writtenText != "/a/file1.txt" {
		t.Errorf("expected written path = /a/file1.txt, got %q", mock.writtenText)
	}
}

func TestNewKeyBindingsExist(t *testing.T) {
	km := DefaultKeyMap()

	if len(km.CycleAction.Keys()) == 0 {
		t.Error("CycleAction key binding not set")
	}
	if len(km.ResetGroup.Keys()) == 0 {
		t.Error("ResetGroup key binding not set")
	}
	if len(km.CopyPath.Keys()) == 0 {
		t.Error("CopyPath key binding not set")
	}
	if len(km.OpenFile.Keys()) == 0 {
		t.Error("OpenFile key binding not set")
	}
	if len(km.OpenDir.Keys()) == 0 {
		t.Error("OpenDir key binding not set")
	}
}

func TestShortHelpIncludesCycleAction(t *testing.T) {
	km := DefaultKeyMap()
	shortHelp := km.ShortHelp()

	found := false
	for _, binding := range shortHelp {
		if binding.Help().Key == "c" {
			found = true
			break
		}
	}

	if !found {
		t.Error("CycleAction not found in ShortHelp")
	}
}

func TestFullHelpIncludesNewKeys(t *testing.T) {
	km := DefaultKeyMap()
	fullHelp := km.FullHelp()

	hasFileOpsSection := false
	hasPanelKeys := false
	for _, section := range fullHelp {
		for _, binding := range section {
			key := binding.Help().Key
			if key == "Y" || key == "o" || key == "O" {
				hasFileOpsSection = true
			}
			if key == "tab" {
				hasPanelKeys = true
			}
		}
	}

	if !hasFileOpsSection {
		t.Error("File operations keys not found in FullHelp")
	}
	if !hasPanelKeys {
		t.Error("Panel navigation keys not found in FullHelp")
	}
}

func TestGroupPanelScrolling(t *testing.T) {
	var groups []scan.DuplicateGroup
	for i := 0; i < 20; i++ {
		groups = append(groups, scan.DuplicateGroup{
			Size: int64(1024 * (i + 1)),
			Files: []scan.FileInfo{
				{Path: "/a/file" + string(rune('A'+i)) + "1.txt", Size: int64(1024 * (i + 1))},
				{Path: "/a/file" + string(rune('A'+i)) + "2.txt", Size: int64(1024 * (i + 1))},
			},
		})
	}

	result := &scan.ScanResult{Groups: groups}
	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.width = 120
	m.height = 24

	m.groupViewport.Height = 5

	if m.groupScrollOffset != 0 {
		t.Errorf("expected initial groupScrollOffset = 0, got %d", m.groupScrollOffset)
	}

	for i := 0; i < 6; i++ {
		m.handlePanelDown()
	}

	if m.cursor != 6 {
		t.Errorf("expected cursor = 6 after 6 downs, got %d", m.cursor)
	}

	if m.groupScrollOffset < 1 {
		t.Errorf("expected groupScrollOffset > 0 after scrolling past visible area, got %d", m.groupScrollOffset)
	}

	if m.cursor < m.groupScrollOffset || m.cursor >= m.groupScrollOffset+5 {
		t.Errorf("cursor %d is not visible with scrollOffset %d and height 5", m.cursor, m.groupScrollOffset)
	}

	for i := 0; i < 6; i++ {
		m.handlePanelUp()
	}

	if m.cursor != 0 {
		t.Errorf("expected cursor = 0 after 6 ups, got %d", m.cursor)
	}

	if m.groupScrollOffset != 0 {
		t.Errorf("expected groupScrollOffset = 0 after scrolling back to top, got %d", m.groupScrollOffset)
	}
}

func TestFilePanelScrolling(t *testing.T) {
	var files []scan.FileInfo
	for i := 0; i < 15; i++ {
		files = append(files, scan.FileInfo{
			Path: "/a/file" + string(rune('A'+i)) + ".txt",
			Size: 1024,
		})
	}

	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{Size: 1024, Files: files},
		},
	}
	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.width = 120
	m.height = 24

	m.fileViewport.Height = 5
	m.focusedPanel = PanelFiles

	if m.fileScrollOffset != 0 {
		t.Errorf("expected initial fileScrollOffset = 0, got %d", m.fileScrollOffset)
	}

	for i := 0; i < 6; i++ {
		m.handlePanelDown()
	}

	if m.fileCursor != 6 {
		t.Errorf("expected fileCursor = 6 after 6 downs, got %d", m.fileCursor)
	}

	if m.fileScrollOffset < 1 {
		t.Errorf("expected fileScrollOffset > 0 after scrolling past visible area, got %d", m.fileScrollOffset)
	}

	if m.fileCursor < m.fileScrollOffset || m.fileCursor >= m.fileScrollOffset+5 {
		t.Errorf("fileCursor %d is not visible with scrollOffset %d and height 5", m.fileCursor, m.fileScrollOffset)
	}

	for i := 0; i < 6; i++ {
		m.handlePanelUp()
	}

	if m.fileCursor != 0 {
		t.Errorf("expected fileCursor = 0 after 6 ups, got %d", m.fileCursor)
	}

	if m.fileScrollOffset != 0 {
		t.Errorf("expected fileScrollOffset = 0 after scrolling back to top, got %d", m.fileScrollOffset)
	}
}

func TestScrollOffsetResetOnGroupChange(t *testing.T) {
	var files1, files2 []scan.FileInfo
	for i := 0; i < 10; i++ {
		files1 = append(files1, scan.FileInfo{Path: "/a/file" + string(rune('A'+i)) + ".txt", Size: 1024})
		files2 = append(files2, scan.FileInfo{Path: "/b/file" + string(rune('A'+i)) + ".txt", Size: 2048})
	}

	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{Size: 1024, Files: files1},
			{Size: 2048, Files: files2},
		},
	}
	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.fileViewport.Height = 5
	m.focusedPanel = PanelFiles

	for i := 0; i < 6; i++ {
		m.handlePanelDown()
	}

	if m.fileScrollOffset == 0 {
		t.Error("expected fileScrollOffset to be non-zero after scrolling down")
	}

	m.focusedPanel = PanelGroups
	m.handlePanelDown()

	if m.cursor != 1 {
		t.Errorf("expected cursor = 1 after moving to next group, got %d", m.cursor)
	}

	if m.fileScrollOffset != 0 {
		t.Errorf("expected fileScrollOffset to reset to 0 when changing groups, got %d", m.fileScrollOffset)
	}

	if m.fileCursor != 0 {
		t.Errorf("expected fileCursor to reset to 0 when changing groups, got %d", m.fileCursor)
	}
}

func TestSearchModeActivation(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/doc1.pdf", Size: 2048},
					{Path: "/b/doc2.pdf", Size: 2048},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	if m.SearchMode() {
		t.Error("expected search mode to be false initially")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	if !m.SearchMode() {
		t.Error("expected search mode to be true after pressing /")
	}
	if m.SearchQuery() != "" {
		t.Errorf("expected empty search query, got %q", m.SearchQuery())
	}
}

func TestSearchModeTyping(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/doc1.pdf", Size: 2048},
					{Path: "/b/doc2.pdf", Size: 2048},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	if m.SearchQuery() != "doc" {
		t.Errorf("expected search query 'doc', got %q", m.SearchQuery())
	}
}

func TestSearchModeBackspace(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	if m.SearchQuery() != "abc" {
		t.Errorf("expected search query 'abc', got %q", m.SearchQuery())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = updated.(Model)

	if m.SearchQuery() != "ab" {
		t.Errorf("expected search query 'ab' after backspace, got %q", m.SearchQuery())
	}
}

func TestSearchModeEscape(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/doc1.pdf", Size: 2048},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)

	if m.SearchMode() {
		t.Error("expected search mode to be false after escape")
	}
	if m.SearchQuery() != "" {
		t.Errorf("expected empty search query after escape, got %q", m.SearchQuery())
	}
	if m.SearchActive() {
		t.Error("expected search active to be false after escape")
	}
	if m.FilteredGroupCount() != 2 {
		t.Errorf("expected all 2 groups visible after escape, got %d", m.FilteredGroupCount())
	}
}

func TestSearchModeEnter(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/doc1.pdf", Size: 2048},
					{Path: "/b/doc2.pdf", Size: 2048},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.SearchMode() {
		t.Error("expected search mode to be false after enter")
	}
	if !m.SearchActive() {
		t.Error("expected search active to be true after enter with query")
	}
	if m.SearchQuery() != "doc" {
		t.Errorf("expected search query 'doc' to be preserved, got %q", m.SearchQuery())
	}
	if m.FilteredGroupCount() != 1 {
		t.Errorf("expected 1 filtered group (matching 'doc'), got %d", m.FilteredGroupCount())
	}
}

func TestSearchFiltering(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/downloads/photo1.jpg", Size: 1024},
					{Path: "/downloads/photo2.jpg", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/documents/report.pdf", Size: 2048},
					{Path: "/backup/report.pdf", Size: 2048},
				},
			},
			{
				Size: 4096,
				Files: []scan.FileInfo{
					{Path: "/downloads/video.mp4", Size: 4096},
					{Path: "/backup/video.mp4", Size: 4096},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.FilteredGroupCount() != 2 {
		t.Errorf("expected 2 groups matching 'download', got %d", m.FilteredGroupCount())
	}

	visible := m.VisibleGroups()
	if len(visible) != 2 {
		t.Errorf("expected 2 visible groups, got %d", len(visible))
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/Downloads/Photo.JPG", Size: 1024},
					{Path: "/downloads/photo.jpg", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.FilteredGroupCount() != 1 {
		t.Errorf("expected 1 group matching 'jpg' (case insensitive), got %d", m.FilteredGroupCount())
	}
}

func TestSearchNoMatches(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
					{Path: "/a/file2.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	visible := m.VisibleGroups()
	if len(visible) != 0 {
		t.Errorf("expected 0 visible groups for non-matching query, got %d", len(visible))
	}
}

func TestSearchNavigationOnFilteredResults(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/txt1.txt", Size: 1024},
					{Path: "/a/txt2.txt", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/b/pdf1.pdf", Size: 2048},
					{Path: "/b/pdf2.pdf", Size: 2048},
				},
			},
			{
				Size: 3072,
				Files: []scan.FileInfo{
					{Path: "/c/txt3.txt", Size: 3072},
					{Path: "/c/txt4.txt", Size: 3072},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.width = 120
	m.height = 24

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.FilteredGroupCount() != 2 {
		t.Errorf("expected 2 filtered groups, got %d", m.FilteredGroupCount())
	}
	if m.Cursor() != 0 {
		t.Errorf("expected cursor at 0, got %d", m.Cursor())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	if m.Cursor() != 1 {
		t.Errorf("expected cursor at 1 after down, got %d", m.Cursor())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	if m.Cursor() != 1 {
		t.Errorf("expected cursor to stay at 1 (last filtered group), got %d", m.Cursor())
	}
}

func TestSearchKeyBindingExists(t *testing.T) {
	km := DefaultKeyMap()

	if len(km.Search.Keys()) == 0 {
		t.Error("Search key binding not set")
	}
	if km.Search.Help().Key != "/" {
		t.Errorf("expected Search key to be /, got %q", km.Search.Help().Key)
	}
}

func TestSearchRealTimeFiltering(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/downloads/photo1.jpg", Size: 1024},
					{Path: "/downloads/photo2.jpg", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/documents/report.pdf", Size: 2048},
					{Path: "/backup/report.pdf", Size: 2048},
				},
			},
			{
				Size: 4096,
				Files: []scan.FileInfo{
					{Path: "/downloads/video.mp4", Size: 4096},
					{Path: "/backup/video.mp4", Size: 4096},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	if !m.SearchMode() {
		t.Error("expected to still be in search mode")
	}
	if m.SearchActive() {
		t.Error("expected search active to be false before enter")
	}

	visible := m.VisibleGroups()
	if len(visible) != 1 {
		t.Errorf("expected 1 visible group during real-time search (query 'doc'), got %d", len(visible))
	}

	if m.FilteredGroupCount() != 1 {
		t.Errorf("expected filtered count of 1, got %d", m.FilteredGroupCount())
	}
}

func TestRenderPanelConsistentHeight(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/a/file1.txt", Size: 1024},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true
	m.width = 120
	m.height = 24

	m.calculatePanelWidths()

	contentHeight := 15
	m.groupViewport.Height = contentHeight
	m.fileViewport.Height = contentHeight
	m.previewViewport.Height = contentHeight

	shortContent := "Line 1\nLine 2\nLine 3"
	longContent := ""
	for i := 0; i < 30; i++ {
		if i > 0 {
			longContent += "\n"
		}
		longContent += "Line " + string(rune('0'+i%10))
	}
	contentWithTrailingNewline := "Line 1\nLine 2\nLine 3\n"

	panel1 := m.renderPanel("Panel1", shortContent, m.groupPanelWidth, contentHeight, false)
	panel2 := m.renderPanel("Panel2", longContent, m.filePanelWidth, contentHeight, false)
	panel3 := m.renderPanel("Panel3", contentWithTrailingNewline, m.previewPanelWidth, contentHeight, false)

	lines1 := strings.Split(panel1, "\n")
	lines2 := strings.Split(panel2, "\n")
	lines3 := strings.Split(panel3, "\n")

	expectedHeight := contentHeight + 2
	if len(lines1) != expectedHeight {
		t.Errorf("panel1 has %d lines, expected %d", len(lines1), expectedHeight)
	}
	if len(lines2) != expectedHeight {
		t.Errorf("panel2 has %d lines, expected %d", len(lines2), expectedHeight)
	}
	if len(lines3) != expectedHeight {
		t.Errorf("panel3 has %d lines, expected %d", len(lines3), expectedHeight)
	}

	if len(lines1) != len(lines2) || len(lines2) != len(lines3) {
		t.Errorf("panels have inconsistent heights: %d, %d, %d", len(lines1), len(lines2), len(lines3))
	}
}

func TestSearchNavigationWhileTyping(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/downloads/photo1.jpg", Size: 1024},
					{Path: "/downloads/photo2.jpg", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/downloads/doc1.pdf", Size: 2048},
					{Path: "/downloads/doc2.pdf", Size: 2048},
				},
			},
			{
				Size: 4096,
				Files: []scan.FileInfo{
					{Path: "/downloads/video.mp4", Size: 4096},
					{Path: "/downloads/video2.mp4", Size: 4096},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)

	if m.Cursor() != 0 {
		t.Errorf("expected cursor at 0, got %d", m.Cursor())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)

	if m.Cursor() != 1 {
		t.Errorf("expected cursor at 1 after down key while typing, got %d", m.Cursor())
	}

	if !m.SearchMode() {
		t.Error("expected to still be in search mode after navigation")
	}

	if m.SearchQuery() != "do" {
		t.Errorf("expected search query to be 'do', got %q", m.SearchQuery())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = updated.(Model)

	if m.Cursor() != 0 {
		t.Errorf("expected cursor at 0 after up key while typing, got %d", m.Cursor())
	}

	if !m.SearchMode() {
		t.Error("expected to still be in search mode after up navigation")
	}
}

func TestSearchEscapeAfterEnter(t *testing.T) {
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/downloads/photo1.jpg", Size: 1024},
					{Path: "/downloads/photo2.jpg", Size: 1024},
				},
			},
			{
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/documents/doc1.pdf", Size: 2048},
					{Path: "/documents/doc2.pdf", Size: 2048},
				},
			},
			{
				Size: 4096,
				Files: []scan.FileInfo{
					{Path: "/backup/video.mp4", Size: 4096},
					{Path: "/backup/video2.mp4", Size: 4096},
				},
			},
		},
	}

	cfg := config.DefaultConfig()
	m := NewModel(result, cfg)
	m.ready = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.SearchMode() {
		t.Error("expected search mode to be false after enter")
	}
	if !m.SearchActive() {
		t.Error("expected search active to be true after enter")
	}
	if m.FilteredGroupCount() != 1 {
		t.Errorf("expected 1 filtered group, got %d", m.FilteredGroupCount())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)

	if m.SearchActive() {
		t.Error("expected search active to be false after escape")
	}
	if m.SearchQuery() != "" {
		t.Errorf("expected search query to be empty after escape, got %q", m.SearchQuery())
	}
	if m.FilteredGroupCount() != 3 {
		t.Errorf("expected all 3 groups visible after escape, got %d", m.FilteredGroupCount())
	}

	visible := m.VisibleGroups()
	if len(visible) != 3 {
		t.Errorf("expected 3 visible groups after clearing filter, got %d", len(visible))
	}
}
