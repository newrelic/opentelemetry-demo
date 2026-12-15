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
	apiKeySetting = setting{Env: "NEW_RELIC_API_KEY", Flag: "api-key", Usage: "New Relic User API key (starts with NRAK-)",
		Prompt: "New Relic User API key (starts with NRAK-)", Secret: true, Validate: validateUserAPIKey}
	accountIDSetting = setting{Env: "NEW_RELIC_ACCOUNT_ID", Flag: "account-id", Usage: "New Relic account ID the demo reports to",
		Prompt: "New Relic account ID the demo reports to", Validate: validateAccountID}
	parentAccountIDSetting = setting{Env: "NEW_RELIC_PARENT_ACCOUNT_ID", Flag: "parent-account-id", Usage: "New Relic parent account to create the sub-account in",
		Prompt: "Parent account ID to create the sub-account in", Validate: validateAccountID}

	// The Terraform settings use the name of the Terraform variable as their
	// environment variable, so any variable of the module can also be set
	// that way, whether or not the CLI has a flag for it.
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
	for _, k := range []string{licenseKeySetting.Env, apiKeySetting.Env} {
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
		val, source = v, st.Env+" in "+savedConfigFile
	}
	val = strings.TrimSpace(val)
	if st.Secret {
		s.run.AddSecret(val)
	}
	return val, source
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
	} else if st.Validate != nil {
		if err := st.Validate(val); err != nil {
			return "", fmt.Errorf("invalid %s: %w", source, err)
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
func (s *session) optional(st setting) (string, error) {
	val := s.get(st)
	if val == "" && st.Prompt != "" && s.interactive {
		var err error
		if val, err = promptOptional(st.Prompt); err != nil {
			return "", err
		}
	}
	s.remember(st.Env, val)
	return val, nil
}

func (s *session) region() (string, error) {
	r, source := s.lookup(regionSetting)
	if r == "" {
		r = "US"
	}
	if err := validateRegion(r); err != nil {
		return "", fmt.Errorf("invalid %s: %w", source, err)
	}
	r = strings.ToUpper(r)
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
