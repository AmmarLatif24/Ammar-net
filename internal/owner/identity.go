package owner

import (
	"net/netip"
	"strings"
	"time"
)

type App struct {
	Name  string
	Wired bool
}

// Only inherit the browser policy for browser helpers. Download managers,
// shells and unrelated programs launched from a browser keep their own policy.
func classify(name, parent string, registered map[string]bool) App {
	name = strings.ToLower(name)
	if name == "" {
		return App{"unresolved", true}
	}
	wired := commonBrowser(name) || registered[name]
	if isHelper(name) {
		parent = strings.ToLower(parent)
		wired = wired || parent == "" || commonBrowser(parent) || registered[parent]
	}
	return App{name, wired}
}
func isHelper(name string) bool {
	switch name {
	case "msedgewebview2.exe", "plugin-container.exe", "browser_helper.exe", "chrome_helper.exe", "firefox_helper.exe", "opera_browser_assistant.exe", "webviewhost.exe", "webcontent.exe":
		return true
	}
	return false
}

// A newly opened socket may appear in the ownership table just after its
// first packet. Never infer ownership from a port alone.
func resolvePID(local, remote netip.AddrPort, udp bool, lookup func(bool, netip.AddrPort, netip.AddrPort) uint32) uint32 {
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 3 * time.Millisecond)
		}
		if pid := lookup(udp, local, remote); pid != 0 {
			return pid
		}
		if local.Addr().Is4() && remote.Addr().Is4() {
			// A dual-stack Windows socket may have an IPv4-mapped IPv6 endpoint.
			mapped := func(a netip.AddrPort) netip.AddrPort {
				return netip.AddrPortFrom(netip.AddrFrom16(a.Addr().As16()), a.Port())
			}
			if pid := lookup(udp, mapped(local), mapped(remote)); pid != 0 {
				return pid
			}
		}
	}
	return 0
}
