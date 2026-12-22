package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	k8sNamespace      = "opentelemetry-demo"
	licenseSecretName = "newrelic-license-key"
	browserSecretName = "newrelic-browser"
	otelDemoRelease   = "otel-demo"
	nrK8sRelease      = "nr-k8s-otel-collector"
)

var helmRepos = [][2]string{
	{"newrelic", "https://helm-charts.newrelic.com"},
	{"open-telemetry", "https://open-telemetry.github.io/opentelemetry-helm-charts"},
}

// openShift resolves --openshift or IS_OPENSHIFT_CLUSTER, and otherwise
// detects OpenShift from the cluster's API groups.
func openShift(s *session) bool {
	if v := s.get(openShiftSetting); v != "" {
		return parseBool(v)
	}
	out, ok := s.run.Probe("kubectl", []string{"api-versions"}, nil)
	detected := ok && strings.Contains(out, "security.openshift.io")
	if detected {
		fmt.Println("OpenShift detected.")
	}
	return detected
}

// checkCluster fails early when kubectl can't reach a cluster, before the
// CLI changes anything or reports a release as missing.
func checkCluster(s *session) error {
	if err := checkTools("kubectl", "helm"); err != nil {
		return err
	}
	if s.run.DryRun {
		return nil
	}
	context, ok := s.run.Probe("kubectl", []string{"config", "current-context"}, nil)
	if !ok || context == "" {
		return fmt.Errorf("kubectl has no current context: start a cluster or pick one with kubectl config use-context, then re-run")
	}
	if _, ok := s.run.Probe("kubectl", []string{"version", "--request-timeout=10s"}, nil); !ok {
		return fmt.Errorf("can't reach the Kubernetes cluster of kubectl context %q: check it's running, or pick another with kubectl config use-context", context)
	}
	return nil
}

func installK8s(s *session) error {
	if err := checkCluster(s); err != nil {
		return err
	}
	licenseKey, err := s.require(licenseKeySetting)
	if err != nil {
		return err
	}
	region, err := s.region()
	if err != nil {
		return err
	}
	versions, err := s.repo.ChartVersions()
	if err != nil {
		return err
	}
	app, err := prepareBrowser(s)
	if err != nil {
		return err
	}
	isOpenShift := openShift(s)

	step("Adding Helm repositories")
	for _, r := range helmRepos {
		if err := s.run.Run("helm", []string{"repo", "add", r[0], r[1], "--force-update"}, nil); err != nil {
			return err
		}
	}
	if err := s.run.Run("helm", []string{"repo", "update", helmRepos[0][0], helmRepos[1][0]}, nil); err != nil {
		return err
	}

	step("Creating the %s namespace and its secrets", k8sNamespace)
	if _, exists := s.run.Probe("kubectl", []string{"get", "namespace", k8sNamespace}, nil); !exists {
		if err := s.run.Run("kubectl", []string{"create", "namespace", k8sNamespace}, nil); err != nil {
			return err
		}
	}
	if err := applySecret(s, licenseSecretName, map[string]string{"license-key": licenseKey}); err != nil {
		return err
	}
	if app != nil {
		data := make(map[string]string, len(browserSecretKeys))
		for env, key := range browserSecretKeys {
			data[key] = app[env]
		}
		if err := applySecret(s, browserSecretName, data); err != nil {
			return err
		}
	}

	step("Installing the New Relic Kubernetes OpenTelemetry collector")
	nrArgs := []string{"upgrade", "--install", nrK8sRelease, "newrelic/nr-k8s-otel-collector",
		"--version", versions.NrK8s, "-n", k8sNamespace,
		"-f", s.repo.Path("k8s", "helm", "nr-k8s-otel-collector.yaml"),
		"--set", "global.region=" + strings.ToLower(region)}
	if isOpenShift {
		nrArgs = append(nrArgs, "--set", "provider=OPEN_SHIFT")
	}
	if err := s.run.Run("helm", nrArgs, nil); err != nil {
		return err
	}

	step("Installing the OpenTelemetry Demo")
	demoArgs := []string{"upgrade", "--install", otelDemoRelease, "open-telemetry/opentelemetry-demo",
		"--version", versions.OtelDemo, "-n", k8sNamespace,
		"-f", s.repo.Path("k8s", "helm", "opentelemetry-demo.yaml")}
	if app != nil {
		demoArgs = append(demoArgs, "-f", s.repo.Path("k8s", "helm", "nr-browser-agent.yaml"),
			"--set-file", `components.frontend.mountedConfigMaps[0].data.monkey-patch\.js=`+s.repo.Path("browser", "monkey-patch.js"))
	}
	if isOpenShift {
		demoArgs = append(demoArgs, "--set", "serviceAccount.create=false", "--set", "serviceAccount.name="+k8sNamespace)
	}
	if err := s.run.Run("helm", demoArgs, nil); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Printf("Open the store with: kubectl -n %s port-forward svc/frontend-proxy 8080:8080\n", k8sNamespace)
	return nil
}

func waitK8s(s *session) error {
	if err := checkCluster(s); err != nil {
		return err
	}
	step("Waiting up to 5 minutes for all pods to be running")
	return s.run.Run("kubectl", []string{"wait", "--for=condition=Ready", "pod", "--all",
		"--field-selector=status.phase!=Succeeded", "-n", k8sNamespace, "--timeout=300s"}, nil)
}

func uninstallK8s(s *session) error {
	c := &cleanup{}
	if c.check("remove the demo from Kubernetes", checkCluster(s)) {
		for _, release := range []string{otelDemoRelease, nrK8sRelease} {
			if _, exists := s.run.Probe("helm", []string{"status", release, "-n", k8sNamespace}, nil); !exists {
				fmt.Printf("Helm release %s not found, skipping.\n", release)
				continue
			}
			c.check("uninstall the Helm release "+release, s.run.Run("helm", []string{"uninstall", release, "-n", k8sNamespace}, nil))
		}
		if _, exists := s.run.Probe("kubectl", []string{"get", "namespace", k8sNamespace}, nil); exists {
			c.check("delete the "+k8sNamespace+" namespace", s.run.Run("kubectl", []string{"delete", "namespace", k8sNamespace}, nil))
		}
	}
	return c.err()
}

var browserSecretKeys = map[string]string{
	"NEW_RELIC_BROWSER_LICENSE_KEY":    "license-key",
	"NEW_RELIC_BROWSER_APPLICATION_ID": "application-id",
	"NEW_RELIC_BROWSER_ACCOUNT_ID":     "account-id",
	"NEW_RELIC_BROWSER_TRUST_KEY":      "trust-key",
	"NEW_RELIC_BROWSER_AGENT_ID":       "agent-id",
	browserBeaconEnv:                   "beacon",
}

func applySecret(s *session, name string, values map[string]string) error {
	data := make(map[string]string, len(values))
	for k, v := range values {
		data[k] = base64.StdEncoding.EncodeToString([]byte(v))
	}
	secret, err := json.Marshal(map[string]any{
		"apiVersion": "v1",
		"kind":       "Secret",
		"type":       "Opaque",
		"metadata":   map[string]string{"name": name, "namespace": k8sNamespace},
		"data":       data,
	})
	if err != nil {
		return err
	}
	return s.run.RunInput("kubectl", []string{"apply", "-f", "-"}, nil, secret)
}
