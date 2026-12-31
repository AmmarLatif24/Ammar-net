//go:build !windows

package owner

import "net/netip"

func Identify(udp bool, local, remote netip.AddrPort) App { return App{Name: "desktop"} }
