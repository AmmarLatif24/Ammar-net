//go:build !windows

package control

func Approve(action string) bool { return true }
func Load()                      {}
func Edit()                      {}
func Change()                    {}
func Scheduled() bool            { return false }

func ApproveChange() bool { return true }
func Notify(s string)     {}
