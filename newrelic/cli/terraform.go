package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

func (t *terraform) init() error {
	return t.s.run.Run("terraform", t.args("init", "-input=false"), t.env)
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

// change applies or destroys the module. With --verbose, Terraform shows its
// full plan and asks for approval itself. Otherwise the CLI saves the plan,
// prints a summary of it, asks for approval, and applies that saved plan.
func (t *terraform) change(destroy bool, extra ...string) error {
	command := "apply"
	if destroy {
		command = "destroy"
	}
	if t.s.verbose {
		args := append(append(t.args(command), t.varArgs()...), extra...)
		if t.s.autoApprove {
			args = append(args, "-auto-approve", "-input=false")
		}
		return t.s.run.Run("terraform", args, t.env)
	}

	tmp, err := os.MkdirTemp("", "nr-otel-demo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	planFile := filepath.Join(tmp, "tfplan")
	planArgs := append(t.args("plan", "-input=false", "-out="+planFile), t.varArgs()...)
	if destroy {
		planArgs = append(planArgs, "-destroy")
	}
	if err := t.s.run.Run("terraform", append(planArgs, extra...), t.env); err != nil {
		return err
	}
	applyArgs := t.args("apply", "-input=false", planFile)
	if t.s.run.DryRun {
		return t.s.run.Run("terraform", applyArgs, t.env)
	}

	out, ok := t.s.run.Probe("terraform", t.args("show", "-json", planFile), t.env)
	if !ok {
		return fmt.Errorf("reading the Terraform plan in %s failed", t.dir)
	}
	plan, err := summarizePlan([]byte(out))
	if err != nil {
		return err
	}
	fmt.Print(plan.String())
	if plan.changes() > 0 && !t.s.autoApprove {
		fmt.Println(colorDim + "Run with --verbose to see Terraform's full plan." + colorReset)
		label := "Apply these changes?"
		if destroy {
			label = "Destroy these resources?"
		}
		approved, err := promptBool(label, false)
		if err != nil {
			return err
		}
		if !approved {
			return errors.New("cancelled: Terraform made no changes")
		}
	}
	if err := t.s.run.Run("terraform", applyArgs, t.env); err != nil {
		return err
	}
	if plan.changes() > 0 {
		fmt.Printf("Terraform %s.\n", plan.counts("added", "changed", "destroyed"))
	}
	return nil
}

// planSummary counts the resource changes in a Terraform plan. Additions and
// deletions are grouped by resource type, while updates and replacements,
// usually few and the ones worth checking, are listed by address.
type planSummary struct {
	add, update, destroy int
	lines                []string
}

func (p planSummary) changes() int { return p.add + p.update + p.destroy }

// counts describes the non-zero counts with the given verbs, for example
// "add 3 and destroy 1 resources" or "destroy 1 resource".
func (p planSummary) counts(add, update, destroy string) string {
	var parts []string
	for _, c := range []struct {
		verb string
		n    int
	}{{add, p.add}, {update, p.update}, {destroy, p.destroy}} {
		if c.n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", c.verb, c.n))
		}
	}
	text := strings.Join(parts, ", ")
	if i := strings.LastIndex(text, ", "); i >= 0 {
		text = text[:i] + " and " + text[i+2:]
	}
	if p.changes() == 1 {
		return text + " resource"
	}
	return text + " resources"
}

func (p planSummary) String() string {
	if p.changes() == 0 {
		return "Terraform: no changes.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Terraform will %s:\n", p.counts("add", "change", "destroy"))
	for _, l := range p.lines {
		fmt.Fprintf(&b, "  %s\n", l)
	}
	return b.String()
}

func summarizePlan(data []byte) (planSummary, error) {
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Mode    string `json:"mode"`
			Type    string `json:"type"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	var p planSummary
	if err := json.Unmarshal(data, &plan); err != nil {
		return p, fmt.Errorf("parsing the Terraform plan: %w", err)
	}
	created, deleted := map[string]int{}, map[string]int{}
	var updated, replaced []string
	for _, rc := range plan.ResourceChanges {
		if rc.Mode != "managed" {
			continue
		}
		switch strings.Join(rc.Change.Actions, ",") {
		case "create":
			p.add++
			created[rc.Type]++
		case "delete":
			p.destroy++
			deleted[rc.Type]++
		case "update":
			p.update++
			updated = append(updated, rc.Address)
		case "delete,create", "create,delete":
			p.add++
			p.destroy++
			replaced = append(replaced, rc.Address)
		}
	}
	byType := func(symbol string, counts map[string]int) {
		types := make([]string, 0, len(counts))
		for t := range counts {
			types = append(types, t)
		}
		sort.Strings(types)
		for _, t := range types {
			p.lines = append(p.lines, fmt.Sprintf("%s %3d %s", symbol, counts[t], t))
		}
	}
	byType(colorGreen+"+"+colorReset, created)
	byType(colorRed+"-"+colorReset, deleted)
	sort.Strings(updated)
	sort.Strings(replaced)
	for _, a := range updated {
		p.lines = append(p.lines, colorYellow+"~"+colorReset+" update  "+a)
	}
	for _, a := range replaced {
		p.lines = append(p.lines, colorRed+"-/+"+colorReset+" replace "+a)
	}
	return p, nil
}

// accountVars returns the variables the CLI sets for the module, which are
// only those it also uses elsewhere: the region and User API key, when they
// are set. Every other variable is left to Terraform.
func accountVars(s *session) (map[string]string, error) {
	vars := map[string]string{}
	if v, _ := s.lookup(regionSetting); v != "" {
		region, err := s.region()
		if err != nil {
			return nil, err
		}
		vars["newrelic_region"] = region
	}
	if key, source := s.lookup(apiKeySetting); key != "" {
		if err := validateUserAPIKey(key); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", source, err)
		}
		s.remember(apiKeySetting.Env, key)
		vars["newrelic_api_key"] = key
	}
	return vars, nil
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

	for _, st := range []setting{accountIDSetting, licenseKeySetting} {
		if os.Getenv(st.Env) != "" {
			fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new sub-account's value saved by the CLI. Unset it to deploy to the sub-account.%s\n", colorRed, st.Env, colorReset)
		}
	}
	s.remember(accountIDSetting.Env, accountID)
	s.remember(licenseKeySetting.Env, licenseKey)
	step("Sub-account %s created. Its account ID and license key are saved in %s for the next commands.", accountID, s.savedConfigPath())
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
	accountID, _ := tf.output("account_id")
	licenseKey, _ := tf.output("license_key")
	s.run.AddSecret(licenseKey)
	if err := tf.destroy(); err != nil {
		return err
	}

	if s.saved[accountIDSetting.Env] == accountID {
		s.forget(accountIDSetting.Env)
	}
	if s.saved[licenseKeySetting.Env] == licenseKey {
		s.forget(licenseKeySetting.Env)
	}
	return nil
}
