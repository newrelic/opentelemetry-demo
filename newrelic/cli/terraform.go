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

const (
	moduleAccount   = "nr_account"
	moduleResources = "nr_resources"
	moduleBrowser   = "nr_browser"
)

type terraform struct {
	s   *session
	dir string
	env []string
}

func (s *session) terraform(module string, vars map[string]string) *terraform {
	env := map[string]string{}
	for k, v := range vars {
		env["TF_VAR_"+k] = v
	}
	return &terraform{s: s, dir: s.repo.Path("terraform", module), env: overrideEnv(env)}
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

// stateAccounts returns the distinct New Relic account IDs recorded on the
// resources in the module's local state.
func (t *terraform) stateAccounts() []string {
	data, err := os.ReadFile(filepath.Join(t.dir, "terraform.tfstate"))
	if err != nil {
		return nil
	}
	var state struct {
		Resources []struct {
			Instances []struct {
				Attributes struct {
					AccountID any `json:"account_id"`
				} `json:"attributes"`
			} `json:"instances"`
		} `json:"resources"`
	}
	if json.Unmarshal(data, &state) != nil {
		return nil
	}
	seen := map[string]bool{}
	var accounts []string
	for _, r := range state.Resources {
		for _, i := range r.Instances {
			if id := formatID(i.Attributes.AccountID); id != "" && !seen[id] {
				seen[id] = true
				accounts = append(accounts, id)
			}
		}
	}
	return accounts
}

// otherAccount returns the first account in the module's state that isn't
// accountID, or "" when the state only belongs to accountID.
func (t *terraform) otherAccount(accountID string) string {
	for _, a := range t.stateAccounts() {
		if a != accountID {
			return a
		}
	}
	return ""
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

// change applies or destroys the module. With --verbose, Terraform shows its
// full plan and asks for approval itself. Otherwise the CLI saves the plan,
// prints a summary of it, asks for approval, and applies that saved plan.
func (t *terraform) change(destroy bool, extra ...string) error {
	command := "apply"
	if destroy {
		command = "destroy"
	}
	if t.s.verbose {
		args := append(t.args(command), extra...)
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
	planArgs := t.args("plan", "-input=false", "-out="+planFile)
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
		if !promptBool(label, false) {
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

func (t *terraform) output(name string) (string, error) {
	return t.s.run.Output("terraform", t.args("output", "-raw", name), t.env, "<"+name+">")
}

// addOptional adds a Terraform variable only when its setting has a value,
// leaving the module's default in place otherwise.
func addOptional(s *session, vars map[string]string, name string, st setting) {
	if v := s.get(st); v != "" {
		s.remember(st.Env, v)
		vars[name] = v
	}
}

// --- account ---------------------------------------------------------------

func accountVars(s *session) (map[string]string, error) {
	region, err := s.region()
	if err != nil {
		return nil, err
	}
	vars := map[string]string{"newrelic_region": region}
	for _, v := range []struct {
		name string
		st   setting
	}{
		{"newrelic_api_key", apiKeySetting},
		{"newrelic_parent_account_id", parentAccountIDSetting},
		{"subaccount_name", subaccountNameSetting},
		{"admin_group_name", adminGroupNameSetting},
	} {
		if vars[v.name], err = s.require(v.st); err != nil {
			return nil, err
		}
	}
	if email := s.optional(readonlyEmailSetting); email != "" {
		vars["readonly_user_email"] = email
		if vars["readonly_user_name"], err = s.require(readonlyNameSetting); err != nil {
			return nil, err
		}
	}
	addOptional(s, vars, "admin_role_name", adminRoleNameSetting)
	addOptional(s, vars, "admin_authentication_domain_name", adminAuthDomainSetting)
	addOptional(s, vars, "readonly_role_name", readonlyRoleNameSetting)
	addOptional(s, vars, "readonly_authentication_domain_name", readonlyAuthDomainSetting)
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
	tf := s.terraform(moduleAccount, vars)
	if err := tf.init(); err != nil {
		return err
	}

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
		if v := os.Getenv(st.Env); v != "" {
			fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new sub-account's value saved by the CLI. Unset it to deploy to the sub-account.%s\n", colorRed, st.Env, colorReset)
		}
	}
	s.remember(accountIDSetting.Env, accountID)
	s.remember(licenseKeySetting.Env, licenseKey)
	// Browser details belong to the previous account.
	s.forget(browserKeys...)
	step("Sub-account %s created. Its account ID and license key are saved in %s for the next commands.", accountID, s.savedConfigPath())
	return nil
}

func uninstallAccount(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	tf := s.terraform(moduleAccount, nil)
	if !tf.hasState() {
		fmt.Println("No Terraform state found for the sub-account, nothing to uninstall.")
		return nil
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}

	// The alerts, SLOs and Browser application in the sub-account go before
	// the account itself. State for another account is left alone.
	c := &cleanup{}
	subAccountID, _ := s.run.Probe("terraform", tf.args("output", "-raw", "account_id"), nil)
	for _, a := range []addon{resourcesAddon, browserAddon} {
		dep := s.terraform(a.module, nil)
		if !dep.hasState() {
			continue
		}
		if other := dep.otherAccount(subAccountID); other != "" {
			fmt.Printf("Leaving the %s: their Terraform state is in account %s, not the sub-account.\n", a.what, other)
			continue
		}
		step("Removing the %s from the sub-account first", a.what)
		c.check("remove the "+a.what, destroyModule(s, a, subAccountID))
	}

	vars, err := accountVars(s)
	if !c.check("delete the sub-account", err) {
		return c.err()
	}
	tf = s.terraform(moduleAccount, vars)
	if !c.check("delete the sub-account", tf.init()) {
		return c.err()
	}
	accountID, _ := tf.output("account_id")
	licenseKey, _ := tf.output("license_key")
	s.run.AddSecret(licenseKey)
	if !c.check("delete the sub-account", tf.destroy()) {
		return c.err()
	}

	if s.saved[accountIDSetting.Env] == accountID {
		s.forget(accountIDSetting.Env)
	}
	if s.saved[licenseKeySetting.Env] == licenseKey {
		s.forget(licenseKeySetting.Env)
	}
	s.forget(subaccountNameSetting.Env, adminGroupNameSetting.Env, readonlyEmailSetting.Env, readonlyNameSetting.Env)
	s.forget(browserKeys...)
	return c.err()
}

// --- resources -------------------------------------------------------------

// accountScopedVars returns the variables of the nr_browser and nr_resources
// modules, for accountID or, when empty, the account of this run.
func accountScopedVars(s *session, accountID string) (map[string]string, error) {
	region, err := s.region()
	if err != nil {
		return nil, err
	}
	vars := map[string]string{"newrelic_region": region, "newrelic_account_id": accountID}
	if vars["newrelic_api_key"], err = s.require(apiKeySetting); err != nil {
		return nil, err
	}
	if accountID == "" {
		if vars["newrelic_account_id"], err = s.require(accountIDSetting); err != nil {
			return nil, err
		}
	}
	addOptional(s, vars, "web_app_name", webAppNameSetting)
	return vars, nil
}

func installResources(s *session) error {
	if err := checkTools("terraform"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := accountScopedVars(s, "")
	if err != nil {
		return err
	}
	tf := s.terraform(moduleResources, vars)
	if err := tf.init(); err != nil {
		return err
	}
	return tf.apply()
}

// destroyModule destroys an add-on's Terraform state in accountID or, when
// empty, the account of this run. It refuses to run against state that
// belongs to a different account.
func destroyModule(s *session, a addon, accountID string) error {
	if err := checkTools("terraform"); err != nil {
		return err
	}
	if !s.terraform(a.module, nil).hasState() {
		fmt.Printf("No Terraform state found for the %s, nothing to remove.\n", a.what)
		return nil
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := accountScopedVars(s, accountID)
	if err != nil {
		return err
	}
	tf := s.terraform(a.module, vars)
	if other := tf.otherAccount(vars["newrelic_account_id"]); other != "" {
		return fmt.Errorf("the Terraform state for the %s is in account %s, not %s; re-run with --account-id %s to remove them",
			a.what, other, vars["newrelic_account_id"], other)
	}
	if err := tf.init(); err != nil {
		return err
	}
	if err := tf.destroy(); err != nil {
		return err
	}
	s.forget(a.setting.Env)
	if a.module == moduleBrowser {
		s.forget(browserKeys...)
	}
	return nil
}
