//go:build !windows

package security

import (
	"os"
)

func IsRunningAsRoot() bool {
	return os.Geteuid() == 0
}

func GetEffectiveUserID() int {
	return os.Geteuid()
}
