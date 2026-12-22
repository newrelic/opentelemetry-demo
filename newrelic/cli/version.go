package main

import "fmt"

// Set at build time with -ldflags "-X main.version=... -X main.commit=...".
// A build without them (go run, go build) is a dev build and skips the
// checkout version check.
var (
	version = "dev"
	commit  = ""
)

func versionString() string {
	if commit == "" {
		return version
	}
	return fmt.Sprintf("%s (commit %s)", version, commit)
}
