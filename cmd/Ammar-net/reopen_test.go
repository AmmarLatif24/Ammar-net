package main

import (
	"testing"
	"time"
)

func TestRapidReopen(t *testing.T) {
	for _, release := range []int{1, 8, 32, 100} {
		tries := 0
		got := claimTray(func() bool { tries++; return tries >= release }, func(d time.Duration) {
			if d != 250*time.Millisecond {
				t.Fatal(d)
			}
		})
		if got != (release <= 33) || tries != min(33, release) {
			t.Fatalf("release %d, got %v, tries %d", release, got, tries)
		}
	}
}
