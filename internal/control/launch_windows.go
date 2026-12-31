package control

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
)

// Permit an unattended tray launch only from the Windows task host.
func Scheduled() bool {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return false
	}
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return false
	}
	p, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(os.Getppid()))
	if e != nil {
		return false
	}
	defer windows.CloseHandle(p)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil {
		return false
	}
	path := windows.UTF16ToString(buf[:n])
	for _, name := range []string{"svchost.exe", "taskeng.exe", "taskhostw.exe"} {
		if strings.EqualFold(path, filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}
