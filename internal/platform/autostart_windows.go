package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const taskName = "Ammar-net"

// trayExe prefers the windowless tray build installed next to this exe.
func trayExe() string {
	exe, _ := os.Executable()
	gui := filepath.Join(filepath.Dir(exe), "Ammar-net-tray.exe")
	if _, err := os.Stat(gui); err == nil {
		return gui
	}
	return exe
}

// Autostart turns start-at-sign-in "on" or "off", or prints its "status".
func Autostart(action string) error {
	if action == "status" {
		if AutostartEnabled() {
			fmt.Println("autostart is ON (starts at sign-in, no UAC prompt).")
		} else {
			fmt.Println("autostart is OFF.")
		}
		return nil
	}
	if !IsAdmin() {
		return RelaunchElevated([]string{"autostart", action}, false)
	}
	if action == "off" {
		if !taskExists() {
			fmt.Println("autostart is already OFF.")
			return nil
		}
		if err := SetAutostart(false); err != nil {
			return err
		}
		fmt.Println("autostart is OFF.")
		return nil
	}
	if err := SetAutostart(true); err != nil {
		return err
	}
	fmt.Println("autostart is ON: Ammar-net starts at sign-in without a UAC prompt.")
	return nil
}

// AutostartEnabled reports whether Ammar-net starts at sign-in.
func taskExists() bool { return run("schtasks", "/Query", "/TN", taskName) == nil }

func AutostartEnabled() bool {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false
	}
	cmd := exec.Command("schtasks", "/Query", "/TN", taskName, "/XML")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	account := os.Getenv("USERDOMAIN") + `\` + os.Getenv("USERNAME")
	return err == nil && taskMatches(out, trayExe(), user.User.Sid.String(), account)
}

// SetAutostart adds or removes the sign-in task. It needs admin, which the tray has.
func SetAutostart(on bool) error {
	if !on {
		if !taskExists() {
			return nil
		}
		return run("schtasks", "/Delete", "/F", "/TN", taskName)
	}
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	user := tokenUser.User.Sid.String()
	// Next to the program, not in Temp: there any program running as this user, without admin rights, could
	// swap the file before schtasks reads it, and the task runs with admin rights at every sign-in.
	f, err := os.CreateTemp(filepath.Dir(trayExe()), "task-*.xml")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(utf16le(taskXML(user, trayExe())))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := run("schtasks", "/Create", "/F", "/TN", taskName, "/XML", tmp); err != nil {
		return err
	}
	if !AutostartEnabled() {
		return fmt.Errorf("could not verify the Ammar-net sign-in task for this Windows account")
	}
	return nil
}

// HasConsole is false for the windowless tray build and for a double-clicked GUI launch.
func HasConsole() bool {
	r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
	return r != 0
}

// ShowError is how the windowless build reports a fatal error: there is no console to print to.
func ShowError(msg string) {
	t, _ := windows.UTF16PtrFromString(msg)
	c, _ := windows.UTF16PtrFromString("Ammar-net")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONERROR)
}
