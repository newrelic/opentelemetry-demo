package main

import (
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

func installAccount(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := terraformVars(s)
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

	if os.Getenv(licenseKeySetting.Env) != "" {
		fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new sub-account's license key saved by the CLI. Unset it to deploy to the sub-account.%s\n", colorRed, licenseKeySetting.Env, colorReset)
	}
	s.remember(licenseKeySetting.Env, licenseKey)
	step("Sub-account %s created. Its license key is saved in %s for the next commands.", accountID, s.savedConfigPath())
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
	vars, err := terraformVars(s)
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
		warnSavedValuesKept("sub-account's")
		return err
	}
	if licenseErr != nil {
		fmt.Printf("%sWarning: couldn't read the sub-account's license key (%v), so the one saved in %s was not removed. Remove it if it belongs to the sub-account.%s\n",
			colorRed, licenseErr, savedConfigFile, colorReset)
	} else if s.saved[licenseKeySetting.Env] == licenseKey {
		s.forget(licenseKeySetting.Env)
	}
	if accountErr != nil {
		fmt.Printf("%sWarning: couldn't read the sub-account's ID (%v), so the Browser application details saved in %s were not removed. Remove them if they belong to the sub-account.%s\n",
			colorRed, accountErr, savedConfigFile, colorReset)
	} else if s.saved["NEW_RELIC_BROWSER_ACCOUNT_ID"] == accountID {
		s.forget(browserKeys...)
	}
	return nil
}
