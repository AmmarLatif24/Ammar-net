package owner

import (
	"encoding/binary"
	"net/netip"
	"testing"
)

func TestWindowsRows(t *testing.T) {
	for _, tc := range []struct {
		l, r                string
		udp                 bool
		sz, a, p, b, q, pid int
	}{
		{"10.0.0.2:31000", "203.0.113.5:443", false, 24, 4, 8, 12, 16, 20},
		{"[2001:db8::2]:31000", "[2001:db8::5]:443", false, 56, 0, 20, 24, 44, 52},
		{"10.0.0.2:31000", "203.0.113.5:443", true, 12, 0, 4, 0, 0, 8},
		{"[2001:db8::2]:31000", "[2001:db8::5]:443", true, 28, 0, 20, 0, 0, 24},
	} {
		l, r := netip.MustParseAddrPort(tc.l), netip.MustParseAddrPort(tc.r)
		buf := make([]byte, 4+tc.sz)
		binary.LittleEndian.PutUint32(buf, 1)
		row := buf[4:]
		if !tc.udp {
			copy(row[tc.a:], l.Addr().AsSlice())
			copy(row[tc.b:], r.Addr().AsSlice())
			binary.BigEndian.PutUint16(row[tc.q:], 443)
		}
		binary.BigEndian.PutUint16(row[tc.p:], 31000)
		binary.LittleEndian.PutUint32(row[tc.pid:], 812)
		if pidFor(buf, tc.udp, l, r) != 812 {
			t.Fatalf("missing owner: %+v", tc)
		}
		if pidFor(buf[:len(buf)-1], tc.udp, l, r) != 0 {
			t.Fatal("accepted truncated table")
		}
		if pidFor(buf, tc.udp, netip.AddrPortFrom(l.Addr(), 31001), r) != 0 {
			t.Fatal("matched wrong source port")
		}
		if tc.udp {
			buf = append(buf, row...)
			binary.LittleEndian.PutUint32(buf, 2)
			binary.LittleEndian.PutUint32(buf[4+tc.sz+tc.pid:], 999)
			if pidFor(buf, true, l, r) != 0 {
				t.Fatal("ambiguous UDP owner")
			}
		}
	}
	if !commonBrowser("CHROME.EXE") || commonBrowser("IDMan.exe") || commonBrowser("curl.exe") {
		t.Fatal("browser classification")
	}
}

func TestHelperAndDesktop(t *testing.T) {
	browsers := map[string]bool{"officebrowser.exe": true}
	for _, tt := range []struct {
		name, parent string
		want         bool
	}{
		{"IDMan.exe", "chrome.exe", false}, {"curl.exe", "msedge.exe", false}, {"powershell.exe", "", false}, {"Dropbox.exe", "", false},
		{"msedgewebview2.exe", "msedge.exe", true}, {"msedgewebview2.exe", "Teams.exe", false}, {"plugin-container.exe", "firefox.exe", true},
		{"OfficeBrowser.exe", "", true}, {"Chrome.exe", "", true}, {"", "", true},
	} {
		if got := classify(tt.name, tt.parent, browsers); got.Wired != tt.want {
			t.Errorf("%+v got %+v", tt, got)
		}
	}
}
func TestMappedAndDelayedLookup(t *testing.T) {
	l := netip.MustParseAddrPort("192.0.2.3:30001")
	r := netip.MustParseAddrPort("203.0.113.2:443")
	calls := 0
	got := resolvePID(l, r, false, func(udp bool, a, b netip.AddrPort) uint32 {
		calls++
		if udp || a.Port() != l.Port() || b.Port() != r.Port() || a.Addr().Unmap() != l.Addr() || b.Addr().Unmap() != r.Addr() {
			t.Fatal("tuple changed")
		}
		if calls > 2 && a.Addr().Is4In6() && b.Addr().Is4In6() {
			return 871
		}
		return 0
	})
	if got != 871 || calls != 4 {
		t.Fatal(got, calls)
	}
}
