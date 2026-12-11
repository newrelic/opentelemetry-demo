package main

import (
	"fmt"
	"strings"
)

// cleanup collects the failures of an uninstall, which keeps going after a
// step fails so that it removes as much as it can.
type cleanup struct {
	failures []string
}

func (c *cleanup) check(what string, err error) bool {
	if err == nil {
		return true
	}
	fmt.Printf("%sFailed to %s: %v. Continuing with the rest of the uninstall.%s\n", colorRed, what, err, colorReset)
	c.failures = append(c.failures, fmt.Sprintf("%s: %v", what, err))
	return false
}

func (c *cleanup) err() error {
	if len(c.failures) == 0 {
		return nil
	}
	steps := "1 step"
	if len(c.failures) > 1 {
		steps = fmt.Sprintf("%d steps", len(c.failures))
	}
	return fmt.Errorf("the uninstall finished, but %s failed:\n  - %s", steps, strings.Join(c.failures, "\n  - "))
}
