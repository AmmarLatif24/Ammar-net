package platform

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"strings"
	"unicode/utf16"
)

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// A scheduled task (not a Run-key entry) is what lets an admin-only app start at sign-in without
// a UAC prompt. It's defined by XML because the schtasks command line can't turn off the defaults
// that would break a tray app: "stop after 3 days" and "don't run on battery".
func taskXML(user, exe string) string {
	return `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>Starts Ammar-net (multi-adapter connection balancer) at sign-in.</Description></RegistrationInfo>
  <Triggers><LogonTrigger><Enabled>true</Enabled><UserId>` + xmlEscape(user) + `</UserId><Delay>PT15S</Delay></LogonTrigger></Triggers>
  <Principals><Principal id="Author"><UserId>` + xmlEscape(user) + `</UserId><LogonType>InteractiveToken</LogonType><RunLevel>HighestAvailable</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RestartOnFailure><Interval>PT1M</Interval><Count>5</Count></RestartOnFailure>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author"><Exec><Command>` + xmlEscape(exe) + `</Command><Arguments>tray</Arguments></Exec></Actions>
</Task>`
}

func utf16le(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2+2*len(u))
	b[0], b[1] = 0xFF, 0xFE // BOM
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2+2*i:], c)
	}
	return b
}

// schtasks may return a UTF-16 stream or already converted text.
func taskMatches(data []byte, exe, sid, account string) bool {
	if bytes.HasPrefix(data, []byte{0xff, 0xfe}) || (len(data) > 1 && data[1] == 0) {
		var words []uint16
		for len(data) >= 2 {
			words = append(words, binary.LittleEndian.Uint16(data))
			data = data[2:]
		}
		data = []byte(string(utf16.Decode(words)))
	}
	i := bytes.Index(data, []byte("<Task"))
	if i < 0 {
		return false
	}
	var t struct {
		Enabled *bool  `xml:"Settings>Enabled"`
		Trigger *bool  `xml:"Triggers>LogonTrigger>Enabled"`
		User    string `xml:"Triggers>LogonTrigger>UserId"`
		Owner   string `xml:"Principals>Principal>UserId"`
		Level   string `xml:"Principals>Principal>RunLevel"`
		Logon   string `xml:"Principals>Principal>LogonType"`
		Command string `xml:"Actions>Exec>Command"`
		Args    string `xml:"Actions>Exec>Arguments"`
	}
	if xml.Unmarshal(data[i:], &t) != nil {
		return false
	}
	same := func(v string) bool { return v != "" && (strings.EqualFold(v, sid) || strings.EqualFold(v, account)) }
	return (t.Enabled == nil || *t.Enabled) && (t.Trigger == nil || *t.Trigger) && same(t.User) && same(t.Owner) && t.Level == "HighestAvailable" && t.Logon == "InteractiveToken" && strings.EqualFold(t.Command, exe) && t.Args == "tray"
}
