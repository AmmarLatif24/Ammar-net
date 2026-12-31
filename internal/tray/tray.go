// Package tray is the notification-area icon: green/grey for on/off, live speeds on hover, and
// a menu to pause, change the IPv6 mode, start at sign-in or quit.
package tray

import (
	"fmt"
	"math"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"

	"fyne.io/systray"

	"Ammar-net/internal/control"
	"Ammar-net/internal/engine"
	"Ammar-net/internal/icon"
	"Ammar-net/internal/logx"
	"Ammar-net/internal/nics"
	"Ammar-net/internal/platform"
	"Ammar-net/internal/provider"
	"Ammar-net/internal/schedule"
	"Ammar-net/internal/state"
	"Ammar-net/internal/tun"
)

const trayRows = 4 // adapters shown in the menu; extra rows stay hidden

// Run shows the tray icon and blocks until Quit, and closes ready once the icon exists. With
// startOn it merges as soon as it can (at once, or, with autoPause, once two connections work).
func Run(t *tun.Tun, sched *engine.Scheduler, bal *engine.Balancer, stateDir, version string, startOn, autoPause bool, ready chan struct{}) {
	ui := &trayUI{tun: t, sched: sched, bal: bal, stateDir: stateDir, version: version, startOn: startOn,
		iconOn: icon.Tray(true), iconOff: icon.Tray(false), ready: ready}
	ui.ap.enabled = autoPause || runtime.GOOS == "windows"
	ui.providers = provider.New()
	defer ui.providers.Close()
	exit := sync.OnceFunc(func() { t.Close(); state.Clear(stateDir); removeTraySpeed() })
	ui.shutdown = exit
	systray.Run(ui.onReady, exit)
	exit() // macOS's Run returns on Quit without calling onExit; both are idempotent
}

type trayUI struct {
	shutdown                             func()
	weekItem, overrideItem, passwordItem *menuItem
	tun                                  *tun.Tun
	bal                                  *engine.Balancer
	sched                                *engine.Scheduler
	stateDir                             string
	version                              string
	startOn                              bool
	iconOn                               []byte
	iconOff                              []byte
	ready                                chan struct{} // closed once the tray icon exists

	lastArmed bool
	links     schedule.Links
	pause     schedule.Pause
	ap        autoPauser

	limitClicks chan limitClick
	rowNames    [trayRows]string
	limitUnlim  [trayRows]*menuItem
	limitPreset [trayRows][]*menuItem

	header, toggleItem, v6Item, autoItem, signInItem *menuItem
	coolItem, gameItem                               *menuItem
	versionItem                                      *menuItem
	updatesItem                                      *menuItem
	speedItem                                        *menuItem // macOS and Windows, else nil
	showSpeed                                        bool
	lastSpeed                                        string
	checkUpdates, updateShown                        atomic.Bool
	recheck                                          chan struct{}
	newRelease                                       chan string // from watchUpdates to the menu loop
	rows                                             []*menuItem
	lastOn                                           *bool
	lastHeader                                       string
	lastTip                                          string
	lastRows                                         [trayRows]string
	lastErr                                          string
	busyUntil                                        time.Time
	ispItem                                          *menuItem
	prefs                                            state.TrayPreferences
	providers                                        *provider.Resolver
	adaptersKey                                      string
	adapters                                         []nics.Nic
	kinds                                            map[string]nics.Kind
	lastKinds                                        [trayRows]nics.Kind
}

func (u *trayUI) setupMenu() *menuItem {
	var err error
	u.prefs, err = state.LoadTrayPreferences(u.stateDir)
	if err != nil {
		logx.Printf("warning: tray preferences: %v\n", err)
	}
	if u.ready != nil {
		close(u.ready)
	}
	systray.SetIcon(u.iconOff)
	systray.SetTooltip("Ammar-net")
	settings, _ := state.LoadSettings(u.stateDir) // a bad file was already reported at start
	startMenu(settings.PlainMenu)
	u.header = addMenuItem("Ammar-net", "")
	u.header.Disable()
	addSeparator()
	u.limitClicks = make(chan limitClick, trayRows)
	for i := 0; i < trayRows; i++ {
		r := addMenuItem("", "Click to cap this adapter's speed (download and upload)")
		setAdapterIcon(r, nics.Unknown)
		u.rows = append(u.rows, r)
		addLimit := func(mbitPerSec float64, title string) *menuItem {
			it := r.AddSubMenuItemCheckbox(title, limitTip(mbitPerSec), false)
			go func() {
				for range it.ClickedCh {
					u.limitClicks <- limitClick{row: i, mbitPerSec: mbitPerSec}
				}
			}()
			return it
		}
		u.limitUnlim[i] = addLimit(0, "Unlimited")
		for _, mbitPerSec := range limitPresets {
			u.limitPreset[i] = append(u.limitPreset[i], addLimit(mbitPerSec, limitText(mbitPerSec)))
		}
		// Add the children while the row is still in the menu: on Windows a hidden item is
		// removed from the menu, so converting it to a submenu afterwards fails and only the
		// entries added later (when they are first checked) would appear.
		r.Hide()
	}
	addSeparator()
	u.ispItem = addMenuItemCheckbox("Show ISP Names", "Asks isp-api.net-merge.org, the upstream lookup with no logs, through each adapter; it sees that adapter's public IP. On until you untick it.", u.prefs.LookupISP)
	u.v6Item = addMenuItemCheckbox("Use All Adapters", "Ticked: apps are pushed to IPv4 so every adapter is used. Unticked: IPv6 is allowed and funnels onto the adapters that have it.", u.bal.V6Mode() == engine.V6Auto)
	u.gameItem = addMenuItemCheckbox("Game Mode", "Detects active game or voice UDP streams and keeps new downloads off that connection.", u.sched.GameMode())
	u.autoItem = addMenuItemCheckbox("Auto-Pause", "Pauses merging by itself when fewer than two connections have internet, and starts it again when a second one works. Pausing or starting by hand always wins.", u.ap.enabled)
	u.coolItem = addMenuItemCheckbox("Cool Down Phone", coolTip(u.sched.CoolRate()), u.sched.PhoneCooling())
	if runtime.GOOS == "windows" {
		u.autoItem.SetTitle("Auto-Pause (always on)")
		u.autoItem.Disable()
	}
	if runtime.GOOS == "windows" {
		u.weekItem = addMenuItem("Custom Schedule...", "Choose stop and resume times by day")
		u.overrideItem = addMenuItem("Ignore Schedule for 1 Hour", "The two-link requirement still applies")
		u.passwordItem = addMenuItem("Change Password...", "Change the password for protected controls")
	}
	u.signInItem = addMenuItemCheckbox("Start at Sign-In", "Starts Ammar-net when you sign in, with no password or admin prompt.", platform.AutostartEnabled())
	u.checkUpdates.Store(false)
	u.recheck = make(chan struct{}, 1)
	u.newRelease = make(chan string)
	u.updatesItem = addMenuItemCheckbox("Private build", "Install a newer Ammar-net package to update.", false)
	u.updatesItem.Disable()
	u.showSpeed = !settings.HideSpeed
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" { // Linux panels: Ammar-net status -waybar
		u.speedItem = addMenuItemCheckbox("Show Speed", "Shows download and upload beside the icon: all connections while merging, the default one while paused.", u.showSpeed)
		setSymbol(u.speedItem, "speed")
	}
	u.toggleItem = addMenuItem("Start Merging", "")
	u.versionItem = addMenuItem(versionLabel(u.version), "Installed Ammar-net version")
	u.versionItem.Disable()
	quit := addMenuItem("Quit", "Turns system-wide mode off and exits")
	for it, name := range map[*menuItem]string{
		u.header: "speed", u.ispItem: "isp", u.v6Item: "globe", u.gameItem: "game",
		u.autoItem: "link", u.coolItem: "cool", u.signInItem: "person", u.updatesItem: "sync", u.toggleItem: "play",
		u.versionItem: "info", quit: "power",
	} {
		setSymbol(it, name)
	}
	return quit
}

func clicks(it *menuItem) <-chan struct{} {
	if it == nil {
		return nil
	}
	return it.ClickedCh
}

// Keep the link and time checks running even when a password or settings
// dialog is left open. Only the main tray goroutine manipulates the tunnel.
func (u *trayUI) approve(label string, edit func()) bool {
	return u.dialog(func() bool { return control.Approve(label) }, edit)
}
func (u *trayUI) dialog(authorize func() bool, edit func()) bool {
	if runtime.GOOS != "windows" {
		return true
	}
	result := make(chan bool, 1)
	go func() {
		ok := authorize()
		if ok && edit != nil {
			edit()
		}
		result <- ok
	}()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case yes := <-result:
			return yes
		case <-t.C:
			u.scheduleTick(time.Now())
			u.refresh()
		}
	}
}

// Complete route and device cleanup before hiding the icon. Never let a
// stalled shell message loop hold the instance mutex after an approved quit.
func (u *trayUI) quit() {
	if runtime.GOOS == "windows" {
		u.shutdown()
		time.AfterFunc(4*time.Second, func() { os.Exit(0) })
	}
	systray.Quit()
}
func (u *trayUI) onReady() {
	quit := u.setupMenu()
	// This private build has no release feed.

	go func() {
		u.ap.start(u.startOn)
		switch {
		case u.scheduleTick(time.Now()):
		case !u.startOn:
		case u.ap.enabled:
			// Merging starts when two connections work. The adapter is made now, before a phone is
			// plugged in, because on macOS making it later would drop that phone's link.
			if err := u.tun.Warm(); err != nil {
				logx.Printf("warning: %v\n", err)
			}
		default:
			u.turn(true)
		}
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			u.refresh()
			select {
			case <-clicks(u.weekItem):
				u.approve("Open Custom Schedule", control.Edit)
				u.scheduleTick(time.Now())
			case <-clicks(u.passwordItem):
				u.dialog(control.ApproveChange, control.Change)
			case <-clicks(u.overrideItem):
				cancel := schedule.Overridden(time.Now())
				if u.approve("Change one-hour schedule override", nil) {
					if cancel {
						schedule.OverrideUntil(time.Time{})
					} else {
						schedule.OverrideUntil(time.Now().Add(time.Hour))
						u.ap.userSet(true, u.usable())
					}
					u.scheduleTick(time.Now())
				}
			case <-u.ispItem.ClickedCh:
				if !u.approve("Change ISP display", nil) {
					continue
				}
				u.toggleISP()
			case <-u.toggleItem.ClickedCh:
				if !u.approve("Change merging state", nil) {
					continue
				}
				if runtime.GOOS == "windows" {
					u.manual(u.ap.manualOff)
				} else {
					u.manual(!u.tun.IsOn())
				}
			case <-u.gameItem.ClickedCh:
				if !u.approve("Change Game Mode", nil) {
					continue
				}
				on := !u.gameItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.GameMode = on }); err != nil {
					u.lastErr = "keep a connection free: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.gameItem.Check()
				} else {
					u.gameItem.Uncheck()
				}
				u.sched.SetGameMode(u.gameItem.Checked())
			case <-u.autoItem.ClickedCh:
				if !u.approve("Change Auto-Pause", nil) {
					continue
				}
				if u.autoItem.Checked() {
					u.autoItem.Uncheck()
				} else {
					u.autoItem.Check()
				}
				u.ap.setEnabled(u.autoItem.Checked(), u.tun.IsOn())
			case <-u.signInItem.ClickedCh:
				if !u.approve("Change Start at Sign-In", nil) {
					continue
				}
				on := !u.signInItem.Checked()
				u.lastErr = ""
				if err := platform.SetAutostart(on); err != nil {
					u.lastErr = "start at sign-in: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.signInItem.Check()
				} else {
					u.signInItem.Uncheck()
				}
			case <-u.v6Item.ClickedCh:
				if !u.approve("Change adapter selection", nil) {
					continue
				}
				if u.v6Item.Checked() {
					u.v6Item.Uncheck()
					u.bal.SetV6Mode(engine.V6On)
				} else {
					u.v6Item.Check()
					u.bal.SetV6Mode(engine.V6Auto)
				}
			case <-u.coolItem.ClickedCh:
				if !u.approve("Change phone cooling", nil) {
					continue
				}
				on := !u.coolItem.Checked()
				u.lastErr = ""
				// Saved first, so the box never shows a choice that is gone after a restart.
				if err := u.saveSetting(func(s *state.Settings) { s.PhoneCooling = on }); err != nil {
					u.lastErr = "cool down phone hotspots: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
				} else if on {
					u.coolItem.Check()
				} else {
					u.coolItem.Uncheck()
				}
				u.sched.SetPhoneCooling(u.coolItem.Checked())
			case <-u.speedClicks():
				if !u.approve("Change speed display", nil) {
					continue
				}
				on := !u.speedItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.HideSpeed = !on }); err != nil {
					u.lastErr = "show speed: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.speedItem.Check()
				} else {
					u.speedItem.Uncheck()
				}
				u.showSpeed = on
			case latest := <-u.newRelease:
				if u.checkUpdates.Load() { // not unticked meanwhile
					u.showUpdate(latest)
				}
			case <-u.updatesItem.ClickedCh:
				if !u.approve("Change update settings", nil) {
					continue
				}
				on := !u.updatesItem.Checked()
				u.lastErr = ""
				if err := u.saveSetting(func(s *state.Settings) { s.NoUpdateCheck = !on }); err != nil {
					u.lastErr = "check for updates: " + err.Error()
					logx.Printf("error: %s\n", u.lastErr)
					continue
				}
				if on {
					u.updatesItem.Check()
				} else {
					u.updatesItem.Uncheck()
				}
				u.setUpdateCheck(on)
			case <-u.versionItem.ClickedCh:
				if err := platform.OpenURL(u.versionURL()); err != nil {
					logx.Printf("error: opening the release page: %v\n", err)
				}
			case c := <-u.limitClicks:
				if !u.approve("Change adapter bandwidth limit", nil) {
					continue
				}
				if c.name != "" {
					u.applyLimit(c.name, c.mbitPerSec)
				} else {
					u.applyLimit(u.rowNames[c.row], c.mbitPerSec)
				}
			case <-quit.ClickedCh:
				if !u.approve("Quit Ammar-net", nil) {
					continue
				}
				u.quit()
				return
			case <-tick.C:
				if req, ok := state.TakeAlias(u.stateDir); ok && u.approve("CLI request to change an adapter name", nil) {
					if err := state.SetAlias(u.stateDir, req.Adapter, req.Alias); err != nil {
						u.lastErr = "alias: " + err.Error()
					} else if p, err := state.LoadTrayPreferences(u.stateDir); err == nil {
						u.applyPrefs(p)
					}
				}
				if req, ok := state.TakeLimit(u.stateDir); ok && u.approve("CLI request to change a bandwidth limit", nil) { // `Ammar-net limit ...` from a terminal
					u.applyLimit(req.Adapter, req.Mbps)
				}
				switch { // `Ammar-net on|off|quit` from a terminal
				case state.TakeMarker(u.stateDir, "quit"):
					if !u.approve("CLI request to quit Ammar-net", nil) {
						continue
					}
					u.quit()
					return
				case state.TakeMarker(u.stateDir, "off"):
					if !u.approve("CLI request to pause merging", nil) {
						continue
					}
					u.manual(false)
				case state.TakeMarker(u.stateDir, "on"):
					if !u.approve("CLI request to start merging", nil) {
						continue
					}
					u.manual(true)
				}
				if u.scheduleTick(time.Now()) {
					continue
				}
				switch u.ap.tick(time.Now(), u.tun.IsOn(), u.usable(), u.movingFlows()) {
				case autoPause:
					u.turn(false)
				case autoResume:
					if u.turn(true); !u.tun.IsOn() {
						u.ap.resumeFailed()
					}
				}
			}
		}
	}()
}

// manual is a switch by the user (menu or `Ammar-net on|off`), which pausing by itself must respect.
func (u *trayUI) manual(on bool) {
	if !on {
		schedule.OverrideUntil(time.Time{})
	}
	u.ap.userSet(on, u.usable())
	if runtime.GOOS == "windows" {
		u.scheduleTick(time.Now())
		return
	}
	if schedule.Quiet(time.Now()) {
		u.scheduleTick(time.Now())
		return
	}
	u.turn(on)
}

func (u *trayUI) scheduleTick(now time.Time) bool {
	if runtime.GOOS == "windows" {
		u.links.Check(now, u.tun.IsOn(), !u.ap.manualOff, u.sched.Snapshot(), func(on bool) bool { u.turn(on); return u.tun.IsOn() == on })
		if u.links.Status != "" && u.links.Status != "Checking connections" {
			u.lastErr = ""
		}
		return true
	}
	return u.pause.Check(now, u.tun.IsOn(), !u.ap.manualOff, func(on bool) bool { u.turn(on); return u.tun.IsOn() == on })
}

// usable is how many connections reach the internet right now.
func (u *trayUI) usable() (n int) {
	for _, s := range u.sched.Snapshot() {
		if s.Present && (s.State == "up" || s.State6 == "up") {
			n++
		}
	}
	return n
}

// movingFlows is how many connections Ammar-net is relaying while data is really moving. Idle
// keep-alive connections are always open, so they don't count and don't hold back a pause.
func (u *trayUI) movingFlows() (n int64) {
	var rate float64
	for _, s := range u.sched.Snapshot() {
		if s.Present {
			n += s.Active
			rate += s.RateIn + s.RateOut
		}
	}
	if rate < quietRate {
		return 0
	}
	return n
}

func (u *trayUI) turn(on bool) {
	u.lastErr = ""
	if !on {
		u.tun.Off()
		state.Clear(u.stateDir)
		return
	}
	u.setHeader("Turning On...")
	if err := u.tun.On(); err != nil {
		u.lastErr = err.Error()
		logx.Printf("error: %v\n", err)
	}
}

func (u *trayUI) setHeader(s string) {
	if s != u.lastHeader {
		u.header.SetTitle(s)
		u.lastHeader = s
	}
}

func (u *trayUI) refresh() {
	on := u.tun.IsOn()
	var live []engine.SlotStats
	for _, s := range u.sched.Snapshot() {
		if s.Present {
			live = append(live, s)
		}
	}
	u.refreshMenu(on, live)
}

func (u *trayUI) refreshMenu(on bool, live []engine.SlotStats) {
	u.refreshMetadata(live)
	armed := on || (runtime.GOOS == "windows" && !u.ap.manualOff)
	if u.lastOn == nil || *u.lastOn != on || u.lastArmed != armed {
		if on {
			systray.SetIcon(u.iconOn)
			u.toggleItem.SetTitle("Pause Merging")
			setSymbol(u.toggleItem, "pause")
		} else {
			systray.SetIcon(u.iconOff)
			if armed {
				u.toggleItem.SetTitle("Pause Automatic Start")
			} else {
				u.toggleItem.SetTitle("Start Merging")
			}
			setSymbol(u.toggleItem, "play")
		}
		u.lastOn = &on
		u.lastArmed = armed
	}

	// Speeds are each adapter's real traffic from the OS's counters, i.e. every app (qBittorrent binds
	// to adapters directly and never passes through Ammar-net), and they are shown even when paused.
	var down, up float64
	for _, s := range live {
		down += s.LinkIn
		up += s.LinkOut
	}
	u.refreshSpeed(on, live)
	state := stateWord(on)
	if u.overrideItem != nil {
		if schedule.Overridden(time.Now()) {
			u.overrideItem.SetTitle("Cancel Schedule Override")
			if on {
				state = "Merging (override)"
			}
		} else {
			u.overrideItem.SetTitle("Ignore Schedule for 1 Hour")
		}
	}
	if !on && u.ap.enabled && u.ap.waiting && !u.ap.manualOff {
		state = "Paused: One Connection"
	}

	if !on && schedule.Quiet(time.Now()) {
		state = schedule.Reason(time.Now())
	}
	if !on && runtime.GOOS == "windows" && u.links.Status != "" {
		state = u.links.Status
	}
	if u.lastErr != "" {
		u.setHeader("Error: " + shorten(u.lastErr, 70))
	} else {
		u.setHeader(fmt.Sprintf("%s  ·  ↓%s ↑%s Mbps", state, mbps(down), mbps(up)))
	}

	for i, r := range u.rows {
		if i >= len(live) {
			if u.lastRows[i] != "" {
				r.Hide()
				u.lastRows[i] = ""
				u.rowNames[i] = ""
				u.lastKinds[i] = ""
			}
			continue
		}
		s := live[i]
		u.rowNames[i] = s.Name
		isp := u.providers.Get(s.Name)
		txt := menuText(adapterRow(s, on, u.prefs.Aliases[s.Name], isp))
		if txt != u.lastRows[i] {
			r.SetTitle(txt)
			r.Show()
			u.lastRows[i] = txt
		}
		kind := rowKind(u.kinds, s)
		if kind != u.lastKinds[i] {
			setAdapterIcon(r, kind)
			u.lastKinds[i] = kind
		}
		u.showLimit(i, s.LimitMbps)
	}

	// Hover tooltip: one line per adapter, so speeds are visible without opening the menu.
	tipLive := append([]engine.SlotStats(nil), live...)
	for i := range tipLive {
		if alias := u.prefs.Aliases[tipLive[i].Name]; alias != "" {
			tipLive[i].Name = alias
		}
	}
	tip := trayTooltip(state, down, up, tipLive)
	if tip != u.lastTip {
		systray.SetTooltip(tip)
		u.lastTip = tip
	}
}

// refreshMetadata only enumerates hardware when the adapter/address set changes.
// The resolver separately coalesces these UI refreshes into one lookup per address.
func (u *trayUI) refreshMetadata(live []engine.SlotStats) {
	var key strings.Builder
	for _, s := range live {
		fmt.Fprintf(&key, "%s/%s/%s\x00", s.Name, s.IP, s.IP6)
	}
	if key.String() != u.adaptersKey {
		u.adaptersKey = key.String()
		u.kinds = nics.AdapterKinds()
		u.adapters = nil
		for _, s := range live {
			ifc, err := net.InterfaceByName(s.Name)
			if err == nil {
				u.adapters = append(u.adapters, nics.Nic{Name: s.Name, Index: ifc.Index, IP: net.ParseIP(s.IP), IP6: net.ParseIP(s.IP6)})
			}
		}
	}
	u.providers.Refresh(u.adapters, u.prefs.LookupISP)
}

// rowKind is the icon of an adapter's row. The driver and description decide it, except for a link
// the scheduler treats as a phone: an iPhone hotspot joined over Wi-Fi (found by its address) or an
// adapter named with -phone, which its driver doesn't reveal.
func rowKind(kinds map[string]nics.Kind, s engine.SlotStats) nics.Kind {
	if s.Phone {
		return nics.Phone
	}
	if k := kinds[s.Name]; k != "" {
		return k
	}
	return nics.Unknown
}

func (u *trayUI) toggleISP() {
	want := !u.ispItem.Checked() // what the click asked for, whatever the file says by now
	p, err := state.UpdateTrayPreferences(u.stateDir, func(p *state.TrayPreferences) { p.LookupISP = want })
	if err != nil {
		u.lastErr = "ISP lookup preference: " + err.Error()
		logx.Printf("error: %s\n", u.lastErr)
		return
	}
	u.applyPrefs(p)
}

// applyPrefs puts preferences read from disk on screen: Ammar-net isp-names or alias may have
// changed them since the tray started.
func (u *trayUI) applyPrefs(p state.TrayPreferences) {
	u.prefs = p
	if p.LookupISP {
		u.ispItem.Check()
	} else {
		u.ispItem.Uncheck()
	}
	u.providers.Refresh(u.adapters, p.LookupISP) // turning off cancels pending requests now
}

func adapterRow(s engine.SlotStats, on bool, alias, isp string) string {
	name := s.Name
	if alias != "" {
		name = alias
	}
	if isp != "" && isp != name {
		name += " · " + shorten(isp, 45)
	}
	// Keep the numeric traffic suffix left-to-right after an Arabic/Hebrew alias.
	txt := fmt.Sprintf("%s\u200e  ↓%s ↑%s", name, mbps(s.LinkIn), mbps(s.LinkOut))
	if s.LimitMbps > 0 {
		txt += "  max " + strconv.FormatFloat(s.LimitMbps, 'f', -1, 64)
	}
	if on && s.CoolMbps > 0 { // only traffic Ammar-net relays is held back, so say it only while merging
		txt += "  cooling " + strconv.FormatFloat(s.CoolMbps, 'f', -1, 64)
	}
	if s.State != "up" && s.State6 != "up" { // neither family verified yet, or no internet
		txt += "  - " + s.State
	}
	return txt
}

// Windows 11 shows only the first 64 characters of a tray tooltip (measured: the text stopped mid-
// line at exactly 64), although the API accepts 128. So the hover text drops detail until it fits.
const tooltipMax = 63

// stateWord is how the tray names the two states.
func stateWord(on bool) string {
	if on {
		return "Merging"
	}
	return "Paused"
}

// versionLabel is the line above Quit, so a bug report has the version without a terminal.
// Release builds pass "0.3.3" and get "v0.3.3"; a build from source says "dev".
func versionLabel(v string) string {
	if v = strings.TrimSpace(v); v == "" {
		v = "dev"
	}
	return withV(v)
}

// updateLabel is the version line once GitHub has a newer release.
func updateLabel(running string) string { return versionLabel(running) + " (Update Available)" }

// withV adds the "v" that releases are tagged with, unless the build says "dev" or has one already.
func withV(v string) string {
	if v == "" || v == "dev" || strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

// trayTooltip lists each adapter's speed and a Total line, e.g.
//
//	Merging
//	Eth 3 ↓16 ↑0.2
//	Eth 4 ↓79 ↑7.0
//	Total ↓95 ↑7.2 Mbps
//
// It drops detail (the app name, then per-adapter upload, then the unit) until it fits; every
// adapter keeps its download speed and the total is always shown.
func trayTooltip(state string, down, up float64, live []engine.SlotStats) string {
	build := func(head string, withUp bool, unit string) string {
		lines := []string{head}
		for _, s := range live {
			l := shortName(s.Name) + " ↓" + mbps(s.LinkIn)
			if withUp {
				l += " ↑" + mbps(s.LinkOut)
			}
			if s.State == "no internet" && s.State6 != "up" {
				l += " (no net)"
			}
			lines = append(lines, l)
		}
		lines = append(lines, "Total ↓"+mbps(down)+" ↑"+mbps(up)+unit)
		return strings.Join(lines, "\n")
	}
	leanest := build(state, false, "")
	for _, t := range []string{
		build("Ammar-net · "+state, true, " Mbps"),
		build(state, true, " Mbps"),
		build(state, false, " Mbps"),
		leanest,
	} {
		if utf16Len(t) <= tooltipMax {
			return t
		}
	}
	return shorten(leanest, tooltipMax)
}

// shortName keeps adapter names short enough for the tooltip ("Ethernet 3" -> "Eth 3").
var shortNamer = strings.NewReplacer("Ethernet", "Eth", "Wi-Fi", "WiFi", "Local Area Connection", "LAN", "Cellular", "Cell")

func shortName(n string) string { return shortNamer.Replace(n) }

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// mbps formats bytes/s as Mbit/s compactly: one decimal below 10, whole numbers above.
func mbps(bytesPerSec float64) string { return Mbps(bytesPerSec) }

// Mbps writes a rate the way the tray does, for other places that show one.
func Mbps(bytesPerSec float64) string {
	m := bytesPerSec * 8 / 1e6
	if m < 9.95 {
		return fmt.Sprintf("%.1f", m)
	}
	return fmt.Sprintf("%.0f", m)
}

// shorten cuts s to at most n UTF-16 units (what Windows counts), ending in an ellipsis.
func shorten(s string, n int) string {
	if utf16Len(s) <= n {
		return s
	}
	units := 0
	for i, r := range s {
		w := utf16.RuneLen(r)
		if units+w > n-1 {
			return s[:i] + "…"
		}
		units += w
	}
	return s
}

// saveSetting changes one saved tray choice and leaves the others as they are.
func (u *trayUI) saveSetting(set func(*state.Settings)) error {
	s, _ := state.LoadSettings(u.stateDir) // a broken file is replaced
	set(&s)
	return state.SaveSettings(u.stateDir, s)
}

// coolTip explains the opt-in. A phone is always checked for internet gently and kept off light
// traffic when another link is as fast; this box only adds the slowdown, which costs speed.
func coolTip(mbitPerSec float64) string {
	return "Off: a phone hotspot keeps its full speed. Ticked: after 3 minutes of heavy use a phone hotspot is held at " +
		limitText(mbitPerSec) + " until it has had a rest, so it stays cooler. Remembered after a restart."
}

// limitPresets are the caps offered in each adapter's submenu, in Mbit/s.
var limitPresets = []float64{1, 2, 5, 10, 20, 50, 100}

type limitClick struct {
	row        int
	name       string // set by `Ammar-net limit`, which knows the adapter by name, not row
	mbitPerSec float64
}

func limitLabel(mbitPerSec float64) string {
	if mbitPerSec == math.Trunc(mbitPerSec) {
		return fmt.Sprintf("%.0f", mbitPerSec)
	}
	return fmt.Sprintf("%.1f", mbitPerSec)
}

// limitText is a cap as the menu and status line show it, e.g. "12.5 Mbit/s".
func limitText(mbitPerSec float64) string {
	return limitLabel(mbitPerSec) + " Mbit/s"
}

func limitTip(mbitPerSec float64) string {
	if mbitPerSec <= 0 {
		return "No cap: the adapter may use its full speed."
	}
	return "Cap this adapter at " + limitText(mbitPerSec) +
		" for downloads and uploads, across all of its flows. Takes effect immediately."
}

// showLimit ticks the cap the adapter shown in row is using.
func (u *trayUI) showLimit(row int, mbitPerSec float64) {
	tick := func(it *menuItem, want bool) {
		if it != nil && it.Checked() != want {
			if want {
				it.Check()
			} else {
				it.Uncheck()
			}
		}
	}
	tick(u.limitUnlim[row], mbitPerSec <= 0)
	for i, it := range u.limitPreset[row] {
		tick(it, math.Abs(limitPresets[i]-mbitPerSec) < 0.01)
	}
}

// applyLimit caps the adapter with this name; 0 removes the cap. It runs on the menu goroutine,
// so the checkmarks can be updated right away instead of on the next refresh.
func (u *trayUI) applyLimit(name string, mbitPerSec float64) {
	if name == "" {
		return
	}
	u.sched.SetLimit(name, mbitPerSec)
	if err := state.SaveLimits(u.stateDir, u.sched.Limits()); err != nil {
		u.lastErr = "speed limit: " + err.Error()
		logx.Printf("error: %v\n", err)
	}
	for i, n := range u.rowNames {
		if n == name {
			u.showLimit(i, mbitPerSec)
		}
	}
}

// refreshSpeed keeps the speed beside the icon current, if Show Speed is ticked.
func (u *trayUI) refreshSpeed(on bool, live []engine.SlotStats) {
	down, up := "", ""
	if u.speedItem != nil && u.showSpeed {
		if d, p, ok := speedNow(on, live, defaultAddr); ok {
			down, up = mbps(d), mbps(p)
		}
	}
	if key := fmt.Sprint(on, down, " ", up); key != u.lastSpeed {
		setTraySpeed(down, up, on)
		u.lastSpeed = key
	}
}

// speedNow is the traffic to show: every adapter together while merging, else the default adapter's.
func speedNow(on bool, live []engine.SlotStats, defaultAddr func() string) (down, up float64, ok bool) {
	if on {
		for _, s := range live {
			down, up = down+s.LinkIn, up+s.LinkOut
		}
		return down, up, true
	}
	if addr := defaultAddr(); addr != "" {
		for _, s := range live {
			if s.IP == addr || s.IP6 == addr {
				return s.LinkIn, s.LinkOut, true
			}
		}
	}
	return 0, 0, false
}

// defaultAddr is the local address the system would use for the internet, so the default adapter's.
// Connecting a UDP socket only picks the route: nothing is sent.
func defaultAddr() string {
	for _, target := range []string{"1.1.1.1:53", "[2606:4700:4700::1111]:53"} {
		if c, err := net.Dial("udp", target); err == nil {
			addr := c.LocalAddr().(*net.UDPAddr).IP.String()
			c.Close()
			return addr
		}
	}
	return ""
}

// speedClicks is nil, which never fires in a select, where there is no Show Speed box.
func (u *trayUI) speedClicks() <-chan struct{} {
	if u.speedItem == nil {
		return nil
	}
	return u.speedItem.ClickedCh
}
