//go:build !windows

package security

import (
	"os"
)

// IsRunningAsRoot returns true if the process has root privileges.
func IsRunningAsRoot() bool {
	return os.Geteuid() == 0
}

// GetEffectiveUserID returns the effective user ID of the current process.
func GetEffectiveUserID() int {
	return os.Geteuid()
}
