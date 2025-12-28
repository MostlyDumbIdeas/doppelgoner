// Package ui implements the terminal user interface for doppelgoner.
//
// # Scan Error Display Design
//
// Scan errors are displayed in two locations:
//   - Groups screen: Error count is shown in the subtitle bar (e.g., "| 5 scan errors")
//     This provides visibility without cluttering the main file selection interface.
//   - Complete screen: Full error details are shown in a scrollable list after execution,
//     allowing users to review what failed without interrupting the workflow.
//
// This design was chosen because:
//  1. Most scan errors are permission issues that don't affect the user's ability to work
//     with the duplicates that were successfully found.
//  2. Showing a full error list in the main groups view would reduce screen space for
//     the primary task of selecting files.
//  3. Users can still see errors exist via the count and review them after completing
//     their file operations.
package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewGroups() string {
	var b strings.Builder

	title := m.styles.Title.Render("doppelgoner - Duplicate File Finder")
	b.WriteString(title)
	b.WriteString("\n")

	subtitle := fmt.Sprintf("Found %d duplicate groups (%s reclaimable)",
		len(m.groups), formatBytes(m.reclaimable))
	if len(m.scanErrors) > 0 {
		subtitle += fmt.Sprintf(" | %d scan errors", len(m.scanErrors))
	}
	b.WriteString(m.styles.Subtitle.Render(subtitle))
	b.WriteString("\n\n")

	if len(m.groups) == 0 {
		b.WriteString(m.styles.Muted.Render("No duplicates found."))
		b.WriteString("\n")
	} else {
		b.WriteString(m.renderThreePanelLayout())
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())

	return b.String()
}

func (m Model) renderThreePanelLayout() string {
	groupsPanel := m.renderGroupsPanel()
	filesPanel := m.renderFilesPanel()

	if m.previewPanelWidth > 0 {
		previewPanel := m.renderPreviewPanel()
		return lipgloss.JoinHorizontal(lipgloss.Top, groupsPanel, filesPanel, previewPanel)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, groupsPanel, filesPanel)
}

func (m Model) renderGroupsPanel() string {
	isFocused := m.focusedPanel == PanelGroups
	contentHeight := m.groupViewport.Height
	if contentHeight < 1 {
		contentHeight = 10
	}

	visible := m.visibleGroups()

	searchLineHeight := 0
	if m.searchMode || m.searchActive {
		searchLineHeight = 1
		contentHeight--
	}

	scrollOffset := m.groupScrollOffset
	if scrollOffset < 0 {
		scrollOffset = 0
	}
	if scrollOffset > len(visible)-contentHeight && len(visible) > contentHeight {
		scrollOffset = len(visible) - contentHeight
	}

	var lines []string

	if m.searchMode {
		searchLine := m.styles.SearchPrompt.Render("/") + m.styles.SearchInput.Render(m.searchQuery+"_")
		lines = append(lines, searchLine)
	} else if m.searchActive {
		searchLine := m.styles.SearchPrompt.Render("/") + m.styles.Muted.Render(m.searchQuery) + " " + m.styles.Muted.Render("[esc to clear]")
		lines = append(lines, searchLine)
	}

	if len(visible) == 0 && (m.searchMode || m.searchActive) {
		lines = append(lines, m.styles.SearchNoMatch.Render("No matches"))
	} else {
		endIdx := scrollOffset + contentHeight
		if endIdx > len(visible) {
			endIdx = len(visible)
		}
		for i := scrollOffset; i < endIdx; i++ {
			isSelected := i == m.cursor
			line := m.formatCompactGroupRow(i, visible[i], isSelected)
			lines = append(lines, line)
		}
	}

	_ = searchLineHeight
	content := strings.Join(lines, "\n")

	width := m.groupPanelWidth
	if width < minGroupPanelWidth {
		width = minGroupPanelWidth
	}

	panelTitle := "Groups"
	isFiltering := m.searchActive || (m.searchMode && m.searchQuery != "")
	if isFiltering && len(m.filteredGroups) > 0 {
		panelTitle = fmt.Sprintf("Groups (%d/%d)", len(m.filteredGroups), len(m.groups))
	} else if isFiltering && m.searchQuery != "" && len(m.filteredGroups) == 0 {
		panelTitle = fmt.Sprintf("Groups (0/%d)", len(m.groups))
	}

	return m.renderPanel(panelTitle, content, width, m.groupViewport.Height, isFocused)
}

func (m Model) formatCompactGroupRow(idx int, g scan.DuplicateGroup, selected bool) string {
	indicator := "  "
	if selected {
		indicator = "> "
	}

	text := fmt.Sprintf("%d files  %s", len(g.Files), formatBytes(g.Size))

	if selected {
		return m.styles.FileSelected.Render(indicator + text)
	}
	return indicator + text
}

func (m Model) renderFilesPanel() string {
	isFocused := m.focusedPanel == PanelFiles
	contentHeight := m.fileViewport.Height
	if contentHeight < 1 {
		contentHeight = 10
	}

	var lines []string

	visible := m.visibleGroups()
	if m.cursor < len(visible) {
		g := visible[m.cursor]
		numFiles := len(g.Files)

		scrollOffset := m.fileScrollOffset
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		if scrollOffset > numFiles-contentHeight && numFiles > contentHeight {
			scrollOffset = numFiles - contentHeight
		}

		endIdx := scrollOffset + contentHeight
		if endIdx > numFiles {
			endIdx = numFiles
		}
		for j := scrollOffset; j < endIdx; j++ {
			isSelected := j == m.fileCursor
			line := m.formatCompactFileRow(g.Files[j], isSelected)
			lines = append(lines, line)
		}
	}

	content := strings.Join(lines, "\n")

	width := m.filePanelWidth
	if width < minFilePanelWidth {
		width = minFilePanelWidth
	}

	return m.renderPanel("Files", content, width, contentHeight, isFocused)
}

func (m Model) formatCompactFileRow(f scan.FileInfo, selected bool) string {
	action := m.fileActions[f.Path]
	prefix := m.styles.ActionPrefix(action)
	actionStyle := m.styles.ActionStyle(action)

	name := filepath.Base(f.Path)

	prefixLen := len(prefix)
	indicatorLen := 2

	availableWidth := m.filePanelWidth - 4
	maxNameLen := availableWidth - prefixLen - indicatorLen
	if maxNameLen < 10 {
		maxNameLen = 10
	}

	if len(name) > maxNameLen && maxNameLen > 3 {
		name = name[:maxNameLen-3] + "..."
	}

	row := actionStyle.Render(prefix) + name

	if selected {
		return "> " + row
	}
	return "  " + row
}

func (m Model) renderPreviewPanel() string {
	isFocused := m.focusedPanel == PanelPreview
	contentHeight := m.previewViewport.Height
	if contentHeight < 1 {
		contentHeight = 10
	}

	content := m.previewContent

	width := m.previewPanelWidth
	if width < minPreviewPanelWidth {
		width = minPreviewPanelWidth
	}

	return m.renderPanel("Preview", content, width, contentHeight, isFocused)
}

func (m Model) renderPanel(title, content string, width, height int, focused bool) string {
	var borderStyle, titleStyle lipgloss.Style

	if focused {
		borderStyle = m.styles.PanelBorderFocused
		titleStyle = m.styles.PanelTitleFocused
	} else {
		borderStyle = m.styles.PanelBorder
		titleStyle = m.styles.PanelTitle
	}

	innerHeight := height

	if innerHeight < 1 {
		innerHeight = 1
	}

	content = strings.TrimSuffix(content, "\n")
	contentLines := strings.Split(content, "\n")
	maxLines := innerHeight
	if maxLines > len(contentLines) {
		maxLines = len(contentLines)
	}
	truncatedLines := make([]string, 0, maxLines)
	for i, line := range contentLines {
		if i >= innerHeight {
			break
		}
		truncatedLines = append(truncatedLines, line)
	}

	for len(truncatedLines) < innerHeight {
		truncatedLines = append(truncatedLines, "")
	}

	paddedContent := strings.Join(truncatedLines, "\n")

	styledTitle := titleStyle.Render(title)

	panel := borderStyle.
		Width(width).
		Height(height).
		Render(paddedContent)

	panel = strings.TrimSuffix(panel, "\n")
	lines := strings.Split(panel, "\n")

	expectedHeight := height + 2
	for len(lines) < expectedHeight {
		lines = append(lines, strings.Repeat(" ", width))
	}
	if len(lines) > expectedHeight {
		lines = lines[:expectedHeight]
	}

	if len(lines) > 0 {
		firstLine := lines[0]
		if len(firstLine) > 4 && len(styledTitle) > 0 {
			titleInsert := " " + styledTitle + " "
			insertPos := 2
			if insertPos+len(titleInsert) < len(firstLine) {
				newFirst := firstLine[:insertPos] + titleInsert + firstLine[insertPos+len(titleInsert):]
				lines[0] = newFirst
			}
		}
		return strings.Join(lines, "\n")
	}

	return panel
}

func (m Model) renderStatusBar() string {
	if m.statusMsg != "" {
		return m.styles.Error.Render(m.statusMsg)
	}

	if !m.validateActions() {
		return m.styles.Warning.Render("Warning: Each group must have at least one file marked as KEEP")
	}

	trashCount, deleteCount, trashBytes, deleteBytes := m.countActions()
	if trashCount == 0 && deleteCount == 0 {
		return m.styles.Muted.Render("No actions pending. Mark files with t/d to trash/delete.")
	}

	var parts []string
	if trashCount > 0 {
		parts = append(parts, fmt.Sprintf("Trash: %d files (%s)", trashCount, formatBytes(trashBytes)))
	}
	if deleteCount > 0 {
		parts = append(parts, fmt.Sprintf("Delete: %d files (%s)", deleteCount, formatBytes(deleteBytes)))
	}

	status := strings.Join(parts, " | ")
	return m.styles.StatusBar.Render(status + " | Press 'a' to apply")
}

func (m Model) viewConfirm() string {
	var b strings.Builder

	title := m.styles.Title.Render("Confirm Actions")
	b.WriteString(title)
	b.WriteString("\n\n")

	trashCount, deleteCount, trashBytes, deleteBytes := m.countActions()

	if trashCount > 0 {
		line := fmt.Sprintf("  Trash %d files (%s)", trashCount, formatBytes(trashBytes))
		b.WriteString(m.styles.FileTrash.Render(line))
		b.WriteString("\n")
	}

	if deleteCount > 0 {
		line := fmt.Sprintf("  Permanently delete %d files (%s)", deleteCount, formatBytes(deleteBytes))
		b.WriteString(m.styles.FileDelete.Render(line))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	if deleteCount > 0 {
		warning := "WARNING: Deleted files cannot be recovered!"
		b.WriteString(m.styles.Error.Render(warning))
		b.WriteString("\n\n")
	}

	b.WriteString("Proceed with these actions?\n\n")

	confirmStyle := m.styles.DialogButton
	cancelStyle := m.styles.DialogButton
	if m.confirmButton == 0 {
		confirmStyle = m.styles.DialogButtonSel
	} else {
		cancelStyle = m.styles.DialogButtonSel
	}

	buttons := lipgloss.JoinHorizontal(lipgloss.Center,
		confirmStyle.Render("[Y] Confirm"),
		cancelStyle.Render("[N] Cancel"))

	b.WriteString(buttons)
	b.WriteString("\n\n")

	help := m.styles.Muted.Render("y/n or arrow keys + enter")
	b.WriteString(help)

	return m.styles.DialogBox.Render(b.String())
}

func (m Model) viewExecuting() string {
	var b strings.Builder

	title := m.styles.Title.Render("Executing Actions")
	b.WriteString(title)
	b.WriteString("\n\n")

	progress := m.execProgress
	if progress.Total > 0 {
		pct := float64(progress.Completed) / float64(progress.Total)
		b.WriteString(m.renderProgressBar(pct, 40))
		b.WriteString("\n\n")

		status := fmt.Sprintf("Progress: %d/%d files", progress.Completed, progress.Total)
		b.WriteString(m.styles.Subtitle.Render(status))
		b.WriteString("\n")
	}

	if progress.Current != "" {
		current := fmt.Sprintf("Current: %s", progress.Current)
		b.WriteString(m.styles.Muted.Render(current))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	if progress.Trashed > 0 {
		line := fmt.Sprintf("  Trashed: %d files (%s)", progress.Trashed, formatBytes(progress.TrashedBytes))
		b.WriteString(m.styles.FileTrash.Render(line))
		b.WriteString("\n")
	}

	if progress.Deleted > 0 {
		line := fmt.Sprintf("  Deleted: %d files (%s)", progress.Deleted, formatBytes(progress.DeletedBytes))
		b.WriteString(m.styles.FileDelete.Render(line))
		b.WriteString("\n")
	}

	if progress.Errors > 0 {
		line := fmt.Sprintf("  Errors: %d", progress.Errors)
		b.WriteString(m.styles.Error.Render(line))
		b.WriteString("\n")
	}

	return b.String()
}

func (m Model) viewComplete() string {
	var b strings.Builder

	title := m.styles.Title.Render("Execution Complete")
	b.WriteString(title)
	b.WriteString("\n\n")

	progress := m.execProgress

	b.WriteString("Summary:\n\n")

	if progress.Trashed > 0 {
		line := fmt.Sprintf("  Trashed: %d files (%s)", progress.Trashed, formatBytes(progress.TrashedBytes))
		b.WriteString(m.styles.Success.Render(line))
		b.WriteString("\n")
	}

	if progress.Deleted > 0 {
		line := fmt.Sprintf("  Deleted: %d files (%s)", progress.Deleted, formatBytes(progress.DeletedBytes))
		b.WriteString(m.styles.Success.Render(line))
		b.WriteString("\n")
	}

	totalReclaimed := progress.TrashedBytes + progress.DeletedBytes
	if totalReclaimed > 0 {
		b.WriteString("\n")
		line := fmt.Sprintf("  Total reclaimed: %s", formatBytes(totalReclaimed))
		b.WriteString(m.styles.Success.Render(line))
		b.WriteString("\n")
	}

	if len(m.execErrors) > 0 {
		b.WriteString("\n")
		b.WriteString(m.styles.Error.Render(fmt.Sprintf("Execution Errors (%d):", len(m.execErrors))))
		b.WriteString("\n\n")

		maxErrors := 10
		for i, e := range m.execErrors {
			if i >= maxErrors {
				remaining := len(m.execErrors) - maxErrors
				b.WriteString(m.styles.Muted.Render(fmt.Sprintf("  ... and %d more errors", remaining)))
				b.WriteString("\n")
				break
			}
			line := fmt.Sprintf("  %s %s: %v", e.Action, m.shortenPathWithCache(e.Path), e.Err)
			b.WriteString(m.styles.Error.Render(line))
			b.WriteString("\n")
		}
	}

	if len(m.scanErrors) > 0 {
		b.WriteString("\n")
		b.WriteString(m.styles.Warning.Render(fmt.Sprintf("Scan Errors (%d):", len(m.scanErrors))))
		b.WriteString("\n\n")

		maxErrors := 10
		for i, e := range m.scanErrors {
			if i >= maxErrors {
				remaining := len(m.scanErrors) - maxErrors
				b.WriteString(m.styles.Muted.Render(fmt.Sprintf("  ... and %d more scan errors", remaining)))
				b.WriteString("\n")
				break
			}
			line := fmt.Sprintf("  [%s] %s: %v", e.Category, m.shortenPathWithCache(e.Path), e.Err)
			b.WriteString(m.styles.Warning.Render(line))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	remainingGroups := m.countRemainingGroups()
	if remainingGroups > 0 {
		b.WriteString(m.styles.Muted.Render(fmt.Sprintf("Press 'enter' to continue (%d groups remaining) or 'q' to exit", remainingGroups)))
	} else {
		b.WriteString(m.styles.Muted.Render("Press 'q' to exit"))
	}

	return b.String()
}

func (m Model) countRemainingGroups() int {
	processedPaths := make(map[string]bool)
	for _, item := range m.execFileQueue {
		if _, hasError := m.execErrorPaths[item.path]; !hasError {
			processedPaths[item.path] = true
		}
	}

	count := 0
	for _, g := range m.groups {
		remainingFiles := 0
		for _, f := range g.Files {
			if !processedPaths[f.Path] {
				remainingFiles++
			}
		}
		if remainingFiles > 1 {
			count++
		}
	}
	return count
}

func (m Model) viewHelp() string {
	var b strings.Builder

	title := m.styles.Title.Render("Keyboard Shortcuts")
	b.WriteString(title)
	b.WriteString("\n\n")

	type helpSection struct {
		name     string
		bindings []struct {
			keys string
			help string
		}
	}

	k := m.keys
	sections := []helpSection{
		{
			name: "Navigation",
			bindings: []struct{ keys, help string }{
				{k.Up.Help().Key + "/" + k.Down.Help().Key, "Move cursor up/down"},
				{k.Left.Help().Key + "/" + k.Right.Help().Key, "Switch panels"},
				{k.PageUp.Help().Key + "/" + k.PageDown.Help().Key, "Page up/down"},
				{k.Home.Help().Key + "/" + k.End.Help().Key, "Go to top/bottom"},
			},
		},
		{
			name: "Panels",
			bindings: []struct{ keys, help string }{
				{k.NextPanel.Help().Key + "/" + k.PrevPanel.Help().Key, "Next/prev panel"},
				{k.Expand.Help().Key, "Focus files panel"},
				{k.Search.Help().Key, k.Search.Help().Desc},
			},
		},
		{
			name: "File Actions",
			bindings: []struct{ keys, help string }{
				{k.Keep.Help().Key, k.Keep.Help().Desc},
				{k.Trash.Help().Key, k.Trash.Help().Desc},
				{k.Delete.Help().Key, k.Delete.Help().Desc},
				{k.CycleAction.Help().Key, k.CycleAction.Help().Desc},
				{k.TrashAllGroup.Help().Key, k.TrashAllGroup.Help().Desc},
				{k.ResetGroup.Help().Key, k.ResetGroup.Help().Desc},
			},
		},
		{
			name: "File Operations",
			bindings: []struct{ keys, help string }{
				{k.CopyPath.Help().Key, k.CopyPath.Help().Desc},
				{k.OpenFile.Help().Key, k.OpenFile.Help().Desc},
				{k.OpenDir.Help().Key, k.OpenDir.Help().Desc},
			},
		},
		{
			name: "Apply & Exit",
			bindings: []struct{ keys, help string }{
				{k.Apply.Help().Key, k.Apply.Help().Desc},
				{k.Quit.Help().Key, k.Quit.Help().Desc},
				{k.Help.Help().Key, k.Help.Help().Desc},
			},
		},
	}

	for _, section := range sections {
		b.WriteString(m.styles.Subtitle.Render(section.name))
		b.WriteString("\n")
		for _, binding := range section.bindings {
			keyStr := m.styles.HelpKey.Render(fmt.Sprintf("  %-20s", binding.keys))
			descStr := m.styles.HelpDesc.Render(binding.help)
			b.WriteString(keyStr + descStr)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(m.styles.Muted.Render("Press '" + k.Help.Help().Key + "' or '" + k.Quit.Help().Key + "' to close help"))

	return b.String()
}

func (m Model) renderProgressBar(pct float64, width int) string {
	filled := int(pct * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := strings.Repeat("=", filled) + strings.Repeat("-", empty)

	return fmt.Sprintf("[%s] %3.0f%%", bar, pct*100)
}
