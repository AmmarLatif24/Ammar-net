package engine

import (
	"Ammar-net/internal/nics"
	"Ammar-net/internal/owner"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

func TestAppDistribution(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("LAN", "10.0.0.2", 1), nic("Wi-Fi", "192.168.0.2", 1)})
	s.SetAuto(true)
	lan, wifi := s.slots[0], s.slots[1]
	lan.wired = true
	app := "idman.exe"
	first := s.acquire(Fam4, nil, 0, false)
	second := s.acquire(Fam4, nil, 0, false)
	if first == second || first == nil || second == nil {
		t.Fatal("parallel segments did not use both eligible adapters")
	}
	for _, sl := range []*Slot{first, second} {
		s.recordRoute(sl, owner.App{Name: app}).down.Add(2400)
		s.ReleaseFor(sl, Fam4)
		if sl.active.Load() != 0 {
			t.Fatal("flow reservation leaked")
		}
	}
	for range 3 {
		sl := s.acquire(Fam4, nil, 0, true)
		if sl != lan {
			t.Fatal("browser left Ethernet")
		}
		s.recordRoute(sl, owner.App{Name: "chrome.exe", Wired: true}).up.Add(1000)
		s.ReleaseFor(sl, Fam4)
	}
	stats := s.Routes()
	if len(stats) != 3 || stats[0].Adapter != "LAN" || stats[0].Up != 3000 || stats[0].Connections != 3 || stats[1].Down != 2400 || stats[2].Down != 2400 {
		t.Fatalf("incorrect counters %+v", stats)
	}
	s.SetState(wifi, Fam4, false)
	for range 2 {
		if s.acquire(Fam4, nil, 0, false) != lan {
			t.Fatal("unhealthy link selected")
		}
	}
}

func TestRouteBytesOverLoopback(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		c, err := listener.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		io.CopyN(c, c, 5)
	}()
	s := NewScheduler([]nics.Nic{nic("LAN", "127.0.0.1", 1)})
	s.slots[0].wired = true
	c, err := NewBalancer(s).DialPinned(context.Background(), "127.0.0.1", listener.Addr().(*net.TCPAddr).Port, owner.App{Name: "chrome.exe", Wired: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err = c.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 5)
	if _, err = io.ReadFull(c, data); err != nil || string(data) != "hello" {
		t.Fatal(err, string(data))
	}
	c.Close()
	routes := s.Routes()
	if len(routes) != 1 || routes[0].Down != 5 || routes[0].Up != 5 || routes[0].Adapter != "LAN" || s.slots[0].active.Load() != 0 {
		t.Fatal(routes)
	}
}

// Use distinct loopback source addresses to exercise the real TCP dial and
// byte accounting path without external servers or hardware.
func TestParallelDesktopTransfers(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, e := ln.Accept()
			if e != nil {
				return
			}
			go func(c net.Conn) { defer c.Close(); io.Copy(c, c) }(c)
		}
	}()
	s := NewScheduler([]nics.Nic{nic("Ethernet", "127.0.0.1", 1), nic("Wi-Fi", "127.0.0.2", 1)})
	s.slots[0].wired = true
	s.SetAuto(true)
	b := NewBalancer(s)
	peers := map[string]int{}
	for range 8 {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		c, e := b.DialPinned(ctx, "127.0.0.1", ln.Addr().(*net.TCPAddr).Port, owner.App{Name: "powershell.exe"})
		cancel()
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		peers[c.LocalAddr().(*net.TCPAddr).IP.String()]++
		c.SetDeadline(time.Now().Add(2 * time.Second))
		data := make([]byte, 32768)
		if _, e = c.Write(data); e != nil {
			t.Fatal(e)
		}
		if _, e = io.ReadFull(c, data); e != nil {
			t.Fatal(e)
		}
	}
	if peers["127.0.0.1"] != 4 || peers["127.0.0.2"] != 4 {
		t.Fatal(peers)
	}
	stats := s.Routes()
	if len(stats) != 2 {
		t.Fatal(stats)
	}
	for _, r := range stats {
		if r.Down != 4*32768 || r.Up != 4*32768 || r.Connections != 4 {
			t.Fatal(r)
		}
	}
}

func TestClassicDesktopWeights(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("Ethernet", "10.0.0.2", 1), nic("Wi-Fi", "192.168.1.2", 1), nic("USB", "10.1.0.2", 1)})
	s.slots[0].wired = true
	s.SetAuto(true)
	for i, rate := range []int64{3000000, 2000000, 1500000} {
		s.slots[i].bytesIn[Fam4].Add(rate)
	}
	s.Tick(time.Second)
	for range 13 {
		s.acquire(Fam4, nil, 0, false)
	}
	for i, want := range []int64{6, 4, 3} {
		if got := s.slots[i].active.Load(); got != want {
			t.Fatalf("slot %d got %d want %d", i, got, want)
		}
	}
}
