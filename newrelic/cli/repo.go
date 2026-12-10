package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Repo points at the newrelic/ directory of a clone of the repository. Every
// file the CLI reads or writes is resolved from here, so the CLI behaves the
// same from any working directory.
type Repo struct {
	Root string
}

const chartVersionsFile = "k8s/chart-versions.yaml"

func isNewRelicDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, chartVersionsFile))
	return err == nil
}

// findRepo resolves the newrelic/ directory from --repo-dir, which may point
// at either the repository root or newrelic/ itself, or by walking up from
// the current directory.
func findRepo(repoDir string) (*Repo, error) {
	if repoDir != "" {
		abs, err := filepath.Abs(repoDir)
		if err != nil {
			return nil, err
		}
		for _, dir := range []string{abs, filepath.Join(abs, "newrelic")} {
			if isNewRelicDir(dir) {
				return &Repo{Root: dir}, nil
			}
		}
		return nil, fmt.Errorf("--repo-dir %s is not a clone of the New Relic OpenTelemetry Demo repository", repoDir)
	}

	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		for _, candidate := range []string{dir, filepath.Join(dir, "newrelic")} {
			if isNewRelicDir(candidate) {
				return &Repo{Root: candidate}, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("could not find the New Relic OpenTelemetry Demo repository from the current directory; run the CLI inside a clone or pass --repo-dir")
		}
		dir = parent
	}
}

// Path joins elements onto the newrelic/ directory.
func (r *Repo) Path(elem ...string) string {
	return filepath.Join(append([]string{r.Root}, elem...)...)
}

// TopLevel joins elements onto the repository root (the parent of newrelic/).
func (r *Repo) TopLevel(elem ...string) string {
	return filepath.Join(append([]string{filepath.Dir(r.Root)}, elem...)...)
}

type ChartVersions struct {
	OtelDemo string `yaml:"otelDemoChartVersion"`
	NrK8s    string `yaml:"nrK8sChartVersion"`
}

func (r *Repo) ChartVersions() (ChartVersions, error) {
	var v ChartVersions
	data, err := os.ReadFile(r.Path(chartVersionsFile))
	if err != nil {
		return v, err
	}
	if err := yaml.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("parsing %s: %w", chartVersionsFile, err)
	}
	if v.OtelDemo == "" || v.NrK8s == "" {
		return v, fmt.Errorf("%s must set otelDemoChartVersion and nrK8sChartVersion", chartVersionsFile)
	}
	return v, nil
}
