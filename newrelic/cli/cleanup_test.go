package main

import (
	"errors"
	"testing"
)

func TestCleanupCollectsFailures(t *testing.T) {
	c := &cleanup{}
	if !c.check("first step", nil) {
		t.Error("check() with nil error returned false")
	}
	if c.err() != nil {
		t.Errorf("err() with no failures = %v", c.err())
	}
	if c.check("stop containers", errors.New("boom")) {
		t.Error("check() with an error returned true")
	}
	want := "the uninstall finished, but 1 step failed:\n  - stop containers: boom"
	if err := c.err(); err == nil || err.Error() != want {
		t.Errorf("err() = %v, want %q", err, want)
	}
	c.check("remove volumes", errors.New("denied"))
	want = "the uninstall finished, but 2 steps failed:\n  - stop containers: boom\n  - remove volumes: denied"
	if err := c.err(); err == nil || err.Error() != want {
		t.Errorf("err() = %v, want %q", err, want)
	}
}
