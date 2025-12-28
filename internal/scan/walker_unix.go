//go:build unix

package scan

import (
	"os"
	"strings"
	"syscall"
)

func getDevInode(info os.FileInfo, path string) (dev uint64, ino uint64) {
	_ = path
	if sys := info.Sys(); sys != nil {
		if stat, ok := sys.(*syscall.Stat_t); ok {
			return uint64(stat.Dev), stat.Ino //nolint:gosec // G115: Dev is int32 on darwin, conversion is safe for unique ID
		}
	}
	return 0, 0
}

func isHidden(name string, path string) bool {
	_ = path
	return strings.HasPrefix(name, ".")
}
