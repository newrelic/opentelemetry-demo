package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestTerraformModuleDirAndEnv(t *testing.T) {
	clearNREnv(t)
	s := newTestSession(t, newTestCmd())
	tf, err := s.terraform(moduleAccount, map[string]string{"newrelic_region": "EU"})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(s.repo.Root, "terraform", moduleAccount); tf.dir != want {
		t.Errorf("module dir = %q, want %q", tf.dir, want)
	}
	if countEntry(tf.env, "TF_VAR_newrelic_region=EU") != 1 {
		t.Errorf("TF_VAR_newrelic_region not set once in env")
	}
}

func TestTerraformArgs(t *testing.T) {
	dir := filepath.Join("root", "terraform", moduleAccount)
	tf := &terraform{dir: dir, varFiles: []string{filepath.Join("vars", "a.tfvars"), filepath.Join("vars", "b.tfvars")}}
	if got, want := tf.args("apply", "-input=false"), []string{"-chdir=" + dir, "apply", "-input=false"}; !slices.Equal(got, want) {
		t.Errorf("args() = %v, want %v", got, want)
	}
	want := []string{"-var-file=" + filepath.Join("vars", "a.tfvars"), "-var-file=" + filepath.Join("vars", "b.tfvars")}
	if got := tf.varArgs(); !slices.Equal(got, want) {
		t.Errorf("varArgs() = %v, want %v", got, want)
	}
}

func TestVarFiles(t *testing.T) {
	good := filepath.Join(t.TempDir(), "prod.tfvars")
	if err := os.WriteFile(good, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().StringArray("var-file", nil, "")
	if err := cmd.Flags().Set("var-file", good); err != nil {
		t.Fatal(err)
	}
	files, err := newTestSession(t, cmd).varFiles()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{good}) {
		t.Errorf("varFiles() = %v, want %v", files, []string{good})
	}

	missing := &cobra.Command{Use: "test"}
	missing.Flags().StringArray("var-file", nil, "")
	if err := missing.Flags().Set("var-file", filepath.Join(t.TempDir(), "missing.tfvars")); err != nil {
		t.Fatal(err)
	}
	if _, err := newTestSession(t, missing).varFiles(); err == nil || !strings.Contains(err.Error(), "--var-file") {
		t.Errorf("varFiles() with missing file error = %v", err)
	}
}

func TestHasState(t *testing.T) {
	cases := []struct {
		name    string
		create  bool
		content string
		want    bool
	}{
		{"no state file", false, "", false},
		{"state with resources", true, `{"resources":[{"type":"x"}]}`, true},
		{"state without resources", true, `{"resources":[]}`, false},
		{"unreadable state", true, "not json", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestSession(t, newTestCmd())
			tf, err := s.terraform(moduleAccount, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.create {
				if err := os.MkdirAll(tf.dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(tf.dir, "terraform.tfstate"), []byte(tc.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := tf.hasState(); got != tc.want {
				t.Errorf("hasState() = %v, want %v", got, tc.want)
			}
		})
	}
}
