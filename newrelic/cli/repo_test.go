package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFindRepo(t *testing.T) {
	dir := t.TempDir()
	if _, err := findRepo(dir); err == nil || !strings.Contains(err.Error(), "is not the newrelic/ directory") {
		t.Errorf("findRepo() without chart versions error = %v", err)
	}
	writeChartVersions(t, dir, "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n")
	repo, err := findRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if repo.Root != dir {
		t.Errorf("repo root = %q, want %q", repo.Root, dir)
	}
}

func TestRepoPaths(t *testing.T) {
	r := &Repo{Root: filepath.Join("clone", "newrelic")}
	if got, want := r.Path("docker", "docker-compose.yml"), filepath.Join("clone", "newrelic", "docker", "docker-compose.yml"); got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
	if got, want := r.TopLevel(".env"), filepath.Join("clone", ".env"); got != want {
		t.Errorf("TopLevel() = %q, want %q", got, want)
	}
}

func TestChartVersions(t *testing.T) {
	cases := []struct {
		name    string
		content string
		write   bool
		want    ChartVersions
		wantErr string
	}{
		{"valid", "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n", true, ChartVersions{OtelDemo: "1.0.0", NrK8s: "2.0.0"}, ""},
		{"missing nr-k8s version", "otelDemoChartVersion: 1.0.0\n", true, ChartVersions{}, "must set otelDemoChartVersion and nrK8sChartVersion"},
		{"invalid yaml", "otelDemoChartVersion: [\n", true, ChartVersions{}, "parsing"},
		{"missing file", "", false, ChartVersions{}, "no such file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.write {
				writeChartVersions(t, dir, tc.content)
			}
			got, err := (&Repo{Root: dir}).ChartVersions()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ChartVersions() error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("ChartVersions() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
