package main

import (
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func subcommand(t *testing.T, parent *cobra.Command, name string) *cobra.Command {
	t.Helper()
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	t.Fatalf("%s has no subcommand %q", parent.Name(), name)
	return nil
}

func TestRootCommand(t *testing.T) {
	root := newRootCmd()
	if root.Use != "nr-otel-demo" {
		t.Errorf("root Use = %q, want nr-otel-demo", root.Use)
	}
	for _, flag := range []string{"working-dir", "dry-run", "verbose", "region"} {
		if root.PersistentFlags().Lookup(flag) == nil {
			t.Errorf("root is missing the --%s flag", flag)
		}
	}
}

func TestCommandTree(t *testing.T) {
	want := map[string][]string{
		"install":   {"k8s", "docker", "account", "browser", "resources"},
		"uninstall": {"k8s", "docker", "account", "browser", "resources"},
		"validate":  {"k8s", "docker", "newrelic"},
	}
	root := newRootCmd()
	for action, targets := range want {
		ac := subcommand(t, root, action)
		for _, target := range targets {
			subcommand(t, ac, target)
		}
	}
	if got := len(root.Commands()); got != len(want) {
		t.Errorf("root has %d subcommands, want %d", got, len(want))
	}
}

func TestTargetFlags(t *testing.T) {
	cases := []struct {
		path    []string
		present []string
		absent  []string
	}{
		{[]string{"install", "k8s"}, []string{"license-key", "openshift"}, []string{"api-key"}},
		{[]string{"install", "docker"}, []string{"license-key"}, []string{"openshift"}},
		{[]string{"install", "account"}, []string{"var-file", "tf-auto-approve"}, []string{"license-key"}},
		{[]string{"uninstall", "k8s"}, nil, []string{"license-key", "api-key"}},
		{[]string{"uninstall", "docker"}, nil, []string{"license-key", "api-key"}},
		{[]string{"uninstall", "account"}, []string{"var-file", "tf-auto-approve"}, []string{"license-key"}},
		{[]string{"install", "resources"}, []string{"var-file", "tf-auto-approve"}, []string{"license-key", "api-key", "account-id"}},
		{[]string{"uninstall", "resources"}, []string{"var-file", "tf-auto-approve"}, []string{"license-key", "api-key", "account-id"}},
		{[]string{"validate", "k8s"}, []string{"api-key", "account-id"}, []string{"license-key", "var-file", "tf-auto-approve"}},
		{[]string{"validate", "docker"}, []string{"api-key", "account-id"}, []string{"license-key", "var-file", "tf-auto-approve"}},
		{[]string{"validate", "newrelic"}, []string{"api-key", "account-id"}, []string{"license-key", "var-file", "tf-auto-approve"}},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.path, " "), func(t *testing.T) {
			cmd := newRootCmd()
			for _, name := range tc.path {
				cmd = subcommand(t, cmd, name)
			}
			for _, flag := range tc.present {
				if cmd.Flags().Lookup(flag) == nil {
					t.Errorf("missing --%s", flag)
				}
			}
			for _, flag := range tc.absent {
				if cmd.Flags().Lookup(flag) != nil {
					t.Errorf("unexpected --%s", flag)
				}
			}
		})
	}
}

func TestArgValidation(t *testing.T) {
	for _, args := range [][]string{
		{"bogus"},
		{"install", "bogus"},
		{"install", "k8s", "extra"},
		{"uninstall", "account", "extra"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			root := newRootCmd()
			root.SetOut(io.Discard)
			root.SetErr(io.Discard)
			root.SetArgs(args)
			if err := root.Execute(); err == nil {
				t.Errorf("Execute(%v) succeeded, want an argument error", args)
			}
		})
	}
}
