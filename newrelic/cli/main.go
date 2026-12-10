package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type target struct {
	name  string
	short string
	run   func(*session) error
	flags []setting
	// extra adds flags that aren't settings.
	extra func(*cobra.Command)
}

type action struct {
	name    string
	short   string
	targets []target
}

var (
	deployFlags  = []setting{licenseKeySetting, enableBrowserSetting, withResourcesSetting, apiKeySetting, accountIDSetting, webAppNameSetting}
	accountFlags = []setting{apiKeySetting, parentAccountIDSetting, subaccountNameSetting, adminGroupNameSetting,
		adminRoleNameSetting, adminAuthDomainSetting, readonlyEmailSetting, readonlyNameSetting,
		readonlyRoleNameSetting, readonlyAuthDomainSetting}
	accountScopedFlags = []setting{apiKeySetting, accountIDSetting, webAppNameSetting}
	validateFlags      = []setting{apiKeySetting, accountIDSetting}
)

func openShiftFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("openshift", false, "install for OpenShift; auto-detected when not set [$IS_OPENSHIFT_CLUSTER]")
}

func removeExtrasFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("remove-browser", false, "also delete the Browser application created with --enable-browser (the default answer in a terminal)")
	cmd.Flags().Bool("remove-resources", false, "also delete the alerts and SLOs created with --with-resources (the default answer in a terminal)")
}

func cleanupFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("cleanup", false, "uninstall the deployment after a successful validation")
}

var actions = []action{
	{name: "install", short: "Install or update the demo, or create a New Relic sub-account for it", targets: []target{
		{name: "k8s", short: "Deploy the demo to Kubernetes with Helm, or update an existing deployment", run: installK8s, flags: deployFlags, extra: openShiftFlag},
		{name: "docker", short: "Deploy the demo with Docker Compose, or update an existing deployment", run: installDocker, flags: deployFlags},
		{name: "account", short: "Create a New Relic sub-account and license key with Terraform, or update an existing one", run: installAccount, flags: accountFlags},
	}},
	{name: "uninstall", short: "Remove the demo, or delete its New Relic sub-account", targets: []target{
		{name: "k8s", short: "Remove the demo from Kubernetes", run: uninstallK8s, flags: accountScopedFlags, extra: removeExtrasFlags},
		{name: "docker", short: "Stop and remove the Docker Compose deployment and its volumes", run: uninstallDocker, flags: accountScopedFlags, extra: removeExtrasFlags},
		{name: "account", short: "Delete the sub-account, after removing the alerts, SLOs and Browser application in it", run: uninstallAccount, flags: accountFlags},
	}},
	{name: "validate", short: "Check that the demo is running and reporting to New Relic", targets: []target{
		{name: "k8s", short: "Wait for the Kubernetes pods, then check New Relic", run: validateDeployment(waitK8s, uninstallK8s), flags: validateFlags, extra: cleanupFlag},
		{name: "docker", short: "Wait for the Docker containers, then check New Relic", run: validateDeployment(waitDocker, uninstallDocker), flags: validateFlags, extra: cleanupFlag},
		{name: "newrelic", short: "Only check that the demo's telemetry is in New Relic", run: validateNewRelic, flags: validateFlags},
	}},
}

func execute(cmd *cobra.Command, run func(*session) error) error {
	s, err := newSession(cmd)
	if err != nil {
		return err
	}
	// Save even after a failure, so that a partial uninstall doesn't leave
	// details of deleted New Relic resources behind for the next command.
	err = run(s)
	if saveErr := s.save(); err == nil {
		err = saveErr
	}
	return err
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "nr-otel-cli",
		Short:         "Deploy the OpenTelemetry Demo with New Relic",
		Long:          "Deploy the OpenTelemetry Demo to Kubernetes or Docker with New Relic, optionally with Browser monitoring, alerts and SLOs.\nIt can also create a New Relic sub-account for the demo.\nRun without arguments in a terminal for an interactive menu.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !isInteractive() {
				return cmd.Help()
			}
			return wizard(cmd)
		},
	}
	pf := root.PersistentFlags()
	pf.String("working-dir", "", "the newrelic/ directory of a clone of the repository (default: the current directory)")
	pf.Bool("dry-run", false, "print the commands that would run without running them")
	pf.Bool("verbose", false, "show the full output of helm, kubectl, docker and terraform, including Terraform's full plan")
	pf.Bool("auto-approve-terraform", false, "apply Terraform changes without asking for approval; required without a terminal")
	pf.String(regionSetting.Flag, "", fmt.Sprintf("%s [$%s]", regionSetting.Usage, regionSetting.Env))

	for _, a := range actions {
		ac := &cobra.Command{Use: a.name, Short: a.short, Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
		for _, t := range a.targets {
			run := t.run
			tc := &cobra.Command{
				Use:   t.name,
				Short: t.short,
				Args:  cobra.NoArgs,
				RunE:  func(cmd *cobra.Command, _ []string) error { return execute(cmd, run) },
			}
			addFlags(tc, t.flags...)
			if t.extra != nil {
				t.extra(tc)
			}
			ac.AddCommand(tc)
		}
		root.AddCommand(ac)
	}
	return root
}

// wizard is the interactive menu shown when the CLI runs without arguments.
func wizard(root *cobra.Command) error {
	fmt.Println(colorCyan + "=======================================================" + colorReset)
	fmt.Println(colorBold + "New Relic OpenTelemetry Demo - CLI" + colorReset)
	names := make([]string, len(actions))
	for i, a := range actions {
		names[i] = a.short
	}
	for {
		s, err := newSession(root)
		if err != nil {
			return err
		}
		region := s.get(regionSetting)
		if region == "" {
			region = "US"
		}
		accountID := s.get(accountIDSetting)
		if accountID == "" {
			accountID = colorDim + "not set" + colorReset
		}
		fmt.Printf("\nWorking directory: %s\nRegion: %s  Account ID: %s  License key: %s  User API key: %s\n",
			s.repo.Root, region, accountID,
			maskValue(s.get(licenseKeySetting)), maskValue(s.get(apiKeySetting)))

		ai, ok := promptChoice("Choose an action:", names)
		if !ok {
			return nil
		}
		a := actions[ai]
		targets := make([]string, len(a.targets))
		for i, t := range a.targets {
			targets[i] = fmt.Sprintf("%-10s %s", t.name, t.short)
		}
		ti, ok := promptChoice(fmt.Sprintf("%s: choose a target:", a.name), targets)
		if !ok {
			continue
		}
		t := a.targets[ti]
		step("Running: %s %s", a.name, t.name)
		if err := t.run(s); err != nil {
			fmt.Printf("%sError: %v%s\n", colorRed, err, colorReset)
		}
		if err := s.save(); err != nil {
			return err
		}
	}
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}
}
