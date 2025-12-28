//go:build windows

package scan

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func getDevInode(info os.FileInfo, path string) (dev uint64, ino uint64) {
	_ = info
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0
	}

	handle, err := windows.CreateFile(
		pathPtr,
		0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return 0, 0
	}
	defer windows.CloseHandle(handle)

	var fileInfo windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &fileInfo); err != nil {
		return 0, 0
	}

	dev = uint64(fileInfo.VolumeSerialNumber)
	ino = uint64(fileInfo.FileIndexHigh)<<32 | uint64(fileInfo.FileIndexLow)
	return dev, ino
}

func isHidden(name string, path string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}

	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}

	attrs, err := windows.GetFileAttributes(pathPtr)
	if err != nil {
		return false
	}

	return attrs&windows.FILE_ATTRIBUTE_HIDDEN != 0
}
