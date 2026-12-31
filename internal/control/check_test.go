package control

import (
	"os"
	"testing"
)

func TestPasswordChange(t *testing.T) {
	p := "synthetic-test-value"
	a, b := newKey(p), newKey(p)
	if a == b || !verify(p, a) || verify(p+"x", a) || verify(p, "bad") || verify("", b) {
		t.Fatal("password verification")
	}
}
func TestBuildPassword(t *testing.T) {
	if v := os.Getenv("AMMAR_VERIFY_BUILD"); v != "" {
		if !verify(v, initial) || verify(v+"1", initial) {
			t.Fatal("build password")
		}
	}
}
