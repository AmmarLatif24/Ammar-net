package control

import (
	"Ammar-net/internal/schedule"
	"encoding/binary"
	"fmt"
	"golang.org/x/sys/windows"
	"runtime"
	"sync"
	"unicode/utf16"
	"unsafe"
)

var user = windows.NewLazySystemDLL("user32.dll")
var dialog = user.NewProc("DialogBoxIndirectParamW")
var finish = user.NewProc("EndDialog")
var text = user.NewProc("GetDlgItemTextW")
var setText = user.NewProc("SetDlgItemTextW")
var check = user.NewProc("CheckDlgButton")
var checked = user.NewProc("IsDlgButtonChecked")
var msg = user.NewProc("SendDlgItemMessageW")
var popup = user.NewProc("MessageBoxW")
var mutex sync.Mutex

type form struct {
	data   []byte
	fields int
	init   func(uintptr)
	ok     func(uintptr) error
	extra  func(uintptr)
}

func (f *form) words(v ...int) {
	for _, x := range v {
		f.data = binary.LittleEndian.AppendUint16(f.data, uint16(x))
	}
}
func (f *form) dword(x int) { f.words(x, x>>16) }
func (f *form) str(s string) {
	for _, v := range utf16.Encode([]rune(s)) {
		f.words(int(v))
	}
	f.words(0)
}
func makeForm(title string, w, h int) *form {
	f := &form{}
	f.dword(0x80c808c0) // caption, close box, centered modal dialog with font
	f.dword(8)
	f.words(0, 0, 0, w, h, 0, 0)
	f.str(title)
	f.words(9)
	f.str("Segoe UI")
	return f
}
func (f *form) item(kind, id, style, x, y, w, h int, s string) {
	for len(f.data)%4 != 0 {
		f.data = append(f.data, 0)
	}
	f.dword(0x50000000 | style)
	f.dword(0)
	f.words(x, y, w, h, id, 0xffff, kind)
	f.str(s)
	f.words(0)
	f.fields++
	binary.LittleEndian.PutUint16(f.data[8:], uint16(f.fields))
}
func (f *form) label(x, y, w int, s string) { f.item(0x82, 65535, 0x80, x, y, w, 12, s) }
func (f *form) edit(id, x, y, w int, v string, secret bool) {
	style := 0x00810080
	if secret {
		style |= 0x20
	}
	f.item(0x81, id, style, x, y, w, 15, v)
}
func (f *form) buttons(y int, s string) {
	f.item(0x80, 1, 0x10001, 126, y, 72, 17, s)
	f.item(0x80, 2, 0x10000, 204, y, 64, 17, "Cancel")
}
func read(h uintptr, id int) string {
	var a [512]uint16
	text.Call(h, uintptr(id), uintptr(unsafe.Pointer(&a[0])), uintptr(len(a)))
	return windows.UTF16ToString(a[:])
}
func fill(h uintptr, id int, s string) {
	p, _ := windows.UTF16PtrFromString(s)
	setText.Call(h, uintptr(id), uintptr(unsafe.Pointer(p)))
}
func tick(h uintptr, id int, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	check.Call(h, uintptr(id), v)
}
func yes(h uintptr, id int) bool { v, _, _ := checked.Call(h, uintptr(id)); return v == 1 }
func alert(h uintptr, s string) {
	p, _ := windows.UTF16PtrFromString(s)
	t, _ := windows.UTF16PtrFromString("Ammar-net")
	popup.Call(h, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x40030)
}

var active *form
var handler = windows.NewCallback(func(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x110:
		if active.init != nil {
			active.init(h)
		}
		return 1
	case 0x10:
		finish.Call(h, 0)
		return 1
	case 0x111:
		switch w & 65535 {
		case 1:
			if e := active.ok(h); e != nil {
				alert(h, e.Error())
			} else {
				finish.Call(h, 1)
			}
			return 1
		case 2:
			finish.Call(h, 0)
			return 1
		case 3:
			if active.extra != nil {
				active.extra(h)
			}
			return 1
		}
	}
	return 0
})

func (f *form) show() bool {
	mutex.Lock()
	defer mutex.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	active = f
	defer func() { active = nil }()
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	result, _, e := dialog.Call(instance, uintptr(unsafe.Pointer(&f.data[0])), 0, handler, 0)
	runtime.KeepAlive(f)
	if result == ^uintptr(0) {
		alert(0, "Could not open dialog. "+e.Error())
	}
	return result == 1
}
func Approve(action string) bool { return prompt(action, ordinary) }
func ApproveChange() bool {
	return prompt("Enter the password reserved for Change Password.", passwordChange)
}
func prompt(action string, use purpose) bool {
	f := makeForm("Ammar-net  |  Protected control", 280, 86)
	f.label(12, 9, 258, action)
	f.label(12, 31, 60, "Password")
	f.edit(10, 76, 28, 192, "", true)
	f.init = func(h uintptr) { msg.Call(h, 10, 0xc5, 128, 0) }
	f.buttons(56, "Unlock")
	f.ok = func(h uintptr) error {
		var e error
		var key string
		if use == ordinary {
			key, e = get("Verifier", initial)
		}
		if e != nil {
			return e
		}
		ok := permits(use, read(h, 10), key)
		fill(h, 10, "")
		if !ok {
			return fmt.Errorf("Incorrect password. Try again or cancel.")
		}
		return nil
	}
	return f.show()
}
func Change() {
	f := makeForm("Ammar-net  |  Change password", 280, 112)
	f.label(12, 8, 256, "Enter 8 to 128 characters. Keep a private copy.")
	f.label(12, 32, 74, "New password")
	f.edit(10, 88, 29, 180, "", true)
	f.label(12, 55, 74, "Confirm")
	f.edit(11, 88, 52, 180, "", true)
	f.buttons(82, "Save")
	f.ok = func(h uintptr) error {
		p := read(h, 10)
		if len([]rune(p)) < 8 || len(utf16.Encode([]rune(p))) > 128 || p != read(h, 11) {
			return fmt.Errorf("Use 8 to 128 characters and enter the same password twice.")
		}
		if verify(p, changeVerifier) {
			return fmt.Errorf("This password is reserved for changing passwords. Choose a different one.")
		}
		return save("Verifier", newKey(p))
	}
	if f.show() {
		Notify("Everyday password updated. The change-only password is unchanged.")
	}
}
func Notify(s string) {
	p, _ := windows.UTF16PtrFromString(s)
	t, _ := windows.UTF16PtrFromString("Ammar-net")
	popup.Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x40040)
}
func Edit() {
	w := schedule.Current()
	f := makeForm("Ammar-net  |  Custom Schedule", 280, 283)
	f.item(0x80, 10, 0x10003, 12, 9, 255, 13, "Enable weekly schedule")
	f.label(12, 28, 260, "Local time (24-hour). Earlier resume times mean next day.")
	f.label(12, 48, 88, "Pause on")
	f.label(116, 48, 65, "Stop")
	f.label(201, 48, 64, "Resume")
	for row := 0; row < 7; row++ {
		i := (row + 1) % 7
		day := w.Days[i]
		y := 63 + row*22
		f.item(0x80, 20+i, 0x10003, 12, y+1, 99, 13, timeDay(i))
		f.edit(30+i, 116, y, 63, schedule.Clock(day.Stop), false)
		f.edit(40+i, 201, y, 63, schedule.Clock(day.Start), false)
	}
	f.item(0x80, 3, 0x10000, 12, 220, 160, 17, "Copy Monday times to all days")
	f.buttons(253, "Save")
	f.init = func(h uintptr) {
		tick(h, 10, w.Enabled)
		for i, d := range w.Days {
			tick(h, 20+i, d.Enabled)
		}
	}
	f.extra = func(h uintptr) {
		for i := range w.Days {
			fill(h, 30+i, read(h, 31))
			fill(h, 40+i, read(h, 41))
		}
	}
	f.ok = func(h uintptr) error {
		w.Enabled = yes(h, 10)
		for i := range w.Days {
			a, e := schedule.Parse(read(h, 30+i))
			b, e2 := schedule.Parse(read(h, 40+i))
			if e != nil || e2 != nil || a == b {
				return fmt.Errorf("%s needs two different times in HH:MM format.", timeDay(i))
			}
			w.Days[i] = schedule.Day{Enabled: yes(h, 20+i), Stop: a, Start: b}
		}
		return storeWeek(w)
	}
	f.show()
}
func timeDay(i int) string {
	return [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[i]
}
