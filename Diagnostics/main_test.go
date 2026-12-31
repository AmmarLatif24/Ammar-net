package main

import (
	"strings"
	"testing"
	"time"
)

func TestDelta(t *testing.T) {
	a := Sample{PID: 1, Updated: time.Now(), NICs: []NIC{{Name: "Wi-Fi", Present: true}, {Name: "Ethernet", Present: true}}, Routes: []Route{{App: "powershell.exe", Adapter: "Ethernet", Connections: 32, Down: 500}}}
	b := Sample{PID: 1, Updated: a.Updated.Add(time.Second), NICs: []NIC{{Name: "Wi-Fi", Present: true, LinkIn: 20000000}, {Name: "Ethernet", Present: true, LinkIn: 13000000, BytesIn: 12500000}}, Routes: []Route{{App: "powershell.exe", Adapter: "Ethernet", Connections: 32, Down: 12500500}}}
	var r Report
	if r.add(a, b) != nil || r.add(b, b) != nil || r.seconds != 1 || r.apps[Key{"powershell.exe", "Ethernet", false}].starts != 0 || !strings.Contains(r.show(), "100.00") || !strings.Contains(r.show(), "160.00") || r.links["Wi-Fi"].inside != 0 {
		t.Fatal(r)
	}
	b.PID = 3
	if r.add(a, b) == nil {
		t.Fatal("session change")
	}
}
