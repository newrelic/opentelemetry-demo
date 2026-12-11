package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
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
	Bool   bool
	// Default is the value of a Bool setting that is not set anywhere.
	Default  bool
	Validate func(string) error
}

var (
	regionSetting = setting{Env: "NEW_RELIC_REGION", Flag: "region", Usage: "New Relic region: US, EU or JP (default US)", Validate: validateRegion}

	licenseKeySetting = setting{Env: "NEW_RELIC_LICENSE_KEY", Flag: "license-key", Usage: "New Relic license key (ends in NRAL)",
		Prompt: "New Relic license key (ends in NRAL)", Secret: true, Validate: validateLicenseKey}
	apiKeySetting = setting{Env: "NEW_RELIC_API_KEY", Flag: "api-key", Usage: "New Relic User API key (starts with NRAK-)",
		Prompt: "New Relic User API key (starts with NRAK-)", Secret: true, Validate: validateUserAPIKey}
	accountIDSetting = setting{Env: "NEW_RELIC_ACCOUNT_ID", Flag: "account-id", Usage: "New Relic account ID the demo reports to",
		Prompt: "New Relic account ID the demo reports to", Validate: validateAccountID}
	parentAccountIDSetting = setting{Env: "NEW_RELIC_PARENT_ACCOUNT_ID", Flag: "parent-account-id", Usage: "New Relic parent account to create the sub-account in",
		Prompt: "Parent account ID to create the sub-account in", Validate: validateAccountID}
	enableBrowserSetting = setting{Env: "NEW_RELIC_ENABLE_BROWSER", Flag: "enable-browser", Usage: "enable New Relic Browser monitoring on the frontend",
		Prompt: "Enable New Relic Browser monitoring on the frontend?", Bool: true, Default: true}

	withResourcesSetting = setting{Env: "NEW_RELIC_WITH_RESOURCES", Flag: "with-resources", Usage: "create alerts and SLOs for the demo with Terraform",
		Prompt: "Create New Relic alerts and SLOs for the demo?", Bool: true, Default: true}

	subaccountNameSetting = setting{Env: "TF_VAR_subaccount_name", Flag: "subaccount-name", Usage: "name of the sub-account to create",
		Prompt: "Name of the sub-account to create", Validate: validateNotEmpty}
	adminGroupNameSetting = setting{Env: "TF_VAR_admin_group_name", Flag: "admin-group-name", Usage: "existing group to grant admin access to the sub-account",
		Prompt: "Existing group to grant admin access to the sub-account", Validate: validateNotEmpty}
	adminRoleNameSetting   = setting{Env: "TF_VAR_admin_role_name", Flag: "admin-role-name", Usage: "role granted to the admin group (Terraform default: all_product_admin)"}
	adminAuthDomainSetting = setting{Env: "TF_VAR_admin_authentication_domain_name", Flag: "admin-auth-domain", Usage: "authentication domain of the admin group (Terraform default: Default)"}
	readonlyEmailSetting   = setting{Env: "TF_VAR_readonly_user_email", Flag: "readonly-user-email", Usage: "email of a read-only user to create (optional)",
		Prompt: "Email of a read-only user to create"}
	readonlyNameSetting = setting{Env: "TF_VAR_readonly_user_name", Flag: "readonly-user-name", Usage: "display name of the read-only user",
		Prompt: "Display name of the read-only user", Validate: validateNotEmpty}
	readonlyRoleNameSetting   = setting{Env: "TF_VAR_readonly_role_name", Flag: "readonly-role-name", Usage: "role granted to the read-only group (Terraform default: read_only)"}
	readonlyAuthDomainSetting = setting{Env: "TF_VAR_readonly_authentication_domain_name", Flag: "readonly-auth-domain", Usage: "authentication domain for the read-only user (Terraform default: Default)"}
	webAppNameSetting         = setting{Env: "TF_VAR_web_app_name", Flag: "web-app-name", Usage: "name of the Browser application (Terraform default: frontend)"}
)

// Browser application details, produced by the nr_browser Terraform module.
// They are passed to the frontend as environment variables of the same name.
var browserKeys = []string{
	"NEW_RELIC_BROWSER_LICENSE_KEY",
	"NEW_RELIC_BROWSER_APPLICATION_ID",
	"NEW_RELIC_BROWSER_ACCOUNT_ID",
	"NEW_RELIC_BROWSER_TRUST_KEY",
	"NEW_RELIC_BROWSER_AGENT_ID",
}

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
	verbose     bool
	interactive bool
}

func newSession(cmd *cobra.Command) (*session, error) {
	workingDir, _ := cmd.Flags().GetString("working-dir")
	repo, err := findRepo(workingDir)
	if err != nil {
		return nil, err
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	autoApprove, _ := cmd.Flags().GetBool("auto-approve-terraform")
	verbose, _ := cmd.Flags().GetBool("verbose")
	s := &session{
		cmd:         cmd,
		repo:        repo,
		run:         &Runner{DryRun: dryRun, Quiet: !verbose},
		autoApprove: autoApprove,
		verbose:     verbose,
		interactive: isInteractive(),
	}
	s.saved, err = loadSavedConfig(s.savedConfigPath())
	if err != nil {
		return nil, err
	}
	// Earlier versions saved the Browser application details, which are now
	// always read from Terraform or the environment.
	s.forget(browserKeys...)
	for _, k := range []string{licenseKeySetting.Env, apiKeySetting.Env} {
		s.run.AddSecret(s.saved[k])
		s.run.AddSecret(os.Getenv(k))
	}
	s.run.AddSecret(os.Getenv("NEW_RELIC_BROWSER_LICENSE_KEY"))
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
		val = promptString(st.Prompt, st.Validate, false)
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

// optional returns a setting's value, prompting for it (allowing an empty
// answer) only if it has a prompt and the session is interactive.
func (s *session) optional(st setting) string {
	val := s.get(st)
	if val == "" && st.Prompt != "" && s.interactive {
		val = promptString(st.Prompt, nil, true)
	}
	if val != "" {
		s.remember(st.Env, val)
	}
	return val
}

// flagBool resolves a boolean setting from its flag, environment variable,
// saved value or default, in that order. When the session is interactive, the
// user is always asked, with that value as the default answer.
func (s *session) flagBool(st setting) bool {
	b := st.Default
	if v := s.get(st); v != "" {
		b = parseBool(v)
	}
	if s.interactive {
		b = promptBool(st.Prompt, b)
	}
	s.remember(st.Env, fmt.Sprint(b))
	return b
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

func (s *session) forget(keys ...string) {
	for _, k := range keys {
		delete(s.saved, k)
	}
}

// save persists the values used by a successful run, so that later commands
// (for example, deploying with the license key of a sub-account the CLI just
// created) don't need them again.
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

var errTerraformApproval = errors.New("terraform needs approval before changing anything in New Relic: run in a terminal to review the plan, or pass --auto-approve-terraform")

// confirmTerraform checks that Terraform can ask for approval, or that the
// user already gave it with --auto-approve-terraform.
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

// Matches a positive integer with no leading zeros.
var accountIDPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

func validateAccountID(v string) error {
	if !accountIDPattern.MatchString(v) {
		return fmt.Errorf("must be a numeric account ID")
	}
	return nil
}

func validateNotEmpty(v string) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("value is required")
	}
	return nil
}
