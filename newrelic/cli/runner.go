package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner executes external tools. Every command that changes something is
// printed before it runs, with secrets masked, so users can see (and copy)
// exactly what the CLI does. With DryRun set, those commands are only printed.
// With Quiet set, their output is shown only when they fail.
type Runner struct {
	DryRun  bool
	Quiet   bool
	secrets []string
}

func (r *Runner) AddSecret(s string) {
	if s != "" {
		r.secrets = append(r.secrets, s)
	}
}

func (r *Runner) mask(s string) string {
	for _, secret := range r.secrets {
		s = strings.ReplaceAll(s, secret, "****")
	}
	return s
}

func (r *Runner) print(name string, args []string) {
	quoted := make([]string, 0, len(args)+1)
	quoted = append(quoted, name)
	for _, a := range args {
		if strings.ContainsAny(a, " \t\"'{}[]<>$*?;&|") {
			a = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		quoted = append(quoted, a)
	}
	prefix := "+"
	if r.DryRun {
		prefix = "[dry-run]"
	}
	fmt.Printf("%s%s %s%s\n", colorDim, prefix, r.mask(strings.Join(quoted, " ")), colorReset)
}

func command(name string, args []string, env []string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	if env != nil {
		cmd.Env = env
	}
	return cmd
}

// Run prints and runs a command, attached to the terminal unless Quiet is set.
func (r *Runner) Run(name string, args []string, env []string) error {
	return r.run(name, args, env, nil, r.Quiet, nil)
}

// RunAttached is Run for a command that talks to the user, like Terraform
// asking for approval: it is always attached to the terminal. It also returns
// what the command printed.
func (r *Runner) RunAttached(name string, args []string, env []string) (string, error) {
	var printed bytes.Buffer
	err := r.run(name, args, env, nil, false, &printed)
	return printed.String(), err
}

// RunInput is Run with the given bytes as stdin instead of the terminal.
func (r *Runner) RunInput(name string, args []string, env []string, stdin []byte) error {
	return r.run(name, args, env, stdin, r.Quiet, nil)
}

func (r *Runner) run(name string, args []string, env []string, stdin []byte, quiet bool, printed *bytes.Buffer) error {
	r.print(name, args)
	if r.DryRun {
		return nil
	}
	cmd := command(name, args, env)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	if quiet {
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprint(os.Stderr, r.mask(string(out)))
			return fmt.Errorf("%s %s failed: %w", name, firstArg(args), err)
		}
		return nil
	}
	if stdin == nil {
		cmd.Stdin = os.Stdin
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if printed != nil {
		cmd.Stdout, cmd.Stderr = io.MultiWriter(os.Stdout, printed), io.MultiWriter(os.Stderr, printed)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s failed: %w", name, firstArg(args), err)
	}
	return nil
}

// Output prints and runs a command, returning its stdout. In dry-run mode it
// returns placeholder.
func (r *Runner) Output(name string, args []string, env []string, placeholder string) (string, error) {
	r.print(name, args)
	if r.DryRun {
		return placeholder, nil
	}
	cmd := command(name, args, env)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s failed: %w", name, firstArg(args), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Probe runs a read-only command silently, even in dry-run mode, and reports
// whether it succeeded along with its stdout.
func (r *Runner) Probe(name string, args []string, env []string) (string, bool) {
	out, err := command(name, args, env).Output()
	return strings.TrimSpace(string(out)), err == nil
}

func firstArg(args []string) string {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a
		}
	}
	return ""
}

func checkTools(tools ...string) error {
	var missing []string
	for _, t := range tools {
		if _, err := exec.LookPath(t); err != nil {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("required tools not found in PATH: %s", strings.Join(missing, ", "))
	}
	return nil
}

// overrideEnv returns a copy of the process environment with the given
// key/value overrides applied. It's not enough to just append "KEY=value" to
// os.Environ(): exec.Cmd.Env passes duplicate keys straight through to the
// OS, and most getenv() implementations (including Terraform's and
// docker's) return the FIRST match, not the last. Appending a duplicate
// therefore silently loses to whatever os.Environ() already had for that
// key. Empty override values are skipped, leaving any existing value (or
// none) in place.
func overrideEnv(overrides map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, kv := range os.Environ() {
		key := strings.SplitN(kv, "=", 2)[0]
		if v, ok := overrides[key]; ok && v != "" {
			continue
		}
		env = append(env, kv)
	}
	for k, v := range overrides {
		if v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}
