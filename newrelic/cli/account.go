package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	moduleAccount      = "nr_account"
	licenseKeyAttempts = 10
	licenseKeyWait     = 60 * time.Second
)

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
		if err := setTerraformDefault(vars, "newrelic_api_key", key, source, func(a, b string) bool { return a == b }); err != nil {
			return nil, err
		}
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
	if _, err := tf.apply("-target=newrelic_account_management.subaccount"); err != nil {
		return err
	}
	accountID, err := tf.output("account_id")
	if err != nil {
		return err
	}

	step("Granting access and creating the license key")
	if err := createLicenseKey(s, tf); err != nil {
		return err
	}
	licenseKey, err := tf.output("license_key")
	if err != nil {
		return err
	}
	s.run.AddSecret(licenseKey)

	for _, st := range []setting{licenseKeySetting, accountIDSetting} {
		if os.Getenv(st.Env) != "" {
			fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new sub-account's value saved by the CLI. Unset it to deploy to the sub-account.%s\n", colorRed, st.Env, colorReset)
		}
	}
	s.remember(licenseKeySetting.Env, licenseKey)
	s.remember(accountIDSetting.Env, accountID)
	step("Sub-account %s created. Its license key and ID are saved in %s for the next commands.", accountID, s.savedConfigPath())
	return nil
}

// createLicenseKey applies the admin access grant and the license key. New
// Relic takes minutes to apply a grant, and refuses to create the key with
// FORBIDDEN until then, so that error is retried. The user approved the plan
// with the first attempt, so the retries don't ask again.
func createLicenseKey(s *session, tf *terraform) error {
	var extra []string
	for attempt := 1; ; attempt++ {
		printed, err := tf.apply(extra...)
		if err == nil {
			return nil
		}
		if !strings.Contains(printed, "FORBIDDEN") {
			return err
		}
		if attempt == licenseKeyAttempts {
			return fmt.Errorf("the license key is still refused after %d attempts: check that the user of the API key is in the admin group, and that the group's role can create license keys: %w", attempt, err)
		}
		fmt.Printf("%sNew Relic hasn't applied the admin access grant yet (attempt %d/%d): retrying in %.0fs. This can take 5-10 minutes.%s\n",
			colorRed, attempt, licenseKeyAttempts, licenseKeyWait.Seconds(), colorReset)
		time.Sleep(licenseKeyWait)
		if !s.autoApprove {
			extra = []string{"-auto-approve"}
		}
	}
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
	licenseKey, licenseErr := tf.output("license_key")
	accountID, accountErr := tf.output("account_id")
	if err := tf.destroy(); err != nil {
		return err
	}
	if err := errors.Join(licenseErr, accountErr); err != nil {
		fmt.Printf("%sWarning: couldn't read the sub-account's license key and ID (%v), so the values saved in %s were not removed. Remove them if they belong to the sub-account.%s\n",
			colorRed, err, savedConfigFile, colorReset)
		return nil
	}
	// Remove the values saved for the sub-account we just deleted, but not
	// those of another account.
	for env, deleted := range map[string]string{licenseKeySetting.Env: licenseKey, accountIDSetting.Env: accountID} {
		if s.saved[env] == deleted {
			s.forget(env)
		}
	}
	// The Browser application of the sub-account is deleted with it.
	if s.saved["NEW_RELIC_BROWSER_ACCOUNT_ID"] == accountID {
		s.forget(browserKeys...)
	}
	return nil
}
