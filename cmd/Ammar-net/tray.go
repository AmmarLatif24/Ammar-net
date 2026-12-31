package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"Ammar-net/internal/control"
	"Ammar-net/internal/logx"
	"Ammar-net/internal/platform"
	"Ammar-net/internal/state"
	"Ammar-net/internal/tray"
	"Ammar-net/internal/tun"
)

func cmdTray(args []string) {
	fs := flag.NewFlagSet("tray", flag.ExitOnError)
	var c common
	c.register(fs)
	hidden := fs.Bool("hidden", true, "hide the console window of the elevated process")
	startOff := fs.Bool("off", false, "start with system-wide mode OFF (default: ON)")
	autoPause := fs.Bool("auto-pause", true, "always active on Windows. Pause by itself when fewer than two connections work, and resume when two do (pausing by hand always wins)")
	fs.Parse(args)

	if !platform.IsAdmin() {
		child := append([]string{"tray"}, args...)
		if c.stateDir != state.DefaultDir() { // the macOS passwordless rule only matches a bare `tray`
			child = append(child, "-state-dir", c.stateDir)
		}
		if err := platform.RelaunchTray(child, *hidden && runtime.GOOS != "windows"); err != nil {
			die(err)
		}
		fmt.Println("Approve the admin prompt. Look for the Ammar-net icon in the system tray (^ overflow arrow) or menu bar.")
		return
	}
	if !claimTray(platform.SingleInstance, time.Sleep) {
		const msg = "Ammar-net is already running. Open the hidden icons by the clock. If merging is paused, check Custom Schedule and the two connections."
		if runtime.GOOS == "windows" && !control.Scheduled() {
			control.Notify(msg)
		} else {
			fmt.Println(msg)
		}
		return
	}
	if c.logFile == "" {
		c.stats = 0 // nobody is watching a hidden console
		if !platform.HasConsole() {
			c.logFile = filepath.Join(c.stateDir, "Ammar-net.log") // windowless build: keep a log for diagnosis
		}
	}
	if err := c.setup(); err != nil {
		die(err)
	}
	// Only the owner of the instance mutex can discard old session commands.
	if runtime.GOOS == "windows" {
		for _, name := range []string{"quit", "on", "off"} {
			state.TakeMarker(c.stateDir, name)
		}
		state.Clear(c.stateDir)
	}
	if err := platform.CheckDriver(); err != nil {
		die(err)
	}

	t := tun.New(nil)
	t.MTU = c.mtu
	mode := func() string {
		if t.IsOn() {
			return "system-wide (tray)"
		}
		return ""
	}
	c.waitForLinks = runtime.GOOS == "windows"
	sched, bal, err := c.boot(mode)
	if err != nil {
		die(err)
	}
	t.B = bal

	// Started at sign-in this process can beat the desktop shell by a fraction of a second. With no
	// taskbar the tray library fails to create the icon and never becomes ready, so wait for it.
	wait := 3 * time.Minute
	if runtime.GOOS == "windows" && !control.Scheduled() {
		wait = 10 * time.Second
	}
	if !platform.WaitForTray(wait) {
		logx.Printf("warning: taskbar not found after 3 minutes, trying anyway\n")
	}
	ready := make(chan struct{})
	go func() { // safety net: if the icon still can't be created, exit so autostart can retry
		select {
		case <-ready:
		case <-time.After(30 * time.Second):
			logx.Printf("error: tray icon did not initialise within 30s; exiting so autostart can restart it\n")
			if runtime.GOOS == "windows" && !control.Scheduled() {
				platform.ShowError("Tray initialization timed out. Check Windows Security protection history and Check-Startup.cmd.")
			}
			os.Exit(4)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { // logout, `launchctl bootout`, kill: turn off cleanly instead of leaving routes behind
		<-sig
		t.Close()
		state.Clear(c.stateDir)
		os.Exit(0)
	}()
	tray.Run(t, sched, bal, c.stateDir, version, !*startOff, *autoPause, ready)
}

// A second launch immediately after Quit can overlap device teardown.
func claimTray(try func() bool, sleep func(time.Duration)) bool {
	for i := 0; i < 32; i++ {
		if try() {
			return true
		}
		sleep(250 * time.Millisecond)
	}
	return try()
}
