package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	k8sNamespace      = "opentelemetry-demo"
	licenseSecretName = "newrelic-license-key"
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

	step("Creating the %s namespace and license key secret", k8sNamespace)
	if _, exists := s.run.Probe("kubectl", []string{"get", "namespace", k8sNamespace}, nil); !exists {
		if err := s.run.Run("kubectl", []string{"create", "namespace", k8sNamespace}, nil); err != nil {
			return err
		}
	}
	// The secret goes through stdin so the key never appears in a command line.
	secret, err := json.Marshal(map[string]any{
		"apiVersion": "v1",
		"kind":       "Secret",
		"type":       "Opaque",
		"metadata":   map[string]string{"name": licenseSecretName, "namespace": k8sNamespace},
		"data":       map[string]string{"license-key": base64.StdEncoding.EncodeToString([]byte(licenseKey))},
	})
	if err != nil {
		return err
	}
	if err := s.run.RunInput("kubectl", []string{"apply", "-f", "-"}, nil, secret); err != nil {
		return err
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
		agentValues := s.repo.Path("k8s", "helm", "nr-browser-agent.yaml")
		envArgs, err := browserEnvArgs(agentValues, app)
		if err != nil {
			return err
		}
		demoArgs = append(demoArgs, "-f", agentValues,
			"--set-file", `components.frontend.mountedConfigMaps[0].data.monkey-patch\.js=`+s.repo.Path("browser", "monkey-patch.js"))
		demoArgs = append(demoArgs, envArgs...)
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

// browserEnvArgs returns the Helm arguments that set the value of each Browser
// environment variable in the frontend's envOverrides of the values file. The
// index of each one is looked up by name, as Helm sets list items by position.
func browserEnvArgs(valuesFile string, app browserApp) ([]string, error) {
	data, err := os.ReadFile(valuesFile)
	if err != nil {
		return nil, err
	}
	var values struct {
		Components struct {
			Frontend struct {
				EnvOverrides []struct {
					Name string `yaml:"name"`
				} `yaml:"envOverrides"`
			} `yaml:"frontend"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", valuesFile, err)
	}
	names := make([]string, 0, len(browserKeys))
	for _, o := range values.Components.Frontend.EnvOverrides {
		names = append(names, o.Name)
	}
	args := make([]string, 0, 2*len(browserKeys))
	for _, k := range browserKeys {
		i := slices.Index(names, k)
		if i < 0 {
			return nil, fmt.Errorf("%s does not declare %s in the envOverrides of the frontend", valuesFile, k)
		}
		args = append(args, "--set-string", fmt.Sprintf("components.frontend.envOverrides[%d].value=%s", i, app[k]))
	}
	return args, nil
}
