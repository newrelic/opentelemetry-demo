package main

import (
	"slices"
	"strings"
	"testing"
)

func TestMaskReplacesSecrets(t *testing.T) {
	r := &Runner{}
	r.AddSecret("s3cret-value")
	r.AddSecret("")
	if got, want := r.mask("key=s3cret-value"), "key=****"; got != want {
		t.Errorf("mask() = %q, want %q", got, want)
	}
	if got := r.mask("nothing to hide"); got != "nothing to hide" {
		t.Errorf("mask() changed text without a secret: %q", got)
	}
	if len(r.secrets) != 1 {
		t.Errorf("empty secret was recorded: %v", r.secrets)
	}
}

func TestFirstArg(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"skips flags", []string{"--verbose", "apply", "-auto-approve"}, "apply"},
		{"only flags", []string{"-a", "--b"}, ""},
		{"none", nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := firstArg(tc.args); got != tc.want {
				t.Errorf("firstArg() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCommandSetsEnv(t *testing.T) {
	env := []string{"A=1"}
	if got := command("nr-otel-demo-missing-tool", []string{"x"}, env); !slices.Equal(got.Env, env) {
		t.Errorf("command() Env = %v, want %v", got.Env, env)
	}
	if got := command("nr-otel-demo-missing-tool", nil, nil); got.Env != nil {
		t.Errorf("command() with nil env set Env = %v", got.Env)
	}
}

func TestCheckTools(t *testing.T) {
	if err := checkTools(); err != nil {
		t.Errorf("checkTools() with no tools = %v", err)
	}
	err := checkTools("nr-otel-demo-missing-a", "nr-otel-demo-missing-b")
	want := "required tools not found in PATH: nr-otel-demo-missing-a, nr-otel-demo-missing-b"
	if err == nil || err.Error() != want {
		t.Errorf("checkTools() error = %v, want %q", err, want)
	}
}

func TestDryRunDoesNotExecute(t *testing.T) {
	r := &Runner{DryRun: true}
	if err := r.Run("nr-otel-demo-missing-tool", []string{"apply"}, nil); err != nil {
		t.Errorf("dry-run Run() = %v", err)
	}
	out, err := r.Output("nr-otel-demo-missing-tool", []string{"output"}, nil, "<placeholder>")
	if err != nil || out != "<placeholder>" {
		t.Errorf("dry-run Output() = (%q, %v), want placeholder", out, err)
	}
}

func TestOverrideEnv(t *testing.T) {
	t.Setenv("NR_CLI_TEST_OVERRIDE", "old")
	t.Setenv("NR_CLI_TEST_BLANK", "kept")
	env := overrideEnv(map[string]string{"NR_CLI_TEST_OVERRIDE": "new", "NR_CLI_TEST_BLANK": ""})
	if n := countKey(env, "NR_CLI_TEST_OVERRIDE"); n != 1 {
		t.Errorf("NR_CLI_TEST_OVERRIDE appears %d times, want 1", n)
	}
	if countEntry(env, "NR_CLI_TEST_OVERRIDE=new") != 1 {
		t.Errorf("override value not applied")
	}
	if countEntry(env, "NR_CLI_TEST_BLANK=kept") != 1 {
		t.Errorf("empty override replaced the existing value")
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "NR_CLI_TEST_OVERRIDE=old") {
			t.Errorf("stale value kept: %s", kv)
		}
	}
}
