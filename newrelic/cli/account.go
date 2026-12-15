package main

import (
	"fmt"
	"os"
)

const moduleAccount = "nr_account"

func installAccount(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := providerVars(s)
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
	vars, err := providerVars(s)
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
