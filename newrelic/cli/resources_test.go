package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeTerraform puts a terraform script first in PATH that logs its arguments.
// With TF_FAKE_FAIL set it prints TF_FAKE_OUTPUT and fails on apply.
func fakeTerraform(t *testing.T) (logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake terraform is a shell script")
	}
	dir := t.TempDir()
	logPath = filepath.Join(dir, "terraform.log")
	script := `#!/bin/sh
echo "$*" >> "$TF_FAKE_LOG"
case "$*" in
  *" apply"*) if [ -n "$TF_FAKE_FAIL" ]; then echo "$TF_FAKE_OUTPUT"; exit 1; fi;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "terraform"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TF_FAKE_LOG", logPath)
	t.Setenv("TF_FAKE_FAIL", "")
	t.Setenv("TF_FAKE_OUTPUT", "")
	return logPath
}

func terraformCalls(t *testing.T, logPath string) []string {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func resourcesSession(t *testing.T, autoApprove bool) *session {
	t.Helper()
	clearNREnv(t)
	s := newTestSession(t, newTestCmd())
	s.autoApprove = autoApprove
	return s
}

func writeResourcesState(t *testing.T, s *session) {
	t.Helper()
	dir := s.repo.Path("terraform", moduleResources)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(`{"resources":[{"type":"x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInstallResourcesInitializesAndApplies(t *testing.T) {
	log := fakeTerraform(t)
	s := resourcesSession(t, true)
	if err := installResources(s); err != nil {
		t.Fatal(err)
	}
	calls := terraformCalls(t, log)
	module := s.repo.Path("terraform", moduleResources)
	if len(calls) != 2 || !strings.HasPrefix(calls[0], "-chdir="+module+" init") || !strings.HasPrefix(calls[1], "-chdir="+module+" apply") {
		t.Fatalf("terraform calls = %q, want init and then apply in %s", calls, module)
	}
	if !strings.Contains(calls[1], "-auto-approve") {
		t.Errorf("apply = %q, want -auto-approve", calls[1])
	}
}

func TestInstallResourcesNeedsApprovalWithoutATerminal(t *testing.T) {
	log := fakeTerraform(t)
	err := installResources(resourcesSession(t, false))
	if err != errTerraformApproval {
		t.Errorf("error = %v, want %v", err, errTerraformApproval)
	}
	if calls := terraformCalls(t, log); len(calls) != 0 {
		t.Errorf("terraform ran before the approval check: %q", calls)
	}
}

func TestInstallResourcesHintsWhenTheServicesAreMissing(t *testing.T) {
	fakeTerraform(t)
	t.Setenv("TF_FAKE_FAIL", "1")
	t.Setenv("TF_FAKE_OUTPUT", "Error: no entities found for the provided search parameters, please ensure your schema attributes are valid")
	err := installResources(resourcesSession(t, true))
	if err == nil || !strings.Contains(err.Error(), "run validate") {
		t.Errorf("error = %v, want the hint to run validate", err)
	}
}

func TestInstallResourcesNoHintForOtherFailures(t *testing.T) {
	fakeTerraform(t)
	t.Setenv("TF_FAKE_FAIL", "1")
	t.Setenv("TF_FAKE_OUTPUT", "Error: 401 unauthorized")
	err := installResources(resourcesSession(t, true))
	if err == nil || strings.Contains(err.Error(), "run validate") {
		t.Errorf("error = %v, want the plain Terraform failure", err)
	}
}

func TestUninstallResourcesWithoutState(t *testing.T) {
	log := fakeTerraform(t)
	if err := uninstallResources(resourcesSession(t, true)); err != nil {
		t.Fatal(err)
	}
	if calls := terraformCalls(t, log); len(calls) != 0 {
		t.Errorf("terraform ran without any state: %q", calls)
	}
}

func TestUninstallResourcesDestroys(t *testing.T) {
	log := fakeTerraform(t)
	s := resourcesSession(t, true)
	writeResourcesState(t, s)
	if err := uninstallResources(s); err != nil {
		t.Fatal(err)
	}
	calls := terraformCalls(t, log)
	if len(calls) != 2 || !strings.Contains(calls[0], " init") || !strings.Contains(calls[1], " destroy") {
		t.Errorf("terraform calls = %q, want init and then destroy", calls)
	}
}

func TestUninstallResourcesNeedsApprovalWithoutATerminal(t *testing.T) {
	log := fakeTerraform(t)
	s := resourcesSession(t, false)
	writeResourcesState(t, s)
	if err := uninstallResources(s); err != errTerraformApproval {
		t.Errorf("error = %v, want %v", err, errTerraformApproval)
	}
	if calls := terraformCalls(t, log); len(calls) != 0 {
		t.Errorf("terraform ran before the approval check: %q", calls)
	}
}

func TestMissingEntities(t *testing.T) {
	coloured := "\x1b[31m│\x1b[0m \x1b[1m\x1b[31mError: \x1b[0m\x1b[1mno entities found for the provided search\x1b[0m\n" +
		"\x1b[31m│\x1b[0m \x1b[1mparameters, please ensure your schema attributes are valid\x1b[0m\n"
	for name, tc := range map[string]struct {
		output string
		want   bool
	}{
		"the provider's message": {"Error: no entities found for the provided search parameters, please ensure your schema attributes are valid", true},
		"coloured and wrapped":   {coloured, true},
		"another entity error":   {"Error: entity not found", false},
		"an auth failure":        {"Error: 401 unauthorized", false},
		"a plan":                 {"Plan: 12 to add, 0 to change", false},
		"empty":                  {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := missingEntities(tc.output); got != tc.want {
				t.Errorf("missingEntities() = %v, want %v", got, tc.want)
			}
		})
	}
}
