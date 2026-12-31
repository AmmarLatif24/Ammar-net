package owner

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"
)

var iphelper = windows.NewLazySystemDLL("iphlpapi.dll")
var tcpTable = iphelper.NewProc("GetExtendedTcpTable")
var udpTable = iphelper.NewProc("GetExtendedUdpTable")
var registered = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		for _, view := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
			k, e := registry.OpenKey(root, `SOFTWARE\Clients\StartMenuInternet`, registry.READ|view)
			if e != nil {
				continue
			}
			children, _ := k.ReadSubKeyNames(-1)
			for _, child := range children {
				sub, e := registry.OpenKey(k, child+`\shell\open\command`, registry.QUERY_VALUE|view)
				if e != nil {
					continue
				}
				cmd, _, _ := sub.GetStringValue("")
				sub.Close()
				cmd = strings.TrimSpace(cmd)
				end := strings.Index(strings.ToLower(cmd), ".exe")
				if end >= 0 {
					names[strings.ToLower(filepath.Base(strings.Trim(cmd[:end+4], `"`)))] = true
				}
			}
			k.Close()
		}
	}
	return names
})

func socketPID(udp bool, local, remote netip.AddrPort) uint32 {
	// Unknown ownership stays on Ethernet to avoid splitting a browser session.
	family := uintptr(windows.AF_INET)
	if local.Addr().Is6() {
		family = windows.AF_INET6
	}
	proc, class := tcpTable, uintptr(5)
	if udp {
		proc, class = udpTable, 1
	}
	size := uint32(16384)
	for try := 0; try < 4 && size >= 4 && size <= 32<<20; try++ {
		b := make([]byte, size)
		code, _, _ := proc.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&size)), 0, family, class, 0)
		if code == uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
			continue
		}
		if code != 0 {
			return 0
		}
		return pidFor(b, udp, local, remote)
	}
	return 0
}

// Snapshot fallback also works when a socket owner cannot be opened for
// image queries. Only resolve parent names for known helper executables.
func snapshotNames(pid uint32) (string, string) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", ""
	}
	defer windows.CloseHandle(h)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	names := map[uint32]string{}
	var parent uint32
	for err = windows.Process32First(h, &pe); err == nil; err = windows.Process32Next(h, &pe) {
		names[pe.ProcessID] = windows.UTF16ToString(pe.ExeFile[:])
		if pe.ProcessID == pid {
			parent = pe.ParentProcessID
		}
	}
	return names[pid], names[parent]
}
func imageName(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var path [1024]uint16
	n := uint32(len(path))
	if windows.QueryFullProcessImageName(h, 0, &path[0], &n) != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(windows.UTF16ToString(path[:n])))
}
func Identify(udp bool, local, remote netip.AddrPort) App {
	pid := resolvePID(local, remote, udp, socketPID)
	if pid == 0 {
		return App{"unresolved", true}
	}
	name := imageName(pid)
	var parent string
	if name == "" || isHelper(name) {
		observed, caller := snapshotNames(pid)
		if name == "" {
			name = observed
		}
		if strings.EqualFold(name, observed) {
			parent = caller
		}
	}
	return classify(name, parent, registered())
}
