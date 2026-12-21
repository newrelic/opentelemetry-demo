package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func testLicenseKey() string { return strings.Repeat("a", 36) + "NRAL" }

func testUserAPIKey() string { return "NRAK-" + strings.Repeat("A", 27) }

func newTestCmd(settings ...setting) *cobra.Command {
	cmd := &cobra.Command{Use: "test"}
	addFlags(cmd, settings...)
	return cmd
}

func newTestSession(t *testing.T, cmd *cobra.Command) *session {
	t.Helper()
	return &session{cmd: cmd, repo: &Repo{Root: t.TempDir()}, run: &Runner{}, saved: map[string]string{}}
}

func clearNREnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{regionSetting.Env, licenseKeySetting.Env, apiKeySetting.Env,
		"TF_VAR_newrelic_region", "TF_VAR_newrelic_api_key", "IS_OPENSHIFT_CLUSTER"} {
		t.Setenv(k, "")
	}
}

func writeChartVersions(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "k8s"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, chartVersionsFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != mode {
		t.Errorf("%s mode = %o, want %o", path, got, mode)
	}
}

func countEntry(env []string, entry string) int {
	n := 0
	for _, kv := range env {
		if kv == entry {
			n++
		}
	}
	return n
}

func countKey(env []string, key string) int {
	n := 0
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); ok && k == key {
			n++
		}
	}
	return n
}
