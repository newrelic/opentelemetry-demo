package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const moduleAccount = "nr_account"

type terraform struct {
	s        *session
	dir      string
	env      []string
	varFiles []string
}

// terraform returns the module's runner. vars are set as TF_VAR_ environment
// variables, which Terraform gives the lowest precedence, below terraform.tfvars,
// *.auto.tfvars and the var files. Terraform reads every other TF_VAR_
// variable of the environment as it is.
func (s *session) terraform(module string, vars map[string]string) (*terraform, error) {
	env := map[string]string{}
	for k, v := range vars {
		env["TF_VAR_"+k] = v
	}
	files, err := s.varFiles()
	if err != nil {
		return nil, err
	}
	return &terraform{s: s, dir: s.repo.Path("terraform", module), env: overrideEnv(env), varFiles: files}, nil
}

// varFiles returns the --var-file paths as absolute paths, as Terraform
// resolves relative ones in the module's directory.
func (s *session) varFiles() ([]string, error) {
	paths, _ := s.cmd.Flags().GetStringArray("var-file")
	files := make([]string, 0, len(paths))
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("--var-file: %w", err)
		}
		files = append(files, abs)
	}
	return files, nil
}

// varArgs are the arguments that give a Terraform command the var files.
func (t *terraform) varArgs() []string {
	args := make([]string, len(t.varFiles))
	for i, f := range t.varFiles {
		args[i] = "-var-file=" + f
	}
	return args
}

func (t *terraform) args(args ...string) []string {
	return append([]string{"-chdir=" + t.dir}, args...)
}

// hasState reports whether the module's local state holds any resources.
func (t *terraform) hasState() bool {
	data, err := os.ReadFile(filepath.Join(t.dir, "terraform.tfstate"))
	if err != nil {
		return false
	}
	var state struct {
		Resources []json.RawMessage `json:"resources"`
	}
	return json.Unmarshal(data, &state) == nil && len(state.Resources) > 0
}

// init upgrades the providers within the module's version constraints, as the
// lock files are gitignored and a stale one fails when a constraint is bumped.
func (t *terraform) init() error {
	return t.s.run.Run("terraform", t.args("init", "-input=false", "-upgrade"), t.env)
}

func (t *terraform) apply(extra ...string) error {
	return t.change(false, extra...)
}

func (t *terraform) destroy() error {
	return t.change(true)
}

func (t *terraform) output(name string) (string, error) {
	return t.s.run.Output("terraform", t.args("output", "-raw", name), t.env, "<"+name+">")
}

// change applies or destroys the module. Terraform shows its plan and asks
// for approval itself, and for any variable that isn't set, unless the
// session has no terminal. --auto-approve-terraform skips the approval.
func (t *terraform) change(destroy bool, extra ...string) error {
	command := "apply"
	if destroy {
		command = "destroy"
	}
	args := append(append(t.args(command), t.varArgs()...), extra...)
	if t.s.autoApprove {
		args = append(args, "-auto-approve")
	}
	if !t.s.interactive {
		args = append(args, "-input=false")
	}
	return t.s.run.RunAttached("terraform", args, t.env)
}

// accountVars returns the variables the CLI sets for the module, which are
// only those it also uses elsewhere: the region and User API key, when they
// are set. Every other variable is left to Terraform.
//
// They are defaults, as Terraform gives TF_VAR_ environment variables the
// lowest precedence: one that is already set is left alone. When the CLI has
// a different value, from a flag, a NEW_RELIC_ variable or the saved
// configuration, it fails as the two answers disagree.
func accountVars(s *session) (map[string]string, error) {
	vars := map[string]string{}
	region, source := s.lookup(regionSetting)
	if region != "" {
		var err error
		if region, err = s.region(); err != nil {
			return nil, err
		}
		if err := setTerraformDefault(vars, "newrelic_region", region, source, strings.EqualFold); err != nil {
			return nil, err
		}
	}
	if key, source := s.lookup(apiKeySetting); key != "" {
		if err := validateUserAPIKey(key); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", source, err)
		}
		s.remember(apiKeySetting.Env, key)
		if err := setTerraformDefault(vars, "newrelic_api_key", key, source, func(a, b string) bool { return a == b }); err != nil {
			return nil, err
		}
	}
	return vars, nil
}

// setTerraformDefault sets a Terraform variable unless TF_VAR_<name> is set.
// Then it fails if the value differs from it. The values aren't shown, as one
// is a secret.
func setTerraformDefault(vars map[string]string, name, value, source string, equal func(a, b string) bool) error {
	env := "TF_VAR_" + name
	existing := os.Getenv(env)
	if existing == "" {
		vars[name] = value
		return nil
	}
	if !equal(existing, value) {
		return fmt.Errorf("%s and %s are both set, to different values: unset one of them", source, env)
	}
	return nil
}

func installAccount(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := accountVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleAccount, vars)
	if err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}

	// The account has to exist before the grants and the license key that
	// depend on it can be planned.
	step("Creating the sub-account")
	if err := tf.apply("-target=newrelic_account_management.subaccount"); err != nil {
		return err
	}
	accountID, err := tf.output("account_id")
	if err != nil {
		return err
	}

	step("Granting access and creating the license key")
	if err := tf.apply(); err != nil {
		return err
	}
	licenseKey, err := tf.output("license_key")
	if err != nil {
		return err
	}
	s.run.AddSecret(licenseKey)

	if os.Getenv(licenseKeySetting.Env) != "" {
		fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new sub-account's license key saved by the CLI. Unset it to deploy to the sub-account.%s\n", colorRed, licenseKeySetting.Env, colorReset)
	}
	s.remember(licenseKeySetting.Env, licenseKey)
	step("Sub-account %s created. Its license key is saved in %s for the next commands.", accountID, s.savedConfigPath())
	return nil
}

func uninstallAccount(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	vars, err := accountVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleAccount, vars)
	if err != nil {
		return err
	}
	if !tf.hasState() {
		fmt.Println("No Terraform state found for the sub-account, nothing to uninstall.")
		return nil
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}
	licenseKey, _ := tf.output("license_key")
	s.run.AddSecret(licenseKey)
	if err := tf.destroy(); err != nil {
		return err
	}

	if s.saved[licenseKeySetting.Env] == licenseKey {
		s.forget(licenseKeySetting.Env)
	}
	return nil
}
