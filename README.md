# doppelgoner

An interactive duplicate file finder with a terminal UI.

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey)
![License](https://img.shields.io/badge/License-MIT-blue)

## Features

- **Fast duplicate detection** - Progressive filtering minimizes disk I/O
  - Groups by file size first (eliminates 70-90% with zero reads)
  - Partial hash of first 8KB (xxHash64)
  - Full content hash only when needed (BLAKE3)

- **Interactive 3-panel TUI** - Lazygit-style interface
  ```
  +-- Groups ------------+-- Files ------------------+-- Preview -------------+
  | > 3 files    15.2 MB |   KEEP   photo.jpg        | Path: ~/Photos/...     |
  |   2 files     8.0 MB | > TRASH  photo (1).jpg    | Size: 5.2 MB           |
  |   4 files    22.1 MB |   TRASH  photo (2).jpg    | Modified: 2024-01-15   |
  +----------------------+---------------------------+------------------------+
  ```

- **Safe by default** - Moves to trash instead of permanent deletion
- **Cross-platform** - Linux, macOS, and Windows support
- **Accessible** - High-contrast mode and NO_COLOR support

## Installation

### From source

```bash
go install github.com/MostlyDumbIdeas/doppelgoner/cmd/doppelgoner@latest
```

### Build locally

```bash
git clone https://github.com/MostlyDumbIdeas/doppelgoner
cd doppelgoner
go build -o doppelgoner ./cmd/doppelgoner
```

## Usage

```bash
# Scan a directory
doppelgoner ~/Downloads

# Scan multiple directories
doppelgoner ~/Downloads ~/Documents

# Include hidden files
doppelgoner -H ~/Downloads

# Set minimum file size
doppelgoner -m 1MB ~/Downloads

# JSON output (for scripting)
doppelgoner -j ~/Downloads

# Dry run (show duplicates without UI)
doppelgoner -n ~/Downloads
```

## Keyboard Shortcuts

### Navigation

| Key | Action |
|-----|--------|
| `j` / `k` | Move up/down in focused panel |
| `Tab` | Cycle panel focus (Groups -> Files -> Preview) |
| `h` / `l` | Switch to previous/next panel |
| `Enter` | Focus Files panel (from Groups) |
| `g` / `G` | Go to top/bottom |
| `PgUp` / `PgDn` | Page up/down |

### Search

| Key | Action |
|-----|--------|
| `/` | Start search (filter groups by file path) |
| `Enter` | Confirm search filter |
| `Escape` | Clear search filter |

### File Actions

| Key | Action |
|-----|--------|
| `t` | Toggle trash on current file |
| `d` | Toggle delete on current file |
| `K` | Mark as keep |
| `c` | Cycle action (keep -> trash -> delete) |
| `T` | Trash all duplicates in group (keep suggested) |
| `r` | Reset group (keep all) |

### Other

| Key | Action |
|-----|--------|
| `a` | Apply actions |
| `Y` | Copy file path to clipboard |
| `o` | Open file |
| `O` | Open containing directory |
| `?` | Show help |
| `q` | Quit |

## Command-line Options

```
Flags:
  -m, --min-size string    Minimum file size (default "1B")
  -M, --max-size string    Maximum file size (unlimited)
  -H, --hidden             Include hidden files
  -L, --follow-symlinks    Follow symbolic links
  -i, --ignore strings     Glob patterns to ignore
  -j, --json               Output JSON instead of TUI
  -n, --dry-run            Show duplicates without interactive UI
  -p, --parallel int       Worker count (0 = auto)
      --no-partial         Skip partial hashing (always full hash)
      --progress           Show progress (default true in TTY)
      --no-progress        Hide progress
  -v, --verbose            Verbose output
      --high-contrast      High contrast mode for accessibility
      --config string      Config file path
  -h, --help               Show help
      --version            Show version
```

## Configuration

Create `~/.config/doppelgoner/config.toml`:

```toml
# Default paths to scan
default_paths = ["~/Downloads", "~/Documents"]

# Patterns to ignore
ignore = ["node_modules", ".git", "*.tmp", ".DS_Store", "Thumbs.db"]

# Minimum file size
min_size = "1KB"

# Include hidden files
hidden = false

# Follow symbolic links
follow_symlinks = false

# Number of parallel workers (0 = auto)
parallel = 0

# High contrast mode
high_contrast = false
```

Environment variables:
- `NO_COLOR` - Disable colors
- `DOPPELGONER_PARALLEL` - Set worker count
- `DOPPELGONER_CONFIG` - Config file path

## How It Works

1. **Enumerate** - Walk directories, skip ignored patterns
2. **Group by size** - Files with unique sizes can't be duplicates
3. **Partial hash** - Hash first 8KB with xxHash64 for fast bucketing
4. **Full hash** - BLAKE3 hash for final verification
5. **Present** - Show duplicate groups sorted by reclaimable space

The algorithm is designed to minimize disk reads. Most files are eliminated by size comparison alone, and partial hashing catches most remaining non-duplicates before expensive full-file reads.

## Platform Notes

### macOS

Trash functionality requires Terminal to have Automation permission for Finder:
- System Settings > Privacy & Security > Automation > Terminal > Finder

### Linux

Uses freedesktop.org Trash Specification (`~/.local/share/Trash`).

### Windows

Uses the Windows Recycle Bin via `SHFileOperationW`.

## License

MIT License - see LICENSE file for details.
