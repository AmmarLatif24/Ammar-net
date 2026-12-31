package control

import (
	"os"
	"testing"
)

func TestSeparatePasswords(t *testing.T) {
	a, b := os.Getenv("AMMAR_VERIFY_BUILD"), os.Getenv("AMMAR_VERIFY_CHANGE")
	if a == "" || b == "" {
		t.Skip("private build test")
	}
	if !permits(ordinary, a, initial) || permits(ordinary, b, initial) || !permits(passwordChange, b, initial) || permits(passwordChange, a, initial) {
		t.Fatal("incorrect password scope")
	}
	changed := newKey("test only value")
	if permits(ordinary, a, changed) || !permits(ordinary, "test only value", changed) || !permits(passwordChange, b, changed) || permits(passwordChange, "test only value", changed) || permits(ordinary, b, newKey(b)) {
		t.Fatal("change isolation failed")
	}
}
