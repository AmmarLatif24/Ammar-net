package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type NIC struct {
	Name, State       string
	Present           bool
	BytesIn, BytesOut int64
	LinkIn, LinkOut   float64
}
type Route struct {
	App, Adapter          string
	Wired                 bool
	Connections, Down, Up int64
}
type Sample struct {
	PID            int
	Since, Updated time.Time
	NICs           []NIC
	Routes         []Route
}
type Key struct {
	app, nic string
	wired    bool
}
type Totals struct{ down, up, starts int64 }
type Link struct {
	rx, tx, inside, outside float64
	state                   string
}
type Report struct {
	seconds float64
	links   map[string]Link
	apps    map[Key]Totals
}

func read() (s Sample, err error) {
	dir, e := os.UserCacheDir()
	if e != nil {
		return s, e
	}
	data, e := os.ReadFile(filepath.Join(dir, "Ammar-net", "status.json"))
	if e != nil {
		return s, errors.New("No live merging status. Check the tray, account, schedule and both links.")
	}
	if json.Unmarshal(data, &s) != nil || s.PID <= 0 || time.Since(s.Updated) > 4*time.Second {
		return s, errors.New("Merging status is stale. Wait for Merging and try again.")
	}
	return s, nil
}
func (r *Report) add(a, b Sample) error {
	dt := b.Updated.Sub(a.Updated).Seconds()
	if a.PID != b.PID || !a.Since.Equal(b.Since) || dt > 3 || dt < 0 {
		return errors.New("Session changed or samples were missed. Try again with stable connections.")
	}
	if dt == 0 {
		return nil
	}
	if r.links == nil {
		r.links = map[string]Link{}
		r.apps = map[Key]Totals{}
	}
	before := map[string]NIC{}
	for _, n := range a.NICs {
		if n.Present {
			before[n.Name] = n
		}
	}
	for _, n := range b.NICs {
		if !n.Present {
			continue
		}
		p, ok := before[n.Name]
		if !ok || n.BytesIn < p.BytesIn || n.BytesOut < p.BytesOut {
			return errors.New("Adapter changed. Repeat after reconnection.")
		}
		delete(before, n.Name)
		l := r.links[n.Name]
		l.rx += n.LinkIn * dt
		l.tx += n.LinkOut * dt
		l.inside += float64(n.BytesIn - p.BytesIn)
		l.outside += float64(n.BytesOut - p.BytesOut)
		l.state = n.State
		r.links[n.Name] = l
	}
	if len(before) != 0 {
		return errors.New("Adapter disappeared. Repeat after reconnection.")
	}
	old := map[Key]Route{}
	for _, v := range a.Routes {
		old[Key{v.App, v.Adapter, v.Wired}] = v
	}
	for _, v := range b.Routes {
		k := Key{v.App, v.Adapter, v.Wired}
		o := old[k]
		t := r.apps[k]
		t.down += v.Down - o.Down
		t.up += v.Up - o.Up
		t.starts += v.Connections - o.Connections
		r.apps[k] = t
	}
	r.seconds += dt
	return nil
}
func (r Report) show() string {
	var s strings.Builder
	scale := 8e-6 / r.seconds
	fmt.Fprintf(&s, "Ammar-net  |  %.1f seconds  |  Mbps averaged over the same interval\n\n", r.seconds)
	fmt.Fprintln(&s, "Adapter           IPv4         Windows RX  Tunnel RX   Windows TX  Tunnel TX")
	var names []string
	for name := range r.links {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		n := r.links[name]
		fmt.Fprintf(&s, "%-17s %-12s %9.2f  %9.2f    %9.2f  %9.2f\n", name, n.state, n.rx*scale, n.inside*scale, n.tx*scale, n.outside*scale)
	}
	fmt.Fprintln(&s, "\nTunnel traffic by program (top 10)\nProgram                Adapter          Policy       RX Mbps  TX Mbps   New")
	var keys []Key
	for k, v := range r.apps {
		if v.down+v.up > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { a, b := r.apps[keys[i]], r.apps[keys[j]]; return a.down+a.up > b.down+b.up })
	if len(keys) == 0 {
		fmt.Fprintln(&s, "No application bytes measured in the tunnel.")
	}
	for _, k := range keys[:min(10, len(keys))] {
		t := r.apps[k]
		policy := "Balanced"
		if k.wired {
			policy = "Wired"
		}
		fmt.Fprintf(&s, "%-22s %-16s %-10s %8.2f %8.2f %5d\n", k.app, k.nic, policy, float64(t.down)*scale, float64(t.up)*scale, t.starts)
	}
	fmt.Fprintln(&s, "\nNew = connections or UDP sockets opened during this sample.\nWindows includes all traffic. Tunnel counts relayed payload only.")
	return s.String()
}
func measure() error {
	fmt.Println("Keep both adapters connected and the download running for 12 seconds.")
	a, e := read()
	if e != nil {
		return e
	}
	var r Report
	for i := 0; i < 12; i++ {
		time.Sleep(time.Second)
		b, e := read()
		if e != nil {
			return e
		}
		if e = r.add(a, b); e != nil {
			return e
		}
		a = b
	}
	if r.seconds < 8 {
		return errors.New("Too few fresh samples. Try again.")
	}
	fmt.Println(r.show())
	script := `$ErrorActionPreference='Stop'; $ips=@{}; Get-NetIPAddress | ForEach-Object { $ips[$_.IPAddress]=$_.InterfaceAlias }; $names=@{}; Get-Process | ForEach-Object { $names[$_.Id]=$_.ProcessName }; Get-NetTCPConnection -State Established | Where-Object {$_.LocalAddress -notin @('127.0.0.1','::1') -and $names[$_.OwningProcess] -in @('powershell','pwsh','rclone','curl','aria2c','IDMan','python','python3','Dropbox','wget','robocopy','bitsadmin','node','ffmpeg')} | ForEach-Object { $names[$_.OwningProcess]+' on '+$ips[$_.LocalAddress] } | Group-Object | ForEach-Object { Write-Output ($_.Name+'    '+$_.Count) }`
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
	fmt.Println("Selected apps | established TCP sockets at end (may include idle sockets)")
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Socket counts unavailable.")
	} else if len(out) == 0 {
		fmt.Println("No matching sockets.")
	} else {
		fmt.Print(string(out))
	}
	return nil
}
func main() {
	if e := measure(); e != nil {
		fmt.Println(e)
	}
	fmt.Println("\nPress Enter to close.")
	fmt.Scanln()
}
