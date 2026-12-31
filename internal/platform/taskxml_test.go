package platform

import (
	"strings"
	"testing"
)

func TestStartupTask(t *testing.T) {
	const sid = "S-1-5-21-123-456-789-1001"
	const account = `TEST\User`
	const exe = `C:\Program Files\A & B\Ammar-net-tray.exe`
	x := taskXML(sid, exe)
	for _, b := range [][]byte{utf16le(x), []byte(x), utf16le(strings.ReplaceAll(x, sid, account))} {
		if !taskMatches(b, exe, sid, account) {
			t.Fatal("enabled task rejected")
		}
	}
	for _, bad := range []string{strings.ReplaceAll(x, sid, "Other"), strings.ReplaceAll(x, "<Enabled>true", "<Enabled>false"), strings.Replace(x, "Ammar-net-tray.exe", "old.exe", 1), strings.Replace(x, "HighestAvailable", "LeastPrivilege", 1), strings.Replace(x, ">tray<", ">run<", 1), ""} {
		if taskMatches(utf16le(bad), exe, sid, account) {
			t.Fatal("invalid task accepted")
		}
	}
	for _, part := range []string{"PT15S", "<StopIfGoingOnBatteries>false", "<DisallowStartIfOnBatteries>false", "<ExecutionTimeLimit>PT0S", "<RestartOnFailure>"} {
		if !strings.Contains(x, part) {
			t.Fatal(part)
		}
	}
}
