package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// setting is a value the CLI can take from a flag, an environment variable or
// the saved config file, in that order of precedence, before prompting for it.
// The environment variable name doubles as the key in the saved config file.
type setting struct {
	Env    string
	Flag   string
	Usage  string
	Prompt string
	Secret bool
	// Bool settings are yes/no flags. Default is the value when nothing sets
	// them, and is also the answer a terminal prompt starts with.
	Bool     bool
	Default  bool
	Validate func(string) error
}

var (
	regionSetting = setting{Env: "NEW_RELIC_REGION", Flag: "region", Usage: "New Relic region: US, EU or JP (default US)", Validate: validateRegion}

	licenseKeySetting = setting{Env: "NEW_RELIC_LICENSE_KEY", Flag: "license-key", Usage: "New Relic license key (ends in NRAL)",
		Prompt: "New Relic license key (ends in NRAL)", Secret: true, Validate: validateLicenseKey}
	apiKeySetting = setting{Env: "NEW_RELIC_API_KEY", Flag: "api-key", Usage: "New Relic User API key (starts with NRAK-)",
		Secret: true, Validate: validateUserAPIKey}
	accountIDSetting = setting{Env: "NEW_RELIC_ACCOUNT_ID", Flag: "account-id", Usage: "New Relic account ID the demo reports to",
		Validate: validateNumber}

	enableBrowserSetting = setting{Env: "NEW_RELIC_ENABLE_BROWSER", Flag: "enable-browser", Usage: "enable New Relic Browser monitoring on the frontend",
		Prompt: "Enable New Relic Browser monitoring on the frontend?", Bool: true}
	openShiftSetting = setting{Env: "IS_OPENSHIFT_CLUSTER", Flag: "openshift", Usage: "install for OpenShift; auto-detected when not set", Bool: true}
)

// browserSettings describe a Browser application. The frontend reads them as
// environment variables, so they keep these names.
var browserSettings = []setting{
	{Env: "NEW_RELIC_BROWSER_LICENSE_KEY", Flag: "browser-license-key", Usage: "license key of the Browser application",
		Prompt: "Browser application license key", Secret: true},
	{Env: "NEW_RELIC_BROWSER_APPLICATION_ID", Flag: "browser-app-id", Usage: "ID of the Browser application",
		Prompt: "Browser application ID", Validate: validateNumber},
	{Env: "NEW_RELIC_BROWSER_ACCOUNT_ID", Flag: "browser-account-id", Usage: "ID of the account the Browser application is in",
		Prompt: "Browser application account ID", Validate: validateNumber},
	{Env: "NEW_RELIC_BROWSER_TRUST_KEY", Flag: "browser-trust-key", Usage: "trust key of the Browser application's account",
		Prompt: "Browser application trust key"},
	{Env: "NEW_RELIC_BROWSER_AGENT_ID", Flag: "browser-agent-id", Usage: "agent ID of the Browser application",
		Prompt: "Browser application agent ID", Validate: validateNumber},
}

var browserKeys = func() []string {
	keys := make([]string, len(browserSettings))
	for i, st := range browserSettings {
		keys[i] = st.Env
	}
	return keys
}()

const savedConfigFile = ".nr-otel-demo.env"

func addFlags(cmd *cobra.Command, settings ...setting) {
	for _, s := range settings {
		usage := fmt.Sprintf("%s [$%s]", s.Usage, s.Env)
		if s.Bool {
			cmd.Flags().Bool(s.Flag, s.Default, usage)
		} else {
			cmd.Flags().String(s.Flag, "", usage)
		}
	}
}

// session holds everything a single command run needs.
type session struct {
	cmd         *cobra.Command
	repo        *Repo
	run         *Runner
	saved       map[string]string
	autoApprove bool
	interactive bool
}

func newSession(cmd *cobra.Command) (*session, error) {
	workingDir, _ := cmd.Flags().GetString("working-dir")
	repo, err := findRepo(workingDir)
	if err != nil {
		return nil, err
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	autoApprove, _ := cmd.Flags().GetBool("tf-auto-approve")
	verbose, _ := cmd.Flags().GetBool("verbose")
	s := &session{
		cmd:         cmd,
		repo:        repo,
		run:         &Runner{DryRun: dryRun, Quiet: !verbose},
		autoApprove: autoApprove,
		interactive: isInteractive(),
	}
	s.saved, err = loadSavedConfig(s.savedConfigPath())
	if err != nil {
		return nil, err
	}
	for _, k := range []string{licenseKeySetting.Env, apiKeySetting.Env, browserSettings[0].Env} {
		s.run.AddSecret(s.saved[k])
		s.run.AddSecret(os.Getenv(k))
	}
	return s, nil
}

func (s *session) savedConfigPath() string {
	return s.repo.Path(savedConfigFile)
}

// lookup returns a setting's value without prompting, or "" if unset, and
// where the value came from. An empty flag counts as unset.
func (s *session) lookup(st setting) (val, source string) {
	if f := s.cmd.Flags().Lookup(st.Flag); f != nil && f.Changed && strings.TrimSpace(f.Value.String()) != "" {
		val, source = f.Value.String(), "--"+st.Flag
	} else if v := strings.TrimSpace(os.Getenv(st.Env)); v != "" {
		val, source = v, st.Env
	} else if v := s.saved[st.Env]; v != "" {
		val, source = v, savedSource(st)
	}
	val = strings.TrimSpace(val)
	if st.Secret {
		s.run.AddSecret(val)
	}
	return val, source
}

// savedSource is the source lookup reports for a value from the saved
// configuration.
func savedSource(st setting) string {
	return st.Env + " in " + savedConfigFile
}

func (s *session) get(st setting) string {
	val, _ := s.lookup(st)
	return val
}

// require returns a setting's value, prompting for it when running
// interactively, or failing with a hint about how to provide it.
func (s *session) require(st setting) (string, error) {
	val, source := s.lookup(st)
	if val == "" {
		if !s.interactive {
			return "", fmt.Errorf("missing --%s (or the %s environment variable)", st.Flag, st.Env)
		}
		var err error
		if val, err = promptString(st.Prompt, st.Validate, st.Secret); err != nil {
			return "", err
		}
		// remember the value if entered in an inteactive session only
		s.remember(st.Env, val)
	} else if st.Validate != nil {
		if err := st.Validate(val); err != nil {
			return "", fmt.Errorf("invalid %s: %w", source, err)
		}
	}
	if st.Secret {
		s.run.AddSecret(val)
	}
	return val, nil
}

// enabled returns the value of a Bool setting. A flag or an environment
// variable decides it. Otherwise a terminal asks, with the saved value, or the
// default, as the answer to accept, and remembers the answer. Without a
// terminal, the saved value or the default applies.
func (s *session) enabled(st setting) bool {
	val, source := s.lookup(st)
	answer := st.Default
	if val != "" {
		answer = parseBool(val)
	}
	if s.interactive && (val == "" || source == savedSource(st)) {
		answer = promptBool(st.Prompt, answer)
		s.remember(st.Env, strconv.FormatBool(answer))
	}
	return answer
}

func (s *session) region() (string, error) {
	r, source := s.lookup(regionSetting)
	if r == "" {
		r = "US"
	}
	if err := validateRegion(r); err != nil {
		return "", fmt.Errorf("invalid %s: %w", source, err)
	}
	return strings.ToUpper(r), nil
}

func (s *session) remember(key, val string) {
	if val != "" {
		s.saved[key] = val
	}
}

func (s *session) forget(keys ...string) {
	for _, k := range keys {
		delete(s.saved, k)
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

var errTerraformApproval = errors.New("terraform needs approval before changing anything in New Relic: run in a terminal to review the plan, or pass --tf-auto-approve")

// confirmTerraform checks that Terraform can ask for approval, or that the
// user already gave it with --tf-auto-approve.
func (s *session) confirmTerraform() error {
	if s.autoApprove || s.interactive || s.run.DryRun {
		return nil
	}
	return errTerraformApproval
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

func validateNumber(v string) error {
	if _, err := strconv.ParseUint(v, 10, 64); err != nil {
		return fmt.Errorf("must be a number")
	}
	return nil
}

func validateLicenseKey(v string) error {
	if len(v) != 40 || !strings.HasSuffix(v, "NRAL") {
		return fmt.Errorf("must be 40 characters and end with NRAL")
	}
	return nil
}

func validateUserAPIKey(v string) error {
	if !strings.HasPrefix(v, "NRAK-") || len(v) != 32 {
		return fmt.Errorf("must start with NRAK- and be 32 characters")
	}
	return nil
}
