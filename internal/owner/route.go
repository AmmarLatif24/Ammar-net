package owner

import (
	"encoding/binary"
	"net/netip"
	"strings"
)

// pidFor finds the local socket that emitted this TUN flow. TCP needs the
// remote tuple too. UDP can bind a wildcard; ambiguous matches stay unknown.
func pidFor(table []byte, udp bool, local, remote netip.AddrPort) uint32 {
	if len(table) < 4 {
		return 0
	}
	size, addr, port, peer, peerPort, pid, width := 24, 4, 8, 12, 16, 20, 4
	if local.Addr().Is6() {
		size, addr, port, peer, peerPort, pid, width = 56, 0, 20, 24, 44, 52, 16
	}
	if udp {
		addr = 0
		size = 12
		port = 4
		pid = 8
		if width == 16 {
			size = 28
			port = 20
			pid = 24
		}
	}
	n := binary.LittleEndian.Uint32(table)
	table = table[4:]
	if uint64(n)*uint64(size) > uint64(len(table)) {
		return 0
	}
	var found uint32
	for i := uint32(0); i < n; i++ {
		row := table[:size]
		table = table[size:]
		if binary.BigEndian.Uint16(row[port:]) != local.Port() {
			continue
		}
		a, _ := netip.AddrFromSlice(row[addr : addr+width])
		if a != local.Addr() && !(udp && a.IsUnspecified()) {
			continue
		}
		if !udp {
			r, _ := netip.AddrFromSlice(row[peer : peer+width])
			if r != remote.Addr() || binary.BigEndian.Uint16(row[peerPort:]) != remote.Port() {
				continue
			}
		}
		p := binary.LittleEndian.Uint32(row[pid:])
		if p == 0 || found != 0 && p != found {
			return 0
		}
		found = p
	}
	return found
}
func commonBrowser(name string) bool {
	switch strings.ToLower(name) {
	case "chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "opera.exe", "opera_gx.exe", "vivaldi.exe", "chromium.exe", "waterfox.exe", "librewolf.exe", "floorp.exe", "thorium.exe", "arc.exe", "browser.exe", "zen.exe", "iexplore.exe", "duckduckgo.exe", "duckduckgobrowser.exe", "palemoon.exe", "mullvadbrowser.exe", "iron.exe", "maxthon.exe", "seamonkey.exe", "whale.exe", "avastbrowser.exe", "avgbrowser.exe", "slimjet.exe", "epic.exe", "firefoxportable.exe", "yandex.exe", "comet.exe", "arcsearch.exe":
		return true
	}
	return false
}
