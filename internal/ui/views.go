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
	"strings"
	"time"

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
		b.WriteString(m.viewport.View())
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())

	return b.String()
}

func (m Model) renderGroupList() string {
	var b strings.Builder

	for i, g := range m.groups {
		isSelected := i == m.cursor && !m.expanded[i]

		headerText := m.formatGroupHeader(i, g)
		if isSelected {
			b.WriteString(m.styles.GroupSelected.Render(headerText))
		} else {
			b.WriteString(m.styles.GroupHeader.Render(headerText))
		}
		b.WriteString("\n")

		if m.expanded[i] {
			for j, f := range g.Files {
				fileSelected := i == m.cursor && j == m.fileCursor
				b.WriteString(m.renderFileRow(f, fileSelected))
				b.WriteString("\n")
			}
		}
	}

	return b.String()
}

func (m Model) formatGroupHeader(idx int, g scan.DuplicateGroup) string {
	expandIcon := "+"
	if m.expanded[idx] {
		expandIcon = "-"
	}

	return fmt.Sprintf("[%s] Group %d: %d files x %s (%s reclaimable)",
		expandIcon,
		idx+1,
		len(g.Files),
		formatBytes(g.Size),
		formatBytes(g.ReclaimableBytes()))
}

func (m Model) renderFileRow(f scan.FileInfo, selected bool) string {
	action := m.fileActions[f.Path]
	prefix := m.styles.ActionPrefix(action)

	actionStyle := m.styles.ActionStyle(action)
	pathStyle := m.styles.FilePath

	suggestMarker := ""
	if f.IsSuggestedKeep {
		if m.highContrast {
			suggestMarker = " (suggested)"
		} else {
			suggestMarker = " *"
		}
	}

	path := m.shortenPathWithCache(f.Path)
	date := f.ModTime.Format(time.DateOnly)
	size := formatBytes(f.Size)

	var row string
	if selected {
		cursor := m.styles.Cursor.Render(">")
		row = fmt.Sprintf("%s %s%s%s  %s  %s",
			cursor,
			actionStyle.Render(prefix),
			pathStyle.Render(path),
			m.styles.FileSuggested.Render(suggestMarker),
			m.styles.FileSize.Render(size),
			m.styles.FileDate.Render(date))
	} else {
		row = fmt.Sprintf("  %s%s%s  %s  %s",
			actionStyle.Render(prefix),
			pathStyle.Render(path),
			m.styles.FileSuggested.Render(suggestMarker),
			m.styles.FileSize.Render(size),
			m.styles.FileDate.Render(date))
	}

	return row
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
	b.WriteString(m.styles.Muted.Render("Press 'q' to exit"))

	return b.String()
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
				{k.PageUp.Help().Key + "/" + k.PageDown.Help().Key, "Page up/down"},
				{k.Home.Help().Key + "/" + k.End.Help().Key, "Go to top/bottom"},
				{k.NextFile.Help().Key + "/" + k.PrevFile.Help().Key, "Next/previous file"},
			},
		},
		{
			name: "Groups",
			bindings: []struct{ keys, help string }{
				{k.Expand.Help().Key, k.Expand.Help().Desc},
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
