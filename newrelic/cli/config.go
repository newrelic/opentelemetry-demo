package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// setting is a value the CLI can take from a flag, an environment variable or
// the saved config file, in that order of precedence, before prompting for it.
// The environment variable name doubles as the key in the saved config file.
type setting struct {
	Env      string
	Flag     string
	Usage    string
	Prompt   string
	Secret   bool
	Validate func(string) error
}

var (
	regionSetting = setting{Env: "NEW_RELIC_REGION", Flag: "region", Usage: "New Relic region: US, EU or JP (default US)", Validate: validateRegion}

	licenseKeySetting = setting{Env: "NEW_RELIC_LICENSE_KEY", Flag: "license-key", Usage: "New Relic license key (ends in NRAL)",
		Prompt: "New Relic license key (ends in NRAL)", Secret: true, Validate: validateLicenseKey}
)

const savedConfigFile = ".nr-otel-demo.env"

func addFlags(cmd *cobra.Command, settings ...setting) {
	for _, s := range settings {
		cmd.Flags().String(s.Flag, "", fmt.Sprintf("%s [$%s]", s.Usage, s.Env))
	}
}

// session holds everything a single command run needs.
type session struct {
	cmd         *cobra.Command
	repo        *Repo
	run         *Runner
	saved       map[string]string
	interactive bool
}

func newSession(cmd *cobra.Command) (*session, error) {
	workingDir, _ := cmd.Flags().GetString("working-dir")
	repo, err := findRepo(workingDir)
	if err != nil {
		return nil, err
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	verbose, _ := cmd.Flags().GetBool("verbose")
	s := &session{
		cmd:         cmd,
		repo:        repo,
		run:         &Runner{DryRun: dryRun, Quiet: !verbose},
		interactive: isInteractive(),
	}
	s.saved, err = loadSavedConfig(s.savedConfigPath())
	if err != nil {
		return nil, err
	}
	s.run.AddSecret(s.saved[licenseKeySetting.Env])
	s.run.AddSecret(os.Getenv(licenseKeySetting.Env))
	if r := s.get(regionSetting); r != "" {
		if err := validateRegion(r); err != nil {
			return nil, fmt.Errorf("invalid --%s: %w", regionSetting.Flag, err)
		}
	}
	return s, nil
}

func (s *session) savedConfigPath() string {
	return s.repo.Path(savedConfigFile)
}

// get returns a setting's value without prompting, or "" if unset.
func (s *session) get(st setting) string {
	val := ""
	if f := s.cmd.Flags().Lookup(st.Flag); f != nil && f.Changed {
		val = f.Value.String()
	} else if v := os.Getenv(st.Env); v != "" {
		val = v
	} else {
		val = s.saved[st.Env]
	}
	val = strings.TrimSpace(val)
	if st.Secret {
		s.run.AddSecret(val)
	}
	return val
}

// require returns a setting's value, prompting for it when running
// interactively, or failing with a hint about how to provide it.
func (s *session) require(st setting) (string, error) {
	val := s.get(st)
	if val == "" {
		if !s.interactive {
			return "", fmt.Errorf("missing --%s (or the %s environment variable)", st.Flag, st.Env)
		}
		val = promptString(st.Prompt, st.Validate, st.Secret)
	}
	if st.Validate != nil {
		if err := st.Validate(val); err != nil {
			return "", fmt.Errorf("invalid --%s: %w", st.Flag, err)
		}
	}
	if st.Secret {
		s.run.AddSecret(val)
	}
	s.remember(st.Env, val)
	return val, nil
}

func (s *session) region() (string, error) {
	r := strings.ToUpper(s.get(regionSetting))
	if r == "" {
		r = "US"
	}
	if err := validateRegion(r); err != nil {
		return "", err
	}
	s.remember(regionSetting.Env, r)
	return r, nil
}

func (s *session) remember(key, val string) {
	if val != "" {
		s.saved[key] = val
	}
}

// save persists the values a run used, so that later commands don't need
// them again.
func (s *session) save() error {
	if s.run.DryRun {
		return nil
	}
	keys := make([]string, 0, len(s.saved))
	for k, v := range s.saved {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, s.saved[k])
	}
	if err := os.WriteFile(s.savedConfigPath(), []byte(b.String()), 0o600); err != nil {
		return err
	}
	// WriteFile keeps the mode of an existing file, so tighten it explicitly.
	return os.Chmod(s.savedConfigPath(), 0o600)
}

func loadSavedConfig(path string) (map[string]string, error) {
	saved := map[string]string{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return saved, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			saved[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return saved, nil
}

func parseBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "y", "yes", "1":
		return true
	}
	return false
}

func validateRegion(v string) error {
	switch strings.ToUpper(v) {
	case "US", "EU", "JP":
		return nil
	}
	return fmt.Errorf("region must be US, EU or JP, got %q", v)
}

func validateLicenseKey(v string) error {
	if len(v) != 40 || !strings.HasSuffix(v, "NRAL") {
		return fmt.Errorf("must be 40 characters and end with NRAL")
	}
	return nil
}
